package middleware

import (
	"net/http"

	"afl-plataforma-mobile-api/internal/models"

	"github.com/gin-gonic/gin"
)

type UserFinder interface {
	FindByID(id uint) (*models.User, error)
}

// RequireAdmin exige que o usuário autenticado (definido pelo middleware Auth) seja um administrador ativo.
func RequireAdmin(users UserFinder) gin.HandlerFunc {
	return func(c *gin.Context) {
		value, exists := c.Get(ContextUserIDKey)
		userID, ok := value.(uint)
		if !exists || !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"message": "usuário não autenticado",
			})
			return
		}

		user, err := users.FindByID(userID)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"message": "usuário não encontrado",
			})
			return
		}

		if user.Role != models.UserRoleAdmin || user.Status != models.UserStatusActive {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"success": false,
				"message": "acesso restrito a administradores",
			})
			return
		}

		c.Next()
	}
}
