package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"afl-plataforma-mobile-api/internal/utils"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func newProtectedRouter(jwt *utils.JWTManager) *gin.Engine {
	r := gin.New()
	r.GET("/protected", Auth(jwt), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"user_id": c.GetUint(ContextUserIDKey)})
	})
	return r
}

func doAuthRequest(r *gin.Engine, headerValue string, includeHeader bool) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	if includeHeader {
		req.Header.Set("Authorization", headerValue)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestAuthMiddleware(t *testing.T) {
	jwt := utils.NewJWTManager("test-secret", time.Hour)
	token, err := jwt.Generate(42, "maria@exemplo.com")
	if err != nil {
		t.Fatalf("erro ao gerar token: %v", err)
	}
	r := newProtectedRouter(jwt)

	tests := []struct {
		name     string
		header   string
		include  bool
		wantCode int
	}{
		{"Bearer válido", "Bearer " + token, true, http.StatusOK},
		{"bearer minúsculo", "bearer " + token, true, http.StatusOK},
		{"token puro", token, true, http.StatusOK},
		{"token com espaços", "  Bearer   " + token + "  ", true, http.StatusOK},
		{"sem header", "", false, http.StatusUnauthorized},
		{"header vazio", "", true, http.StatusUnauthorized},
		{"esquema inválido", "Basic " + token, true, http.StatusUnauthorized},
		{"token inválido", "Bearer abc.def.ghi", true, http.StatusUnauthorized},
		{"Bearer sem token", "Bearer ", true, http.StatusUnauthorized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := doAuthRequest(r, tt.header, tt.include)
			if w.Code != tt.wantCode {
				t.Fatalf("esperado status %d, obtido %d: %s", tt.wantCode, w.Code, w.Body.String())
			}
		})
	}
}

func TestAuthMiddlewareSetsUserID(t *testing.T) {
	jwt := utils.NewJWTManager("test-secret", time.Hour)
	token, _ := jwt.Generate(42, "maria@exemplo.com")
	r := newProtectedRouter(jwt)

	w := doAuthRequest(r, "Bearer "+token, true)
	if w.Code != http.StatusOK {
		t.Fatalf("esperado 200, obtido %d", w.Code)
	}
	if body := w.Body.String(); body != `{"user_id":42}` {
		t.Fatalf("user_id não foi definido no contexto: %s", body)
	}
}

func TestAuthMiddlewareRejectsTokenFromOtherSecret(t *testing.T) {
	jwt := utils.NewJWTManager("test-secret", time.Hour)
	other := utils.NewJWTManager("outro-secret", time.Hour)
	token, _ := other.Generate(1, "maria@exemplo.com")
	r := newProtectedRouter(jwt)

	w := doAuthRequest(r, "Bearer "+token, true)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("esperado 401, obtido %d", w.Code)
	}
}
