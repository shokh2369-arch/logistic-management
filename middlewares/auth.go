package middlewares

import (
	"net/http"

	"example.com/logistic_management/utils"
	"github.com/gin-gonic/gin"
)

func Authenticate(c *gin.Context) {
	token := c.GetHeader("Authorization")
	if token == "" {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "You did not input the token"})
		return
	}
	username, err := utils.TokenVerification(token)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Invalid token"})
		return
	}

	c.Set("username", username)
	c.Next()
}
