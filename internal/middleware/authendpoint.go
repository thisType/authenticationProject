package middleware

import (
	"authenticationProject/internal/auth"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	userid = "auth.userid"
	role   = "auth.role"
)

func GetAuthRequired(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Missing authorization header",
			})
			return
		}
		tknString := strings.TrimPrefix(authHeader, "Bearer ")
		if tknString == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Missing token",
			})
			return
		}
		clms, err := auth.ParseToken(secret, tknString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid token",
			})
			return
		}
		c.Set(userid, clms.Subject)
		c.Set(role, clms.Role)
		c.Next()
	}
}

func GetUserId(c *gin.Context) (string, error) {
	val, ok := c.Get(userid)
	if ok {
		return val.(string), nil
	}
	return "", errors.New("user not found")
}

func GetRole(c *gin.Context) (string, error) {
	val, ok := c.Get(role)
	if ok {
		return val.(string), nil
	}
	return "", errors.New("role not found")
}
