//go:build integration

package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"afl-plataforma-mobile-api/internal/config"
	"afl-plataforma-mobile-api/internal/database"
	"afl-plataforma-mobile-api/internal/dto"
	"afl-plataforma-mobile-api/internal/router"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	testCfg    *config.Config
	testDB     *gorm.DB
	testServer *httptest.Server
)

func TestMain(m *testing.M) {
	cfg := config.Load()
	cfg.AppEnv = "test"
	cfg.DBName = os.Getenv("TEST_DB_NAME")
	if cfg.DBName == "" {
		cfg.DBName = "afl_plataforma_test"
	}
	if cfg.AdminEmail == "" {
		cfg.AdminEmail = "admin@teste.com"
	}
	if cfg.AdminPassword == "" {
		cfg.AdminPassword = "admin123"
	}
	if cfg.AdminName == "" {
		cfg.AdminName = "Administrador"
	}

	testCfg = cfg
	testDB = database.Connect(cfg)

	// Garante estado limpo mesmo se uma execução anterior falhou.
	for _, table := range []string{"erbs", "profiles", "users"} {
		if err := testDB.Exec("DELETE FROM " + table).Error; err != nil {
			fmt.Fprintf(os.Stderr, "erro ao limpar tabela %s do banco de teste: %v\n", table, err)
			os.Exit(1)
		}
	}
	if err := database.SeedAdmin(testDB, cfg); err != nil {
		fmt.Fprintf(os.Stderr, "erro ao criar admin de teste: %v\n", err)
		os.Exit(1)
	}

	testServer = httptest.NewServer(router.New(cfg, testDB))

	code := m.Run()

	testServer.Close()
	if sqlDB, err := testDB.DB(); err == nil {
		_ = sqlDB.Close()
	}
	dropTestDatabase(cfg)

	os.Exit(code)
}

func dropTestDatabase(cfg *config.Config) {
	baseDSN := fmt.Sprintf("%s:%s@tcp(%s:%s)/?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort)
	db, err := gorm.Open(mysql.Open(baseDSN), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		return
	}
	_ = db.Exec(fmt.Sprintf("DROP DATABASE IF EXISTS `%s`", cfg.DBName)).Error
	if sqlDB, err := db.DB(); err == nil {
		_ = sqlDB.Close()
	}
}

func resetUsers(t *testing.T) {
	t.Helper()
	if err := testDB.Exec("DELETE FROM users").Error; err != nil {
		t.Fatalf("erro ao limpar tabela users: %v", err)
	}
}

func doRequest(t *testing.T, method, path string, body any, token string) (*http.Response, []byte) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("erro ao serializar body: %v", err)
		}
		reader = bytes.NewReader(payload)
	}

	req, err := http.NewRequest(method, testServer.URL+path, reader)
	if err != nil {
		t.Fatalf("erro ao criar requisição: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("erro ao executar requisição %s %s: %v", method, path, err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("erro ao ler resposta: %v", err)
	}
	return resp, respBody
}

func decode[T any](t *testing.T, body []byte) T {
	t.Helper()
	var out T
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatalf("erro ao decodificar JSON: %v (body: %s)", err, string(body))
	}
	return out
}

func signupUser(t *testing.T, name, email, password string) dto.UserData {
	t.Helper()
	resp, body := doRequest(t, http.MethodPost, "/api/v1/auth/signup", map[string]string{
		"name":     name,
		"email":    email,
		"password": password,
	}, "")
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("signup deveria retornar 201, obtido %d: %s", resp.StatusCode, string(body))
	}
	if bytes.Contains(body, []byte(`"token"`)) {
		t.Fatalf("signup pendente não deveria retornar token: %s", string(body))
	}
	data := decode[dto.UserResponse](t, body)
	if data.Data.ID == 0 || data.Data.Status != "pending" || data.Data.Role != "user" {
		t.Fatalf("signup deveria retornar usuário pending/user: %+v", data)
	}
	return data.Data
}

func loginUser(t *testing.T, email, password string) (int, dto.AuthResponse) {
	t.Helper()
	resp, body := doRequest(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    email,
		"password": password,
	}, "")
	return resp.StatusCode, decode[dto.AuthResponse](t, body)
}

func loginError(t *testing.T, email, password string) (int, dto.ErrorResponse) {
	t.Helper()
	resp, body := doRequest(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    email,
		"password": password,
	}, "")
	return resp.StatusCode, decode[dto.ErrorResponse](t, body)
}

// adminToken garante o admin de teste (seed) e retorna um token JWT válido dele.
func adminToken(t *testing.T) string {
	t.Helper()
	if err := database.SeedAdmin(testDB, testCfg); err != nil {
		t.Fatalf("erro ao criar admin de teste: %v", err)
	}
	status, resp := loginUser(t, testCfg.AdminEmail, testCfg.AdminPassword)
	if status != http.StatusOK || resp.Data.Token == "" {
		t.Fatalf("login do admin deveria retornar 200 com token, obtido %d: %+v", status, resp)
	}
	return resp.Data.Token
}

func approveUser(t *testing.T, adminTok string, userID uint) dto.UserData {
	t.Helper()
	resp, body := doRequest(t, http.MethodPut, fmt.Sprintf("/api/v1/users/%d/approve", userID), nil, adminTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("aprovação deveria retornar 200, obtido %d: %s", resp.StatusCode, string(body))
	}
	data := decode[dto.UserResponse](t, body)
	if data.Data.Status != "active" {
		t.Fatalf("usuário aprovado deveria ficar active: %+v", data)
	}
	return data.Data
}

// registerAndActivate faz signup, aprova via admin e retorna o usuário e o token de login.
func registerAndActivate(t *testing.T, adminTok, name, email, password string) (dto.UserData, dto.AuthData) {
	t.Helper()
	user := signupUser(t, name, email, password)
	approved := approveUser(t, adminTok, user.ID)
	status, resp := loginUser(t, email, password)
	if status != http.StatusOK || resp.Data.Token == "" {
		t.Fatalf("login do usuário aprovado deveria retornar 200, obtido %d: %+v", status, resp)
	}
	return approved, resp.Data
}

func TestHealthAndSwagger(t *testing.T) {
	resetUsers(t)

	resp, body := doRequest(t, http.MethodGet, "/health", nil, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("health deveria retornar 200, obtido %d: %s", resp.StatusCode, string(body))
	}

	resp, body = doRequest(t, http.MethodGet, "/swagger/index.html", nil, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("swagger UI deveria retornar 200, obtido %d", resp.StatusCode)
	}

	resp, body = doRequest(t, http.MethodGet, "/swagger/doc.json", nil, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("swagger doc.json deveria retornar 200, obtido %d", resp.StatusCode)
	}
	spec := decode[map[string]any](t, body)
	if spec["swagger"] == nil && spec["openapi"] == nil {
		t.Fatalf("doc.json não parece um spec Swagger válido: %s", string(body))
	}
}

func TestSignupPersistsPendingUserAndHashesPassword(t *testing.T) {
	resetUsers(t)

	user := signupUser(t, " Maria Silva ", " MARIA@Exemplo.com ", "secret123")
	if user.Email != "maria@exemplo.com" {
		t.Errorf("e-mail deveria ser normalizado: %q", user.Email)
	}
	if user.Name != "Maria Silva" {
		t.Errorf("nome deveria ser trimado: %q", user.Name)
	}

	var storedName, storedEmail, storedPassword, storedStatus, storedRole string
	row := testDB.Raw("SELECT name, email, password, status, role FROM users WHERE id = ?", user.ID).Row()
	if err := row.Scan(&storedName, &storedEmail, &storedPassword, &storedStatus, &storedRole); err != nil {
		t.Fatalf("erro ao consultar usuário no banco: %v", err)
	}
	if storedEmail != "maria@exemplo.com" {
		t.Errorf("e-mail no banco inesperado: %q", storedEmail)
	}
	if storedPassword == "secret123" || storedPassword == "" {
		t.Fatalf("senha deveria estar com hash no banco, obtido %q", storedPassword)
	}
	if storedStatus != "pending" || storedRole != "user" {
		t.Errorf("usuário deveria ser persistido como pending/user, obtido %q/%q", storedStatus, storedRole)
	}

	// E-mail duplicado deve ser barrado pela checagem da aplicação.
	resp, body := doRequest(t, http.MethodPost, "/api/v1/auth/signup", map[string]string{
		"name": "Outra Maria", "email": "maria@exemplo.com", "password": "secret123",
	}, "")
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("e-mail duplicado deveria retornar 409, obtido %d: %s", resp.StatusCode, string(body))
	}
}

func TestSignupValidation(t *testing.T) {
	resetUsers(t)

	tests := []struct {
		name string
		body map[string]string
	}{
		{"email inválido", map[string]string{"name": "Maria", "email": "invalido", "password": "secret123"}},
		{"senha curta", map[string]string{"name": "Maria", "email": "maria@exemplo.com", "password": "123"}},
		{"nome curto", map[string]string{"name": "M", "email": "maria@exemplo.com", "password": "secret123"}},
		{"campos ausentes", map[string]string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, body := doRequest(t, http.MethodPost, "/api/v1/auth/signup", tt.body, "")
			if resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("esperado 400, obtido %d: %s", resp.StatusCode, string(body))
			}
			errResp := decode[dto.ErrorResponse](t, body)
			if errResp.Success || errResp.Message == "" {
				t.Errorf("resposta de erro inesperada: %+v", errResp)
			}
		})
	}
}

func TestLoginFlow(t *testing.T) {
	resetUsers(t)
	adminTok := adminToken(t)
	created := signupUser(t, "Maria Silva", "maria@exemplo.com", "secret123")

	// Enquanto pending, login é bloqueado com 403.
	status, errResp := loginError(t, "maria@exemplo.com", "secret123")
	if status != http.StatusForbidden || errResp.Message != "usuário aguardando aprovação" {
		t.Fatalf("login pending deveria retornar 403 aguardando aprovação, obtido %d: %+v", status, errResp)
	}

	// Senha errada continua 401.
	status, _ = loginUser(t, "maria@exemplo.com", "errada")
	if status != http.StatusUnauthorized {
		t.Fatalf("senha errada deveria retornar 401, obtido %d", status)
	}

	// E-mail inexistente 401.
	status, _ = loginUser(t, "nao.existe@exemplo.com", "secret123")
	if status != http.StatusUnauthorized {
		t.Fatalf("e-mail inexistente deveria retornar 401, obtido %d", status)
	}

	// Após aprovação do admin, login funciona e retorna status active.
	approveUser(t, adminTok, created.ID)
	status, resp := loginUser(t, "maria@exemplo.com", "secret123")
	if status != http.StatusOK {
		t.Fatalf("login após aprovação deveria retornar 200, obtido %d", status)
	}
	if !resp.Success || resp.Data.Token == "" || resp.Data.User.ID != created.ID || resp.Data.User.Status != "active" || resp.Data.User.Role != "user" {
		t.Fatalf("resposta de login inesperada: %+v", resp)
	}
}

func TestAdminApprovalFlow(t *testing.T) {
	resetUsers(t)
	adminTok := adminToken(t)

	first := signupUser(t, "Primeiro", "primeiro@exemplo.com", "secret123")
	second := signupUser(t, "Segundo", "segundo@exemplo.com", "secret123")

	// Lista filtrada por status pending (admin ativo não aparece).
	resp, body := doRequest(t, http.MethodGet, "/api/v1/users?status=pending", nil, adminTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("listagem de pendentes deveria retornar 200, obtido %d: %s", resp.StatusCode, string(body))
	}
	pending := decode[dto.UsersResponse](t, body)
	if pending.Meta.Total != 2 || len(pending.Data) != 2 {
		t.Fatalf("esperado 2 usuários pendentes, obtido %+v", pending)
	}
	for _, u := range pending.Data {
		if u.Status != "pending" {
			t.Errorf("usuário fora do filtro pending: %+v", u)
		}
	}

	// Status inválido na listagem.
	resp, _ = doRequest(t, http.MethodGet, "/api/v1/users?status=invalido", nil, adminTok)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status inválido deveria retornar 400, obtido %d", resp.StatusCode)
	}

	// Aprova o primeiro e faz login.
	approveUser(t, adminTok, first.ID)
	status, loginResp := loginUser(t, "primeiro@exemplo.com", "secret123")
	if status != http.StatusOK || loginResp.Data.Token == "" {
		t.Fatalf("login do primeiro usuário aprovado deveria funcionar, obtido %d", status)
	}
	regularTok := loginResp.Data.Token

	// Usuário comum não pode aprovar/rejeitar (403).
	resp, body = doRequest(t, http.MethodPut, fmt.Sprintf("/api/v1/users/%d/approve", second.ID), nil, regularTok)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("não-admin deveria receber 403, obtido %d: %s", resp.StatusCode, string(body))
	}
	resp, body = doRequest(t, http.MethodPut, fmt.Sprintf("/api/v1/users/%d/reject", second.ID), nil, regularTok)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("não-admin deveria receber 403 ao rejeitar, obtido %d: %s", resp.StatusCode, string(body))
	}

	// Rejeita o segundo e verifica bloqueio no login.
	resp, body = doRequest(t, http.MethodPut, fmt.Sprintf("/api/v1/users/%d/reject", second.ID), nil, adminTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("rejeição deveria retornar 200, obtido %d: %s", resp.StatusCode, string(body))
	}
	rejected := decode[dto.UserResponse](t, body)
	if rejected.Data.Status != "rejected" {
		t.Fatalf("usuário deveria ficar rejected: %+v", rejected.Data)
	}
	status, errResp := loginError(t, "segundo@exemplo.com", "secret123")
	if status != http.StatusForbidden || errResp.Message != "cadastro rejeitado" {
		t.Fatalf("login rejected deveria retornar 403 cadastro rejeitado, obtido %d: %+v", status, errResp)
	}

	// Erros de validação/autenticação nos endpoints de aprovação.
	resp, _ = doRequest(t, http.MethodPut, "/api/v1/users/999999/approve", nil, adminTok)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("aprovar inexistente deveria retornar 404, obtido %d", resp.StatusCode)
	}
	resp, _ = doRequest(t, http.MethodPut, "/api/v1/users/abc/approve", nil, adminTok)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("id inválido deveria retornar 400, obtido %d", resp.StatusCode)
	}
	resp, _ = doRequest(t, http.MethodPut, fmt.Sprintf("/api/v1/users/%d/approve", first.ID), nil, "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("aprovar sem token deveria retornar 401, obtido %d", resp.StatusCode)
	}

	// Admin não pode ser rejeitado.
	var adminID uint
	testDB.Raw("SELECT id FROM users WHERE email = ?", testCfg.AdminEmail).Scan(&adminID)
	resp, body = doRequest(t, http.MethodPut, fmt.Sprintf("/api/v1/users/%d/reject", adminID), nil, adminTok)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("rejeitar admin deveria retornar 400, obtido %d: %s", resp.StatusCode, string(body))
	}
}

func TestProtectedRoutesRequireValidToken(t *testing.T) {
	resetUsers(t)

	tests := []struct {
		name   string
		method string
		path   string
		body   any
	}{
		{"GET /users/me sem token", http.MethodGet, "/api/v1/users/me", nil},
		{"PUT /users/me sem token", http.MethodPut, "/api/v1/users/me", map[string]string{"name": "Maria", "email": "maria@exemplo.com"}},
		{"PUT /users/me/password sem token", http.MethodPut, "/api/v1/users/me/password", map[string]string{"current_password": "a", "new_password": "bbbbbb"}},
		{"GET /users sem token", http.MethodGet, "/api/v1/users", nil},
		{"PUT /users/1/approve sem token", http.MethodPut, "/api/v1/users/1/approve", nil},
		{"PUT /users/1/reject sem token", http.MethodPut, "/api/v1/users/1/reject", nil},
		{"PUT /users/1/role sem token", http.MethodPut, "/api/v1/users/1/role", map[string]string{"role": "admin"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, body := doRequest(t, tt.method, tt.path, tt.body, "")
			if resp.StatusCode != http.StatusUnauthorized {
				t.Fatalf("esperado 401, obtido %d: %s", resp.StatusCode, string(body))
			}
		})
	}

	t.Run("token inválido", func(t *testing.T) {
		resp, _ := doRequest(t, http.MethodGet, "/api/v1/users/me", nil, "token-invalido")
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("esperado 401, obtido %d", resp.StatusCode)
		}
	})

	t.Run("formato de header inválido", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, testServer.URL+"/api/v1/users/me", nil)
		req.Header.Set("Authorization", "Basic abc")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("erro na requisição: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("esperado 401, obtido %d", resp.StatusCode)
		}
	})
}

func TestExpiredTokenRejected(t *testing.T) {
	resetUsers(t)
	// Garante que o admin exista antes de gerar o token expirado pelo servidor com expiração negativa.
	_ = adminToken(t)

	expiredCfg := *testCfg
	expiredCfg.JWTExpiresIn = -time.Hour
	expiredServer := httptest.NewServer(router.New(&expiredCfg, testDB))
	defer expiredServer.Close()

	payload, _ := json.Marshal(map[string]string{
		"email": testCfg.AdminEmail, "password": testCfg.AdminPassword,
	})
	resp, err := http.Post(expiredServer.URL+"/api/v1/auth/login", "application/json", bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("erro no login: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login deveria retornar 200, obtido %d: %s", resp.StatusCode, string(body))
	}
	token := decode[dto.AuthResponse](t, body).Data.Token

	req, _ := http.NewRequest(http.MethodGet, expiredServer.URL+"/api/v1/users/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("erro ao chamar /users/me: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("token expirado deveria retornar 401, obtido %d", resp.StatusCode)
	}
}

func TestUserProfileUpdateFlow(t *testing.T) {
	resetUsers(t)
	adminTok := adminToken(t)
	created, authData := registerAndActivate(t, adminTok, "Maria Silva", "maria@exemplo.com", "secret123")
	token := authData.Token

	// Cria outro usuário para testar conflito de e-mail.
	signupUser(t, "João", "joao@exemplo.com", "secret123")

	resp, body := doRequest(t, http.MethodGet, "/api/v1/users/me", nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /users/me deveria retornar 200, obtido %d: %s", resp.StatusCode, string(body))
	}
	me := decode[dto.UserResponse](t, body)
	if me.Data.ID != created.ID || me.Data.Email != "maria@exemplo.com" || me.Data.Status != "active" || me.Data.Role != "user" {
		t.Fatalf("dados do usuário inesperados: %+v", me.Data)
	}

	// Conflito de e-mail.
	resp, body = doRequest(t, http.MethodPut, "/api/v1/users/me", map[string]string{
		"name": "Maria", "email": "joao@exemplo.com",
	}, token)
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("e-mail em uso deveria retornar 409, obtido %d: %s", resp.StatusCode, string(body))
	}

	// Atualização válida.
	resp, body = doRequest(t, http.MethodPut, "/api/v1/users/me", map[string]string{
		"name": "Maria Souza", "email": "maria.souza@exemplo.com",
	}, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PUT /users/me deveria retornar 200, obtido %d: %s", resp.StatusCode, string(body))
	}
	updated := decode[dto.UserResponse](t, body)
	if updated.Data.Name != "Maria Souza" || updated.Data.Email != "maria.souza@exemplo.com" {
		t.Fatalf("usuário não foi atualizado: %+v", updated.Data)
	}

	// Login com e-mail antigo falha e com o novo funciona.
	if status, _ := loginUser(t, "maria@exemplo.com", "secret123"); status != http.StatusUnauthorized {
		t.Fatalf("login com e-mail antigo deveria retornar 401, obtido %d", status)
	}
	if status, _ := loginUser(t, "maria.souza@exemplo.com", "secret123"); status != http.StatusOK {
		t.Fatalf("login com novo e-mail deveria retornar 200, obtido %d", status)
	}

	// GET /users/me reflete alteração persistida.
	resp, body = doRequest(t, http.MethodGet, "/api/v1/users/me", nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /users/me deveria retornar 200, obtido %d", resp.StatusCode)
	}
	me = decode[dto.UserResponse](t, body)
	if me.Data.Name != "Maria Souza" || me.Data.Email != "maria.souza@exemplo.com" {
		t.Fatalf("GET /users/me não refletiu atualização: %+v", me.Data)
	}
}

func TestPasswordChangeFlow(t *testing.T) {
	resetUsers(t)
	adminTok := adminToken(t)
	_, authData := registerAndActivate(t, adminTok, "Maria Silva", "maria@exemplo.com", "secret123")
	token := authData.Token

	resp, body := doRequest(t, http.MethodPut, "/api/v1/users/me/password", map[string]string{
		"current_password": "errada", "new_password": "novasenha123",
	}, token)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("senha atual errada deveria retornar 401, obtido %d: %s", resp.StatusCode, string(body))
	}

	resp, body = doRequest(t, http.MethodPut, "/api/v1/users/me/password", map[string]string{
		"current_password": "secret123", "new_password": "novasenha123",
	}, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("troca de senha deveria retornar 200, obtido %d: %s", resp.StatusCode, string(body))
	}

	if status, _ := loginUser(t, "maria@exemplo.com", "secret123"); status != http.StatusUnauthorized {
		t.Fatalf("senha antiga deveria falhar no login, obtido %d", status)
	}
	if status, _ := loginUser(t, "maria@exemplo.com", "novasenha123"); status != http.StatusOK {
		t.Fatalf("nova senha deveria funcionar no login, obtido %d", status)
	}
}

func TestListUsersPagination(t *testing.T) {
	resetUsers(t)
	adminTok := adminToken(t)
	for i := 1; i <= 3; i++ {
		signupUser(t, fmt.Sprintf("User %d", i), fmt.Sprintf("user%d@exemplo.com", i), "secret123")
	}

	// Admin (id 1) + 3 usuários = 4 no total. Página 2 com limit 2 => user2 e user3.
	resp, body := doRequest(t, http.MethodGet, "/api/v1/users?page=2&limit=2", nil, adminTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /users deveria retornar 200, obtido %d: %s", resp.StatusCode, string(body))
	}
	list := decode[dto.UsersResponse](t, body)
	if list.Meta.Page != 2 || list.Meta.Limit != 2 || list.Meta.Total != 4 {
		t.Fatalf("metadados de paginação inesperados: %+v", list.Meta)
	}
	if len(list.Data) != 2 {
		t.Fatalf("segunda página deveria ter 2 usuários, obtido %d", len(list.Data))
	}
	if list.Data[0].Email != "user2@exemplo.com" || list.Data[1].Email != "user3@exemplo.com" {
		t.Errorf("usuários da segunda página inesperados: %+v", list.Data)
	}
}
func TestAdminRoleFlow(t *testing.T) {
	resetUsers(t)
	adminTok := adminToken(t)

	user := signupUser(t, "Promovido", "promovido@exemplo.com", "secret123")
	approveUser(t, adminTok, user.ID)

	status, loginResp := loginUser(t, "promovido@exemplo.com", "secret123")
	if status != http.StatusOK || loginResp.Data.Token == "" {
		t.Fatalf("login deveria funcionar, obtido %d", status)
	}
	resp, body := doRequest(t, http.MethodPut, fmt.Sprintf("/api/v1/users/%d/role", user.ID), map[string]string{"role": "admin"}, loginResp.Data.Token)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("nao-admin deveria receber 403, obtido %d: %s", resp.StatusCode, string(body))
	}

	resp, body = doRequest(t, http.MethodPut, fmt.Sprintf("/api/v1/users/%d/role", user.ID), map[string]string{"role": "admin"}, adminTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("promocao deveria retornar 200, obtido %d: %s", resp.StatusCode, string(body))
	}
	promoted := decode[dto.UserResponse](t, body)
	if promoted.Data.Role != "admin" {
		t.Fatalf("role deveria ser admin: %+v", promoted.Data)
	}

	resp, body = doRequest(t, http.MethodGet, "/api/v1/users?role=admin", nil, adminTok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("listagem por role deveria retornar 200, obtido %d: %s", resp.StatusCode, string(body))
	}
	list := decode[dto.UsersResponse](t, body)
	found := false
	for _, u := range list.Data {
		if u.Role != "admin" {
			t.Fatalf("usuario fora do filtro role=admin: %+v", u)
		}
		if u.ID == promoted.Data.ID {
			found = true
		}
	}
	if !found || list.Meta.Total < 2 {
		t.Fatalf("esperado usuario promovido na listagem de admins, total=%d found=%v", list.Meta.Total, found)
	}

	resp, _ = doRequest(t, http.MethodPut, fmt.Sprintf("/api/v1/users/%d/role", user.ID), map[string]string{"role": "owner"}, adminTok)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("role invalida deveria retornar 400, obtido %d", resp.StatusCode)
	}

	var adminID uint
	testDB.Raw("SELECT id FROM users WHERE email = ?", testCfg.AdminEmail).Scan(&adminID)
	resp, body = doRequest(t, http.MethodPut, fmt.Sprintf("/api/v1/users/%d/role", adminID), map[string]string{"role": "user"}, adminTok)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("auto-rebaixamento deveria retornar 400, obtido %d: %s", resp.StatusCode, string(body))
	}
}