package middleware

import (
	"auth_center/common"
	"github.com/gin-gonic/gin"
	"net/http"
	"strings"
)

func UserMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization başlygy ýok"})
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization format nädogry"})
			c.Abort()
			return
		}

		tokenString := parts[1]

		claims, err := utils.ValidateUserToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token nädogry ýa-da möhleti geçdi"})
			c.Abort()
			return
		}

		c.Set("user", claims)
		c.Next()
	}
}
