package main

import (
	"codex-query-app/server"
	"codex-query-app/tracing"
	exvault "codex-query-app/vault"
	"fmt"

	"github.com/spf13/viper"
)

func main() {
	initConfig()
	exvault.InitVault()
	tracing.InitTracing()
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
