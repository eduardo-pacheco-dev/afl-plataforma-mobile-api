//go:build integration

package integration

import (
	"fmt"
	"net/http"
	"regexp"
	"testing"

	"afl-plataforma-mobile-api/internal/dto"
)

var erbCodePattern = regexp.MustCompile(`^ERB-[0-9A-F]{8}$`)

func resetERBs(t *testing.T) {
	t.Helper()
	if err := testDB.Exec("DELETE FROM erbs").Error; err != nil {
		t.Fatalf("erro ao limpar tabela erbs: %v", err)
	}
}

func validERBPayload() map[string]any {
	return map[string]any{
		"site_id":    "SITE-SP-0001",
		"end_id":     "END-SP-0001",
		"name":       "Estação Paulista",
		"operator":   "Claro",
		"technology": "4G",
		"latitude":   -23.561684,
		"longitude":  -46.655981,
		"address":    "Av. Paulista, 1000",
		"city":       "São Paulo",
		"state":      "SP",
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

	data := signupUser(t, "Admin", "admin@exemplo.com", "secret123")
	token := data.Token

	// Create — code é gerado pela API; site_id/end_id são normalizados (trim).
	body := validERBPayload()
	body["site_id"] = " SITE-SP-0001 "
	body["end_id"] = " END-SP-0001 "
	body["name"] = " Estação Paulista "
	body["technology"] = " 4g "
	body["state"] = " sp "
	body["code"] = "CODIGO-MANUAL"

	resp, respBody := doRequest(t, http.MethodPost, "/api/v1/erbs", body, token)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /erbs deveria retornar 201, obtido %d: %s", resp.StatusCode, string(respBody))
	}
	created := decode[dto.ERBResponse](t, respBody).Data
	if created.ID == 0 || !erbCodePattern.MatchString(created.Code) {
		t.Fatalf("código deveria ser gerado automaticamente: %+v", created)
	}
	if created.Code == "CODIGO-MANUAL" {
		t.Fatalf("código enviado pelo cliente não deveria ser usado: %q", created.Code)
	}
	if created.SiteID != "SITE-SP-0001" || created.EndID != "END-SP-0001" {
		t.Fatalf("site_id/end_id inesperados: %q / %q", created.SiteID, created.EndID)
	}
	if created.Technology != "4G" || created.State != "SP" || created.Name != "Estação Paulista" {
		t.Fatalf("ERB criada inesperada: %+v", created)
	}
	if created.Status != "active" {
		t.Errorf("status padrão deveria ser active, obtido %q", created.Status)
	}

	// Verifica persistência real no banco (incluindo site_id/end_id e código gerado).
	var count int64
	testDB.Raw("SELECT COUNT(*) FROM erbs WHERE id = ? AND code = ? AND site_id = ? AND end_id = ?",
		created.ID, created.Code, "SITE-SP-0001", "END-SP-0001").Scan(&count)
	if count != 1 {
		t.Fatalf("ERB deveria estar persistida no banco com código gerado, site_id e end_id")
	}

	// Get
	resp, respBody = doRequest(t, http.MethodGet, fmt.Sprintf("/api/v1/erbs/%d", created.ID), nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /erbs/:id deveria retornar 200, obtido %d: %s", resp.StatusCode, string(respBody))
	}
	fetched := decode[dto.ERBResponse](t, respBody).Data
	if fetched.Code != created.Code || fetched.SiteID != "SITE-SP-0001" || fetched.EndID != "END-SP-0001" || fetched.City != "São Paulo" {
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

	// Cria mais 2 e garante que os códigos gerados são únicos.
	second := validERBPayload()
	second["site_id"] = "SITE-RJ-0001"
	second["end_id"] = "END-RJ-0001"
	resp, respBody = doRequest(t, http.MethodPost, "/api/v1/erbs", second, token)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("segundo POST /erbs deveria retornar 201, obtido %d: %s", resp.StatusCode, string(respBody))
	}
	secondCreated := decode[dto.ERBResponse](t, respBody).Data

	third := validERBPayload()
	third["site_id"] = "SITE-MG-0001"
	third["end_id"] = "END-MG-0001"
	resp, respBody = doRequest(t, http.MethodPost, "/api/v1/erbs", third, token)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("terceiro POST /erbs deveria retornar 201, obtido %d: %s", resp.StatusCode, string(respBody))
	}
	thirdCreated := decode[dto.ERBResponse](t, respBody).Data

	if created.Code == secondCreated.Code || created.Code == thirdCreated.Code || secondCreated.Code == thirdCreated.Code {
		t.Fatalf("códigos gerados deveriam ser únicos: %q, %q, %q", created.Code, secondCreated.Code, thirdCreated.Code)
	}

	// List com paginação
	resp, respBody = doRequest(t, http.MethodGet, "/api/v1/erbs?page=2&limit=2", nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /erbs deveria retornar 200, obtido %d: %s", resp.StatusCode, string(respBody))
	}
	list := decode[dto.ERBsResponse](t, respBody)
	if list.Meta.Page != 2 || list.Meta.Limit != 2 || list.Meta.Total != 3 || len(list.Data) != 1 {
		t.Fatalf("paginação inesperada: meta=%+v len=%d", list.Meta, len(list.Data))
	}
	if list.Data[0].Code != thirdCreated.Code {
		t.Errorf("ERB da segunda página inesperada: %+v", list.Data[0])
	}

	// Update: altera site_id/end_id e demais campos; code não muda mesmo se enviado
	updateBody := validERBPayload()
	updateBody["code"] = "CODIGO-MANUAL"
	updateBody["site_id"] = "SITE-SP-9999"
	updateBody["end_id"] = "END-SP-9999"
	updateBody["name"] = "Paulista 5G"
	updateBody["technology"] = "5G"
	updateBody["latitude"] = -23.5
	updateBody["longitude"] = -46.6
	updateBody["status"] = "maintenance"
	resp, respBody = doRequest(t, http.MethodPut, fmt.Sprintf("/api/v1/erbs/%d", created.ID), updateBody, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PUT /erbs/:id deveria retornar 200, obtido %d: %s", resp.StatusCode, string(respBody))
	}
	updated := decode[dto.ERBResponse](t, respBody).Data
	if updated.Code != created.Code {
		t.Fatalf("code não deveria ser alterado: esperado %q, obtido %q", created.Code, updated.Code)
	}
	if updated.SiteID != "SITE-SP-9999" || updated.EndID != "END-SP-9999" || updated.Name != "Paulista 5G" || updated.Technology != "5G" || updated.Status != "maintenance" {
		t.Fatalf("ERB não atualizada corretamente: %+v", updated)
	}
	if updated.Latitude != -23.5 || updated.Longitude != -46.6 {
		t.Errorf("coordenadas não atualizadas: %v, %v", updated.Latitude, updated.Longitude)
	}

	// Confirma atualização persistida via GET
	resp, respBody = doRequest(t, http.MethodGet, fmt.Sprintf("/api/v1/erbs/%d", created.ID), nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET após update deveria retornar 200, obtido %d", resp.StatusCode)
	}
	if got := decode[dto.ERBResponse](t, respBody).Data; got.SiteID != "SITE-SP-9999" || got.EndID != "END-SP-9999" || got.Name != "Paulista 5G" || got.Code != created.Code {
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

func TestERBValidationErrors(t *testing.T) {
	resetUsers(t)
	resetERBs(t)
	token := signupUser(t, "Admin", "admin@exemplo.com", "secret123").Token

	invalidTechnology := validERBPayload()
	invalidTechnology["technology"] = "6G"
	invalidLatitude := validERBPayload()
	invalidLatitude["latitude"] = 100
	invalidLongitude := validERBPayload()
	invalidLongitude["longitude"] = -200
	invalidStatus := validERBPayload()
	invalidStatus["status"] = "desligada"
	missingSiteID := validERBPayload()
	delete(missingSiteID, "site_id")
	missingEndID := validERBPayload()
	delete(missingEndID, "end_id")

	tests := []struct {
		name string
		body map[string]any
	}{
		{"tecnologia inválida", invalidTechnology},
		{"latitude inválida", invalidLatitude},
		{"longitude inválida", invalidLongitude},
		{"status inválido", invalidStatus},
		{"sem site_id", missingSiteID},
		{"sem end_id", missingEndID},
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

	// Nada deve ter sido criado.
	var count int64
	testDB.Raw("SELECT COUNT(*) FROM erbs").Scan(&count)
	if count != 0 {
		t.Fatalf("nenhuma ERB deveria ter sido criada, total=%d", count)
	}
}
