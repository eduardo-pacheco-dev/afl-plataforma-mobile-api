//go:build integration

package integration

import (
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"testing"

	"afl-plataforma-mobile-api/internal/dto"
)

func resetERBs(t *testing.T) {
	t.Helper()
	if err := testDB.Exec("DELETE FROM erbs").Error; err != nil {
		t.Fatalf("erro ao limpar tabela erbs: %v", err)
	}
}

func validERBPayload() map[string]any {
	return map[string]any{
		"site_id":       "SP-VMAR-001",
		"end_id":        "END-SP-01001",
		"operator_name": "Vivo",
		"technologies":  []string{"4G", "5G"},
		"municipality":  "São Paulo",
		"uf":            "SP",
		"latitude":      -23.5893,
		"longitude":     -46.6341,
		"address":       "Rua Domingos de Morais, 1200",
		"notes":         "",
	}
}

func TestERBsRequireAuthentication(t *testing.T) {
	resetUsers(t)
	resetERBs(t)

	tests := []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodPost, "/api/v1/erbs", validERBPayload()},
		{http.MethodGet, "/api/v1/erbs", nil},
		{http.MethodGet, "/api/v1/erbs/1", nil},
		{http.MethodPut, "/api/v1/erbs/1", validERBPayload()},
		{http.MethodDelete, "/api/v1/erbs/1", nil},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			resp, body := doRequest(t, tt.method, tt.path, tt.body, "")
			if resp.StatusCode != http.StatusUnauthorized {
				t.Fatalf("esperado 401, obtido %d: %s", resp.StatusCode, string(body))
			}
		})
	}
}

func TestERBCrudFlow(t *testing.T) {
	resetUsers(t)
	resetERBs(t)
	token := adminToken(t)

	// Create — normalizações e code gerado pela API (ERB-UF-0000).
	body := validERBPayload()
	body["site_id"] = " SP-VMAR-001 "
	body["end_id"] = " end-sp-01001 "
	body["operator_name"] = " Vivo "
	body["technologies"] = []string{"4g", "5G", "4G"}
	body["municipality"] = " São Paulo "
	body["uf"] = " sp "
	body["code"] = "CODIGO-MANUAL"

	resp, respBody := doRequest(t, http.MethodPost, "/api/v1/erbs", body, token)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /erbs deveria retornar 201, obtido %d: %s", resp.StatusCode, string(respBody))
	}
	created := decode[dto.ERBResponse](t, respBody).Data
	if created.ID == 0 || created.Code != "ERB-SP-0001" {
		t.Fatalf("código gerado esperado ERB-SP-0001: %+v", created)
	}
	if created.SiteID != "SP-VMAR-001" || created.EndID != "END-SP-01001" || created.OperatorName != "Vivo" {
		t.Fatalf("identificação não normalizada: %+v", created)
	}
	if !reflect.DeepEqual(created.Technologies, []string{"4G", "5G"}) {
		t.Fatalf("technologies inesperadas: %v", created.Technologies)
	}
	if created.Status != "active" || created.Municipality != "São Paulo" || created.UF != "SP" {
		t.Fatalf("status/municipality/uf inesperados: %+v", created)
	}
	if created.Latitude == nil || *created.Latitude != -23.5893 || created.Longitude == nil || *created.Longitude != -46.6341 {
		t.Fatalf("coordenadas inesperadas: %+v", created)
	}

	// Persistência real no banco (incluindo JSON de technologies).
	var count int64
	testDB.Raw("SELECT COUNT(*) FROM erbs WHERE id = ? AND code = ? AND site_id = ? AND end_id = ? AND JSON_CONTAINS(technologies, '\"5G\"')",
		created.ID, "ERB-SP-0001", "SP-VMAR-001", "END-SP-01001").Scan(&count)
	if count != 1 {
		t.Fatalf("ERB deveria estar persistida no banco com technologies em JSON")
	}

	// Get
	resp, respBody = doRequest(t, http.MethodGet, fmt.Sprintf("/api/v1/erbs/%d", created.ID), nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /erbs/:id deveria retornar 200, obtido %d: %s", resp.StatusCode, string(respBody))
	}
	fetched := decode[dto.ERBResponse](t, respBody).Data
	if fetched.Code != "ERB-SP-0001" || fetched.OperatorName != "Vivo" || !reflect.DeepEqual(fetched.Technologies, []string{"4G", "5G"}) {
		t.Fatalf("ERB buscada inesperada: %+v", fetched)
	}

	// Get inexistente / id inválido
	resp, _ = doRequest(t, http.MethodGet, "/api/v1/erbs/999999", nil, token)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("ERB inexistente deveria retornar 404, obtido %d", resp.StatusCode)
	}
	resp, _ = doRequest(t, http.MethodGet, "/api/v1/erbs/abc", nil, token)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("id inválido deveria retornar 400, obtido %d", resp.StatusCode)
	}

	// Cria mais 2: um em SP (sequencial) e outro no RJ (começa em 0001).
	secondSP := validERBPayload()
	secondSP["site_id"] = "SP-PAUL-014"
	secondSP["end_id"] = "END-SP-02004"
	secondSP["municipality"] = "Campinas"
	secondSP["technologies"] = []string{"4G"}
	secondSP["status"] = "MANUTENCAO"
	resp, respBody = doRequest(t, http.MethodPost, "/api/v1/erbs", secondSP, token)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("segundo POST /erbs deveria retornar 201, obtido %d: %s", resp.StatusCode, string(respBody))
	}
	secondCreated := decode[dto.ERBResponse](t, respBody).Data
	if secondCreated.Code != "ERB-SP-0002" || secondCreated.Status != "maintenance" {
		t.Fatalf("segunda ERB inesperada: %+v", secondCreated)
	}

	rj := validERBPayload()
	rj["site_id"] = "RJ-COPA-004"
	rj["end_id"] = "END-RJ-00750"
	rj["operator_name"] = "TIM"
	rj["technologies"] = []string{"2G", "3G", "4G"}
	rj["municipality"] = "Rio de Janeiro"
	rj["uf"] = "RJ"
	rj["status"] = "INATIVA"
	resp, respBody = doRequest(t, http.MethodPost, "/api/v1/erbs", rj, token)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST RJ deveria retornar 201, obtido %d: %s", resp.StatusCode, string(respBody))
	}
	rjCreated := decode[dto.ERBResponse](t, respBody).Data
	if rjCreated.Code != "ERB-RJ-0001" || rjCreated.Status != "inactive" {
		t.Fatalf("ERB do RJ inesperada: %+v", rjCreated)
	}

	// List padrão ordenada por code
	resp, respBody = doRequest(t, http.MethodGet, "/api/v1/erbs", nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /erbs deveria retornar 200, obtido %d: %s", resp.StatusCode, string(respBody))
	}
	all := decode[dto.ERBsResponse](t, respBody)
	if all.Meta.Total != 3 || len(all.Data) != 3 {
		t.Fatalf("esperado 3 ERBs, obtido %+v", all.Meta)
	}
	if all.Data[0].Code != "ERB-RJ-0001" || all.Data[1].Code != "ERB-SP-0001" || all.Data[2].Code != "ERB-SP-0002" {
		t.Fatalf("ordenação por code inesperada: %+v", all.Data)
	}

	// Paginação
	resp, respBody = doRequest(t, http.MethodGet, "/api/v1/erbs?page=2&limit=2", nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET paginado deveria retornar 200, obtido %d", resp.StatusCode)
	}
	list := decode[dto.ERBsResponse](t, respBody)
	if list.Meta.Page != 2 || list.Meta.Limit != 2 || list.Meta.Total != 3 || len(list.Data) != 1 {
		t.Fatalf("paginação inesperada: meta=%+v len=%d", list.Meta, len(list.Data))
	}
	if list.Data[0].Code != "ERB-SP-0002" {
		t.Errorf("item da página 2 inesperado: %+v", list.Data[0])
	}

	// Busca textual e filtros
	filterCases := []struct {
		name      string
		query     string
		wantCodes []string
	}{
		{"busca por site_id", "q=SP-PAUL", []string{"ERB-SP-0002"}},
		{"busca por operadora", "q=TIM", []string{"ERB-RJ-0001"}},
		{"busca por município", "q=" + url.QueryEscape("campinas"), []string{"ERB-SP-0002"}},
		{"filtro status alias", "status=MANUTENCAO", []string{"ERB-SP-0002"}},
		{"filtro status planejada vazio", "status=PLANEJADA", []string{}},
		{"filtro uf", "uf=rj", []string{"ERB-RJ-0001"}},
		{"filtro tecnologia", "technology=5g", []string{"ERB-SP-0001"}},
		{"filtros combinados", "uf=SP&technology=4G&status=active", []string{"ERB-SP-0001"}},
	}
	for _, tc := range filterCases {
		t.Run(tc.name, func(t *testing.T) {
			resp, body := doRequest(t, http.MethodGet, "/api/v1/erbs?"+tc.query, nil, token)
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("esperado 200, obtido %d: %s", resp.StatusCode, string(body))
			}
			got := decode[dto.ERBsResponse](t, body)
			codes := make([]string, 0, len(got.Data))
			for _, erb := range got.Data {
				codes = append(codes, erb.Code)
			}
			if !reflect.DeepEqual(codes, tc.wantCodes) {
				t.Fatalf("códigos esperados %v, obtidos %v", tc.wantCodes, codes)
			}
			if got.Meta.Total != int64(len(tc.wantCodes)) {
				t.Errorf("total esperado %d, obtido %d", len(tc.wantCodes), got.Meta.Total)
			}
		})
	}

	// Filtros inválidos
	for _, query := range []string{"status=invalido", "uf=XX", "technology=6G"} {
		resp, _ = doRequest(t, http.MethodGet, "/api/v1/erbs?"+query, nil, token)
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("filtro %q deveria retornar 400, obtido %d", query, resp.StatusCode)
		}
	}

	// Update: altera campos e UF, mas preserva o code; status/coordenadas omitidos mantêm valores.
	updateBody := validERBPayload()
	updateBody["code"] = "CODIGO-MANUAL"
	updateBody["site_id"] = "SP-PAUL-999"
	updateBody["end_id"] = "end-sp-09999"
	updateBody["operator_name"] = "Claro"
	updateBody["technologies"] = []string{"5g", "4G"}
	updateBody["status"] = "PLANEJADA"
	updateBody["municipality"] = "Santos"
	updateBody["uf"] = "SP"
	updateBody["latitude"] = -22.9
	updateBody["longitude"] = -43.2
	updateBody["notes"] = "Nova nota"
	resp, respBody = doRequest(t, http.MethodPut, fmt.Sprintf("/api/v1/erbs/%d", created.ID), updateBody, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PUT /erbs/:id deveria retornar 200, obtido %d: %s", resp.StatusCode, string(respBody))
	}
	updated := decode[dto.ERBResponse](t, respBody).Data
	if updated.Code != "ERB-SP-0001" {
		t.Fatalf("code não deveria ser alterado: esperado ERB-SP-0001, obtido %q", updated.Code)
	}
	if updated.EndID != "END-SP-09999" || updated.OperatorName != "Claro" || updated.Municipality != "Santos" || updated.Status != "planned" || updated.Notes != "Nova nota" {
		t.Fatalf("ERB não atualizada corretamente: %+v", updated)
	}
	if !reflect.DeepEqual(updated.Technologies, []string{"4G", "5G"}) {
		t.Errorf("technologies não atualizadas: %v", updated.Technologies)
	}
	if updated.Latitude == nil || *updated.Latitude != -22.9 || updated.Longitude == nil || *updated.Longitude != -43.2 {
		t.Errorf("coordenadas não atualizadas: %v / %v", updated.Latitude, updated.Longitude)
	}

	// Update omitindo status e coordenadas: mantém valores persistidos.
	keepBody := validERBPayload()
	keepBody["site_id"] = "SP-PAUL-999"
	keepBody["end_id"] = "END-SP-09999"
	keepBody["operator_name"] = "Claro"
	keepBody["municipality"] = "Santos"
	keepBody["notes"] = "Nova nota"
	delete(keepBody, "status")
	delete(keepBody, "latitude")
	delete(keepBody, "longitude")
	resp, respBody = doRequest(t, http.MethodPut, fmt.Sprintf("/api/v1/erbs/%d", created.ID), keepBody, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PUT mantendo status deveria retornar 200, obtido %d: %s", resp.StatusCode, string(respBody))
	}
	kept := decode[dto.ERBResponse](t, respBody).Data
	if kept.Status != "planned" {
		t.Errorf("status anterior deveria ser mantido: %q", kept.Status)
	}
	if kept.Latitude == nil || *kept.Latitude != -22.9 || kept.Longitude == nil || *kept.Longitude != -43.2 {
		t.Errorf("coordenadas anteriores deveriam ser mantidas: %v / %v", kept.Latitude, kept.Longitude)
	}

	// Confirma atualização persistida via GET
	resp, respBody = doRequest(t, http.MethodGet, fmt.Sprintf("/api/v1/erbs/%d", created.ID), nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET após update deveria retornar 200, obtido %d", resp.StatusCode)
	}
	if got := decode[dto.ERBResponse](t, respBody).Data; got.Municipality != "Santos" || got.Code != "ERB-SP-0001" || got.OperatorName != "Claro" {
		t.Fatalf("GET não refletiu atualização: %+v", got)
	}

	// Delete
	resp, respBody = doRequest(t, http.MethodDelete, fmt.Sprintf("/api/v1/erbs/%d", created.ID), nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("DELETE /erbs/:id deveria retornar 200, obtido %d: %s", resp.StatusCode, string(respBody))
	}

	// Não deve mais existir
	resp, _ = doRequest(t, http.MethodGet, fmt.Sprintf("/api/v1/erbs/%d", created.ID), nil, token)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("ERB removida deveria retornar 404, obtido %d", resp.StatusCode)
	}
	resp, _ = doRequest(t, http.MethodDelete, fmt.Sprintf("/api/v1/erbs/%d", created.ID), nil, token)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("remover ERB inexistente deveria retornar 404, obtido %d", resp.StatusCode)
	}
}

func TestERBOptionalCoordinatesAndStatusDefaults(t *testing.T) {
	resetUsers(t)
	resetERBs(t)
	token := adminToken(t)

	body := validERBPayload()
	delete(body, "latitude")
	delete(body, "longitude")
	delete(body, "status")
	resp, respBody := doRequest(t, http.MethodPost, "/api/v1/erbs", body, token)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST sem coordenadas deveria retornar 201, obtido %d: %s", resp.StatusCode, string(respBody))
	}
	created := decode[dto.ERBResponse](t, respBody).Data
	if created.Latitude != nil || created.Longitude != nil {
		t.Fatalf("coordenadas ausentes deveriam ser nulas: %v / %v", created.Latitude, created.Longitude)
	}
	if created.Status != "active" {
		t.Fatalf("status padrão deveria ser active: %q", created.Status)
	}

	var nullCount int64
	testDB.Raw("SELECT COUNT(*) FROM erbs WHERE id = ? AND latitude IS NULL AND longitude IS NULL", created.ID).Scan(&nullCount)
	if nullCount != 1 {
		t.Fatal("coordenadas ausentes deveriam ser persistidas como NULL")
	}

	// Coordenadas 0,0 são válidas e persistidas como 0 (não NULL).
	zero := validERBPayload()
	zero["site_id"] = "SP-ZERO-001"
	zero["end_id"] = "END-SP-00002"
	zero["latitude"] = 0
	zero["longitude"] = 0
	zero["status"] = "ATIVA"
	resp, respBody = doRequest(t, http.MethodPost, "/api/v1/erbs", zero, token)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST com coordenadas 0,0 deveria retornar 201, obtido %d: %s", resp.StatusCode, string(respBody))
	}
	zeroResp := decode[dto.ERBResponse](t, respBody).Data
	if zeroResp.Latitude == nil || *zeroResp.Latitude != 0 || zeroResp.Longitude == nil || *zeroResp.Longitude != 0 {
		t.Fatalf("coordenadas 0,0 deveriam ser preservadas: %v / %v", zeroResp.Latitude, zeroResp.Longitude)
	}
}

func TestERBValidationErrors(t *testing.T) {
	resetUsers(t)
	resetERBs(t)
	token := adminToken(t)

	invalidTechnology := validERBPayload()
	invalidTechnology["technologies"] = []string{"6G"}
	emptyTechnologies := validERBPayload()
	emptyTechnologies["technologies"] = []string{}
	invalidUF := validERBPayload()
	invalidUF["uf"] = "XX"
	invalidStatus := validERBPayload()
	invalidStatus["status"] = "desligada"
	invalidLatitude := validERBPayload()
	invalidLatitude["latitude"] = 100
	missingSiteID := validERBPayload()
	delete(missingSiteID, "site_id")
	missingEndID := validERBPayload()
	delete(missingEndID, "end_id")
	missingOperator := validERBPayload()
	delete(missingOperator, "operator_name")
	missingMunicipality := validERBPayload()
	delete(missingMunicipality, "municipality")

	tests := []struct {
		name string
		body map[string]any
	}{
		{"tecnologia inválida", invalidTechnology},
		{"technologies vazia", emptyTechnologies},
		{"uf inválida", invalidUF},
		{"status inválido", invalidStatus},
		{"latitude inválida", invalidLatitude},
		{"sem site_id", missingSiteID},
		{"sem end_id", missingEndID},
		{"sem operator_name", missingOperator},
		{"sem municipality", missingMunicipality},
		{"campos ausentes", map[string]any{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, body := doRequest(t, http.MethodPost, "/api/v1/erbs", tt.body, token)
			if resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("esperado 400, obtido %d: %s", resp.StatusCode, string(body))
			}
		})
	}

	var count int64
	testDB.Raw("SELECT COUNT(*) FROM erbs").Scan(&count)
	if count != 0 {
		t.Fatalf("nenhuma ERB deveria ter sido criada, total=%d", count)
	}
}
