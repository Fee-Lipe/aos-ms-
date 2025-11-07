# Processing Service

Serviço de processamento que consome dados do serviço de autenticação (myapp) e aplica lógica de negócio.

## Funcionalidades

- **Autenticação**: Usa o serviço myapp para autenticar usuários
- **Processamento Individual**: Processa atividade de um usuário específico
- **Relatórios**: Gera relatórios agregados de todos os usuários
- **Processamento em Lote**: Processa múltiplos usuários simultaneamente

## Arquitetura

```
processing-service (porta 8081)
        ↓
   [Autentica via myapp]
        ↓
   [Consome dados de usuários]
        ↓
   [Aplica lógica de processamento]
        ↓
   [Retorna resultados processados]
```

## Endpoints

### Autenticação
```
POST /authenticate
Body: {
  "email": "usuario@example.com",
  "password": "senha123"
}
```

### Processamento (Requer Token)
```
GET /api/process/user/:id
Header: Authorization: Bearer {token}
```

### Relatório (Requer Token)
```
GET /api/report/users
Header: Authorization: Bearer {token}
```

### Processamento em Lote (Requer Token)
```
POST /api/process/batch
Header: Authorization: Bearer {token}
```

### Health Check
```
GET /health
```

## Configuração

### Variáveis de Ambiente (.env)
```
AUTH_SERVICE_URL=http://localhost:8080
PROCESSING_SERVICE_PORT=8081
```

## Como Executar

### Localmente
```bash
# Instalar dependências
go mod download

# Executar
go run cmd/api/server.go
```

### Com Docker
```bash
# Build
docker build -t processing-service .

# Run
docker run -p 8081:8081 processing-service
```

### Com Docker Compose (recomendado)
```bash
# Criar network compartilhada
docker network create app-network

# Executar ambos os serviços
docker-compose up
```

## Exemplo de Uso

### 1. Autenticar
```bash
curl -X POST http://localhost:8081/authenticate \
  -H "Content-Type: application/json" \
  -d '{
    "email": "usuario@example.com",
    "password": "senha123"
  }'
```

### 2. Processar Usuário
```bash
curl http://localhost:8081/api/process/user/1 \
  -H "Authorization: Bearer {token_recebido}"
```

### 3. Gerar Relatório
```bash
curl http://localhost:8081/api/report/users \
  -H "Authorization: Bearer {token_recebido}"
```

## Lógica de Processamento

O serviço aplica as seguintes lógicas:

1. **Activity Score**: Calcula score de atividade baseado em fatores do usuário
2. **Status**: Determina se o usuário está ativo (score >= 50) ou inativo
3. **Plano Recomendado**: 
   - Premium: score >= 80
   - Standard: score >= 50
   - Basic: score < 50

## Estrutura do Projeto

```
processing-service/
├── cmd/
│   └── api/
│       ├── server.go              # Servidor principal
│       ├── domain/
│       │   └── user.go            # Modelos de domínio
│       └── services/
│           ├── auth_service.go    # Cliente para myapp
│           └── processing_service.go  # Lógica de processamento
├── .env
├── docker-compose.yml
├── Dockerfile
├── go.mod
└── README.md
```
