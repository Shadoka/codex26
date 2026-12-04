package api

import (
	"codex-app/client"
	"codex-app/db"
	"net/http"

	"github.com/gin-gonic/gin"
)

func QueryInterpol(c *gin.Context) {
	if c.Param("id") == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id is required"})
		return
	}

	if file := db.ReadFile(c.Param("id")); file == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
	} else {
		file.QueryResult = client.InterpolClient.Query(file.PersonalData, c.Request.Context())
		c.JSON(http.StatusOK, file)
	}
}
