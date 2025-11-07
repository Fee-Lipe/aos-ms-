# Arquitetura do Sistema - AOS Microservices

Este documento apresenta a arquitetura completa do sistema de microserviços AOS, incluindo diagramas de componentes, sequência e fluxo de dados.

## 📋 Índice

1. [Visão Geral](#visão-geral)
2. [Diagrama de Arquitetura](#diagrama-de-arquitetura)
3. [Diagrama de Sequência](#diagrama-de-sequência)
4. [Componentes do Sistema](#componentes-do-sistema)
5. [Fluxo de Dados](#fluxo-de-dados)
6. [Tecnologias](#tecnologias)

---

## 🏗️ Visão Geral

O sistema é composto por 3 microserviços principais que trabalham em conjunto para fornecer autenticação, processamento de dados e geração de relatórios.

### Princípios Arquiteturais

- **Separação de Responsabilidades:** Cada serviço tem uma responsabilidade única e bem definida
- **Comunicação HTTP/REST:** Serviços se comunicam via APIs REST
- **Autenticação Baseada em Token:** Tokens UUID para autenticação stateless
- **Containerização:** Todos os serviços rodam em containers Docker
- **Persistência Centralizada:** PostgreSQL como fonte única de verdade para dados de usuários

---

## 📐 Diagrama de Arquitetura (Visão Simples)

```
┌─────────────────────────────────────────────────────────────────┐
│                         👤 USUÁRIO                              │
│                    (Navegador / curl / API)                     │
└────────────┬────────────────┬──────────────┬────────────────────┘
             │                │              │
             │ ❶ Criar user   │ ❷ Login      │ ❹ Relatórios
             │                │              │
             ↓                ↓              ↓
┌────────────────────┐  ┌──────────────┐  ┌──────────────────────┐
│                    │  │              │  │                      │
│   myapp            │←─┤ processing-  │←─┤  report-service      │
│   Porta 8080       │  │ service      │  │  Porta 8082          │
│                    │  │ Porta 8081   │  │                      │
│ • Criar usuário    │  │              │  │ • Orquestra tudo     │
│ • Login/Token      │  │ • Autentica  │  │ • Gera JSON/CSV/HTML │
│ • CRUD usuários    │  │ • Processa   │  │ • Estatísticas       │
│                    │  │ • Calcula    │  │                      │
└─────────┬──────────┘  └──────────────┘  └──────────────────────┘
          │
          │ SQL (Read/Write)
          ↓
┌─────────────────────┐
│                     │
│   PostgreSQL        │
│   Porta 5432        │
│                     │
│ • Tabela: users     │
│ • Dados persistidos │
│                     │
└─────────────────────┘
```

### Como funciona (passo a passo):

**❶ Criar Usuário**
```
Você → myapp (8080) → PostgreSQL
```
- Você envia nome, email, senha
- myapp salva no banco (senha com hash bcrypt)
- Retorna ID do usuário

**❷ Fazer Login**
```
Você → processing-service (8081) → myapp (8080) → PostgreSQL
```
- Você envia email e senha
- processing-service pede pro myapp validar
- myapp verifica no banco e gera token UUID
- Você recebe o token para usar nas próximas chamadas

**❸ Processar Dados (opcional)**
```
Você → processing-service (8081) → myapp (8080) → PostgreSQL
```
- Você envia token + ID do usuário
- processing-service busca dados do usuário
- Calcula score, status, plano recomendado

**❹ Gerar Relatórios**
```
Você → report-service (8082) → processing-service (8081) → myapp (8080)
                              → myapp (8080)
```
- Você pede relatório (JSON, CSV ou HTML)
- report-service busca dados de todos os serviços
- Junta tudo e formata do jeito que você pediu
- Retorna o relatório pronto

### Portas e Serviços

| Serviço | Porta | Responsabilidade |
|---------|-------|------------------|
| myapp | 8080 | Autenticação, CRUD de usuários, gestão de tokens |
| processing-service | 8081 | Processamento de dados, cálculo de scores, relatórios básicos |
| report-service | 8082 | Orquestração, relatórios multi-formato (JSON/CSV/HTML) |
| PostgreSQL | 5432 | Persistência de dados |

---

## 🔄 Fluxo de Sequência (Ordem das Chamadas)

### EXEMPLO 1: Criar um usuário e fazer login

```
PASSO 1 - CRIAR USUÁRIO
═══════════════════════════════════════════════════════════════

Você                  myapp               PostgreSQL
 │                      │                      │
 │──POST /users────────>│                      │
 │  {name, email, pwd}  │                      │
 │                      │                      │
 │                      │──Criptografa senha   │
 │                      │                      │
 │                      │──INSERT INTO users──>│
 │                      │                      │
 │                      │<─────ID: 1───────────│
 │                      │                      │
 │<─{ID:1, name, email}─│                      │
 │                      │                      │
✓ Usuário criado!


PASSO 2 - FAZER LOGIN
═══════════════════════════════════════════════════════════════

Você           processing-service      myapp           PostgreSQL
 │                    │                  │                  │
 │──POST /auth───────>│                  │                  │
 │  {email, pwd}      │                  │                  │
 │                    │                  │                  │
 │                    │──POST /login────>│                  │
 │                    │  {email, pwd}    │                  │
 │                    │                  │                  │
 │                    │                  │──SELECT user────>│
 │                    │                  │  WHERE email=?   │
 │                    │                  │                  │
 │                    │                  │<─────dados───────│
 │                    │                  │                  │
 │                    │                  │──Verifica senha  │
 │                    │                  │  (bcrypt)        │
 │                    │                  │                  │
 │                    │                  │──Gera token UUID │
 │                    │                  │                  │
 │                    │                  │──UPDATE token───>│
 │                    │                  │                  │
 │                    │<─{user, token}───│                  │
 │                    │                  │                  │
 │<─{user, token}─────│                  │                  │
 │                    │                  │                  │
✓ Login OK! Guarde o token: "550e8400-e29b-41d4-a716-446655440000"
```

### EXEMPLO 2: Gerar relatório completo

```
VOCÊ PEDE RELATÓRIO
═══════════════════════════════════════════════════════════════

Você                 report-service      processing-service    myapp
 │                         │                      │              │
 │──GET /report/full──────>│                      │              │
 │  ?format=json           │                      │              │
 │  [Bearer token]         │                      │              │
 │                         │                      │              │
 │                         │──Valida token        │              │
 │                         │                      │              │
 │                         │──GET /users─────────────────────────>│
 │                         │                      │              │
 │                         │──GET /report/users──>│              │
 │                         │  [Bearer token]      │              │
 │                         │                      │              │
 │                         │                      │──GET /users─>│
 │                         │                      │              │
 │                         │                      │<─[users]─────│
 │                         │                      │              │
 │                         │                      │──Calcula     │
 │                         │                      │  score,      │
 │                         │                      │  status,     │
 │                         │                      │  plano       │
 │                         │                      │              │
 │                         │<─[users processados]─│              │
 │                         │                      │              │
 │                         │──Junta tudo          │              │
 │                         │──Formata JSON/CSV    │              │
 │                         │                      │              │
 │<────RELATÓRIO PRONTO────│                      │              │
 │  {report: [...]}        │                      │              │
 │                         │                      │              │
✓ Relatório gerado!
```

### Fluxo de Autenticação - O que acontece quando você erra a senha?

```
CENÁRIO: SENHA INCORRETA
═══════════════════════════════════════════════════════════════

Você           processing-service      myapp           PostgreSQL
 │                    │                  │                  │
 │──POST /auth───────>│                  │                  │
 │  {email, "errada"} │                  │                  │
 │                    │                  │                  │
 │                    │──POST /login────>│                  │
 │                    │                  │                  │
 │                    │                  │──SELECT user────>│
 │                    │                  │                  │
 │                    │                  │<─────dados───────│
 │                    │                  │                  │
 │                    │                  │──Verifica senha  │
 │                    │                  │  ✗ NÃO BATE!     │
 │                    │                  │                  │
 │                    │<─401 Unauthorized│                  │
 │                    │                  │                  │
 │<─401 Unauthorized──│                  │                  │
 │  "auth failed"     │                  │                  │
 │                    │                  │                  │
✗ Senha incorreta!


CENÁRIO: USUÁRIO NÃO EXISTE
═══════════════════════════════════════════════════════════════

Você           processing-service      myapp           PostgreSQL
 │                    │                  │                  │
 │──POST /auth───────>│                  │                  │
 │  {email inexiste}  │                  │                  │
 │                    │                  │                  │
 │                    │──POST /login────>│                  │
 │                    │                  │                  │
 │                    │                  │──SELECT user────>│
 │                    │                  │                  │
 │                    │                  │<──(vazio)────────│
 │                    │                  │  ✗ NOT FOUND     │
 │                    │                  │                  │
 │                    │<─404 Not Found───│                  │
 │                    │                  │                  │
 │<─401 Unauthorized──│                  │                  │
 │                    │                  │                  │
✗ Usuário não existe!
```

---

## 🧩 Componentes do Sistema (Estrutura Interna)

### 1. myapp (Porta 8080) - Serviço de Autenticação

```
┌─────────────────────────────────────────┐
│          myapp (Porta 8080)             │
├─────────────────────────────────────────┤
│                                         │
│  📝 server.go (API)                     │
│    ├─ POST /users                       │
│    ├─ GET  /users                       │
│    ├─ GET  /users/:id                   │
│    └─ POST /login                       │
│         ↓                               │
│  📦 user_repository.go                  │
│    ├─ CreateUser()                      │
│    ├─ GetAllUsers()                     │
│    ├─ GetUserByID()                     │
│    └─ GetUserByEmail()                  │
│         ↓                               │
│  🔧 db.go (Conexão PostgreSQL)          │
│         ↓                               │
│  📊 user.go (Modelo)                    │
│    • ID      int64                      │
│    • Name    string                     │
│    • Email   string                     │
│    • Password string (hash bcrypt)      │
│    • Token   string (UUID)              │
│                                         │
└─────────────────────────────────────────┘
         ↓
┌─────────────────────┐
│   PostgreSQL        │
│   Porta 5432        │
│   Tabela: users     │
└─────────────────────┘
```

**O que faz:**
- ✅ Criar novos usuários (salva no banco)
- ✅ Fazer login (valida senha e gera token)
- ✅ Listar todos os usuários
- ✅ Buscar usuário por ID ou email
- ✅ Gerenciar tokens de autenticação

---

### 2. processing-service (Porta 8081) - Processamento

```
┌──────────────────────────────────────────────┐
│     processing-service (Porta 8081)          │
├──────────────────────────────────────────────┤
│                                              │
│  📝 server.go (API)                          │
│    ├─ POST /authenticate                     │
│    ├─ GET  /api/process/user/:id             │
│    ├─ POST /api/process/batch                │
│    └─ GET  /api/report/users                 │
│         ↓                                    │
│  🔐 auth_service.go                          │
│    • Chama myapp para validar login          │
│    • Retorna token pro usuário               │
│         ↓                                    │
│  ⚙️ processing_service.go                    │
│    • CalculateScore() → 0-100                │
│    • DetermineStatus() → active/inactive     │
│    • RecommendPlan() → Premium/Standard/Basic│
│         ↓                                    │
│  📊 user.go (Modelo)                         │
│    • Mesma estrutura do myapp                │
│    • Campos extras: Score, Status, Plan      │
│                                              │
└──────────────────────────────────────────────┘
         ↓ (chama via HTTP)
┌─────────────────────┐
│   myapp (8080)      │
│   GET /users        │
│   POST /login       │
└─────────────────────┘
```

**O que faz:**
- ✅ Autenticar usuário (delega pro myapp)
- ✅ Calcular score de atividade do usuário
- ✅ Determinar se usuário está ativo ou inativo
- ✅ Recomendar plano (Premium/Standard/Basic)
- ✅ Gerar relatórios básicos

**Lógica de Cálculo:**
```
Score = (len(nome) × 5) + (len(email) × 3) + (tem_token? 20 : 0)
Máximo: 100 pontos

Status:
  score >= 50  → "active"
  score < 50   → "inactive"

Plano:
  score >= 80  → "Premium"
  score >= 50  → "Standard"
  score < 50   → "Basic"
```

---

### 3. report-service (Porta 8082) - Relatórios

```
┌──────────────────────────────────────────────────┐
│       report-service (Porta 8082)                │
├──────────────────────────────────────────────────┤
│                                                  │
│  📝 server.go (API)                              │
│    ├─ GET /api/report/full?format=json/csv/html │
│    ├─ GET /api/report/statistics                │
│    └─ GET /health                                │
│         ↓                                        │
│  🎨 report_service.go (Orquestrador)             │
│    • Busca dados do processing-service           │
│    • Busca dados do myapp                        │
│    • Junta e organiza tudo                       │
│    • Envia pro formatter certo                   │
│         ↓                                        │
│  ┌────────────────────────────────┐              │
│  │  FORMATTERS (Conversores)      │              │
│  ├────────────────────────────────┤              │
│  │  📄 json_formatter.go          │              │
│  │    → Converte pra JSON         │              │
│  │                                │              │
│  │  📊 csv_formatter.go           │              │
│  │    → Converte pra CSV          │              │
│  │    → Adiciona cabeçalho        │              │
│  │    → Separa por vírgula        │              │
│  │                                │              │
│  │  🌐 html_formatter.go          │              │
│  │    → Converte pra HTML         │              │
│  │    → Cria tabela estilizada    │              │
│  │    → Adiciona CSS/Bootstrap    │              │
│  └────────────────────────────────┘              │
│                                                  │
└──────────────────────────────────────────────────┘
         ↓ (chama via HTTP)
┌─────────────────────┐  ┌──────────────────────┐
│ processing-service  │  │   myapp (8080)       │
│ (8081)              │  │   GET /users         │
│ GET /api/report/    │  └──────────────────────┘
└─────────────────────┘
```

**O que faz:**
- ✅ Orquestrar chamadas aos outros serviços
- ✅ Juntar dados de várias fontes
- ✅ Gerar relatórios em 3 formatos:
  - **JSON** → Para APIs e sistemas
  - **CSV** → Para Excel/planilhas
  - **HTML** → Para ver no navegador
- ✅ Calcular estatísticas totais
- ✅ Agrupar por plano e status

**Exemplo de Saída:**

JSON:
```json
{
  "report": [
    {"ID":1,"name":"João","score":75,"status":"active","plan":"Standard"}
  ]
}
```

CSV:
```
ID,Name,Email,Score,Status,Plan
1,João,joao@example.com,75,active,Standard
```

HTML:
```html
<table>
  <tr><th>ID</th><th>Nome</th><th>Score</th><th>Status</th><th>Plano</th></tr>
  <tr><td>1</td><td>João</td><td>75</td><td>active</td><td>Standard</td></tr>
</table>
```

---

## 🔀 Fluxo de Dados Simplificado

### 1️⃣ Fluxo de Criação de Usuário

```
┌──────────┐
│  INÍCIO  │
└────┬─────┘
     │
     ↓
┌─────────────────────┐
│ Você envia:         │
│ • nome              │
│ • email             │
│ • senha             │
└────┬────────────────┘
     │
     ↓
┌─────────────────────┐       ┌─────────┐
│  myapp valida:      │       │  ERRO?  │
│  • email válido?    │──────>│ 400 Bad │
│  • campos vazios?   │       │ Request │
└────┬────────────────┘       └─────────┘
     │ ✓ OK
     ↓
┌─────────────────────┐
│ Criptografa senha   │
│ (bcrypt)            │
└────┬────────────────┘
     │
     ↓
┌─────────────────────┐       ┌─────────┐
│ Salva no PostgreSQL │       │  ERRO?  │
│ INSERT INTO users   │──────>│ 500     │
└────┬────────────────┘       └─────────┘
     │ ✓ OK
     ↓
┌─────────────────────┐
│ Retorna:            │
│ • ID: 1             │
│ • nome              │
│ • email             │
└────┬────────────────┘
     │
     ↓
┌──────────┐
│   FIM    │
│ 201 OK   │
└──────────┘
```

---

### 2️⃣ Fluxo de Login/Autenticação

```
┌──────────┐
│  INÍCIO  │
└────┬─────┘
     │
     ↓
┌─────────────────────────┐
│ Você envia para         │
│ processing-service:     │
│ • email                 │
│ • senha                 │
└────┬────────────────────┘
     │
     ↓
┌─────────────────────────┐
│ processing-service      │
│ chama myapp:            │
│ POST /login             │
└────┬────────────────────┘
     │
     ↓
┌─────────────────────────┐       ┌──────────────┐
│ myapp busca no banco:   │       │ NÃO EXISTE?  │
│ SELECT * FROM users     │──────>│ 404 Not Found│
│ WHERE email = ?         │       └──────────────┘
└────┬────────────────────┘
     │ ✓ Encontrou
     ↓
┌─────────────────────────┐       ┌──────────────┐
│ Verifica senha:         │       │ SENHA ERRADA?│
│ bcrypt.Compare(...)     │──────>│ 401 Unauth   │
└────┬────────────────────┘       └──────────────┘
     │ ✓ Senha OK
     ↓
┌─────────────────────────┐
│ Gera token UUID:        │
│ "550e8400-..."          │
└────┬────────────────────┘
     │
     ↓
┌─────────────────────────┐
│ Salva token no banco:   │
│ UPDATE users            │
│ SET token = ?           │
└────┬────────────────────┘
     │
     ↓
┌─────────────────────────┐
│ Retorna:                │
│ • user (com token)      │
│ • token                 │
└────┬────────────────────┘
     │
     ↓
┌──────────┐
│   FIM    │
│ 200 OK   │
└──────────┘
```

---

### 3️⃣ Fluxo de Relatório (JSON/CSV/HTML)

```
┌──────────┐
│  INÍCIO  │
└────┬─────┘
     │
     ↓
┌─────────────────────────────┐
│ Você envia para             │
│ report-service:             │
│ GET /api/report/full        │
│ ?format=csv                 │
│ Authorization: Bearer token │
└────┬────────────────────────┘
     │
     ↓
┌─────────────────────────────┐       ┌──────────────┐
│ Valida token                │       │ TOKEN INVÁLIDO│
│                             │──────>│ 401 Unauth   │
└────┬────────────────────────┘       └──────────────┘
     │ ✓ Token OK
     ↓
┌─────────────────────────────┐
│ Busca dados em paralelo:    │
│                             │
│ [1] GET myapp/users         │
│     ↓ recebe lista          │
│                             │
│ [2] GET processing/report   │
│     ↓ recebe dados          │
│       processados           │
└────┬────────────────────────┘
     │
     ↓
┌─────────────────────────────┐
│ Junta os dados:             │
│ • Remove duplicados         │
│ • Organiza por ID           │
└────┬────────────────────────┘
     │
     ↓
┌─────────────────────────────┐
│ Qual formato?               │
└────┬────────────────────────┘
     │
     ├─────> JSON ────> ┌──────────────────┐
     │                  │ json.Marshal()   │
     │                  │ {"report":[...]} │
     │                  └────┬─────────────┘
     │                       │
     ├─────> CSV ─────> ┌──────────────────┐
     │                  │ Cabeçalho        │
     │                  │ ID,Name,Email... │
     │                  │ 1,João,joao@...  │
     │                  └────┬─────────────┘
     │                       │
     └─────> HTML ────> ┌──────────────────┐
                        │ Template HTML    │
                        │ <table>...</table│
                        └────┬─────────────┘
                             │
     ┌───────────────────────┘
     │
     ↓
┌──────────┐
│   FIM    │
│ 200 OK   │
│ Retorna  │
│ relatório│
└──────────┘
```

---

### 4️⃣ Resumo Visual do Sistema Completo

```
    ┌─────────────────────────────────────────────┐
    │         O QUE CADA SERVIÇO FAZ              │
    └─────────────────────────────────────────────┘

┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐
│   myapp         │  │ processing-     │  │  report-        │
│   (8080)        │  │ service (8081)  │  │  service (8082) │
├─────────────────┤  ├─────────────────┤  ├─────────────────┤
│                 │  │                 │  │                 │
│ 📝 Criar user   │  │ 🔐 Faz login    │  │ 🎨 Orquestra    │
│                 │  │    (usa myapp)  │  │    tudo         │
│ 🔐 Login        │  │                 │  │                 │
│                 │  │ ⚙️ Processa     │  │ 📊 Gera:        │
│ 👥 CRUD users   │  │    dados        │  │   • JSON        │
│                 │  │                 │  │   • CSV         │
│ 🎟️ Gera token   │  │ 🧮 Calcula:     │  │   • HTML        │
│                 │  │   • Score       │  │                 │
│ 💾 Banco dados  │  │   • Status      │  │ 📈 Estatísticas │
│                 │  │   • Plano       │  │                 │
└─────────────────┘  └─────────────────┘  └─────────────────┘
        ↕                    ↕ ↕                  ↕ ↕
   PostgreSQL           Chama myapp      Chama myapp e
   (porta 5432)         via HTTP         processing-service
```

---

## 🛠️ Tecnologias

### Stack Tecnológico

| Componente | Tecnologia | Versão |
|------------|------------|--------|
| Linguagem | Go | 1.24.4 |
| Web Framework | Echo | v4 |
| ORM | GORM | Latest |
| Banco de Dados | PostgreSQL | 9.4 |
| Containerização | Docker | 20.10+ |
| Orquestração | Docker Compose | 2.0+ |
| Criptografia | bcrypt | - |
| UUID | google/uuid | - |

### Dependências Go

```go
// go.mod (comum aos 3 serviços)
module myapp/processing-service/report-service

go 1.24

require (
    github.com/labstack/echo/v4 v4.x.x
    github.com/google/uuid v1.x.x
    golang.org/x/crypto v0.x.x  // bcrypt
    gorm.io/gorm v1.x.x
    gorm.io/driver/postgres v1.x.x
)
```

---

## 🔐 Segurança

### Camadas de Segurança

1. **Autenticação**
   - Senhas hasheadas com bcrypt (cost 10)
   - Tokens UUID únicos por usuário
   - Validação de token em rotas protegidas

2. **Autorização**
   - Header `Authorization: Bearer {token}`
   - Middleware de validação de token
   - Timeout de sessão (implementável)

3. **Validação de Dados**
   - Validação de schema JSON
   - Sanitização de inputs
   - Proteção contra SQL injection (GORM ORM)

4. **Network**
   - Containers isolados em rede Docker
   - PostgreSQL não exposto externamente (apenas via rede interna)
   - CORS configurável

---

## 📊 Métricas e Monitoramento

### Health Checks

Todos os serviços expõem endpoint `/health`:

```bash
curl http://localhost:8080/health  # myapp
curl http://localhost:8081/health  # processing-service
curl http://localhost:8082/health  # report-service
```

### Logs

- Structured logging em JSON (implementável)
- Níveis: INFO, WARN, ERROR
- Contexto: request_id, user_id, timestamp

### Métricas Sugeridas (não implementadas)

- Latência de requests (P50, P95, P99)
- Taxa de erro por endpoint
- Throughput (req/s)
- Uso de recursos (CPU, memória)
- Conexões de DB ativas

---

## 🚀 Deployment

### Docker Compose

```yaml
# docker-compose.yml (simplificado)
version: '3.8'

services:
  db:
    image: postgres:9.4
    ports: ["5432:5432"]
    
  myapp:
    build: ./myapp
    ports: ["8080:8080"]
    depends_on: [db]
    
  processing-service:
    build: ./processing-service
    ports: ["8081:8081"]
    depends_on: [myapp]
    
  report-service:
    build: ./report-service
    ports: ["8082:8082"]
    depends_on: [processing-service, myapp]
```

### Comandos

```bash
# Iniciar
docker compose up -d --build

# Ver logs
docker compose logs -f

# Parar
docker compose down

# Rebuild específico
docker compose up -d --build report-service
```

---

## 🔄 Evolução Futura

### Melhorias Sugeridas

1. **Observabilidade**
   - Integração com Prometheus + Grafana
   - Tracing distribuído (Jaeger/Zipkin)
   - Logs centralizados (ELK Stack)

2. **Segurança**
   - JWT em vez de UUID
   - Rate limiting
   - API Gateway (Kong/Traefik)
   - HTTPS/TLS

3. **Performance**
   - Cache (Redis) para usuários frequentes
   - Paginação em listagens
   - Índices de banco de dados otimizados
   - Compressão de responses (gzip)

4. **Escalabilidade**
   - Kubernetes para orquestração
   - Load balancer
   - Réplicas de serviços
   - Banco de dados read replicas

5. **Features**
   - Webhooks para eventos
   - Notificações (email/SMS)
   - Versionamento de API (v1, v2)
   - GraphQL endpoint

---

## 📚 Referências

- [USER_FLOW.md](USER_FLOW.md) - Fluxo detalhado do usuário
- [README.md](README.md) - Documentação principal
- [Echo Framework](https://echo.labstack.com/) - Documentação oficial
- [GORM](https://gorm.io/) - Documentação ORM
- [Docker Compose](https://docs.docker.com/compose/) - Referência oficial

---

## 📄 Licença

Este projeto é uma demonstração educacional de arquitetura de microserviços.

---

**Última atualização:** 2025-11-06  
**Versão do sistema:** 1.0.0
