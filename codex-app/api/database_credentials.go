package api

import (
	"net/http"

	codexvault "codex-app/vault"

	"github.com/gin-gonic/gin"
)

func GenerateCredentials(c *gin.Context) {
	ctx := c.Request.Context()
	user, password := codexvault.MongoCredentials(ctx)

	c.JSON(http.StatusOK, gin.H{
		"user":     user,
		"password": password,
	})
}
