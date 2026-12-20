package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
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
		"site_id":       " SP-VMAR-001 ",
		"end_id":        " end-sp-01001 ",
		"operator_name": " Vivo ",
		"technologies":  []string{"4g", "5G", "4G"},
		"municipality":  " São Paulo ",
		"uf":            " sp ",
		"latitude":      -23.5893,
		"longitude":     -46.6341,
		"address":       " Rua Domingos de Morais, 1200 ",
		"notes":         " Observação ",
	}
}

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
	if data.Code != "ERB-SP-0001" {
		t.Errorf("código esperado ERB-SP-0001, obtido %q", data.Code)
	}
	if data.SiteID != "SP-VMAR-001" || data.EndID != "END-SP-01001" || data.OperatorName != "Vivo" {
		t.Errorf("campos de identificação não normalizados: %+v", data)
	}
	if !reflect.DeepEqual(data.Technologies, []string{"4G", "5G"}) {
		t.Errorf("technologies esperadas [4G 5G], obtidas %v", data.Technologies)
	}
	if data.Status != "active" {
		t.Errorf("status padrão deveria ser active: %q", data.Status)
	}
	if data.Municipality != "São Paulo" || data.UF != "SP" {
		t.Errorf("municipality/uf inesperados: %q / %q", data.Municipality, data.UF)
	}
	if data.Latitude == nil || *data.Latitude != -23.5893 || data.Longitude == nil || *data.Longitude != -46.6341 {
		t.Errorf("coordenadas inesperadas: %v / %v", data.Latitude, data.Longitude)
	}
	if data.Address != "Rua Domingos de Morais, 1200" || data.Notes != "Observação" {
		t.Errorf("address/notes inesperados: %q / %q", data.Address, data.Notes)
	}

	stored := repo.erbs[data.ID]
	if stored == nil || stored.Code != "ERB-SP-0001" {
		t.Fatalf("ERB não foi persistida corretamente: %+v", stored)
	}
}

func TestERBCodeGenerationSequentialPerUF(t *testing.T) {
	repo := newFakeERBRepo()
	repo.add(models.ERB{Code: "ERB-SP-0101", UF: "SP"})
	repo.add(models.ERB{Code: "ERB-SP-0204", UF: "SP"})
	repo.add(models.ERB{Code: "ERB-RJ-0075", UF: "RJ"})
	h := NewERBHandler(repo)
	r := erbRouter(h)

	spBody := validERBBody()
	spBody["uf"] = "SP"
	sp := decodeERBResponse(t, performJSONRequest(t, r, http.MethodPost, "/erbs", spBody, nil).Body.Bytes())
	if sp.Data.Code != "ERB-SP-0205" {
		t.Fatalf("próximo código de SP deveria ser ERB-SP-0205, obtido %q", sp.Data.Code)
	}

	rjBody := validERBBody()
	rjBody["uf"] = "RJ"
	rj := decodeERBResponse(t, performJSONRequest(t, r, http.MethodPost, "/erbs", rjBody, nil).Body.Bytes())
	if rj.Data.Code != "ERB-RJ-0076" {
		t.Fatalf("próximo código do RJ deveria ser ERB-RJ-0076, obtido %q", rj.Data.Code)
	}

	mgBody := validERBBody()
	mgBody["uf"] = "MG"
	mg := decodeERBResponse(t, performJSONRequest(t, r, http.MethodPost, "/erbs", mgBody, nil).Body.Bytes())
	if mg.Data.Code != "ERB-MG-0001" {
		t.Fatalf("primeiro código de MG deveria ser ERB-MG-0001, obtido %q", mg.Data.Code)
	}

	// Código enviado pelo cliente é ignorado.
	manual := validERBBody()
	manual["code"] = "ERB-MANUAL"
	next := decodeERBResponse(t, performJSONRequest(t, r, http.MethodPost, "/erbs", manual, nil).Body.Bytes())
	if next.Data.Code != "ERB-SP-0206" {
		t.Fatalf("código deveria ser gerado pela API (ERB-SP-0206), obtido %q", next.Data.Code)
	}
}

func TestERBNextERBCode(t *testing.T) {
	tests := []struct {
		uf       string
		codes    []string
		expected string
	}{
		{"SP", nil, "ERB-SP-0001"},
		{"sp", []string{"ERB-SP-0101", "ERB-SP-0204", "ERB-RJ-9999"}, "ERB-SP-0205"},
		{"RJ", []string{"ERB-RJ-0009", "ERB-RJ-0010"}, "ERB-RJ-0011"},
		{"", nil, "ERB-BR-0001"},
	}
	for _, tt := range tests {
		if got := nextERBCode(tt.uf, tt.codes); got != tt.expected {
			t.Errorf("nextERBCode(%q, %v) = %q, esperado %q", tt.uf, tt.codes, got, tt.expected)
		}
	}
}

func TestERBStatusAliases(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"active", "active"},
		{"ATIVA", "active"},
		{"maintenance", "maintenance"},
		{"MANUTENCAO", "maintenance"},
		{"manutenção", "maintenance"},
		{"inactive", "inactive"},
		{"INATIVA", "inactive"},
		{"planned", "planned"},
		{"PLANEJADA", "planned"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			h := NewERBHandler(newFakeERBRepo())
			r := erbRouter(h)
			body := validERBBody()
			body["status"] = tt.input
			w := performJSONRequest(t, r, http.MethodPost, "/erbs", body, nil)
			if w.Code != http.StatusCreated {
				t.Fatalf("esperado 201, obtido %d: %s", w.Code, w.Body.String())
			}
			if got := decodeERBResponse(t, w.Body.Bytes()).Data.Status; got != tt.want {
				t.Errorf("status %q deveria normalizar para %q, obtido %q", tt.input, tt.want, got)
			}
		})
	}
}

func TestERBOptionalCoordinates(t *testing.T) {
	h := NewERBHandler(newFakeERBRepo())
	r := erbRouter(h)

	body := validERBBody()
	delete(body, "latitude")
	delete(body, "longitude")
	w := performJSONRequest(t, r, http.MethodPost, "/erbs", body, nil)
	if w.Code != http.StatusCreated {
		t.Fatalf("coordenadas deveriam ser opcionais, obtido %d: %s", w.Code, w.Body.String())
	}
	resp := decodeERBResponse(t, w.Body.Bytes())
	if resp.Data.Latitude != nil || resp.Data.Longitude != nil {
		t.Errorf("coordenadas ausentes deveriam retornar null: %v / %v", resp.Data.Latitude, resp.Data.Longitude)
	}

	zero := validERBBody()
	zero["latitude"] = 0
	zero["longitude"] = 0
	w2 := performJSONRequest(t, r, http.MethodPost, "/erbs", zero, nil)
	if w2.Code != http.StatusCreated {
		t.Fatalf("coordenadas 0,0 deveriam ser aceitas, obtido %d", w2.Code)
	}
	zeroResp := decodeERBResponse(t, w2.Body.Bytes())
	if zeroResp.Data.Latitude == nil || *zeroResp.Data.Latitude != 0 || zeroResp.Data.Longitude == nil || *zeroResp.Data.Longitude != 0 {
		t.Errorf("coordenadas 0,0 deveriam ser preservadas: %v / %v", zeroResp.Data.Latitude, zeroResp.Data.Longitude)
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
		{"sem site_id", func() map[string]any { b := validERBBody(); delete(b, "site_id"); return b }()},
		{"sem end_id", func() map[string]any { b := validERBBody(); delete(b, "end_id"); return b }()},
		{"sem operator_name", func() map[string]any { b := validERBBody(); delete(b, "operator_name"); return b }()},
		{"sem technologies", func() map[string]any { b := validERBBody(); delete(b, "technologies"); return b }()},
		{"technologies vazia", func() map[string]any { b := validERBBody(); b["technologies"] = []string{}; return b }()},
		{"tecnologia inválida", func() map[string]any { b := validERBBody(); b["technologies"] = []string{"6G"}; return b }()},
		{"status inválido", func() map[string]any { b := validERBBody(); b["status"] = "ativo"; return b }()},
		{"sem municipality", func() map[string]any { b := validERBBody(); delete(b, "municipality"); return b }()},
		{"uf inválida", func() map[string]any { b := validERBBody(); b["uf"] = "XX"; return b }()},
		{"uf ausente", func() map[string]any { b := validERBBody(); delete(b, "uf"); return b }()},
		{"latitude fora do intervalo", func() map[string]any { b := validERBBody(); b["latitude"] = 91; return b }()},
		{"longitude fora do intervalo", func() map[string]any { b := validERBBody(); b["longitude"] = -181; return b }()},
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
	t.Run("erro ao listar códigos", func(t *testing.T) {
		repo := newFakeERBRepo()
		repo.codesErr = errors.New("falha")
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
	repo.add(models.ERB{Code: "ERB-SP-0001", SiteID: "SP-VMAR-001", EndID: "END-SP-01001", OperatorName: "Vivo", Technologies: []string{"4G", "5G"}, Status: "active", Municipality: "São Paulo", UF: "SP"})
	repo.add(models.ERB{Code: "ERB-SP-0002", SiteID: "SP-PAUL-014", EndID: "END-SP-02004", OperatorName: "Claro", Technologies: []string{"4G"}, Status: "maintenance", Municipality: "Campinas", UF: "SP"})
	repo.add(models.ERB{Code: "ERB-RJ-0001", SiteID: "RJ-COPA-004", EndID: "END-RJ-00750", OperatorName: "TIM", Technologies: []string{"2G", "3G", "4G"}, Status: "inactive", Municipality: "Rio de Janeiro", UF: "RJ"})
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
		if resp.Data[0].Code != "ERB-RJ-0001" || resp.Data[2].Code != "ERB-SP-0002" {
			t.Errorf("ordenação por código inesperada: %+v", resp.Data)
		}
	})

	t.Run("paginada", func(t *testing.T) {
		w := performJSONRequest(t, r, http.MethodGet, "/erbs?page=2&limit=2", nil, nil)
		var resp dto.ERBsResponse
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		if len(resp.Data) != 1 || resp.Meta.Page != 2 || resp.Meta.Limit != 2 || resp.Meta.Total != 3 {
			t.Fatalf("resposta inesperada: %+v", resp)
		}
		if resp.Data[0].Code != "ERB-SP-0002" {
			t.Errorf("item da página 2 inesperado: %+v", resp.Data[0])
		}
	})

	t.Run("filtro status (alias mobile)", func(t *testing.T) {
		w := performJSONRequest(t, r, http.MethodGet, "/erbs?status=MANUTENCAO", nil, nil)
		var resp dto.ERBsResponse
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		if resp.Meta.Total != 1 || len(resp.Data) != 1 || resp.Data[0].Code != "ERB-SP-0002" {
			t.Fatalf("filtro status inesperado: %+v", resp)
		}
	})

	t.Run("filtro uf", func(t *testing.T) {
		w := performJSONRequest(t, r, http.MethodGet, "/erbs?uf=rj", nil, nil)
		var resp dto.ERBsResponse
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		if resp.Meta.Total != 1 || resp.Data[0].Code != "ERB-RJ-0001" {
			t.Fatalf("filtro uf inesperado: %+v", resp)
		}
	})

	t.Run("filtro tecnologia", func(t *testing.T) {
		w := performJSONRequest(t, r, http.MethodGet, "/erbs?technology=5g", nil, nil)
		var resp dto.ERBsResponse
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		if resp.Meta.Total != 1 || resp.Data[0].Code != "ERB-SP-0001" {
			t.Fatalf("filtro tecnologia inesperado: %+v", resp)
		}
	})

	t.Run("busca textual", func(t *testing.T) {
		w := performJSONRequest(t, r, http.MethodGet, "/erbs?q=campinas", nil, nil)
		var resp dto.ERBsResponse
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		if resp.Meta.Total != 1 || resp.Data[0].Code != "ERB-SP-0002" {
			t.Fatalf("busca textual inesperada: %+v", resp)
		}
	})

	t.Run("filtros combinados", func(t *testing.T) {
		w := performJSONRequest(t, r, http.MethodGet, "/erbs?q=s%C3%A3o&uf=SP&technology=4G&status=active", nil, nil)
		var resp dto.ERBsResponse
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		if resp.Meta.Total != 1 || resp.Data[0].Code != "ERB-SP-0001" {
			t.Fatalf("filtros combinados inesperados: %+v", resp)
		}
	})

	t.Run("status inválido", func(t *testing.T) {
		w := performJSONRequest(t, r, http.MethodGet, "/erbs?status=invalido", nil, nil)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("esperado 400, obtido %d", w.Code)
		}
	})

	t.Run("uf inválida", func(t *testing.T) {
		w := performJSONRequest(t, r, http.MethodGet, "/erbs?uf=XX", nil, nil)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("esperado 400, obtido %d", w.Code)
		}
	})

	t.Run("tecnologia inválida", func(t *testing.T) {
		w := performJSONRequest(t, r, http.MethodGet, "/erbs?technology=6G", nil, nil)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("esperado 400, obtido %d", w.Code)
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
	lat, lon := -23.5893, -46.6341
	erb := repo.add(models.ERB{
		Code: "ERB-SP-0001", SiteID: "SP-VMAR-001", EndID: "END-SP-01001", OperatorName: "Vivo",
		Technologies: []string{"4G", "5G"}, Status: "active", Municipality: "São Paulo", UF: "SP",
		Latitude: &lat, Longitude: &lon, Notes: "Nota",
	})
	h := NewERBHandler(repo)
	r := erbRouter(h)

	t.Run("sucesso", func(t *testing.T) {
		w := performJSONRequest(t, r, http.MethodGet, "/erbs/1", nil, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("esperado 200, obtido %d: %s", w.Code, w.Body.String())
		}
		resp := decodeERBResponse(t, w.Body.Bytes())
		if resp.Data.ID != erb.ID || resp.Data.Code != "ERB-SP-0001" || resp.Data.OperatorName != "Vivo" || resp.Data.Notes != "Nota" {
			t.Fatalf("ERB inesperada: %+v", resp.Data)
		}
		if !reflect.DeepEqual(resp.Data.Technologies, []string{"4G", "5G"}) {
			t.Errorf("technologies inesperadas: %v", resp.Data.Technologies)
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
	lat, lon := -23.5893, -46.6341
	erb := repo.add(models.ERB{
		Code: "ERB-SP-0001", SiteID: "SP-VMAR-001", EndID: "END-SP-01001", OperatorName: "Vivo",
		Technologies: []string{"4G"}, Status: "active", Municipality: "São Paulo", UF: "SP",
		Latitude: &lat, Longitude: &lon,
	})
	h := NewERBHandler(repo)
	r := erbRouter(h)

	t.Run("sucesso", func(t *testing.T) {
		body := validERBBody()
		body["site_id"] = "SP-PAUL-014"
		body["end_id"] = "end-sp-02004"
		body["operator_name"] = "Claro"
		body["technologies"] = []string{"5g", "4G"}
		body["status"] = "MANUTENCAO"
		body["municipality"] = "Campinas"
		body["uf"] = "rj"
		body["latitude"] = -22.9
		body["longitude"] = -43.2
		body["notes"] = "Nova nota"

		w := performJSONRequest(t, r, http.MethodPut, "/erbs/1", body, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("esperado 200, obtido %d: %s", w.Code, w.Body.String())
		}
		resp := decodeERBResponse(t, w.Body.Bytes())
		if resp.Data.Code != "ERB-SP-0001" {
			t.Errorf("código não deveria mudar: %q", resp.Data.Code)
		}
		if resp.Data.SiteID != "SP-PAUL-014" || resp.Data.EndID != "END-SP-02004" || resp.Data.OperatorName != "Claro" {
			t.Errorf("campos de identificação não atualizados: %+v", resp.Data)
		}
		if !reflect.DeepEqual(resp.Data.Technologies, []string{"4G", "5G"}) {
			t.Errorf("technologies não atualizadas: %v", resp.Data.Technologies)
		}
		if resp.Data.Status != "maintenance" || resp.Data.Municipality != "Campinas" || resp.Data.UF != "RJ" {
			t.Errorf("status/municipality/uf não atualizados: %+v", resp.Data)
		}
		if resp.Data.Latitude == nil || *resp.Data.Latitude != -22.9 || resp.Data.Longitude == nil || *resp.Data.Longitude != -43.2 {
			t.Errorf("coordenadas não atualizadas: %v / %v", resp.Data.Latitude, resp.Data.Longitude)
		}
		if resp.Data.Notes != "Nova nota" {
			t.Errorf("notes não atualizado: %q", resp.Data.Notes)
		}
		stored := repo.erbs[erb.ID]
		if stored.Municipality != "Campinas" || stored.Status != "maintenance" || stored.Code != "ERB-SP-0001" {
			t.Fatalf("repositório não reflete atualização: %+v", stored)
		}
	})

	t.Run("mantém status e coordenadas quando omitidos", func(t *testing.T) {
		body := validERBBody()
		body["code"] = "CODIGO-MANUAL"
		delete(body, "status")
		delete(body, "latitude")
		delete(body, "longitude")

		w := performJSONRequest(t, r, http.MethodPut, "/erbs/1", body, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("esperado 200, obtido %d: %s", w.Code, w.Body.String())
		}
		resp := decodeERBResponse(t, w.Body.Bytes())
		if resp.Data.Status != "maintenance" {
			t.Errorf("status anterior deveria ser mantido, obtido %q", resp.Data.Status)
		}
		if resp.Data.Code != "ERB-SP-0001" {
			t.Errorf("código gerado não deveria ser alterado, obtido %q", resp.Data.Code)
		}
		if resp.Data.Latitude == nil || *resp.Data.Latitude != -22.9 || resp.Data.Longitude == nil || *resp.Data.Longitude != -43.2 {
			t.Errorf("coordenadas anteriores deveriam ser mantidas: %v / %v", resp.Data.Latitude, resp.Data.Longitude)
		}
	})

	t.Run("body inválido", func(t *testing.T) {
		body := validERBBody()
		body["technologies"] = []string{"6G"}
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
		repoErr2.add(models.ERB{Code: "ERB-SP-0001", SiteID: "SP-VMAR-001", EndID: "END-SP-01001", OperatorName: "Vivo", Technologies: []string{"4G"}, Municipality: "São Paulo", UF: "SP"})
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
		repo.add(models.ERB{Code: "ERB-SP-0001", SiteID: "SP-VMAR-001", EndID: "END-SP-01001", OperatorName: "Vivo", Technologies: []string{"4G"}, Municipality: "São Paulo", UF: "SP"})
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
