package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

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

func InterpolQuery(c *gin.Context) {
	result := QueryResult{
		System: "interpol",
		State:  DEAD_OR_ALIVE,
	}
	c.JSON(http.StatusOK, result)
}
