package middleware

import (
	"net/http"
	"strings"

	"next-media/internal/service"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(authService *service.AuthService, excludes ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check if the request path is in the excludes list
		for _, exclude := range excludes {
			if c.Request.URL.Path == exclude {
				c.Next()
				return
			}
		}

		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "authorization header required"})
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header format"})
			c.Abort()
			return
		}

		claims, err := authService.ValidateToken(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}

		// 设置用户ID
		userID, err := authService.GetUserIDFromClaims(claims)
		if err == nil {
			c.Set("userID", userID)
		}

		c.Set("claims", claims)
		c.Next()
	}
}
