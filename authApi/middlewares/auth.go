package middlewares

import (
	"authentication/helpers"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func Authentication() gin.HandlerFunc {

	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization") // Authorization: Bearer <token>

		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "authorization header required"})
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token format"})
			c.Abort()
			return
		}

		tokenString := parts[1]

		claims, err := helpers.ValidateToken(tokenString)

		// authHeader = strings.TrimPrefix(authHeader, "Bearer ") // Remove Bearer
		// claims, err := helpers.ValidateToken(authHeader)

		// claims → user data (id, role, etc.)
		// err → if token invalid

		if err != nil {
			log.Printf("Token Validation Error: %v", err)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}
		c.Set("claims", claims) // Store claims in context
		c.Next()
	}
}
