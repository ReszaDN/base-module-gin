package middleware

import (
	"net/http"

	"base-module/utils"

	"github.com/gin-gonic/gin"
)

func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Akses ditolak. Token tidak ditemukan."})
			return
		}

		claims, err := utils.VerifyToken(authHeader)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Token tidak valid atau sudah expired."})
			return
		}
		c.Set("user_id", claims["user_id"])
		c.Set("ref_id", claims["ref_id"])
		c.Set("role", claims["role"])

		c.Next()
	}
}
