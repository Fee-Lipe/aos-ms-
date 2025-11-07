#!/bin/bash

# Script de demonstração do fluxo completo da aplicação

GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m'

echo -e "${BLUE}════════════════════════════════════════════════════════${NC}"
echo -e "${BLUE}  Demonstração: Arquitetura de Microserviços AOS${NC}"
echo -e "${BLUE}════════════════════════════════════════════════════════${NC}"
echo ""

# Verificar se os serviços estão rodando
echo -e "${YELLOW}Verificando serviços...${NC}"
if ! curl -s http://localhost:8080/users > /dev/null 2>&1; then
    echo "❌ myapp não está rodando em http://localhost:8080"
    echo "Execute: ./start.sh"
    exit 1
fi

if ! curl -s http://localhost:8081/health > /dev/null 2>&1; then
    echo "❌ processing-service não está rodando em http://localhost:8081"
    echo "Execute: ./start.sh"
    exit 1
fi

if ! curl -s http://localhost:8082/health > /dev/null 2>&1; then
    echo "❌ report-service não está rodando em http://localhost:8082"
    echo "Execute: ./start.sh"
    exit 1
fi

echo -e "${GREEN}✅ Todos os serviços estão rodando!${NC}"
echo ""

# Passo 1: Criar usuário
echo -e "${BLUE}Passo 1: Criando usuário no myapp...${NC}"

# Gerar email e nome únicos baseados em timestamp
TIMESTAMP=$(date +%s)
USER_NAME="Maria Santos ${TIMESTAMP}"
USER_EMAIL="maria${TIMESTAMP}@example.com"

CREATE_RESPONSE=$(curl -s -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d "{
    \"name\": \"${USER_NAME}\",
    \"email\": \"${USER_EMAIL}\",
    \"password\": \"senha123\"
  }")

echo "$CREATE_RESPONSE" | jq '.' 2>/dev/null || echo "$CREATE_RESPONSE"
echo ""

# Aguardar um pouco
sleep 1

# Passo 2: Autenticar via processing-service
echo -e "${BLUE}Passo 2: Autenticando via processing-service...${NC}"
AUTH_RESPONSE=$(curl -s -X POST http://localhost:8081/authenticate \
  -H "Content-Type: application/json" \
  -d "{
    \"email\": \"${USER_EMAIL}\",
    \"password\": \"senha123\"
  }")

echo "$AUTH_RESPONSE" | jq '.' 2>/dev/null || echo "$AUTH_RESPONSE"

# Extrair token - tentar com jq primeiro, depois com grep/sed como fallback
if command -v jq &> /dev/null; then
    TOKEN=$(echo "$AUTH_RESPONSE" | jq -r '.token' 2>/dev/null)
else
    # Fallback para grep/sed se jq não estiver disponível
    TOKEN=$(echo "$AUTH_RESPONSE" | grep -o '"token":"[^"]*"' | head -1 | sed 's/"token":"\([^"]*\)"/\1/')
fi

if [ "$TOKEN" == "null" ] || [ -z "$TOKEN" ]; then
    echo "❌ Falha ao obter token"
    echo "Resposta recebida: $AUTH_RESPONSE"
    exit 1
fi

echo ""
echo -e "${GREEN}✅ Token obtido: ${TOKEN:0:20}...${NC}"
echo ""

# Aguardar um pouco
sleep 1

# Passo 3: Processar usuário
echo -e "${BLUE}Passo 3: Processando atividade do usuário...${NC}"
PROCESS_RESPONSE=$(curl -s http://localhost:8081/api/process/user/1 \
  -H "Authorization: Bearer $TOKEN")

echo "$PROCESS_RESPONSE" | jq '.' 2>/dev/null || echo "$PROCESS_RESPONSE"
echo ""

# Aguardar um pouco
sleep 1

# Passo 4: Criar mais usuários
echo -e "${BLUE}Passo 4: Criando mais usuários para demonstração...${NC}"

curl -s -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "João Silva",
    "email": "joao@example.com",
    "password": "senha123"
  }' > /dev/null

curl -s -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Ana Costa",
    "email": "ana@example.com",
    "password": "senha123"
  }' > /dev/null

echo -e "${GREEN}✅ Usuários adicionais criados${NC}"
echo ""

# Aguardar um pouco
sleep 1

# Passo 5: Gerar relatório
echo -e "${BLUE}Passo 5: Gerando relatório de todos os usuários...${NC}"
REPORT_RESPONSE=$(curl -s http://localhost:8081/api/report/users \
  -H "Authorization: Bearer $TOKEN")

echo "$REPORT_RESPONSE" | jq '.' 2>/dev/null || echo "$REPORT_RESPONSE"
echo ""

# Aguardar um pouco
sleep 1

# Passo 6: Processamento em lote
echo -e "${BLUE}Passo 6: Executando processamento em lote...${NC}"
BATCH_RESPONSE=$(curl -s -X POST http://localhost:8081/api/process/batch \
  -H "Authorization: Bearer $TOKEN")

echo "$BATCH_RESPONSE" | jq '.' 2>/dev/null || echo "$BATCH_RESPONSE"
echo ""

# Aguardar um pouco
sleep 1

# Passo 7: Relatórios via Report Service
echo -e "${BLUE}════════════════════════════════════════════════════════${NC}"
echo -e "${BLUE}  Report Service - Demonstração de Relatórios${NC}"
echo -e "${BLUE}════════════════════════════════════════════════════════${NC}"
echo ""

# Passo 7a: Autenticar no Report Service
echo -e "${BLUE}Passo 7a: Autenticando no Report Service...${NC}"
REPORT_AUTH_RESPONSE=$(curl -s -X POST http://localhost:8082/authenticate \
  -H "Content-Type: application/json" \
  -d "{
    \"email\": \"${USER_EMAIL}\",
    \"password\": \"senha123\"
  }")

echo "$REPORT_AUTH_RESPONSE" | jq '.' 2>/dev/null || echo "$REPORT_AUTH_RESPONSE"

# Extrair token do report service
if command -v jq &> /dev/null; then
    REPORT_TOKEN=$(echo "$REPORT_AUTH_RESPONSE" | jq -r '.token // .user.id' 2>/dev/null)
else
    REPORT_TOKEN=$(echo "$REPORT_AUTH_RESPONSE" | grep -o '"token":"[^"]*"' | head -1 | sed 's/"token":"\([^"]*\)"/\1/')
fi

if [ "$REPORT_TOKEN" == "null" ] || [ -z "$REPORT_TOKEN" ]; then
    echo "⚠️  Aviso: Não foi possível obter token do report-service, usando token do processing-service"
    REPORT_TOKEN="$TOKEN"
fi

echo ""
echo -e "${GREEN}✅ Token do Report Service obtido${NC}"
echo ""

# Aguardar um pouco
sleep 1

# Passo 7b: Relatório de usuários em JSON
echo -e "${BLUE}Passo 7b: Gerando relatório de usuários (JSON)...${NC}"
USERS_JSON_REPORT=$(curl -s "http://localhost:8082/api/report/users?format=json" \
  -H "Authorization: Bearer $REPORT_TOKEN")

echo "$USERS_JSON_REPORT" | jq '.' 2>/dev/null || echo "$USERS_JSON_REPORT"
echo ""

# Aguardar um pouco
sleep 1

# Passo 7c: Relatório de usuários em CSV
echo -e "${BLUE}Passo 7c: Gerando relatório de usuários (CSV)...${NC}"
echo "Salvando em /tmp/users_report.csv"
curl -s "http://localhost:8082/api/report/users?format=csv" \
  -H "Authorization: Bearer $REPORT_TOKEN" > /tmp/users_report.csv
echo -e "${GREEN}✅ CSV salvo em: /tmp/users_report.csv${NC}"
head -5 /tmp/users_report.csv
echo ""

# Aguardar um pouco
sleep 1

# Passo 7d: Relatório de usuários em HTML
echo -e "${BLUE}Passo 7d: Gerando relatório de usuários (HTML)...${NC}"
echo "Salvando em /tmp/users_report.html"
curl -s "http://localhost:8082/api/report/users?format=html" \
  -H "Authorization: Bearer $REPORT_TOKEN" > /tmp/users_report.html
echo -e "${GREEN}✅ HTML salvo em: /tmp/users_report.html${NC}"
echo "   Abra em: file:///tmp/users_report.html"
echo ""

# Aguardar um pouco
sleep 1

# Passo 7e: Relatório completo
echo -e "${BLUE}Passo 7e: Gerando relatório completo (HTML)...${NC}"
echo "Salvando em /tmp/full_report.html"
curl -s "http://localhost:8082/api/report/full?format=html" \
  -H "Authorization: Bearer $REPORT_TOKEN" > /tmp/full_report.html
echo -e "${GREEN}✅ Relatório completo salvo em: /tmp/full_report.html${NC}"
echo "   Abra em: file:///tmp/full_report.html"
echo ""

# Aguardar um pouco
sleep 1

# Passo 7f: Estatísticas
echo -e "${BLUE}Passo 7f: Gerando relatório de estatísticas...${NC}"
STATS_RESPONSE=$(curl -s "http://localhost:8082/api/report/statistics?format=json" \
  -H "Authorization: Bearer $REPORT_TOKEN")

echo "$STATS_RESPONSE" | jq '.' 2>/dev/null || echo "$STATS_RESPONSE"
echo ""

echo -e "${BLUE}════════════════════════════════════════════════════════${NC}"
echo -e "${GREEN}  ✅ Demonstração concluída com sucesso!${NC}"
echo -e "${BLUE}════════════════════════════════════════════════════════${NC}"
echo ""
echo "📊 Resumo do que foi demonstrado:"
echo "  1. ✅ Criação de usuário no myapp"
echo "  2. ✅ Autenticação via processing-service"
echo "  3. ✅ Processamento individual de usuário"
echo "  4. ✅ Criação de usuários adicionais"
echo "  5. ✅ Geração de relatório agregado"
echo "  6. ✅ Processamento em lote"
echo "  7. ✅ Relatórios via Report Service:"
echo "      - Autenticação no Report Service"
echo "      - Relatório de usuários (JSON, CSV, HTML)"
echo "      - Relatório completo (HTML)"
echo "      - Estatísticas do sistema"
echo ""
echo "� Arquivos gerados:"
echo "  - /tmp/users_report.csv"
echo "  - /tmp/users_report.html"
echo "  - /tmp/full_report.html"
echo ""
echo "�🔍 Explore mais:"
echo "  - Ver usuários: curl http://localhost:8080/users"
echo "  - Health check processing: curl http://localhost:8081/health"
echo "  - Health check report: curl http://localhost:8082/health"
echo "  - Ver logs: cd myapp && docker-compose logs -f"
echo "  - Relatórios disponíveis:"
echo "    • curl 'http://localhost:8082/api/report/users?format=json' -H 'Authorization: Bearer TOKEN'"
echo "    • curl 'http://localhost:8082/api/report/full?format=html' -H 'Authorization: Bearer TOKEN'"
echo "    • curl 'http://localhost:8082/api/report/statistics?format=json' -H 'Authorization: Bearer TOKEN'"
