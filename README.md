# Arquitetura de Microserviços - AOS

Este projeto demonstra uma arquitetura de microserviços com três serviços principais:

## 📋 Serviços

### 1. myapp (Serviço de Autenticação e Dados) - Porta 8080
Responsável por:
- Gerenciamento de usuários
- Autenticação e geração de tokens
- Armazenamento de dados no PostgreSQL

### 2. processing-service (Serviço de Processamento) - Porta 8081
Responsável por:
- Autenticação usando o myapp
- Consumo de dados de usuários do myapp
- Processamento e análise de dados
- Geração de relatórios básicos

### 3. report-service (Serviço de Relatórios) - Porta 8082
Responsável por:
- Orquestração de chamadas aos outros serviços
- Geração de relatórios finais em múltiplos formatos (JSON, CSV, HTML)
- Agregação de dados de usuários e atividades
- Cálculo de estatísticas consolidadas

## 🏗️ Arquitetura

```
┌─────────────────────────────────────────────┐
│            report-service                   │
│             (porta 8082)                    │
│  ┌──────────────────────────────────────┐  │
│  │ Orquestrador de Relatórios           │  │
│  │ - Formatos: JSON, CSV, HTML          │  │
│  │ - Agregação de dados                 │  │
│  └──────────────────────────────────────┘  │
└────────────┬────────────────┬───────────────┘
             │                │
             │ HTTP Calls     │ HTTP Calls
             ↓                ↓
┌────────────────────┐   ┌───────────────────┐
│ processing-service │   │      myapp        │
│   (porta 8081)     │──→│   (porta 8080)    │
│                    │   │                   │
│ - Processamento    │   │ - Autenticação    │
│ - Análise de dados │   │ - CRUD Usuários   │
│ - Cálculos         │   │ - Tokens          │
└────────────────────┘   └─────────┬─────────┘
                                   │
                                   ↓
                         ┌─────────────────┐
                         │   PostgreSQL    │
                         │  (porta 5432)   │
                         └─────────────────┘
```

## 🚀 Como Executar

### Pré-requisitos
- Docker 20.10+
- Docker Compose 2.0+
- (Opcional) Make

### Opção 1: Docker Compose (Recomendado)

```bash
# Iniciar todos os serviços
docker compose up -d --build

# Ver logs
docker compose logs -f

# Parar todos os serviços
docker compose down
```

### Opção 2: Scripts Automatizados

```bash
# Iniciar todos os serviços
./start.sh

# Ver demonstração completa do fluxo
./demo.sh

# Demonstração do report-service
./report-demo.sh

# Parar todos os serviços
./stop.sh
```

### Opção 3: Makefile (Mais Prático)

```bash
# Ver todos os comandos disponíveis
make help

# Inicialização completa
make init

# Iniciar serviços
make up

# Ver logs
make logs

# Health checks
make health

# Demonstração
make demo

# Parar serviços
make down
```

## 📝 Fluxo de Uso

### 1. Criar um usuário no myapp
```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "João Silva",
    "email": "joao@example.com",
    "password": "senha123"
  }'
```

### 2. Autenticar via processing-service
```bash
curl -X POST http://localhost:8081/authenticate \
  -H "Content-Type: application/json" \
  -d '{
    "email": "joao@example.com",
    "password": "senha123"
  }'
```

Resposta:
```json
{
  "message": "authentication successful",
  "user": {
    "ID": 1,
    "name": "João Silva",
    "email": "joao@example.com",
    "token": "uuid-token-aqui"
  },
  "token": "uuid-token-aqui"
}
```

### 3. Processar dados do usuário
```bash
curl http://localhost:8081/api/process/user/1 \
  -H "Authorization: Bearer {token_recebido}"
```

### 4. Gerar relatório
```bash
curl http://localhost:8081/api/report/users \
  -H "Authorization: Bearer {token_recebido}"
```

### 5. Processamento em lote
```bash
curl -X POST http://localhost:8081/api/process/batch \
  -H "Authorization: Bearer {token_recebido}"
```

### 6. Gerar relatório completo (via report-service)
```bash
# JSON (padrão)
curl http://localhost:8082/api/report/full?format=json \
  -H "Authorization: Bearer {token_recebido}"

# CSV
curl http://localhost:8082/api/report/full?format=csv \
  -H "Authorization: Bearer {token_recebido}"

# HTML
curl http://localhost:8082/api/report/full?format=html \
  -H "Authorization: Bearer {token_recebido}" > report.html
```

### 7. Gerar relatório de estatísticas
```bash
curl http://localhost:8082/api/report/statistics?format=json \
  -H "Authorization: Bearer {token_recebido}"
```

## 🔧 Tecnologias

- **Linguagem**: Go 1.24.4
- **Framework Web**: Echo v4
- **Banco de Dados**: PostgreSQL 9.4
- **ORM**: GORM
- **Containerização**: Docker & Docker Compose

## 📂 Estrutura do Projeto

```
AOS/
├── myapp/                          # Serviço de Autenticação
│   ├── cmd/api/
│   │   ├── server.go
│   │   ├── domain/
│   │   │   └── user.go
│   │   ├── framework/utils/
│   │   │   └── db.go
│   │   └── repositories/
│   │       └── user_repository.go
│   ├── docker-compose.yml
│   ├── Dockerfile
│   ├── rest.http
│   └── go.mod
│
├── processing-service/             # Serviço de Processamento
│   ├── cmd/api/
│   │   ├── server.go
│   │   ├── domain/
│   │   │   └── user.go
│   │   └── services/
│   │       ├── auth_service.go
│   │       └── processing_service.go
│   ├── docker-compose.yml
│   ├── Dockerfile
│   ├── rest.http
│   ├── .env
│   ├── README.md
│   └── go.mod
│
├── report-service/                 # Serviço de Relatórios
│   ├── cmd/api/
│   │   ├── server.go
│   │   ├── domain/
│   │   │   └── user.go
│   │   ├── services/
│   │   │   ├── auth_service.go
│   │   │   ├── processing_service.go
│   │   │   └── report_service.go
│   │   └── formatters/
│   │       ├── json_formatter.go
│   │       ├── csv_formatter.go
│   │       └── html_formatter.go
│   ├── docker-compose.yml
│   ├── Dockerfile
│   ├── rest.http
│   ├── .env
│   ├── README.md
│   └── go.mod
│
├── start.sh                        # Script para iniciar serviços
├── stop.sh                         # Script para parar serviços
├── demo.sh                         # Script de demonstração
├── report-demo.sh                  # Script de demonstração do report-service
├── README.md                       # Documentação principal
└── ARCHITECTURE.md                 # Diagrama de arquitetura
```

## 🔐 Segurança

- As senhas são criptografadas com bcrypt
- Cada usuário recebe um token UUID único
- O processing-service valida tokens em rotas protegidas

## 📊 Lógica de Processamento

O processing-service aplica as seguintes análises:

1. **Activity Score**: Pontuação calculada baseada em características do usuário
2. **Status**: Classifica usuários como ativos (score >= 50) ou inativos
3. **Plano Recomendado**:
   - Premium: score >= 80
   - Standard: score >= 50  
   - Basic: score < 50

## 🐛 Debug e Logs

Ambos os serviços incluem logging detalhado. Para visualizar:

```bash
# Docker
docker-compose logs -f

# Localmente
# Os logs aparecem no terminal onde o serviço está rodando
```

## 🛑 Parar os Serviços

```bash
# Parar processing-service
cd processing-service
docker-compose down

# Parar myapp
cd ../myapp
docker-compose down
```

## 🎯 Quick Start

```bash
# 1. Iniciar os serviços
./start.sh

# 2. Aguardar ~10 segundos para os serviços inicializarem

# 3. Executar demonstração completa
./demo.sh

# Resultado esperado: Demonstração completa do fluxo de autenticação e processamento
```

## 📖 Documentação Adicional

- **ARCHITECTURE.md**: Diagrama completo da arquitetura e fluxo de dados
- **myapp/rest.http**: Exemplos de requisições ao serviço de autenticação
- **processing-service/rest.http**: Exemplos de requisições ao serviço de processamento
- **processing-service/README.md**: Documentação detalhada do serviço de processamento

## 💡 Casos de Uso

### Caso 1: Sistema de Análise de Usuários
O processing-service analisa comportamento de usuários e gera recomendações de planos

### Caso 2: Sistema de Relatórios Multi-Formato
O report-service orquestra chamadas aos outros serviços e gera relatórios em:
- **JSON**: Para consumo de APIs e aplicações
- **CSV**: Para análise em planilhas (Excel, Google Sheets)
- **HTML**: Para visualização em browsers com tabelas estilizadas

### Caso 3: Sistema de Processamento em Lote
Processamento noturno de todos os usuários para atualização de métricas

### Caso 4: Dashboard Executivo
Geração de relatórios consolidados com estatísticas agregadas de toda a base de usuários

## 🎨 Formatos de Relatório

O report-service suporta 3 formatos de exportação:

### JSON
```bash
curl http://localhost:8082/api/report/full?format=json \
  -H "Authorization: Bearer {token}"
```
Ideal para: APIs, aplicações web, integração com outros sistemas

### CSV
```bash
curl http://localhost:8082/api/report/full?format=csv \
  -H "Authorization: Bearer {token}" > report.csv
```
Ideal para: Análise de dados, planilhas, importação em ferramentas de BI

### HTML
```bash
curl http://localhost:8082/api/report/full?format=html \
  -H "Authorization: Bearer {token}" > report.html
```
Ideal para: Visualização em navegador, relatórios executivos, dashboards

## 🎯 Demonstração do Report Service

```bash
# Executar demonstração completa do report-service
chmod +x report-demo.sh
./report-demo.sh
```

Este script irá:
1. ✅ Verificar health check
2. ✅ Autenticar usuário
3. ✅ Gerar relatórios em todos os formatos
4. ✅ Salvar arquivos HTML e CSV localmente
5. ✅ Mostrar estatísticas consolidadas
