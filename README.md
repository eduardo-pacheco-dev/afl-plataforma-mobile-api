# AFL Plataforma Mobile API

API em Go para cadastro, autenticação e gerenciamento de usuários.

## Stack

- [Gin](https://github.com/gin-gonic/gin) — HTTP framework
- [GORM](https://gorm.io/) + MySQL — ORM e banco de dados
- [golang-jwt/jwt](https://github.com/golang-jwt/jwt) — autenticação JWT
- [bcrypt](https://pkg.go.dev/golang.org/x/crypto/bcrypt) — hash de senhas
- [Swaggo](https://github.com/swaggo/swag) — documentação Swagger
- [Air](https://github.com/air-verse/air) — hot reload em desenvolvimento

## Pré-requisitos

- Go 1.22+
- MySQL rodando em `localhost:3306` (usuário `root`, senha `admin` por padrão)
- [Air](https://github.com/air-verse/air) para hot reload (opcional)
- [swag CLI](https://github.com/swaggo/swag) para regenerar a documentação (opcional)

O banco `afl_plataforma` é criado automaticamente na inicialização, assim como a tabela `users`.

## Configuração

As variáveis ficam no arquivo `.env` (veja `.env.example`):

| Variável | Padrão | Descrição |
|---|---|---|
| `APP_PORT` | `8080` | Porta da API |
| `APP_ENV` | `development` | Ambiente (`production` desliga o modo debug do Gin) |
| `DB_HOST` | `localhost` | Host do MySQL |
| `DB_PORT` | `3306` | Porta do MySQL |
| `DB_USER` | `root` | Usuário do MySQL |
| `DB_PASSWORD` | `admin` | Senha do MySQL |
| `DB_NAME` | `afl_plataforma` | Nome do banco |
| `JWT_SECRET` | — | Chave secreta para assinar os tokens JWT |
| `JWT_EXPIRES_IN` | `24h` | Validade do token (formato Go duration) |
| `ADMIN_NAME` | `Administrador` | Nome do administrador inicial |
| `ADMIN_EMAIL` | — | E-mail do administrador inicial (criado/promovido na inicialização; vazio desativa o seed) |
| `ADMIN_PASSWORD` | — | Senha do administrador inicial (usada apenas na criação) |

## Executando

Com Air (hot reload):

```bash
air
```

Ou diretamente:

```bash
go run ./cmd/api
```

- API: http://localhost:8080
- Health check: http://localhost:8080/health
- Swagger UI: http://localhost:8080/swagger/index.html

## Endpoints

| Método | Rota | Autenticação | Descrição |
|---|---|---|---|
| POST | `/api/v1/auth/signup` | Não | Cadastro de usuário (cria com status `pending`, aguardando aprovação; não retorna token) |
| POST | `/api/v1/auth/login` | Não | Login (retorna token JWT; 403 se `pending` ou `rejected`) |
| GET | `/api/v1/users/me` | Bearer | Dados do usuário autenticado |
| PUT | `/api/v1/users/me` | Bearer | Atualiza nome e e-mail do usuário autenticado |
| PUT | `/api/v1/users/me/password` | Bearer | Altera a senha do usuário autenticado |
| GET | `/api/v1/users` | Bearer | Lista usuários (`page`, `limit`, `status`) |
| PUT | `/api/v1/users/{id}/approve` | Bearer + admin | Aprova usuário (`status = active`), liberando o login |
| PUT | `/api/v1/users/{id}/reject` | Bearer + admin | Rejeita usuário (`status = rejected`), bloqueando o login |
| PUT | `/api/v1/users/{id}/role` | Bearer + admin | Define o papel do usuário (`user` ou `admin`) |
| POST | `/api/v1/erbs` | Bearer | Cadastra uma ERB (código gerado automaticamente) |
| GET | `/api/v1/erbs` | Bearer | Lista ERBs (`page`, `limit`, `q`, `status`, `uf`, `technology`) |
| GET | `/api/v1/erbs/{id}` | Bearer | Busca ERB por ID |
| PUT | `/api/v1/erbs/{id}` | Bearer | Atualiza ERB |
| DELETE | `/api/v1/erbs/{id}` | Bearer | Remove ERB |
| POST | `/api/v1/profiles/me` | Bearer | Cria o perfil do usuário autenticado (409 se já existir) |
| GET | `/api/v1/profiles/me` | Bearer | Retorna o perfil do usuário autenticado (404 se não existir) |
| PUT | `/api/v1/profiles/me` | Bearer | Atualiza o perfil do usuário autenticado |
| DELETE | `/api/v1/profiles/me` | Bearer | Remove o perfil do usuário autenticado |

### Perfil do usuário

Cada usuário possui no máximo um perfil (relação 1:1, `user_id` único), com dados complementares ao cadastro:

| Campo | Obrigatório | Descrição |
|---|---|---|
| `phone` | sim | Telefone (até 30 caracteres) |
| `document` | não | Documento, ex.: CPF (até 30 caracteres) |
| `birth_date` | não | Data de nascimento no formato `YYYY-MM-DD` |
| `avatar_url` | não | URL do avatar (até 500 caracteres) |
| `bio` | não | Biografia (até 500 caracteres) |
| `street`, `number`, `complement`, `neighborhood` | não | Endereço |
| `city` | não | Cidade (até 120 caracteres) |
| `state` | não | UF com 2 letras (normalizada em maiúsculas) |
| `zip_code` | não | CEP (até 10 caracteres) |

Os campos são normalizados com trim; `state` em maiúsculas. Remover o perfil não remove o usuário.

Exemplo:

```bash
curl -X POST http://localhost:8080/api/v1/profiles/me \
  -H "Authorization: Bearer <TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"phone":"(11) 99999-9999","document":"123.456.789-00","birth_date":"1990-05-15","city":"São Paulo","state":"SP","zip_code":"01310-100"}'
```

### Fluxo de aprovação de usuários

- Todo usuário cadastrado via signup nasce com `status: "pending"` e `role: "user"`.
- Enquanto `pending`, o login retorna `403` com `"usuário aguardando aprovação"`; se `rejected`, retorna `403` com `"cadastro rejeitado"`.
- Um administrador aprova (`PUT /api/v1/users/{id}/approve`) ou rejeita (`PUT /api/v1/users/{id}/reject`) o usuário.
- O administrador inicial é definido em `ADMIN_EMAIL`/`ADMIN_PASSWORD` no `.env` e criado/promovido automaticamente na inicialização (com `status: "active"` e `role: "admin"`).
- `GET /api/v1/users?status=pending` lista os usuários aguardando aprovação.
- No `.env` de exemplo: `admin@afl.com.br` / `admin123`.

### ERBs (Estações Rádio Base)

Contrato alinhado ao app mobile (`ErbStation`):

| Campo | Obrigatório | Descrição |
|---|---|---|
| `code` | gerado | Código gerado pela API no formato `ERB-UF-0000`, sequencial por UF (ex.: `ERB-SP-0101` → próximo `ERB-SP-0102`). Imutável após a criação; enviado no body é ignorado |
| `site_id` | sim | Site ID — identificador do site (até 50 caracteres, trim) |
| `end_id` | sim | End ID — identificador da estação (até 50 caracteres, normalizado em maiúsculas) |
| `operator_name` | sim | Operadora (até 80 caracteres) |
| `technologies` | sim | Lista não vazia com `2G`, `3G`, `4G` e/ou `5G` (normalizada em maiúsculas, sem duplicatas, ordenada) |
| `status` | não | `active` (padrão), `maintenance`, `inactive` ou `planned`. Também aceita os aliases do app: `ATIVA`, `MANUTENCAO`/`MANUTENÇÃO`, `INATIVA`, `PLANEJADA` (sempre retorna o valor canônico em inglês) |
| `municipality` | sim | Município (até 120 caracteres) |
| `uf` | sim | UF brasileira válida (2 letras, normalizada em maiúsculas, ex.: `SP`) |
| `latitude` | não | Entre -90 e 90 (opcional; `null` quando não informada, aceita `0`) |
| `longitude` | não | Entre -180 e 180 (opcional; `null` quando não informada, aceita `0`) |
| `address` | não | Endereço (até 255 caracteres) |
| `notes` | não | Observações (até 1000 caracteres) |

Exemplo:

```bash
curl -X POST http://localhost:8080/api/v1/erbs \
  -H "Authorization: Bearer <TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"site_id":"SP-VMAR-001","end_id":"END-SP-01001","operator_name":"Vivo","technologies":["4G","5G"],"status":"active","municipality":"São Paulo","uf":"SP","latitude":-23.5893,"longitude":-46.6341,"address":"Rua Domingos de Morais, 1200","notes":""}'
```

Listagem e filtros:

```bash
# Busca por código, Site ID, End ID, operadora, município ou UF
curl "http://localhost:8080/api/v1/erbs?q=SP-VMAR&page=1&limit=20" -H "Authorization: Bearer <TOKEN>"

# Filtros: status (aceita aliases), uf, technology
curl "http://localhost:8080/api/v1/erbs?status=MANUTENCAO&uf=SP&technology=4G" -H "Authorization: Bearer <TOKEN>"
```

No `PUT`, `code` nunca é alterado; `status` omitido mantém o valor atual e `latitude`/`longitude` omitidas mantêm os valores atuais.

### Exemplo rápido

```bash
# Cadastro
curl -X POST http://localhost:8080/api/v1/auth/signup \
  -H "Content-Type: application/json" \
  -d '{"name":"Maria Silva","email":"maria@exemplo.com","password":"secret123"}'

# Login
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"maria@exemplo.com","password":"secret123"}'

# Usuário autenticado
curl http://localhost:8080/api/v1/users/me \
  -H "Authorization: Bearer <TOKEN>"
```

> No Swagger UI, clique em **Authorize** e informe `Bearer <TOKEN>` (ou apenas `<TOKEN>`). No Postman/Insomnia, use o header `Authorization: Bearer <TOKEN>`.

Todas as respostas seguem o formato:

```json
{
  "success": true,
  "message": "Mensagem descritiva",
  "data": {}
}
```

## Testes

### Unitários

```bash
go test ./... -cover
```

Não precisam de banco de dados. Os testes unitários cobrem:

- `internal/utils` — geração/validação de JWT (expirado, segredo errado, algoritmo não HMAC) e hash/verificação de senha com bcrypt
- `internal/middleware` — autenticação via header `Authorization` (`Bearer`, token puro, formato inválido, token inválido) e restrição de administrador (`RequireAdmin`)
- `internal/handler` — signup (status `pending`, senha mínima 8), login (bloqueio por status), perfil (`GET`/`PUT /users/me`), troca de senha, aprovação/rejeição, listagem paginada com filtro de status, CRUD de ERBs (código sequencial por UF, tecnologias múltiplas, status com aliases, coordenadas opcionais, filtros `q`/`status`/`uf`/`technology`) e CRUD de profile (`/profiles/me`), incluindo casos de sucesso, validação e erros de repositório (com repositórios fake em memória)

### Integração

```bash
go test -tags=integration ./tests/integration -v
```

Sobem a API completa (`router.New` + MySQL real via GORM) em um `httptest.Server` e usam um banco isolado `afl_plataforma_test` (pode ser alterado via `TEST_DB_NAME`), criado no início e removido ao final da execução. Cobrem:

- `/health` e Swagger (`/swagger/index.html` e `/swagger/doc.json`)
- signup persistindo usuário no banco com senha em hash e bloqueando e-mail duplicado
- validações de signup
- login (sucesso após aprovação, bloqueio `403` para `pending` e `rejected`, senha errada, e-mail inexistente)
- fluxo de administrador: listagem de pendentes, aprovação, rejeição, bloqueio de não-admin (`403`) e proteção do admin
- rotas protegidas sem token, com token inválido e com header malformado
- token expirado rejeitado
- perfil: consulta, conflito de e-mail, atualização e login com o novo e-mail
- troca de senha com validação da senha antiga e login com a nova senha
- listagem paginada
- CRUD completo de ERBs: autenticação obrigatória, código `ERB-UF-0000` sequencial por UF, persistência de `technologies` em JSON, normalizações, coordenadas opcionais (NULL/0,0), busca textual e filtros por status/UF/tecnologia, atualização preservando `code`, remoção e 404 após remoção
- CRUD de profile (`/profiles/me`): autenticação obrigatória, criação/consulta/atualização/remoção, perfil duplicado (409), validações, isolamento entre usuários e persistência de `user_id` único

> Os testes de integração não rodam com `go test ./...` por causa da build tag `integration`; exigem o MySQL local configurado no `.env`.

## Swagger

A documentação fica em `docs/` e é gerada com:

```bash
swag init -g cmd/api/main.go -o docs --parseInternal
```

## Estrutura do projeto

```
.
├── cmd/api/main.go              # Ponto de entrada
├── docs/                        # Documentação Swagger gerada
├── internal/
│   ├── config/                  # Carregamento de configuração (.env)
│   ├── database/                # Conexão e migrations (GORM/MySQL)
│   ├── dto/                     # Structs de request/response
│   ├── handler/                 # Handlers HTTP (auth, users, erbs)
│   ├── middleware/              # Middleware de autenticação JWT
│   ├── models/                  # Modelos do banco
│   ├── repository/              # Acesso a dados
│   ├── router/                  # Registro de rotas
│   └── utils/                   # JWT e bcrypt
├── .air.toml                    # Configuração do Air
├── .env.example
└── go.mod
```
