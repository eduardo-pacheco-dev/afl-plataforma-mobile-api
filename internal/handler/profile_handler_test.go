package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"afl-plataforma-mobile-api/internal/dto"
	"afl-plataforma-mobile-api/internal/models"

	"github.com/gin-gonic/gin"
)

func profileRouter(h *ProfileHandler, userID uint) *gin.Engine {
	r := gin.New()
	group := r.Group("/profiles")
	group.Use(func(c *gin.Context) {
		if userID != 0 {
			c.Set("user_id", userID)
		}
		c.Next()
	})
	group.POST("/me", h.Create)
	group.GET("/me", h.Get)
	group.PUT("/me", h.Update)
	group.DELETE("/me", h.Delete)
	return r
}

func validProfileBody() map[string]any {
	return map[string]any{
		"phone":        " (11) 99999-9999 ",
		"document":     " 123.456.789-00 ",
		"birth_date":   "1990-05-15",
		"avatar_url":   " https://exemplo.com/avatar.png ",
		"bio":          " Engenheiro ",
		"street":       " Av. Paulista ",
		"number":       " 1000 ",
		"complement":   " Apto 101 ",
		"neighborhood": " Bela Vista ",
		"city":         " São Paulo ",
		"state":        " sp ",
		"zip_code":     " 01310-100 ",
	}
}

func decodeProfileResponse(t *testing.T, body []byte) dto.ProfileResponse {
	t.Helper()
	var resp dto.ProfileResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		t.Fatalf("erro ao decodificar resposta: %v (body: %s)", err, string(body))
	}
	return resp
}

func TestProfileCreateSuccess(t *testing.T) {
	repo := newFakeProfileRepo()
	h := NewProfileHandler(repo)
	r := profileRouter(h, 7)

	w := performJSONRequest(t, r, http.MethodPost, "/profiles/me", validProfileBody(), nil)
	if w.Code != http.StatusCreated {
		t.Fatalf("esperado 201, obtido %d: %s", w.Code, w.Body.String())
	}

	resp := decodeProfileResponse(t, w.Body.Bytes())
	if !resp.Success {
		t.Fatal("esperado success=true")
	}
	data := resp.Data
	if data.UserID != 7 {
		t.Errorf("perfil deveria pertencer ao usuário 7, obtido %d", data.UserID)
	}
	if data.Phone != "(11) 99999-9999" || data.Document != "123.456.789-00" || data.Bio != "Engenheiro" {
		t.Errorf("campos não foram trimados: %+v", data)
	}
	if data.State != "SP" {
		t.Errorf("estado deveria ser normalizado em maiúsculas: %q", data.State)
	}
	if data.BirthDate != "1990-05-15" || data.City != "São Paulo" {
		t.Errorf("campos inesperados: %+v", data)
	}

	stored := repo.profiles[7]
	if stored == nil || stored.Phone != "(11) 99999-9999" || stored.State != "SP" {
		t.Fatalf("perfil não foi persistido no repositório: %+v", stored)
	}
}

func TestProfileCreateValidation(t *testing.T) {
	h := NewProfileHandler(newFakeProfileRepo())
	r := profileRouter(h, 1)

	tests := []struct {
		name string
		body any
	}{
		{"json inválido", "{"},
		{"body vazio", map[string]any{}},
		{"sem phone", func() map[string]any { b := validProfileBody(); delete(b, "phone"); return b }()},
		{"data de nascimento inválida", func() map[string]any { b := validProfileBody(); b["birth_date"] = "15/05/1990"; return b }()},
		{"data inexistente", func() map[string]any { b := validProfileBody(); b["birth_date"] = "1990-13-45"; return b }()},
		{"estado inválido", func() map[string]any { b := validProfileBody(); b["state"] = "SPX"; return b }()},
		{"phone muito longo", func() map[string]any { b := validProfileBody(); b["phone"] = string(make([]byte, 31)); return b }()},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := performJSONRequest(t, r, http.MethodPost, "/profiles/me", tt.body, nil)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("esperado 400, obtido %d: %s", w.Code, w.Body.String())
			}
			var resp dto.ErrorResponse
			if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
				t.Fatalf("resposta inválida: %v", err)
			}
			if resp.Success || resp.Message == "" {
				t.Errorf("resposta de erro inesperada: %+v", resp)
			}
		})
	}
}

func TestProfileCreateOptionalFieldsEmpty(t *testing.T) {
	h := NewProfileHandler(newFakeProfileRepo())
	r := profileRouter(h, 1)

	w := performJSONRequest(t, r, http.MethodPost, "/profiles/me", map[string]any{"phone": "(11) 99999-9999"}, nil)
	if w.Code != http.StatusCreated {
		t.Fatalf("esperado 201, obtido %d: %s", w.Code, w.Body.String())
	}
	resp := decodeProfileResponse(t, w.Body.Bytes())
	if resp.Data.BirthDate != "" || resp.Data.State != "" || resp.Data.Document != "" {
		t.Errorf("campos opcionais deveriam ficar vazios: %+v", resp.Data)
	}
}

func TestProfileCreateErrors(t *testing.T) {
	t.Run("sem usuário no contexto", func(t *testing.T) {
		h := NewProfileHandler(newFakeProfileRepo())
		r := profileRouter(h, 0)
		w := performJSONRequest(t, r, http.MethodPost, "/profiles/me", validProfileBody(), nil)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("esperado 401, obtido %d", w.Code)
		}
	})

	t.Run("perfil já cadastrado", func(t *testing.T) {
		repo := newFakeProfileRepo()
		repo.add(models.Profile{UserID: 1, Phone: "111"})
		h := NewProfileHandler(repo)
		r := profileRouter(h, 1)
		w := performJSONRequest(t, r, http.MethodPost, "/profiles/me", validProfileBody(), nil)
		if w.Code != http.StatusConflict {
			t.Fatalf("esperado 409, obtido %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("erro ao verificar perfil", func(t *testing.T) {
		repo := newFakeProfileRepo()
		repo.existsErr = errors.New("falha")
		h := NewProfileHandler(repo)
		r := profileRouter(h, 1)
		w := performJSONRequest(t, r, http.MethodPost, "/profiles/me", validProfileBody(), nil)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("esperado 500, obtido %d", w.Code)
		}
	})

	t.Run("erro ao criar", func(t *testing.T) {
		repo := newFakeProfileRepo()
		repo.createErr = errors.New("falha")
		h := NewProfileHandler(repo)
		r := profileRouter(h, 1)
		w := performJSONRequest(t, r, http.MethodPost, "/profiles/me", validProfileBody(), nil)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("esperado 500, obtido %d", w.Code)
		}
	})

	t.Run("conflito de unicidade no banco", func(t *testing.T) {
		repo := newFakeProfileRepo()
		repo.createErr = errors.New("Error 1062: Duplicate entry for key 'profiles.user_id'")
		h := NewProfileHandler(repo)
		r := profileRouter(h, 1)
		w := performJSONRequest(t, r, http.MethodPost, "/profiles/me", validProfileBody(), nil)
		if w.Code != http.StatusConflict {
			t.Fatalf("esperado 409, obtido %d", w.Code)
		}
	})
}

func TestProfileGet(t *testing.T) {
	repo := newFakeProfileRepo()
	repo.add(models.Profile{UserID: 5, Phone: "(11) 99999-9999", City: "São Paulo", State: "SP"})
	h := NewProfileHandler(repo)

	t.Run("sucesso", func(t *testing.T) {
		r := profileRouter(h, 5)
		w := performJSONRequest(t, r, http.MethodGet, "/profiles/me", nil, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("esperado 200, obtido %d: %s", w.Code, w.Body.String())
		}
		resp := decodeProfileResponse(t, w.Body.Bytes())
		if resp.Data.UserID != 5 || resp.Data.Phone != "(11) 99999-9999" || resp.Data.City != "São Paulo" {
			t.Fatalf("perfil inesperado: %+v", resp.Data)
		}
	})

	t.Run("não encontrado", func(t *testing.T) {
		r := profileRouter(h, 6)
		w := performJSONRequest(t, r, http.MethodGet, "/profiles/me", nil, nil)
		if w.Code != http.StatusNotFound {
			t.Fatalf("esperado 404, obtido %d", w.Code)
		}
	})

	t.Run("sem usuário no contexto", func(t *testing.T) {
		r := profileRouter(h, 0)
		w := performJSONRequest(t, r, http.MethodGet, "/profiles/me", nil, nil)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("esperado 401, obtido %d", w.Code)
		}
	})

	t.Run("erro no repositório", func(t *testing.T) {
		repoErr := newFakeProfileRepo()
		repoErr.findErr = errors.New("falha")
		hErr := NewProfileHandler(repoErr)
		rErr := profileRouter(hErr, 1)
		w := performJSONRequest(t, rErr, http.MethodGet, "/profiles/me", nil, nil)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("esperado 500, obtido %d", w.Code)
		}
	})
}

func TestProfileUpdate(t *testing.T) {
	newRepo := func() (*fakeProfileRepo, *ProfileHandler) {
		repo := newFakeProfileRepo()
		repo.add(models.Profile{UserID: 3, Phone: "(11) 99999-9999", City: "São Paulo", State: "SP"})
		return repo, NewProfileHandler(repo)
	}

	t.Run("sucesso", func(t *testing.T) {
		repo, h := newRepo()
		r := profileRouter(h, 3)

		body := validProfileBody()
		body["phone"] = "(11) 98888-8888"
		body["city"] = " Campinas "
		body["state"] = " sp "
		body["bio"] = " Nova bio "

		w := performJSONRequest(t, r, http.MethodPut, "/profiles/me", body, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("esperado 200, obtido %d: %s", w.Code, w.Body.String())
		}
		resp := decodeProfileResponse(t, w.Body.Bytes())
		if resp.Data.Phone != "(11) 98888-8888" || resp.Data.City != "Campinas" || resp.Data.State != "SP" || resp.Data.Bio != "Nova bio" {
			t.Fatalf("perfil não atualizado: %+v", resp.Data)
		}
		if resp.Data.UserID != 3 {
			t.Errorf("user_id não deveria mudar: %d", resp.Data.UserID)
		}
		stored := repo.profiles[3]
		if stored.Phone != "(11) 98888-8888" || stored.City != "Campinas" {
			t.Fatalf("repositório não reflete atualização: %+v", stored)
		}
	})

	t.Run("body inválido", func(t *testing.T) {
		_, h := newRepo()
		r := profileRouter(h, 3)
		body := validProfileBody()
		body["birth_date"] = "invalida"
		w := performJSONRequest(t, r, http.MethodPut, "/profiles/me", body, nil)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("esperado 400, obtido %d", w.Code)
		}
	})

	t.Run("sem phone", func(t *testing.T) {
		_, h := newRepo()
		r := profileRouter(h, 3)
		body := validProfileBody()
		delete(body, "phone")
		w := performJSONRequest(t, r, http.MethodPut, "/profiles/me", body, nil)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("esperado 400, obtido %d", w.Code)
		}
	})

	t.Run("não encontrado", func(t *testing.T) {
		_, h := newRepo()
		r := profileRouter(h, 99)
		w := performJSONRequest(t, r, http.MethodPut, "/profiles/me", validProfileBody(), nil)
		if w.Code != http.StatusNotFound {
			t.Fatalf("esperado 404, obtido %d", w.Code)
		}
	})

	t.Run("sem usuário no contexto", func(t *testing.T) {
		_, h := newRepo()
		r := profileRouter(h, 0)
		w := performJSONRequest(t, r, http.MethodPut, "/profiles/me", validProfileBody(), nil)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("esperado 401, obtido %d", w.Code)
		}
	})

	t.Run("erros de repositório", func(t *testing.T) {
		repo := newFakeProfileRepo()
		repo.add(models.Profile{UserID: 3, Phone: "111"})
		repo.updateErr = errors.New("falha")
		h := NewProfileHandler(repo)
		r := profileRouter(h, 3)
		w := performJSONRequest(t, r, http.MethodPut, "/profiles/me", validProfileBody(), nil)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("esperado 500, obtido %d", w.Code)
		}

		repoErr := newFakeProfileRepo()
		repoErr.findErr = errors.New("falha")
		hErr := NewProfileHandler(repoErr)
		rErr := profileRouter(hErr, 3)
		w2 := performJSONRequest(t, rErr, http.MethodPut, "/profiles/me", validProfileBody(), nil)
		if w2.Code != http.StatusInternalServerError {
			t.Fatalf("esperado 500, obtido %d", w2.Code)
		}
	})
}

func TestProfileDelete(t *testing.T) {
	t.Run("sucesso", func(t *testing.T) {
		repo := newFakeProfileRepo()
		repo.add(models.Profile{UserID: 1, Phone: "111"})
		h := NewProfileHandler(repo)
		r := profileRouter(h, 1)

		w := performJSONRequest(t, r, http.MethodDelete, "/profiles/me", nil, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("esperado 200, obtido %d: %s", w.Code, w.Body.String())
		}
		if _, exists := repo.profiles[1]; exists {
			t.Fatal("perfil deveria ter sido removido do repositório")
		}
	})

	t.Run("não encontrado", func(t *testing.T) {
		h := NewProfileHandler(newFakeProfileRepo())
		r := profileRouter(h, 1)
		w := performJSONRequest(t, r, http.MethodDelete, "/profiles/me", nil, nil)
		if w.Code != http.StatusNotFound {
			t.Fatalf("esperado 404, obtido %d", w.Code)
		}
	})

	t.Run("sem usuário no contexto", func(t *testing.T) {
		h := NewProfileHandler(newFakeProfileRepo())
		r := profileRouter(h, 0)
		w := performJSONRequest(t, r, http.MethodDelete, "/profiles/me", nil, nil)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("esperado 401, obtido %d", w.Code)
		}
	})

	t.Run("erro no repositório", func(t *testing.T) {
		repo := newFakeProfileRepo()
		repo.deleteErr = errors.New("falha")
		h := NewProfileHandler(repo)
		r := profileRouter(h, 1)
		w := performJSONRequest(t, r, http.MethodDelete, "/profiles/me", nil, nil)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("esperado 500, obtido %d", w.Code)
		}
	})
}
