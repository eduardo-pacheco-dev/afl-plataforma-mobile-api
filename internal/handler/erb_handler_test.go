package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"testing"

	"afl-plataforma-mobile-api/internal/dto"
	"afl-plataforma-mobile-api/internal/models"

	"github.com/gin-gonic/gin"
)

func erbRouter(h *ERBHandler) *gin.Engine {
	r := gin.New()
	group := r.Group("/erbs")
	group.POST("", h.Create)
	group.GET("", h.List)
	group.GET("/:id", h.Get)
	group.PUT("/:id", h.Update)
	group.DELETE("/:id", h.Delete)
	return r
}

func validERBBody() map[string]any {
	return map[string]any{
		"site_id":    " SITE-SP-0001 ",
		"end_id":     " END-SP-0001 ",
		"name":       " Estação Paulista ",
		"operator":   " Claro ",
		"technology": " 4g ",
		"latitude":   -23.561684,
		"longitude":  -46.655981,
		"address":    " Av. Paulista, 1000 ",
		"city":       " São Paulo ",
		"state":      " sp ",
	}
}

var erbCodePattern = regexp.MustCompile(`^ERB-[0-9A-F]{8}$`)

func decodeERBResponse(t *testing.T, body []byte) dto.ERBResponse {
	t.Helper()
	var resp dto.ERBResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		t.Fatalf("erro ao decodificar resposta: %v (body: %s)", err, string(body))
	}
	return resp
}

func TestERBCreateSuccess(t *testing.T) {
	repo := newFakeERBRepo()
	h := NewERBHandler(repo)
	r := erbRouter(h)

	w := performJSONRequest(t, r, http.MethodPost, "/erbs", validERBBody(), nil)
	if w.Code != http.StatusCreated {
		t.Fatalf("esperado 201, obtido %d: %s", w.Code, w.Body.String())
	}

	resp := decodeERBResponse(t, w.Body.Bytes())
	if !resp.Success {
		t.Fatal("esperado success=true")
	}
	data := resp.Data
	if !erbCodePattern.MatchString(data.Code) {
		t.Errorf("código deveria ser gerado no formato ERB-XXXXXXXX: %q", data.Code)
	}
	if data.SiteID != "SITE-SP-0001" || data.EndID != "END-SP-0001" {
		t.Errorf("site_id/end_id deveriam ser trimados: %q / %q", data.SiteID, data.EndID)
	}
	if data.Technology != "4G" {
		t.Errorf("tecnologia deveria ser normalizada: %q", data.Technology)
	}
	if data.Status != "active" {
		t.Errorf("status padrão deveria ser active: %q", data.Status)
	}
	if data.Name != "Estação Paulista" || data.Operator != "Claro" || data.State != "SP" || data.City != "São Paulo" || data.Address != "Av. Paulista, 1000" {
		t.Errorf("campos não foram normalizados: %+v", data)
	}
	if data.Latitude != -23.561684 || data.Longitude != -46.655981 {
		t.Errorf("coordenadas inesperadas: %v, %v", data.Latitude, data.Longitude)
	}

	stored := repo.erbs[data.ID]
	if stored == nil || stored.Code != data.Code || stored.SiteID != "SITE-SP-0001" || stored.EndID != "END-SP-0001" {
		t.Fatalf("ERB não foi persistida corretamente: %+v", stored)
	}
}

func TestERBCreateGeneratesUniqueCodes(t *testing.T) {
	repo := newFakeERBRepo()
	h := NewERBHandler(repo)
	r := erbRouter(h)

	first := decodeERBResponse(t, performJSONRequest(t, r, http.MethodPost, "/erbs", validERBBody(), nil).Body.Bytes())
	second := decodeERBResponse(t, performJSONRequest(t, r, http.MethodPost, "/erbs", validERBBody(), nil).Body.Bytes())

	if first.Data.Code == second.Data.Code {
		t.Fatalf("códigos gerados deveriam ser diferentes: %q", first.Data.Code)
	}
	if !erbCodePattern.MatchString(first.Data.Code) || !erbCodePattern.MatchString(second.Data.Code) {
		t.Fatalf("códigos fora do padrão: %q / %q", first.Data.Code, second.Data.Code)
	}

	// Ignora o "code" enviado pelo cliente: o código é sempre gerado pela API.
	body := validERBBody()
	body["code"] = "CODIGO-MANUAL"
	third := decodeERBResponse(t, performJSONRequest(t, r, http.MethodPost, "/erbs", body, nil).Body.Bytes())
	if third.Data.Code == "CODIGO-MANUAL" || !erbCodePattern.MatchString(third.Data.Code) {
		t.Fatalf("código enviado pelo cliente não deveria ser usado: %q", third.Data.Code)
	}
}

func TestERBCreateRetriesOnCodeCollision(t *testing.T) {
	repo := newFakeERBRepo()
	// Primeira verificação diz que o código já existe; a segunda deve passar.
	repo.existsQueue = []bool{true}
	h := NewERBHandler(repo)
	r := erbRouter(h)

	w := performJSONRequest(t, r, http.MethodPost, "/erbs", validERBBody(), nil)
	if w.Code != http.StatusCreated {
		t.Fatalf("esperado 201 após colisão de código, obtido %d: %s", w.Code, w.Body.String())
	}
	resp := decodeERBResponse(t, w.Body.Bytes())
	if !erbCodePattern.MatchString(resp.Data.Code) {
		t.Fatalf("código inválido: %q", resp.Data.Code)
	}
}

func TestERBCreateWithExplicitStatusAndZeroCoordinates(t *testing.T) {
	h := NewERBHandler(newFakeERBRepo())
	r := erbRouter(h)

	body := validERBBody()
	body["status"] = " MAINtenance "
	body["latitude"] = 0
	body["longitude"] = 0

	w := performJSONRequest(t, r, http.MethodPost, "/erbs", body, nil)
	if w.Code != http.StatusCreated {
		t.Fatalf("esperado 201, obtido %d: %s", w.Code, w.Body.String())
	}
	resp := decodeERBResponse(t, w.Body.Bytes())
	if resp.Data.Status != "maintenance" {
		t.Errorf("status esperado maintenance, obtido %q", resp.Data.Status)
	}
	if resp.Data.Latitude != 0 || resp.Data.Longitude != 0 {
		t.Errorf("coordenadas 0,0 deveriam ser aceitas: %v, %v", resp.Data.Latitude, resp.Data.Longitude)
	}
}

func TestERBCreateValidation(t *testing.T) {
	h := NewERBHandler(newFakeERBRepo())
	r := erbRouter(h)

	tests := []struct {
		name string
		body any
	}{
		{"json inválido", "{"},
		{"body vazio", map[string]any{}},
		{"tecnologia inválida", func() map[string]any { b := validERBBody(); b["technology"] = "6G"; return b }()},
		{"status inválido", func() map[string]any { b := validERBBody(); b["status"] = "ativo"; return b }()},
		{"latitude fora do intervalo", func() map[string]any { b := validERBBody(); b["latitude"] = 91; return b }()},
		{"longitude fora do intervalo", func() map[string]any { b := validERBBody(); b["longitude"] = -181; return b }()},
		{"sem site_id", func() map[string]any { b := validERBBody(); delete(b, "site_id"); return b }()},
		{"sem end_id", func() map[string]any { b := validERBBody(); delete(b, "end_id"); return b }()},
		{"site_id muito longo", func() map[string]any {
			b := validERBBody()
			b["site_id"] = string(make([]byte, 51))
			return b
		}()},
		{"nome curto", func() map[string]any { b := validERBBody(); b["name"] = "E"; return b }()},
		{"estado inválido", func() map[string]any { b := validERBBody(); b["state"] = "SPX"; return b }()},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := performJSONRequest(t, r, http.MethodPost, "/erbs", tt.body, nil)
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

func TestERBCreateRepositoryErrors(t *testing.T) {
	t.Run("erro ao verificar código", func(t *testing.T) {
		repo := newFakeERBRepo()
		repo.existsErr = errors.New("falha")
		h := NewERBHandler(repo)
		r := erbRouter(h)
		w := performJSONRequest(t, r, http.MethodPost, "/erbs", validERBBody(), nil)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("esperado 500, obtido %d", w.Code)
		}
	})

	t.Run("erro ao criar", func(t *testing.T) {
		repo := newFakeERBRepo()
		repo.createErr = errors.New("falha")
		h := NewERBHandler(repo)
		r := erbRouter(h)
		w := performJSONRequest(t, r, http.MethodPost, "/erbs", validERBBody(), nil)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("esperado 500, obtido %d", w.Code)
		}
	})

	t.Run("colisão persistente de código", func(t *testing.T) {
		repo := newFakeERBRepo()
		repo.createErr = errors.New("Error 1062: Duplicate entry for key 'erbs.code'")
		h := NewERBHandler(repo)
		r := erbRouter(h)
		w := performJSONRequest(t, r, http.MethodPost, "/erbs", validERBBody(), nil)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("esperado 500 após esgotar tentativas, obtido %d", w.Code)
		}
		var resp dto.ErrorResponse
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		if resp.Message != "não foi possível gerar um código único para a ERB" {
			t.Errorf("mensagem inesperada: %q", resp.Message)
		}
	})
}

func TestERBList(t *testing.T) {
	repo := newFakeERBRepo()
	for i := 1; i <= 3; i++ {
		repo.add(models.ERB{Code: "ERB-0000000" + string(rune('0'+i)), SiteID: "SITE", EndID: "END", Name: "ERB", Operator: "Claro", Technology: "4G"})
	}
	h := NewERBHandler(repo)
	r := erbRouter(h)

	t.Run("padrão", func(t *testing.T) {
		w := performJSONRequest(t, r, http.MethodGet, "/erbs", nil, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("esperado 200, obtido %d", w.Code)
		}
		var resp dto.ERBsResponse
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		if len(resp.Data) != 3 || resp.Meta.Total != 3 || resp.Meta.Page != 1 || resp.Meta.Limit != 10 {
			t.Fatalf("resposta inesperada: %+v", resp)
		}
		if resp.Data[0].SiteID != "SITE" || resp.Data[0].EndID != "END" {
			t.Errorf("site_id/end_id deveriam estar na resposta: %+v", resp.Data[0])
		}
	})

	t.Run("paginada", func(t *testing.T) {
		w := performJSONRequest(t, r, http.MethodGet, "/erbs?page=2&limit=2", nil, nil)
		var resp dto.ERBsResponse
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		if len(resp.Data) != 1 || resp.Meta.Page != 2 || resp.Meta.Limit != 2 || resp.Meta.Total != 3 {
			t.Fatalf("resposta inesperada: %+v", resp)
		}
	})

	t.Run("limites", func(t *testing.T) {
		w := performJSONRequest(t, r, http.MethodGet, "/erbs?page=0&limit=999", nil, nil)
		var resp dto.ERBsResponse
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		if resp.Meta.Page != 1 || resp.Meta.Limit != 100 {
			t.Fatalf("esperado page=1 limit=100, obtido %+v", resp.Meta)
		}
	})

	t.Run("erro no repositório", func(t *testing.T) {
		repoErr := newFakeERBRepo()
		repoErr.listErr = errors.New("falha")
		hErr := NewERBHandler(repoErr)
		rErr := erbRouter(hErr)
		w := performJSONRequest(t, rErr, http.MethodGet, "/erbs", nil, nil)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("esperado 500, obtido %d", w.Code)
		}
	})
}

func TestERBGet(t *testing.T) {
	repo := newFakeERBRepo()
	erb := repo.add(models.ERB{Code: "ERB-AAAAAAAA", SiteID: "SITE-SP-0001", EndID: "END-SP-0001", Name: "Paulista", Operator: "Claro", Technology: "4G"})
	h := NewERBHandler(repo)
	r := erbRouter(h)

	t.Run("sucesso", func(t *testing.T) {
		w := performJSONRequest(t, r, http.MethodGet, "/erbs/1", nil, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("esperado 200, obtido %d: %s", w.Code, w.Body.String())
		}
		resp := decodeERBResponse(t, w.Body.Bytes())
		if resp.Data.ID != erb.ID || resp.Data.Code != "ERB-AAAAAAAA" || resp.Data.SiteID != "SITE-SP-0001" || resp.Data.EndID != "END-SP-0001" {
			t.Fatalf("ERB inesperada: %+v", resp.Data)
		}
	})

	t.Run("id inválido", func(t *testing.T) {
		for _, path := range []string{"/erbs/abc", "/erbs/0", "/erbs/-1"} {
			w := performJSONRequest(t, r, http.MethodGet, path, nil, nil)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("path %s: esperado 400, obtido %d", path, w.Code)
			}
		}
	})

	t.Run("não encontrada", func(t *testing.T) {
		w := performJSONRequest(t, r, http.MethodGet, "/erbs/99", nil, nil)
		if w.Code != http.StatusNotFound {
			t.Fatalf("esperado 404, obtido %d", w.Code)
		}
	})

	t.Run("erro no repositório", func(t *testing.T) {
		repoErr := newFakeERBRepo()
		repoErr.findErr = errors.New("falha")
		hErr := NewERBHandler(repoErr)
		rErr := erbRouter(hErr)
		w := performJSONRequest(t, rErr, http.MethodGet, "/erbs/1", nil, nil)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("esperado 500, obtido %d", w.Code)
		}
	})
}

func TestERBUpdate(t *testing.T) {
	repo := newFakeERBRepo()
	erb := repo.add(models.ERB{
		Code: "ERB-AAAAAAAA", SiteID: "SITE-SP-0001", EndID: "END-SP-0001",
		Name: "Paulista", Operator: "Claro", Technology: "4G", Status: "active",
	})
	h := NewERBHandler(repo)
	r := erbRouter(h)

	t.Run("sucesso", func(t *testing.T) {
		body := validERBBody()
		body["site_id"] = "SITE-SP-9999"
		body["end_id"] = "END-SP-9999"
		body["name"] = "Paulista Nova"
		body["technology"] = "5G"
		body["latitude"] = -23.5
		body["longitude"] = -46.6
		body["status"] = "maintenance"

		w := performJSONRequest(t, r, http.MethodPut, "/erbs/1", body, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("esperado 200, obtido %d: %s", w.Code, w.Body.String())
		}
		resp := decodeERBResponse(t, w.Body.Bytes())
		if resp.Data.Name != "Paulista Nova" || resp.Data.Technology != "5G" || resp.Data.Status != "maintenance" {
			t.Fatalf("ERB não atualizada: %+v", resp.Data)
		}
		if resp.Data.SiteID != "SITE-SP-9999" || resp.Data.EndID != "END-SP-9999" {
			t.Errorf("site_id/end_id não atualizados: %q / %q", resp.Data.SiteID, resp.Data.EndID)
		}
		if resp.Data.Code != "ERB-AAAAAAAA" {
			t.Errorf("código não deveria mudar: %q", resp.Data.Code)
		}
		if resp.Data.Latitude != -23.5 || resp.Data.Longitude != -46.6 {
			t.Errorf("coordenadas não atualizadas: %v, %v", resp.Data.Latitude, resp.Data.Longitude)
		}
		stored := repo.erbs[erb.ID]
		if stored.Name != "Paulista Nova" || stored.SiteID != "SITE-SP-9999" || stored.Status != "maintenance" {
			t.Fatalf("repositório não reflete atualização: %+v", stored)
		}
	})

	t.Run("mantém status quando omitido e ignora code enviado", func(t *testing.T) {
		body := validERBBody()
		body["code"] = "CODIGO-MANUAL"
		w := performJSONRequest(t, r, http.MethodPut, "/erbs/1", body, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("esperado 200, obtido %d: %s", w.Code, w.Body.String())
		}
		resp := decodeERBResponse(t, w.Body.Bytes())
		if resp.Data.Status != "maintenance" {
			t.Errorf("status anterior deveria ser mantido, obtido %q", resp.Data.Status)
		}
		if resp.Data.Code != "ERB-AAAAAAAA" {
			t.Errorf("código gerado não deveria ser alterado, obtido %q", resp.Data.Code)
		}
	})

	t.Run("body inválido", func(t *testing.T) {
		body := validERBBody()
		body["technology"] = "6G"
		w := performJSONRequest(t, r, http.MethodPut, "/erbs/1", body, nil)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("esperado 400, obtido %d", w.Code)
		}
	})

	t.Run("sem site_id", func(t *testing.T) {
		body := validERBBody()
		delete(body, "site_id")
		w := performJSONRequest(t, r, http.MethodPut, "/erbs/1", body, nil)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("esperado 400, obtido %d", w.Code)
		}
	})

	t.Run("id inválido", func(t *testing.T) {
		w := performJSONRequest(t, r, http.MethodPut, "/erbs/abc", validERBBody(), nil)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("esperado 400, obtido %d", w.Code)
		}
	})

	t.Run("não encontrada", func(t *testing.T) {
		w := performJSONRequest(t, r, http.MethodPut, "/erbs/99", validERBBody(), nil)
		if w.Code != http.StatusNotFound {
			t.Fatalf("esperado 404, obtido %d", w.Code)
		}
	})

	t.Run("erros de repositório", func(t *testing.T) {
		repoErr2 := newFakeERBRepo()
		repoErr2.add(models.ERB{Code: "ERB-AAAAAAAA", SiteID: "SITE", EndID: "END", Name: "Paulista", Operator: "Claro", Technology: "4G"})
		repoErr2.updateErr = errors.New("falha")
		hErr2 := NewERBHandler(repoErr2)
		rErr2 := erbRouter(hErr2)
		w2 := performJSONRequest(t, rErr2, http.MethodPut, "/erbs/1", validERBBody(), nil)
		if w2.Code != http.StatusInternalServerError {
			t.Fatalf("esperado 500, obtido %d", w2.Code)
		}

		repoErr3 := newFakeERBRepo()
		repoErr3.findErr = errors.New("falha")
		hErr3 := NewERBHandler(repoErr3)
		rErr3 := erbRouter(hErr3)
		w3 := performJSONRequest(t, rErr3, http.MethodPut, "/erbs/1", validERBBody(), nil)
		if w3.Code != http.StatusInternalServerError {
			t.Fatalf("esperado 500, obtido %d", w3.Code)
		}
	})
}

func TestERBDelete(t *testing.T) {
	t.Run("sucesso", func(t *testing.T) {
		repo := newFakeERBRepo()
		repo.add(models.ERB{Code: "ERB-AAAAAAAA", SiteID: "SITE", EndID: "END", Name: "Paulista", Operator: "Claro", Technology: "4G"})
		h := NewERBHandler(repo)
		r := erbRouter(h)

		w := performJSONRequest(t, r, http.MethodDelete, "/erbs/1", nil, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("esperado 200, obtido %d: %s", w.Code, w.Body.String())
		}
		if _, exists := repo.erbs[1]; exists {
			t.Fatal("ERB deveria ter sido removida do repositório")
		}
	})

	t.Run("id inválido", func(t *testing.T) {
		h := NewERBHandler(newFakeERBRepo())
		r := erbRouter(h)
		w := performJSONRequest(t, r, http.MethodDelete, "/erbs/abc", nil, nil)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("esperado 400, obtido %d", w.Code)
		}
	})

	t.Run("não encontrada", func(t *testing.T) {
		h := NewERBHandler(newFakeERBRepo())
		r := erbRouter(h)
		w := performJSONRequest(t, r, http.MethodDelete, "/erbs/99", nil, nil)
		if w.Code != http.StatusNotFound {
			t.Fatalf("esperado 404, obtido %d", w.Code)
		}
	})

	t.Run("erro no repositório", func(t *testing.T) {
		repo := newFakeERBRepo()
		repo.deleteErr = errors.New("falha")
		h := NewERBHandler(repo)
		r := erbRouter(h)
		w := performJSONRequest(t, r, http.MethodDelete, "/erbs/1", nil, nil)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("esperado 500, obtido %d", w.Code)
		}
	})
}
