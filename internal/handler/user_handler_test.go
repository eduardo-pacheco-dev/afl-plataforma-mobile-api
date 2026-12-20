package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"afl-plataforma-mobile-api/internal/dto"
	"afl-plataforma-mobile-api/internal/models"
	"afl-plataforma-mobile-api/internal/utils"

	"github.com/gin-gonic/gin"
)

func userRouter(h *UserHandler, userID uint) *gin.Engine {
	r := gin.New()
	group := r.Group("/users")
	group.Use(func(c *gin.Context) {
		if userID != 0 {
			c.Set("user_id", userID)
		}
		c.Next()
	})
	group.GET("/me", h.Me)
	group.PUT("/me", h.UpdateMe)
	group.PUT("/me/password", h.ChangePassword)
	group.PUT("/:id/approve", h.Approve)
	group.PUT("/:id/reject", h.Reject)
	group.GET("", h.List)
	return r
}

func TestMeSuccess(t *testing.T) {
	repo := newFakeUserRepo()
	user := repo.add(models.User{Name: "Maria", Email: "maria@exemplo.com", Password: "hash"})
	h := NewUserHandler(repo)
	r := userRouter(h, user.ID)

	w := performJSONRequest(t, r, http.MethodGet, "/users/me", nil, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("esperado 200, obtido %d: %s", w.Code, w.Body.String())
	}
	var resp dto.UserResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("resposta inválida: %v", err)
	}
	if !resp.Success || resp.Data.ID != user.ID || resp.Data.Email != "maria@exemplo.com" {
		t.Fatalf("resposta inesperada: %+v", resp)
	}
}

func TestMeErrors(t *testing.T) {
	t.Run("sem usuário no contexto", func(t *testing.T) {
		h := NewUserHandler(newFakeUserRepo())
		r := userRouter(h, 0)
		w := performJSONRequest(t, r, http.MethodGet, "/users/me", nil, nil)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("esperado 401, obtido %d", w.Code)
		}
	})

	t.Run("usuário não encontrado", func(t *testing.T) {
		h := NewUserHandler(newFakeUserRepo())
		r := userRouter(h, 99)
		w := performJSONRequest(t, r, http.MethodGet, "/users/me", nil, nil)
		if w.Code != http.StatusNotFound {
			t.Fatalf("esperado 404, obtido %d", w.Code)
		}
	})

	t.Run("erro no repositório", func(t *testing.T) {
		repo := newFakeUserRepo()
		repo.findErr = errors.New("falha")
		h := NewUserHandler(repo)
		r := userRouter(h, 1)
		w := performJSONRequest(t, r, http.MethodGet, "/users/me", nil, nil)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("esperado 500, obtido %d", w.Code)
		}
	})
}

func TestUpdateMeSuccess(t *testing.T) {
	repo := newFakeUserRepo()
	user := repo.add(models.User{Name: "Maria", Email: "maria@exemplo.com", Password: "hash"})
	h := NewUserHandler(repo)
	r := userRouter(h, user.ID)

	w := performJSONRequest(t, r, http.MethodPut, "/users/me", map[string]string{
		"name":  " Maria Souza ",
		"email": " MARIA.SOUZA@exemplo.com ",
	}, nil)

	if w.Code != http.StatusOK {
		t.Fatalf("esperado 200, obtido %d: %s", w.Code, w.Body.String())
	}
	var resp dto.UserResponse
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Data.Name != "Maria Souza" || resp.Data.Email != "maria.souza@exemplo.com" {
		t.Fatalf("dados não atualizados corretamente: %+v", resp.Data)
	}
	stored := repo.users[user.ID]
	if stored.Name != "Maria Souza" || stored.Email != "maria.souza@exemplo.com" {
		t.Fatalf("repositório não reflete atualização: %+v", stored)
	}
	if stored.Password != "hash" {
		t.Fatal("senha não deveria ser alterada ao atualizar perfil")
	}
}

func TestUpdateMeErrors(t *testing.T) {
	t.Run("email já cadastrado", func(t *testing.T) {
		repo := newFakeUserRepo()
		user := repo.add(models.User{Name: "Maria", Email: "maria@exemplo.com", Password: "hash"})
		repo.add(models.User{Name: "João", Email: "joao@exemplo.com", Password: "hash"})
		h := NewUserHandler(repo)
		r := userRouter(h, user.ID)

		w := performJSONRequest(t, r, http.MethodPut, "/users/me", map[string]string{
			"name": "Maria", "email": "joao@exemplo.com",
		}, nil)
		if w.Code != http.StatusConflict {
			t.Fatalf("esperado 409, obtido %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("body inválido", func(t *testing.T) {
		repo := newFakeUserRepo()
		user := repo.add(models.User{Name: "Maria", Email: "maria@exemplo.com", Password: "hash"})
		h := NewUserHandler(repo)
		r := userRouter(h, user.ID)

		w := performJSONRequest(t, r, http.MethodPut, "/users/me", map[string]string{
			"name": "Maria", "email": "invalido",
		}, nil)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("esperado 400, obtido %d", w.Code)
		}
	})

	t.Run("sem usuário no contexto", func(t *testing.T) {
		h := NewUserHandler(newFakeUserRepo())
		r := userRouter(h, 0)
		w := performJSONRequest(t, r, http.MethodPut, "/users/me", map[string]string{
			"name": "Maria", "email": "maria@exemplo.com",
		}, nil)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("esperado 401, obtido %d", w.Code)
		}
	})

	t.Run("usuário não encontrado", func(t *testing.T) {
		h := NewUserHandler(newFakeUserRepo())
		r := userRouter(h, 99)
		w := performJSONRequest(t, r, http.MethodPut, "/users/me", map[string]string{
			"name": "Maria", "email": "maria@exemplo.com",
		}, nil)
		if w.Code != http.StatusNotFound {
			t.Fatalf("esperado 404, obtido %d", w.Code)
		}
	})

	t.Run("erro ao atualizar", func(t *testing.T) {
		repo := newFakeUserRepo()
		user := repo.add(models.User{Name: "Maria", Email: "maria@exemplo.com", Password: "hash"})
		repo.updateErr = errors.New("falha")
		h := NewUserHandler(repo)
		r := userRouter(h, user.ID)

		w := performJSONRequest(t, r, http.MethodPut, "/users/me", map[string]string{
			"name": "Maria", "email": "maria@exemplo.com",
		}, nil)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("esperado 500, obtido %d", w.Code)
		}
	})

	t.Run("erro ao verificar email", func(t *testing.T) {
		repo := newFakeUserRepo()
		user := repo.add(models.User{Name: "Maria", Email: "maria@exemplo.com", Password: "hash"})
		repo.existsErr = errors.New("falha")
		h := NewUserHandler(repo)
		r := userRouter(h, user.ID)

		w := performJSONRequest(t, r, http.MethodPut, "/users/me", map[string]string{
			"name": "Maria", "email": "nova@exemplo.com",
		}, nil)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("esperado 500, obtido %d", w.Code)
		}
	})
}

func TestChangePasswordSuccess(t *testing.T) {
	hash, _ := utils.HashPassword("secret123")
	repo := newFakeUserRepo()
	user := repo.add(models.User{Name: "Maria", Email: "maria@exemplo.com", Password: hash})
	h := NewUserHandler(repo)
	r := userRouter(h, user.ID)

	w := performJSONRequest(t, r, http.MethodPut, "/users/me/password", map[string]string{
		"current_password": "secret123",
		"new_password":     "newsecret123",
	}, nil)

	if w.Code != http.StatusOK {
		t.Fatalf("esperado 200, obtido %d: %s", w.Code, w.Body.String())
	}
	stored := repo.users[user.ID]
	if !utils.CheckPassword(stored.Password, "newsecret123") {
		t.Fatal("nova senha não foi salva corretamente")
	}
	if utils.CheckPassword(stored.Password, "secret123") {
		t.Fatal("senha antiga ainda é válida")
	}
}

func TestChangePasswordErrors(t *testing.T) {
	newRepoWithUser := func() (*fakeUserRepo, *models.User) {
		hash, _ := utils.HashPassword("secret123")
		repo := newFakeUserRepo()
		user := repo.add(models.User{Name: "Maria", Email: "maria@exemplo.com", Password: hash})
		return repo, user
	}

	t.Run("senha atual incorreta", func(t *testing.T) {
		repo, user := newRepoWithUser()
		h := NewUserHandler(repo)
		r := userRouter(h, user.ID)
		w := performJSONRequest(t, r, http.MethodPut, "/users/me/password", map[string]string{
			"current_password": "errada", "new_password": "newsecret123",
		}, nil)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("esperado 401, obtido %d", w.Code)
		}
	})

	t.Run("nova senha igual à atual", func(t *testing.T) {
		repo, user := newRepoWithUser()
		h := NewUserHandler(repo)
		r := userRouter(h, user.ID)
		w := performJSONRequest(t, r, http.MethodPut, "/users/me/password", map[string]string{
			"current_password": "secret123", "new_password": "secret123",
		}, nil)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("esperado 400, obtido %d", w.Code)
		}
	})

	t.Run("body inválido", func(t *testing.T) {
		repo, user := newRepoWithUser()
		h := NewUserHandler(repo)
		r := userRouter(h, user.ID)
		w := performJSONRequest(t, r, http.MethodPut, "/users/me/password", map[string]string{
			"current_password": "secret123", "new_password": "123",
		}, nil)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("esperado 400, obtido %d", w.Code)
		}
	})

	t.Run("usuário não encontrado", func(t *testing.T) {
		h := NewUserHandler(newFakeUserRepo())
		r := userRouter(h, 99)
		w := performJSONRequest(t, r, http.MethodPut, "/users/me/password", map[string]string{
			"current_password": "secret123", "new_password": "newsecret123",
		}, nil)
		if w.Code != http.StatusNotFound {
			t.Fatalf("esperado 404, obtido %d", w.Code)
		}
	})

	t.Run("erro ao atualizar", func(t *testing.T) {
		repo, user := newRepoWithUser()
		repo.updateErr = errors.New("falha")
		h := NewUserHandler(repo)
		r := userRouter(h, user.ID)
		w := performJSONRequest(t, r, http.MethodPut, "/users/me/password", map[string]string{
			"current_password": "secret123", "new_password": "newsecret123",
		}, nil)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("esperado 500, obtido %d", w.Code)
		}
	})

	t.Run("sem usuário no contexto", func(t *testing.T) {
		h := NewUserHandler(newFakeUserRepo())
		r := userRouter(h, 0)
		w := performJSONRequest(t, r, http.MethodPut, "/users/me/password", map[string]string{
			"current_password": "secret123", "new_password": "newsecret123",
		}, nil)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("esperado 401, obtido %d", w.Code)
		}
	})
}

func TestListUsers(t *testing.T) {
	repo := newFakeUserRepo()
	for i := 1; i <= 3; i++ {
		repo.add(models.User{Name: "User", Email: "user" + string(rune('0'+i)) + "@exemplo.com", Password: "hash"})
	}
	h := NewUserHandler(repo)
	r := userRouter(h, 1)

	t.Run("paginação padrão", func(t *testing.T) {
		w := performJSONRequest(t, r, http.MethodGet, "/users", nil, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("esperado 200, obtido %d", w.Code)
		}
		var resp dto.UsersResponse
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		if len(resp.Data) != 3 || resp.Meta.Total != 3 || resp.Meta.Page != 1 || resp.Meta.Limit != 10 {
			t.Fatalf("resposta inesperada: %+v", resp)
		}
	})

	t.Run("paginação customizada", func(t *testing.T) {
		w := performJSONRequest(t, r, http.MethodGet, "/users?page=2&limit=2", nil, nil)
		var resp dto.UsersResponse
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		if len(resp.Data) != 1 || resp.Meta.Page != 2 || resp.Meta.Limit != 2 || resp.Meta.Total != 3 {
			t.Fatalf("resposta inesperada: %+v", resp)
		}
	})

	t.Run("parâmetros inválidos usam padrão", func(t *testing.T) {
		w := performJSONRequest(t, r, http.MethodGet, "/users?page=-1&limit=999", nil, nil)
		var resp dto.UsersResponse
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		if resp.Meta.Page != 1 || resp.Meta.Limit != 100 {
			t.Fatalf("esperado page=1 limit=100, obtido %+v", resp.Meta)
		}
	})

	t.Run("filtro por status", func(t *testing.T) {
		repoF := newFakeUserRepo()
		repoF.add(models.User{Name: "Ativo", Email: "ativo@exemplo.com", Password: "hash", Status: "active"})
		repoF.add(models.User{Name: "Pendente", Email: "pendente@exemplo.com", Password: "hash", Status: "pending"})
		repoF.add(models.User{Name: "Pendente 2", Email: "pendente2@exemplo.com", Password: "hash", Status: "pending"})
		hF := NewUserHandler(repoF)
		rF := userRouter(hF, 1)

		w := performJSONRequest(t, rF, http.MethodGet, "/users?status=PENDING", nil, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("esperado 200, obtido %d: %s", w.Code, w.Body.String())
		}
		var resp dto.UsersResponse
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		if resp.Meta.Total != 2 || len(resp.Data) != 2 {
			t.Fatalf("esperado 2 usuários pendentes, obtido %+v", resp)
		}
		for _, u := range resp.Data {
			if u.Status != "pending" {
				t.Errorf("usuário fora do filtro: %+v", u)
			}
		}
	})

	t.Run("status inválido", func(t *testing.T) {
		repoErr := newFakeUserRepo()
		hErr := NewUserHandler(repoErr)
		rErr := userRouter(hErr, 1)
		w := performJSONRequest(t, rErr, http.MethodGet, "/users?status=invalido", nil, nil)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("esperado 400, obtido %d", w.Code)
		}
	})

	t.Run("erro no repositório", func(t *testing.T) {
		repoErr := newFakeUserRepo()
		repoErr.listErr = errors.New("falha")
		hErr := NewUserHandler(repoErr)
		rErr := userRouter(hErr, 1)
		w := performJSONRequest(t, rErr, http.MethodGet, "/users", nil, nil)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("esperado 500, obtido %d", w.Code)
		}
	})
}

func TestUserApprove(t *testing.T) {
	t.Run("sucesso", func(t *testing.T) {
		repo := newFakeUserRepo()
		user := repo.add(models.User{Name: "Maria", Email: "maria@exemplo.com", Password: "hash", Status: "pending"})
		h := NewUserHandler(repo)
		r := userRouter(h, 1)

		w := performJSONRequest(t, r, http.MethodPut, "/users/1/approve", nil, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("esperado 200, obtido %d: %s", w.Code, w.Body.String())
		}
		var resp dto.UserResponse
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		if resp.Data.Status != "active" || resp.Data.ID != user.ID {
			t.Fatalf("usuário não foi aprovado: %+v", resp.Data)
		}
		if repo.users[user.ID].Status != "active" {
			t.Fatal("status não foi persistido no repositório")
		}
	})

	t.Run("id inválido", func(t *testing.T) {
		h := NewUserHandler(newFakeUserRepo())
		r := userRouter(h, 1)
		w := performJSONRequest(t, r, http.MethodPut, "/users/abc/approve", nil, nil)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("esperado 400, obtido %d", w.Code)
		}
	})

	t.Run("não encontrado", func(t *testing.T) {
		h := NewUserHandler(newFakeUserRepo())
		r := userRouter(h, 1)
		w := performJSONRequest(t, r, http.MethodPut, "/users/99/approve", nil, nil)
		if w.Code != http.StatusNotFound {
			t.Fatalf("esperado 404, obtido %d", w.Code)
		}
	})

	t.Run("erro no repositório", func(t *testing.T) {
		repo := newFakeUserRepo()
		repo.add(models.User{Name: "Maria", Email: "maria@exemplo.com", Password: "hash", Status: "pending"})
		repo.updateErr = errors.New("falha")
		h := NewUserHandler(repo)
		r := userRouter(h, 1)
		w := performJSONRequest(t, r, http.MethodPut, "/users/1/approve", nil, nil)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("esperado 500, obtido %d", w.Code)
		}
	})
}

func TestUserReject(t *testing.T) {
	t.Run("sucesso", func(t *testing.T) {
		repo := newFakeUserRepo()
		user := repo.add(models.User{Name: "Maria", Email: "maria@exemplo.com", Password: "hash", Status: "pending"})
		h := NewUserHandler(repo)
		r := userRouter(h, 1)

		w := performJSONRequest(t, r, http.MethodPut, "/users/1/reject", nil, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("esperado 200, obtido %d: %s", w.Code, w.Body.String())
		}
		var resp dto.UserResponse
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		if resp.Data.Status != "rejected" || resp.Data.ID != user.ID {
			t.Fatalf("usuário não foi rejeitado: %+v", resp.Data)
		}
		if repo.users[user.ID].Status != "rejected" {
			t.Fatal("status não foi persistido no repositório")
		}
	})

	t.Run("não é possível rejeitar admin", func(t *testing.T) {
		repo := newFakeUserRepo()
		repo.add(models.User{Name: "Admin", Email: "admin@exemplo.com", Password: "hash", Status: "active", Role: "admin"})
		h := NewUserHandler(repo)
		r := userRouter(h, 1)
		w := performJSONRequest(t, r, http.MethodPut, "/users/1/reject", nil, nil)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("esperado 400, obtido %d: %s", w.Code, w.Body.String())
		}
		if repo.users[1].Status != "active" {
			t.Fatal("status do admin não deveria mudar")
		}
	})

	t.Run("id inválido", func(t *testing.T) {
		h := NewUserHandler(newFakeUserRepo())
		r := userRouter(h, 1)
		w := performJSONRequest(t, r, http.MethodPut, "/users/abc/reject", nil, nil)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("esperado 400, obtido %d", w.Code)
		}
	})

	t.Run("não encontrado", func(t *testing.T) {
		h := NewUserHandler(newFakeUserRepo())
		r := userRouter(h, 1)
		w := performJSONRequest(t, r, http.MethodPut, "/users/99/reject", nil, nil)
		if w.Code != http.StatusNotFound {
			t.Fatalf("esperado 404, obtido %d", w.Code)
		}
	})

	t.Run("erro no repositório", func(t *testing.T) {
		repo := newFakeUserRepo()
		repo.add(models.User{Name: "Maria", Email: "maria@exemplo.com", Password: "hash", Status: "pending"})
		repo.updateErr = errors.New("falha")
		h := NewUserHandler(repo)
		r := userRouter(h, 1)
		w := performJSONRequest(t, r, http.MethodPut, "/users/1/reject", nil, nil)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("esperado 500, obtido %d", w.Code)
		}
	})
}
