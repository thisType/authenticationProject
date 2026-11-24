package httpserver

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func HealthHandler(c *gin.Context) {

	c.JSON(http.StatusOK, gin.H{
		"ok":      "success",
		"service": "go-auth",
		"time":    time.Now(),
	})
}
