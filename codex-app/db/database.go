package db

import (
	"codex-app/model"
	codexvault "codex-app/vault"
	"context"
	"errors"
	"log"

	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var Client *mongo.Client
var Collection *mongo.Collection

func InitDatabase() {
	ctx := context.Background()
	client, err := mongo.Connect(BuildClientOptions(ctx))
	if err != nil {
		log.Fatal(err)
	}
	Client = client

	mongoDb := client.Database("admin")
	collection := mongoDb.Collection("files")
	Collection = collection
}

func BuildClientOptions(ctx context.Context) *options.ClientOptions {
	clientOptions := options.Client().ApplyURI(viper.GetString("database_url"))
	user, pwd := codexvault.MongoCredentials(ctx)
	clientOptions.SetAuth(options.Credential{
		AuthMechanism: "SCRAM-SHA-1",
		Username:      user,
		Password:      pwd,
	})
	clientOptions.SetBSONOptions(&options.BSONOptions{
		UseJSONStructTags: false,
		OmitZeroStruct:    true,
	})
	return clientOptions
}

func SaveFile(file *model.File) string {
	result, err := Collection.InsertOne(context.TODO(), file)
	if err != nil {
		log.Println(err)
	}

	return result.InsertedID.(bson.ObjectID).Hex()
}

func ReadFile(id string) *model.File {
	objId, err := bson.ObjectIDFromHex(id)
	if err != nil {
		log.Println(err)
		return nil
	}

	dbResult := Collection.FindOne(context.TODO(), bson.M{"_id": objId})
	if errors.Is(dbResult.Err(), mongo.ErrNoDocuments) {
		return nil
	}

	var result model.File
	err = dbResult.Decode(&result)
	if err != nil {
		log.Println(err)
	}
	return &result
}
