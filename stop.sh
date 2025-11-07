#!/bin/bash

echo "🛑 Parando Arquitetura de Microserviços AOS..."
echo ""

RED='\033[0;31m'
YELLOW='\033[1;33m'
GREEN='\033[0;32m'
NC='\033[0m' # No Color

echo -e "${YELLOW}Parando todos os serviços...${NC}"
docker compose down

echo ""
echo -e "${GREEN}✅ Todos os serviços foram parados!${NC}"
echo ""
echo -e "${YELLOW}Comandos úteis:${NC}"
echo "  docker compose down -v           # Parar e remover volumes"
echo "  docker compose down --rmi all    # Parar e remover imagens"
echo "  docker system prune -a           # Limpar tudo do Docker"
echo ""
