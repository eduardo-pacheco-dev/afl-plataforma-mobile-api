package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"afl-plataforma-mobile-api/internal/dto"
	"afl-plataforma-mobile-api/internal/models"
	"afl-plataforma-mobile-api/internal/utils"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func testJWT() *utils.JWTManager {
	return utils.NewJWTManager("test-secret", time.Hour)
}

func authRouter(h *AuthHandler) *gin.Engine {
	r := gin.New()
	r.POST("/signup", h.Signup)
	r.POST("/login", h.Login)
	return r
}

func performJSONRequest(t *testing.T, r http.Handler, method, path string, body any, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if s, ok := body.(string); ok {
			buf.WriteString(s)
		} else if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("erro ao serializar body: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func decodeAuthResponse(t *testing.T, w *httptest.ResponseRecorder) dto.AuthResponse {
	t.Helper()
	var resp dto.AuthResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("erro ao decodificar resposta: %v (body: %s)", err, w.Body.String())
	}
	return resp
}

func TestSignupSuccess(t *testing.T) {
	repo := newFakeUserRepo()
	jwt := testJWT()
	h := NewAuthHandler(repo, jwt)
	r := authRouter(h)

	w := performJSONRequest(t, r, http.MethodPost, "/signup", map[string]string{
		"name":     "  Maria Silva ",
		"email":    "MARIA@Exemplo.com ",
		"password": "secret123",
	}, nil)

	if w.Code != http.StatusCreated {
		t.Fatalf("esperado status 201, obtido %d: %s", w.Code, w.Body.String())
	}

	var resp dto.UserResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("erro ao decodificar resposta: %v", err)
	}
	if !resp.Success {
		t.Fatal("esperado success=true")
	}
	if resp.Data.Email != "maria@exemplo.com" {
		t.Errorf("e-mail deveria ser normalizado, obtido %q", resp.Data.Email)
	}
	if resp.Data.Name != "Maria Silva" {
		t.Errorf("nome deveria ser trimado, obtido %q", resp.Data.Name)
	}
	if resp.Data.Status != "pending" {
		t.Errorf("usuário novo deveria ficar com status pending, obtido %q", resp.Data.Status)
	}
	if resp.Data.Role != "user" {
		t.Errorf("papel padrão deveria ser user, obtido %q", resp.Data.Role)
	}
	if resp.Message != "Usuário cadastrado com sucesso. Aguardando aprovação." {
		t.Errorf("mensagem inesperada: %q", resp.Message)
	}
	if bytes.Contains(w.Body.Bytes(), []byte("token")) {
		t.Fatal("signup pendente não deveria retornar token")
	}
	if bytes.Contains(w.Body.Bytes(), []byte("secret123")) {
		t.Fatal("senha não deveria aparecer na resposta")
	}

	// O hash salvo no repositório não pode ser a senha em texto puro.
	for _, u := range repo.users {
		if u.Password == "secret123" {
			t.Fatal("senha foi salva em texto puro")
		}
		if !utils.CheckPassword(u.Password, "secret123") {
			t.Fatal("hash da senha não corresponde à senha original")
		}
		if u.Status != "pending" {
			t.Errorf("status persistido deveria ser pending, obtido %q", u.Status)
		}
		if u.Role != "user" {
			t.Errorf("papel persistido deveria ser user, obtido %q", u.Role)
		}
	}
}

func TestSignupDuplicateEmail(t *testing.T) {
	repo := newFakeUserRepo()
	repo.add(models.User{Name: "Existente", Email: "maria@exemplo.com", Password: "hash"})
	h := NewAuthHandler(repo, testJWT())
	r := authRouter(h)

	w := performJSONRequest(t, r, http.MethodPost, "/signup", map[string]string{
		"name":     "Maria Silva",
		"email":    "maria@exemplo.com",
		"password": "secret123",
	}, nil)

	if w.Code != http.StatusConflict {
		t.Fatalf("esperado status 409, obtido %d: %s", w.Code, w.Body.String())
	}
	var resp dto.ErrorResponse
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Message != "e-mail já cadastrado" {
		t.Errorf("mensagem inesperada: %q", resp.Message)
	}
}

func TestSignupValidation(t *testing.T) {
	h := NewAuthHandler(newFakeUserRepo(), testJWT())
	r := authRouter(h)

	tests := []struct {
		name     string
		body     any
		wantCode int
	}{
		{"json inválido", "{", http.StatusBadRequest},
		{"campos vazios", map[string]string{}, http.StatusBadRequest},
		{"email inválido", map[string]string{"name": "Maria", "email": "invalido", "password": "secret123"}, http.StatusBadRequest},
		{"senha curta", map[string]string{"name": "Maria", "email": "maria@exemplo.com", "password": "123"}, http.StatusBadRequest},
		{"nome curto", map[string]string{"name": "M", "email": "maria@exemplo.com", "password": "secret123"}, http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := performJSONRequest(t, r, http.MethodPost, "/signup", tt.body, nil)
			if w.Code != tt.wantCode {
				t.Fatalf("esperado status %d, obtido %d: %s", tt.wantCode, w.Code, w.Body.String())
			}
			var resp dto.ErrorResponse
			if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
				t.Fatalf("resposta não é JSON válido: %v", err)
			}
			if resp.Success || resp.Message == "" {
				t.Errorf("resposta de erro inesperada: %+v", resp)
			}
		})
	}
}

func TestSignupRepositoryErrors(t *testing.T) {
	t.Run("erro ao verificar e-mail", func(t *testing.T) {
		repo := newFakeUserRepo()
		repo.existsErr = errors.New("falha")
		h := NewAuthHandler(repo, testJWT())
		r := authRouter(h)

		w := performJSONRequest(t, r, http.MethodPost, "/signup", map[string]string{
			"name": "Maria", "email": "maria@exemplo.com", "password": "secret123",
		}, nil)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("esperado 500, obtido %d", w.Code)
		}
	})

	t.Run("erro ao criar usuário", func(t *testing.T) {
		repo := newFakeUserRepo()
		repo.createErr = errors.New("falha")
		h := NewAuthHandler(repo, testJWT())
		r := authRouter(h)

		w := performJSONRequest(t, r, http.MethodPost, "/signup", map[string]string{
			"name": "Maria", "email": "maria@exemplo.com", "password": "secret123",
		}, nil)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("esperado 500, obtido %d", w.Code)
		}
	})

	t.Run("e-mail duplicado no banco", func(t *testing.T) {
		repo := newFakeUserRepo()
		repo.createErr = errors.New("Error 1062: Duplicate entry 'maria@exemplo.com' for key 'users.email'")
		h := NewAuthHandler(repo, testJWT())
		r := authRouter(h)

		w := performJSONRequest(t, r, http.MethodPost, "/signup", map[string]string{
			"name": "Maria", "email": "maria@exemplo.com", "password": "secret123",
		}, nil)
		if w.Code != http.StatusConflict {
			t.Fatalf("esperado 409, obtido %d", w.Code)
		}
	})
}

func TestLoginSuccess(t *testing.T) {
	hash, _ := utils.HashPassword("secret123")
	repo := newFakeUserRepo()
	user := repo.add(models.User{Name: "Maria", Email: "maria@exemplo.com", Password: hash})
	h := NewAuthHandler(repo, testJWT())
	r := authRouter(h)

	w := performJSONRequest(t, r, http.MethodPost, "/login", map[string]string{
		"email":    " MARIA@exemplo.com ",
		"password": "secret123",
	}, nil)

	if w.Code != http.StatusOK {
		t.Fatalf("esperado 200, obtido %d: %s", w.Code, w.Body.String())
	}
	resp := decodeAuthResponse(t, w)
	if !resp.Success || resp.Data.Token == "" {
		t.Fatalf("resposta inesperada: %+v", resp)
	}
	if resp.Data.User.ID != user.ID {
		t.Errorf("usuário retornado deveria ser %d, obtido %d", user.ID, resp.Data.User.ID)
	}
}

func TestLoginInvalidCredentials(t *testing.T) {
	hash, _ := utils.HashPassword("secret123")
	repo := newFakeUserRepo()
	repo.add(models.User{Name: "Maria", Email: "maria@exemplo.com", Password: hash})
	h := NewAuthHandler(repo, testJWT())
	r := authRouter(h)

	tests := []struct {
		name string
		body map[string]string
	}{
		{"senha errada", map[string]string{"email": "maria@exemplo.com", "password": "errada"}},
		{"e-mail não cadastrado", map[string]string{"email": "outro@exemplo.com", "password": "secret123"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := performJSONRequest(t, r, http.MethodPost, "/login", tt.body, nil)
			if w.Code != http.StatusUnauthorized {
				t.Fatalf("esperado 401, obtido %d: %s", w.Code, w.Body.String())
			}
			var resp dto.ErrorResponse
			_ = json.Unmarshal(w.Body.Bytes(), &resp)
			if resp.Message != "e-mail ou senha inválidos" {
				t.Errorf("mensagem inesperada: %q", resp.Message)
			}
		})
	}
}

func TestLoginBlockedByStatus(t *testing.T) {
	hash, _ := utils.HashPassword("secret123")

	tests := []struct {
		name       string
		status     string
		wantStatus int
		wantMsg    string
	}{
		{"pending", "pending", http.StatusForbidden, "usuário aguardando aprovação"},
		{"rejected", "rejected", http.StatusForbidden, "cadastro rejeitado"},
		{"desconhecido", "blocked", http.StatusForbidden, "usuário não está ativo"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeUserRepo()
			repo.add(models.User{Name: "Maria", Email: "maria@exemplo.com", Password: hash, Status: tt.status})
			h := NewAuthHandler(repo, testJWT())
			r := authRouter(h)

			w := performJSONRequest(t, r, http.MethodPost, "/login", map[string]string{
				"email": "maria@exemplo.com", "password": "secret123",
			}, nil)
			if w.Code != tt.wantStatus {
				t.Fatalf("esperado %d, obtido %d: %s", tt.wantStatus, w.Code, w.Body.String())
			}
			var resp dto.ErrorResponse
			_ = json.Unmarshal(w.Body.Bytes(), &resp)
			if resp.Message != tt.wantMsg {
				t.Errorf("mensagem esperada %q, obtida %q", tt.wantMsg, resp.Message)
			}
		})
	}
}

func TestLoginValidationAndErrors(t *testing.T) {
	t.Run("body inválido", func(t *testing.T) {
		h := NewAuthHandler(newFakeUserRepo(), testJWT())
		r := authRouter(h)
		w := performJSONRequest(t, r, http.MethodPost, "/login", map[string]string{"email": "invalido"}, nil)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("esperado 400, obtido %d", w.Code)
		}
	})

	t.Run("erro no repositório", func(t *testing.T) {
		repo := newFakeUserRepo()
		repo.findErr = errors.New("falha")
		h := NewAuthHandler(repo, testJWT())
		r := authRouter(h)
		w := performJSONRequest(t, r, http.MethodPost, "/login", map[string]string{
			"email": "maria@exemplo.com", "password": "secret123",
		}, nil)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("esperado 500, obtido %d", w.Code)
		}
	})
}
