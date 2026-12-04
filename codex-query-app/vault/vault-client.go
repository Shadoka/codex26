package vault

import (
	"context"
	"log"
	"time"

	"github.com/hashicorp/vault-client-go"
	"github.com/spf13/viper"
)

var VaultClient *vault.Client

func InitVault() {
	vaultUrl := viper.GetString("vault.url")
	var err error
	VaultClient, err = vault.New(
		vault.WithAddress(vaultUrl),
		vault.WithRequestTimeout(30*time.Second),
	)
	if err != nil {
		log.Fatal(err)
	}

	vaultToken := viper.GetString("vault.token")
	if err = VaultClient.SetToken(vaultToken); err != nil {
		log.Fatal(err)
	}

	generalSecret, err := VaultClient.Secrets.KvV2Read(context.TODO(), "general", vault.WithMountPath("codex-kv"))
	if err != nil {
		log.Fatal(err)
	}

	viper.Set("database_url", generalSecret.Data.Data["database_url"])
	viper.Set("jaeger_url", generalSecret.Data.Data["jaeger_url"])
}
