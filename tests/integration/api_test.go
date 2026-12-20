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

	testCfg = cfg
	testDB = database.Connect(cfg)

	// Garante estado limpo mesmo se uma execução anterior falhou.
	for _, table := range []string{"erbs", "users"} {
		if err := testDB.Exec("DELETE FROM " + table).Error; err != nil {
			fmt.Fprintf(os.Stderr, "erro ao limpar tabela %s do banco de teste: %v\n", table, err)
			os.Exit(1)
		}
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

func signupUser(t *testing.T, name, email, password string) dto.AuthData {
	t.Helper()
	resp, body := doRequest(t, http.MethodPost, "/api/v1/auth/signup", map[string]string{
		"name":     name,
		"email":    email,
		"password": password,
	}, "")
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("signup deveria retornar 201, obtido %d: %s", resp.StatusCode, string(body))
	}
	data := decode[dto.AuthResponse](t, body)
	if data.Data.Token == "" || data.Data.User.ID == 0 {
		t.Fatalf("signup deveria retornar token e usuário: %+v", data)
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

func TestSignupPersistsUserAndHashesPassword(t *testing.T) {
	resetUsers(t)

	data := signupUser(t, " Maria Silva ", " MARIA@Exemplo.com ", "secret123")
	if data.User.Email != "maria@exemplo.com" {
		t.Errorf("e-mail deveria ser normalizado: %q", data.User.Email)
	}
	if data.User.Name != "Maria Silva" {
		t.Errorf("nome deveria ser trimado: %q", data.User.Name)
	}

	var storedName, storedEmail, storedPassword string
	row := testDB.Raw("SELECT name, email, password FROM users WHERE id = ?", data.User.ID).Row()
	if err := row.Scan(&storedName, &storedEmail, &storedPassword); err != nil {
		t.Fatalf("erro ao consultar usuário no banco: %v", err)
	}
	if storedEmail != "maria@exemplo.com" {
		t.Errorf("e-mail no banco inesperado: %q", storedEmail)
	}
	if storedPassword == "secret123" || storedPassword == "" {
		t.Fatalf("senha deveria estar com hash no banco, obtido %q", storedPassword)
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
	created := signupUser(t, "Maria Silva", "maria@exemplo.com", "secret123")

	status, resp := loginUser(t, "maria@exemplo.com", "secret123")
	if status != http.StatusOK {
		t.Fatalf("login deveria retornar 200, obtido %d", status)
	}
	if !resp.Success || resp.Data.Token == "" || resp.Data.User.ID != created.User.ID {
		t.Fatalf("resposta de login inesperada: %+v", resp)
	}

	status, _ = loginUser(t, "maria@exemplo.com", "errada")
	if status != http.StatusUnauthorized {
		t.Fatalf("senha errada deveria retornar 401, obtido %d", status)
	}

	status, _ = loginUser(t, "nao.existe@exemplo.com", "secret123")
	if status != http.StatusUnauthorized {
		t.Fatalf("e-mail inexistente deveria retornar 401, obtido %d", status)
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

	expiredCfg := *testCfg
	expiredCfg.JWTExpiresIn = -time.Hour
	expiredServer := httptest.NewServer(router.New(&expiredCfg, testDB))
	defer expiredServer.Close()

	payload, _ := json.Marshal(map[string]string{
		"name": "Maria", "email": "expirado@exemplo.com", "password": "secret123",
	})
	resp, err := http.Post(expiredServer.URL+"/api/v1/auth/signup", "application/json", bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("erro no signup: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("signup deveria retornar 201, obtido %d: %s", resp.StatusCode, string(body))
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
	created := signupUser(t, "Maria Silva", "maria@exemplo.com", "secret123")
	token := created.Token

	// Cria outro usuário para testar conflito de e-mail.
	signupUser(t, "João", "joao@exemplo.com", "secret123")

	resp, body := doRequest(t, http.MethodGet, "/api/v1/users/me", nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /users/me deveria retornar 200, obtido %d: %s", resp.StatusCode, string(body))
	}
	me := decode[dto.UserResponse](t, body)
	if me.Data.ID != created.User.ID || me.Data.Email != "maria@exemplo.com" {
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
	data := signupUser(t, "Maria Silva", "maria@exemplo.com", "secret123")
	token := data.Token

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
	for i := 1; i <= 3; i++ {
		signupUser(t, fmt.Sprintf("User %d", i), fmt.Sprintf("user%d@exemplo.com", i), "secret123")
	}
	_, loginResp := loginUser(t, "user1@exemplo.com", "secret123")
	token := loginResp.Data.Token

	resp, body := doRequest(t, http.MethodGet, "/api/v1/users?page=2&limit=2", nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /users deveria retornar 200, obtido %d: %s", resp.StatusCode, string(body))
	}
	list := decode[dto.UsersResponse](t, body)
	if list.Meta.Page != 2 || list.Meta.Limit != 2 || list.Meta.Total != 3 {
		t.Fatalf("metadados de paginação inesperados: %+v", list.Meta)
	}
	if len(list.Data) != 1 {
		t.Fatalf("segunda página deveria ter 1 usuário, obtido %d", len(list.Data))
	}
	if list.Data[0].Email != "user3@exemplo.com" {
		t.Errorf("usuário da segunda página inesperado: %+v", list.Data[0])
	}
}
