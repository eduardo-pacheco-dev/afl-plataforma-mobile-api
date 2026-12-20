package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"afl-plataforma-mobile-api/internal/models"

	"github.com/gin-gonic/gin"
)

type fakeUserFinder struct {
	users map[uint]*models.User
	err   error
}

func (f *fakeUserFinder) FindByID(id uint) (*models.User, error) {
	if f.err != nil {
		return nil, f.err
	}
	user, ok := f.users[id]
	if !ok {
		return nil, errors.New("não encontrado")
	}
	return user, nil
}

func adminRouter(finder UserFinder, setUserID bool, userID uint) *gin.Engine {
	r := gin.New()
	r.GET("/admin", func(c *gin.Context) {
		if setUserID {
			c.Set(ContextUserIDKey, userID)
		}
		c.Next()
	}, RequireAdmin(finder), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
	return r
}

func TestRequireAdmin(t *testing.T) {
	finder := &fakeUserFinder{users: map[uint]*models.User{
		1: {ID: 1, Role: models.UserRoleAdmin, Status: models.UserStatusActive},
		2: {ID: 2, Role: models.UserRoleUser, Status: models.UserStatusActive},
		3: {ID: 3, Role: models.UserRoleAdmin, Status: models.UserStatusPending},
	}}

	tests := []struct {
		name      string
		setUserID bool
		userID    uint
		wantCode  int
	}{
		{"admin ativo permitido", true, 1, http.StatusOK},
		{"usuário comum bloqueado", true, 2, http.StatusForbidden},
		{"admin pendente bloqueado", true, 3, http.StatusForbidden},
		{"usuário inexistente", true, 99, http.StatusUnauthorized},
		{"sem usuário no contexto", false, 0, http.StatusUnauthorized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := adminRouter(finder, tt.setUserID, tt.userID)
			req := httptest.NewRequest(http.MethodGet, "/admin", nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != tt.wantCode {
				t.Fatalf("esperado %d, obtido %d: %s", tt.wantCode, w.Code, w.Body.String())
			}
		})
	}
}
