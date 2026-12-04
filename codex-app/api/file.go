package api

import (
	"codex-app/client"
	"codex-app/db"
	"codex-app/model"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateFile(c *gin.Context) {
	var fileToCreate model.File
	if err := c.ShouldBindJSON(&fileToCreate); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	id := db.SaveFile(&fileToCreate)
	client.InterpolClient.Query(fileToCreate.PersonalData, c.Request.Context())
	c.JSON(http.StatusCreated, gin.H{"id": id})
}

func ReadFile(c *gin.Context) {
	if c.Param("id") == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id is required"})
		return
	}

	if file := db.ReadFile(c.Param("id")); file == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
	} else {
		c.JSON(http.StatusOK, file)
	}
}
