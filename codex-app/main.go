package main

import (
	"codex-app/client"
	"codex-app/db"
	"codex-app/server"
	"codex-app/tracing"
	exvault "codex-app/vault"
	"fmt"

	"github.com/spf13/viper"
)

func main() {
	initConfig()
	exvault.InitVault()
	db.InitDatabase()
	tracing.InitTracing()
	client.InitQueryClient()
	server.StartServer()
}

func initConfig() {
	viper.SetConfigName("config")
	viper.AddConfigPath(".")

	err := viper.ReadInConfig()
	if err != nil {
		panic(fmt.Errorf("fatal error config file: %w", err))
	}

	viper.WatchConfig()
}
