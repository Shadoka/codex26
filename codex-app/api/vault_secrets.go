package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

func VaultSecrets(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"user":     viper.Get("user"),
		"password": viper.Get("password"),
	})
}
