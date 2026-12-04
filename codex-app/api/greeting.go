package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

func Greeting(c *gin.Context) {
	name := c.Param("name")
	greetingPrefix := viper.GetString("greeting-prefix")
	message := fmt.Sprintf("%s%s", greetingPrefix, name)

	result := gin.H{
		"message": message,
	}

	c.JSON(http.StatusOK, result)
}
