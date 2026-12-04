package server

import (
	"codex-app/api"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)

func StartServer() {
	r := gin.Default()

	r.Use(otelgin.Middleware(viper.GetString("app.name")))

	r.GET("/greeting/:name", func(c *gin.Context) {
		api.Greeting(c)
	})

	r.GET("/leak", func(c *gin.Context) {
		api.VaultSecrets(c)
	})

	r.GET("/credentials", func(c *gin.Context) {
		api.GenerateCredentials(c)
	})

	r.POST("/file", func(c *gin.Context) {
		api.CreateFile(c)
	})

	r.GET("/file/:id", func(c *gin.Context) {
		api.ReadFile(c)
	})

	r.GET("/query/:id", func(c *gin.Context) {
		api.QueryInterpol(c)
	})

	r.Run()
}
