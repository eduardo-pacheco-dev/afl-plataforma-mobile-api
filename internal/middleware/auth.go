package middleware

import (
	"net/http"
	"strings"

	"afl-plataforma-mobile-api/internal/utils"

	"github.com/gin-gonic/gin"
)

const ContextUserIDKey = "user_id"

func Auth(jwtManager *utils.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"message": "token de autenticação não informado",
			})
			return
		}

		header = strings.TrimSpace(header)
		tokenString := header

		parts := strings.SplitN(header, " ", 2)
		if len(parts) == 2 {
			if !strings.EqualFold(parts[0], "Bearer") {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
					"success": false,
					"message": "formato do header Authorization deve ser: Bearer <token>",
				})
				return
			}
			tokenString = strings.TrimSpace(parts[1])
		}

		if tokenString == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"message": "token de autenticação não informado",
			})
			return
		}

		claims, err := jwtManager.Parse(tokenString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"message": "token inválido ou expirado",
			})
			return
		}

		c.Set(ContextUserIDKey, claims.UserID)
		c.Next()
	}
}
