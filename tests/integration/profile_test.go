//go:build integration

package integration

import (
	"net/http"
	"testing"

	"afl-plataforma-mobile-api/internal/dto"
)

func resetProfiles(t *testing.T) {
	t.Helper()
	if err := testDB.Exec("DELETE FROM profiles").Error; err != nil {
		t.Fatalf("erro ao limpar tabela profiles: %v", err)
	}
}

func validProfilePayload() map[string]any {
	return map[string]any{
		"phone":        "(11) 99999-9999",
		"document":     "123.456.789-00",
		"birth_date":   "1990-05-15",
		"avatar_url":   "https://exemplo.com/avatar.png",
		"bio":          "Engenheiro de telecomunicações",
		"street":       "Av. Paulista",
		"number":       "1000",
		"complement":   "Apto 101",
		"neighborhood": "Bela Vista",
		"city":         "São Paulo",
		"state":        "SP",
		"zip_code":     "01310-100",
	}
}

func TestProfilesRequireAuthentication(t *testing.T) {
	resetUsers(t)
	resetProfiles(t)

	tests := []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodPost, "/api/v1/profiles/me", validProfilePayload()},
		{http.MethodGet, "/api/v1/profiles/me", nil},
		{http.MethodPut, "/api/v1/profiles/me", validProfilePayload()},
		{http.MethodDelete, "/api/v1/profiles/me", nil},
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

func TestProfileCrudFlow(t *testing.T) {
	resetUsers(t)
	resetProfiles(t)
	adminTok := adminToken(t)
	_, authData := registerAndActivate(t, adminTok, "Maria Silva", "maria@exemplo.com", "secret123")
	token := authData.Token

	// Sem perfil ainda -> 404.
	resp, body := doRequest(t, http.MethodGet, "/api/v1/profiles/me", nil, token)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("GET sem perfil deveria retornar 404, obtido %d: %s", resp.StatusCode, string(body))
	}

	// Create com normalização.
	createBody := validProfilePayload()
	createBody["phone"] = " (11) 99999-9999 "
	createBody["city"] = " São Paulo "
	createBody["state"] = " sp "
	createBody["birth_date"] = "1990-05-15"
	resp, body = doRequest(t, http.MethodPost, "/api/v1/profiles/me", createBody, token)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /profiles/me deveria retornar 201, obtido %d: %s", resp.StatusCode, string(body))
	}
	created := decode[dto.ProfileResponse](t, body).Data
	if created.ID == 0 || created.UserID != authData.User.ID {
		t.Fatalf("perfil criado inesperado: %+v", created)
	}
	if created.Phone != "(11) 99999-9999" || created.City != "São Paulo" || created.State != "SP" || created.BirthDate != "1990-05-15" {
		t.Fatalf("normalização inesperada: %+v", created)
	}

	// Persistência real no banco.
	var count int64
	testDB.Raw("SELECT COUNT(*) FROM profiles WHERE id = ? AND user_id = ? AND phone = ?", created.ID, authData.User.ID, "(11) 99999-9999").Scan(&count)
	if count != 1 {
		t.Fatal("perfil deveria estar persistido no banco")
	}

	// Criar novamente -> 409.
	resp, body = doRequest(t, http.MethodPost, "/api/v1/profiles/me", validProfilePayload(), token)
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("perfil duplicado deveria retornar 409, obtido %d: %s", resp.StatusCode, string(body))
	}

	// Get.
	resp, body = doRequest(t, http.MethodGet, "/api/v1/profiles/me", nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /profiles/me deveria retornar 200, obtido %d: %s", resp.StatusCode, string(body))
	}
	fetched := decode[dto.ProfileResponse](t, body).Data
	if fetched.ID != created.ID || fetched.Phone != "(11) 99999-9999" || fetched.Document != "123.456.789-00" || fetched.Neighborhood != "Bela Vista" {
		t.Fatalf("perfil buscado inesperado: %+v", fetched)
	}

	// Update.
	updateBody := validProfilePayload()
	updateBody["phone"] = "(11) 98888-8888"
	updateBody["city"] = "Campinas"
	updateBody["state"] = "sp"
	updateBody["bio"] = "Nova bio"
	resp, body = doRequest(t, http.MethodPut, "/api/v1/profiles/me", updateBody, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PUT /profiles/me deveria retornar 200, obtido %d: %s", resp.StatusCode, string(body))
	}
	updated := decode[dto.ProfileResponse](t, body).Data
	if updated.Phone != "(11) 98888-8888" || updated.City != "Campinas" || updated.State != "SP" || updated.Bio != "Nova bio" {
		t.Fatalf("perfil não atualizado: %+v", updated)
	}
	if updated.ID != created.ID || updated.UserID != authData.User.ID {
		t.Errorf("id/user_id não deveriam mudar: %+v", updated)
	}

	// GET reflete atualização persistida.
	resp, body = doRequest(t, http.MethodGet, "/api/v1/profiles/me", nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET após update deveria retornar 200, obtido %d", resp.StatusCode)
	}
	if got := decode[dto.ProfileResponse](t, body).Data; got.Phone != "(11) 98888-8888" || got.City != "Campinas" || got.Bio != "Nova bio" {
		t.Fatalf("GET não refletiu atualização: %+v", got)
	}

	// Delete.
	resp, body = doRequest(t, http.MethodDelete, "/api/v1/profiles/me", nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("DELETE /profiles/me deveria retornar 200, obtido %d: %s", resp.StatusCode, string(body))
	}

	// Não deve mais existir.
	resp, _ = doRequest(t, http.MethodGet, "/api/v1/profiles/me", nil, token)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("perfil removido deveria retornar 404, obtido %d", resp.StatusCode)
	}
	resp, _ = doRequest(t, http.MethodDelete, "/api/v1/profiles/me", nil, token)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("remover perfil inexistente deveria retornar 404, obtido %d", resp.StatusCode)
	}

	// Usuário continua existindo após remover o perfil.
	resp, body = doRequest(t, http.MethodGet, "/api/v1/users/me", nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("usuário deveria continuar existindo após delete do perfil, obtido %d: %s", resp.StatusCode, string(body))
	}
}

func TestProfileIsolationBetweenUsers(t *testing.T) {
	resetUsers(t)
	resetProfiles(t)
	adminTok := adminToken(t)
	_, authA := registerAndActivate(t, adminTok, "User A", "a@exemplo.com", "secret123")
	_, authB := registerAndActivate(t, adminTok, "User B", "b@exemplo.com", "secret123")

	bodyA := validProfilePayload()
	bodyA["phone"] = "(11) 91111-1111"
	resp, respBody := doRequest(t, http.MethodPost, "/api/v1/profiles/me", bodyA, authA.Token)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("perfil A deveria ser criado, obtido %d: %s", resp.StatusCode, string(respBody))
	}

	// B não vê o perfil de A e consegue criar o próprio.
	resp, _ = doRequest(t, http.MethodGet, "/api/v1/profiles/me", nil, authB.Token)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("B não deveria ver perfil de A, obtido %d", resp.StatusCode)
	}

	bodyB := validProfilePayload()
	bodyB["phone"] = "(11) 92222-2222"
	resp, respBody = doRequest(t, http.MethodPost, "/api/v1/profiles/me", bodyB, authB.Token)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("perfil B deveria ser criado, obtido %d: %s", resp.StatusCode, string(respBody))
	}

	// Delete de B não afeta A.
	resp, _ = doRequest(t, http.MethodDelete, "/api/v1/profiles/me", nil, authB.Token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("delete do perfil B deveria retornar 200, obtido %d", resp.StatusCode)
	}
	resp, respBody = doRequest(t, http.MethodGet, "/api/v1/profiles/me", nil, authA.Token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("perfil A deveria continuar existindo, obtido %d", resp.StatusCode)
	}
	if got := decode[dto.ProfileResponse](t, respBody).Data; got.Phone != "(11) 91111-1111" {
		t.Fatalf("perfil A foi alterado inesperadamente: %+v", got)
	}
}

func TestProfileValidationErrors(t *testing.T) {
	resetUsers(t)
	resetProfiles(t)
	adminTok := adminToken(t)
	_, authData := registerAndActivate(t, adminTok, "Maria", "maria@exemplo.com", "secret123")
	token := authData.Token

	invalidDate := validProfilePayload()
	invalidDate["birth_date"] = "15/05/1990"
	invalidState := validProfilePayload()
	invalidState["state"] = "SPX"
	missingPhone := validProfilePayload()
	delete(missingPhone, "phone")

	tests := []struct {
		name string
		body map[string]any
	}{
		{"data inválida", invalidDate},
		{"estado inválido", invalidState},
		{"sem phone", missingPhone},
		{"campos ausentes", map[string]any{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, body := doRequest(t, http.MethodPost, "/api/v1/profiles/me", tt.body, token)
			if resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("esperado 400, obtido %d: %s", resp.StatusCode, string(body))
			}
		})
	}

	var count int64
	testDB.Raw("SELECT COUNT(*) FROM profiles").Scan(&count)
	if count != 0 {
		t.Fatalf("nenhum perfil deveria ter sido criado, total=%d", count)
	}

	// PUT em perfil inexistente -> 404; validação também se aplica.
	resp, body := doRequest(t, http.MethodPut, "/api/v1/profiles/me", validProfilePayload(), token)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("PUT sem perfil deveria retornar 404, obtido %d: %s", resp.StatusCode, string(body))
	}
	bad := validProfilePayload()
	bad["birth_date"] = "invalida"
	resp, _ = doRequest(t, http.MethodPut, "/api/v1/profiles/me", bad, token)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("PUT inválido deveria retornar 400, obtido %d", resp.StatusCode)
	}
}

func TestProfileTableExistsAndMigration(t *testing.T) {
	if !testDB.Migrator().HasTable("profiles") {
		t.Fatal("tabela profiles deveria existir")
	}
	if !testDB.Migrator().HasIndex("profiles", "idx_profiles_user_id") {
		// O nome do índice único pode variar; verifica via information_schema.
		var n int64
		testDB.Raw("SELECT COUNT(*) FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'profiles' AND column_name = 'user_id' AND non_unique = 0").Scan(&n)
		if n == 0 {
			t.Fatal("user_id deveria ter índice único na tabela profiles")
		}
	}
}
