# Report Service

Serviço de Relatórios que orquestra chamadas aos outros serviços (Auth Service e Processing Service) para gerar relatórios finais em diferentes formatos (JSON, CSV, HTML).

## Funcionalidades

- **Orquestração de Serviços**: Chama os serviços de autenticação e processamento
- **Múltiplos Formatos**: Suporta exportação em JSON, CSV e HTML
- **Relatórios Customizados**: Gera relatórios de usuários, atividades e estatísticas
- **Autenticação**: Valida tokens através do serviço de autenticação

## Endpoints

### Health Check
```
GET /health
```

### Autenticação
```
POST /authenticate
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "password"
}
```

### Relatórios (Requerem autenticação)

#### Relatório de Usuários
```
GET /api/report/users?format=json
GET /api/report/users?format=csv
GET /api/report/users?format=html
Authorization: Bearer <token>
```

#### Relatório de Usuário Específico
```
GET /api/report/user/:id?format=json
Authorization: Bearer <token>
```

#### Relatório Completo (Usuários + Atividades)
```
GET /api/report/full?format=json
GET /api/report/full?format=csv
GET /api/report/full?format=html
Authorization: Bearer <token>
```

#### Relatório de Estatísticas
```
GET /api/report/statistics?format=json
Authorization: Bearer <token>
```

## Variáveis de Ambiente

- `AUTH_SERVICE_URL`: URL do serviço de autenticação (padrão: http://localhost:8080)
- `PROCESSING_SERVICE_URL`: URL do serviço de processamento (padrão: http://localhost:8081)
- `REPORT_SERVICE_PORT`: Porta do serviço (padrão: 8082)

## Executar Localmente

```bash
# Instalar dependências
go mod download

# Executar
go run cmd/api/server.go
```

## Executar com Docker

```bash
# Build
docker build -t report-service .

# Run
docker run -p 8082:8082 \
  -e AUTH_SERVICE_URL=http://myapp:8080 \
  -e PROCESSING_SERVICE_URL=http://processing-service:8081 \
  report-service
```

## Executar com Docker Compose

```bash
docker compose up -d
```

## Formatos de Saída

### JSON
Formato padrão, retorna dados estruturados em JSON.

### CSV
Retorna dados em formato CSV para fácil importação em planilhas.

### HTML
Retorna uma página HTML formatada com tabelas e estilização básica.
