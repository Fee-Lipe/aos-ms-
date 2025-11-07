# Fluxo do Usuário - Sistema de Microserviços AOS

Este documento descreve, passo a passo, o fluxo completo que um usuário executa desde a criação de conta até a geração de relatórios nos formatos JSON, CSV e HTML.

## 📋 Visão Geral do Fluxo

```
Usuário → myapp (8080) → processing-service (8081) → report-service (8082)
   ↓
1. Criar usuário
2. Autenticar (obter token)
3. Processar dados
4. Gerar relatórios (JSON/CSV/HTML)
5. Obter estatísticas
```

## 🚀 Passo a Passo Detalhado

### Passo 1: Criar Usuário no myapp

**Objetivo:** Registrar um novo usuário no sistema  
**Porta:** 8080  
**Endpoint:** `POST /users`

**Comando curl:**
```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "João Silva",
    "email": "joao@example.com",
    "password": "senha123"
  }'
```

**Resposta Esperada (HTTP 200/201):**
```json
{
  "message": "user created",
  "user": {
    "ID": 1,
    "name": "João Silva",
    "email": "joao@example.com"
  }
}
```

**O que acontece internamente:**
- O myapp criptografa a senha usando bcrypt
- Salva o usuário no PostgreSQL
- Retorna o ID numérico (int64) do usuário criado

---

### Passo 2: Autenticar via processing-service

**Objetivo:** Obter token de autenticação para chamadas protegidas  
**Porta:** 8081  
**Endpoint:** `POST /authenticate`

**Comando curl:**
```bash
curl -X POST http://localhost:8081/authenticate \
  -H "Content-Type: application/json" \
  -d '{
    "email": "joao@example.com",
    "password": "senha123"
  }'
```

**Resposta Esperada:**
```json
{
  "message": "authentication successful",
  "user": {
    "ID": 1,
    "name": "João Silva",
    "email": "joao@example.com",
    "token": "550e8400-e29b-41d4-a716-446655440000"
  },
  "token": "550e8400-e29b-41d4-a716-446655440000"
}
```

**O que acontece internamente:**
- processing-service chama myapp para validar credenciais
- myapp verifica hash bcrypt da senha
- Gera token UUID único
- Retorna token para uso em chamadas subsequentes

**⚠️ Importante:** Guarde o token para os próximos passos!

```bash
# Exemplo: salvar em variável
export TOKEN="550e8400-e29b-41d4-a716-446655440000"
```

---

### Passo 3: Processar Dados do Usuário (Opcional)

**Objetivo:** Aplicar análises e cálculos aos dados do usuário  
**Porta:** 8081  
**Endpoint:** `GET /api/process/user/{id}`

**Comando curl (usuário individual):**
```bash
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8081/api/process/user/1
```

**Comando curl (processamento em lote):**
```bash
curl -X POST \
  -H "Authorization: Bearer $TOKEN" \
  http://localhost:8081/api/process/batch
```

**Resposta Esperada:**
```json
{
  "message": "processing complete",
  "processed_count": 1,
  "results": [
    {
      "user_id": 1,
      "score": 75,
      "status": "active",
      "plan": "Standard"
    }
  ]
}
```

**O que acontece internamente:**
- processing-service calcula Activity Score baseado em características do usuário
- Classifica como ativo (score >= 50) ou inativo
- Recomenda plano: Premium (>=80), Standard (>=50), Basic (<50)

---

### Passo 4: Gerar Relatório Básico (via processing-service)

**Objetivo:** Obter relatório simples de usuários processados  
**Porta:** 8081  
**Endpoint:** `GET /api/report/users`

**Comando curl:**
```bash
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8081/api/report/users
```

**Resposta Esperada:**
```json
{
  "users": [
    {
      "ID": 1,
      "name": "João Silva",
      "email": "joao@example.com",
      "score": 75,
      "status": "active",
      "plan": "Standard"
    }
  ],
  "total": 1
}
```

---

### Passo 5: Gerar Relatório Completo (via report-service)

**Objetivo:** Gerar relatórios orquestrados em múltiplos formatos  
**Porta:** 8082  
**Formatos:** JSON, CSV, HTML

#### 5a. Relatório em JSON

```bash
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8082/api/report/full?format=json"
```

**Resposta:**
```json
{
  "report": [
    {
      "ID": 1,
      "name": "João Silva",
      "email": "joao@example.com",
      "score": 75,
      "status": "active",
      "plan": "Standard"
    }
  ],
  "generated_at": "2025-11-06T12:34:56Z",
  "total_users": 1
}
```

**Ideal para:** APIs, aplicações web, integração com outros sistemas

#### 5b. Relatório em CSV

```bash
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8082/api/report/full?format=csv" \
  -o /tmp/users_report.csv
```

**Conteúdo do arquivo CSV:**
```csv
ID,Name,Email,Score,Status,Plan
1,João Silva,joao@example.com,75,active,Standard
```

**Como abrir:**
```bash
libreoffice /tmp/users_report.csv
# ou
xdg-open /tmp/users_report.csv
```

**Ideal para:** Análise em Excel/Google Sheets, ferramentas de BI, planilhas

#### 5c. Relatório em HTML

```bash
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8082/api/report/full?format=html" \
  -o /tmp/users_report.html
```

**Como abrir:**
```bash
xdg-open /tmp/users_report.html
# ou abrir no navegador: file:///tmp/users_report.html
```

**Conteúdo HTML:** Tabela estilizada com bootstrap/CSS

**Ideal para:** Visualização em navegador, relatórios executivos, dashboards

---

### Passo 6: Gerar Estatísticas Consolidadas

**Objetivo:** Obter métricas agregadas de toda a base  
**Porta:** 8082  
**Endpoint:** `GET /api/report/statistics`

**Comando curl:**
```bash
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8082/api/report/statistics?format=json"
```

**Resposta Esperada:**
```json
{
  "total_users": 42,
  "active_users": 30,
  "inactive_users": 12,
  "average_score": 67.5,
  "by_plan": {
    "Premium": 5,
    "Standard": 20,
    "Basic": 17
  },
  "by_status": {
    "active": 30,
    "inactive": 12
  },
  "generated_at": "2025-11-06T12:34:56Z"
}
```

---

## 🔧 Contrato de Dados

### Inputs (Cliente → API)

| Campo | Tipo | Obrigatório | Descrição |
|-------|------|-------------|-----------|
| name | string | ✅ | Nome completo do usuário |
| email | string | ✅ | Email único (usado para login) |
| password | string | ✅ | Senha (será criptografada com bcrypt) |

### Outputs (API → Cliente)

| Campo | Tipo | Descrição |
|-------|------|-----------|
| ID | int64 | Identificador único do usuário |
| name | string | Nome do usuário |
| email | string | Email do usuário |
| token | string (UUID) | Token de autenticação |
| score | int | Pontuação de atividade (0-100) |
| status | string | "active" ou "inactive" |
| plan | string | "Premium", "Standard" ou "Basic" |

### Headers de Autenticação

```
Authorization: Bearer {token_uuid}
```

---

## 🐛 Troubleshooting

### Erro 1: "cannot unmarshal number into Go struct field User.id of type string"

**Causa:** Incompatibilidade de tipos entre serviços (myapp retorna `ID` como number, mas outro serviço espera string)

**Solução:**
1. Verificar que todos os `domain/user.go` usam `ID int64` (não `ID string`)
2. Rebuild dos serviços:
```bash
docker compose down
docker compose up -d --build
```

### Erro 2: "container name is already in use"

**Causa:** Container anterior ainda existe

**Solução:**
```bash
docker rm -f report-service processing-service myapp
# ou
docker compose down
docker compose up -d --build
```

### Erro 3: "authentication failed" ou 401 Unauthorized

**Causas possíveis:**
- Token expirado ou inválido
- Token não enviado no header
- Credenciais incorretas

**Soluções:**
```bash
# Verificar se o token está correto
echo $TOKEN

# Reautenticar
curl -X POST http://localhost:8081/authenticate \
  -H "Content-Type: application/json" \
  -d '{"email":"joao@example.com","password":"senha123"}'

# Verificar que o header está sendo enviado
curl -v -H "Authorization: Bearer $TOKEN" http://localhost:8081/api/report/users
```

### Erro 4: Serviço não responde (Connection refused)

**Causas possíveis:**
- Serviço não iniciou
- Porta incorreta
- Docker network não configurado

**Soluções:**
```bash
# Verificar status dos containers
docker compose ps

# Ver logs
docker compose logs -f

# Verificar health checks
curl http://localhost:8080/health  # myapp
curl http://localhost:8081/health  # processing-service
curl http://localhost:8082/health  # report-service

# Reiniciar tudo
docker compose restart
```

### Erro 5: Relatório vazio ou sem dados

**Causas possíveis:**
- Nenhum usuário criado
- Dados não processados
- Banco de dados vazio

**Soluções:**
```bash
# Criar usuários de teste
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name":"User1","email":"user1@test.com","password":"123"}'

curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name":"User2","email":"user2@test.com","password":"123"}'

# Processar em lote
curl -X POST -H "Authorization: Bearer $TOKEN" \
  http://localhost:8081/api/process/batch
```

---

## 🎯 Edge Cases e Cenários Especiais

### 1. Usuário duplicado
**Request:**
```bash
# Tentar criar usuário com email já existente
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name":"João Silva","email":"joao@example.com","password":"123"}'
```
**Resposta esperada:** HTTP 409 Conflict ou 400 Bad Request

### 2. Senha incorreta
**Request:**
```bash
curl -X POST http://localhost:8081/authenticate \
  -H "Content-Type: application/json" \
  -d '{"email":"joao@example.com","password":"senha_errada"}'
```
**Resposta esperada:** HTTP 401 Unauthorized

### 3. Usuário inexistente
**Request:**
```bash
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8081/api/process/user/99999
```
**Resposta esperada:** HTTP 404 Not Found

### 4. Token ausente
**Request:**
```bash
curl http://localhost:8081/api/report/users
# (sem header Authorization)
```
**Resposta esperada:** HTTP 401 Unauthorized

### 5. Formato inválido
**Request:**
```bash
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8082/api/report/full?format=xml"
```
**Resposta esperada:** HTTP 400 Bad Request (formato não suportado)

---

## 📊 Verificação e Validação

### Health Checks
```bash
# myapp
curl http://localhost:8080/health
# Resposta: {"status":"healthy"}

# processing-service
curl http://localhost:8081/health
# Resposta: {"status":"healthy"}

# report-service
curl http://localhost:8082/health
# Resposta: {"status":"healthy"}
```

### Ver Logs em Tempo Real
```bash
# Todos os serviços
docker compose logs -f

# Serviço específico
docker compose logs -f report-service
docker compose logs -f processing-service
docker compose logs -f myapp
```

### Verificar Banco de Dados
```bash
# Conectar no PostgreSQL
docker compose exec db psql -U postgres -d myapp

# Listar usuários
SELECT * FROM users;

# Sair
\q
```

---

## 🚀 Scripts de Automação

### Demonstração Completa
```bash
# Script que executa todo o fluxo automaticamente
./demo.sh
```

### Demonstração do Report Service
```bash
# Foca no report-service com todos os formatos
chmod +x report-demo.sh
./report-demo.sh
```

### Iniciar Todos os Serviços
```bash
./start.sh
# ou
docker compose up -d --build
```

### Parar Todos os Serviços
```bash
./stop.sh
# ou
docker compose down
```

---

## 📝 Resumo do Fluxo (TL;DR)

1. **Criar usuário:** `POST /users` no myapp (porta 8080)
2. **Autenticar:** `POST /authenticate` no processing-service (porta 8081) → obtém token
3. **Processar:** `GET /api/process/user/{id}` com token (opcional)
4. **Relatório completo:** `GET /api/report/full?format={json|csv|html}` no report-service (porta 8082)
5. **Estatísticas:** `GET /api/report/statistics` no report-service

**Arquivos gerados:**
- `/tmp/users_report.csv` - Planilha com dados
- `/tmp/users_report.html` - Página HTML com tabela estilizada
- `/tmp/full_report.html` - Relatório completo HTML

---

## 🔗 Referências

- [README.md](README.md) - Documentação principal do projeto
- [ARCHITECTURE.md](ARCHITECTURE.md) - Diagramas de arquitetura e sequência
- [myapp/rest.http](myapp/rest.http) - Exemplos de requisições
- [processing-service/README.md](processing-service/README.md) - Doc do processing-service
- [report-service/README.md](report-service/README.md) - Doc do report-service
