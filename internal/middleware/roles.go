package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func GetAdminRole() gin.HandlerFunc {
	return func(c *gin.Context) {

		val, err := GetRole(c)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "UnAuthorized"})
			return
		}

		if !strings.EqualFold(val, "admin") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "UnAuthorized"})
		}

		c.Next()

	}
}
