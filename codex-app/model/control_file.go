package model

import (
	"go.mongodb.org/mongo-driver/v2/bson"
)

type File struct {
	ID           bson.ObjectID `json:"id" bson:"_id,omitempty"`
	PersonalData PersonalData  `json:"personal_data" bson:"personal_data"`
	QueryResult  *QueryResult  `json:"query_result,omitempty" bson:"query_result,omitempty"`
}

type PersonalData struct {
	FirstName string `json:"first_name" bson:"first_name"`
	LastName  string `json:"last_name" bson:"last_name"`
	City      string `json:"city" bson:"city"`
}

type QueryResult struct {
	System string     `json:"system" bson:"system"`
	State  WantedMode `json:"state" bson:"state"`
}

type WantedMode int

const (
	ALIVE WantedMode = iota
	DEAD
	DEAD_OR_ALIVE
)
