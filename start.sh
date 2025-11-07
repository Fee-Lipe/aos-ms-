#!/bin/bash

echo "🚀 Iniciando Arquitetura de Microserviços AOS..."
echo ""

# Cores para output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${BLUE}Iniciando todos os serviços com Docker Compose...${NC}"
echo ""

# Usar docker compose da raiz do projeto
docker compose up -d --build

echo ""
echo -e "${GREEN}✅ Serviços iniciados com sucesso!${NC}"
echo ""
echo "📡 Serviços disponíveis:"
echo "  - PostgreSQL: localhost:5432"
echo "  - myapp (Auth): http://localhost:8080"
echo "  - processing-service: http://localhost:8081"
echo "  - report-service: http://localhost:8082"
echo ""
echo "📋 Verificar status:"
echo "  docker compose ps"
echo ""
echo "📝 Ver logs:"
echo "  docker compose logs -f"
echo "  docker compose logs -f myapp"
echo "  docker compose logs -f processing-service"
echo "  docker compose logs -f report-service"
echo ""
echo "🔍 Health checks:"
echo "  curl http://localhost:8080/health"
echo "  curl http://localhost:8081/health"
echo "  curl http://localhost:8082/health"
echo ""
echo "🛑 Para parar os serviços:"
echo "  ./stop.sh"
echo ""
