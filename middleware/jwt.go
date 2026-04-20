package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func JwtAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "no token"})
			c.Abort()
			return
		}
		// 假设token = "Bearer PF9SeH0NhJnl7hJcIcelBbUYC6IO3qrn"
		parts := strings.Split(token, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.Abort()
			return
		}
		c.Next()
	}
}
