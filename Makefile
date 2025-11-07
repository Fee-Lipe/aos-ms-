.PHONY: help build up down restart logs ps clean test demo

# Cores para output
GREEN  := \033[0;32m
YELLOW := \033[1;33m
BLUE   := \033[0;34m
NC     := \033[0m # No Color

help: ## Mostrar esta ajuda
	@echo "$(BLUE)═══════════════════════════════════════════════════════$(NC)"
	@echo "$(BLUE)  Arquitetura de Microserviços AOS - Makefile$(NC)"
	@echo "$(BLUE)═══════════════════════════════════════════════════════$(NC)"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(YELLOW)%-15s$(NC) %s\n", $$1, $$2}'
	@echo ""

build: ## Build de todas as imagens Docker
	@echo "$(BLUE)🔨 Building Docker images...$(NC)"
	docker compose build

build-no-cache: ## Build sem cache
	@echo "$(BLUE)🔨 Building Docker images (no cache)...$(NC)"
	docker compose build --no-cache

up: ## Iniciar todos os serviços
	@echo "$(BLUE)🚀 Starting all services...$(NC)"
	docker compose up -d
	@echo "$(GREEN)✅ All services started!$(NC)"
	@echo ""
	@make ps

up-build: ## Build e iniciar todos os serviços
	@echo "$(BLUE)🚀 Building and starting all services...$(NC)"
	docker compose up -d --build
	@echo "$(GREEN)✅ All services started!$(NC)"
	@echo ""
	@make ps

down: ## Parar todos os serviços
	@echo "$(YELLOW)🛑 Stopping all services...$(NC)"
	docker compose down
	@echo "$(GREEN)✅ All services stopped!$(NC)"

down-v: ## Parar e remover volumes
	@echo "$(YELLOW)🛑 Stopping all services and removing volumes...$(NC)"
	docker compose down -v
	@echo "$(GREEN)✅ Services stopped and volumes removed!$(NC)"

restart: ## Reiniciar todos os serviços
	@echo "$(YELLOW)🔄 Restarting all services...$(NC)"
	docker compose restart
	@echo "$(GREEN)✅ All services restarted!$(NC)"

restart-myapp: ## Reiniciar apenas myapp
	docker compose restart myapp

restart-processing: ## Reiniciar apenas processing-service
	docker compose restart processing-service

restart-report: ## Reiniciar apenas report-service
	docker compose restart report-service

logs: ## Ver logs de todos os serviços
	docker compose logs -f

logs-myapp: ## Ver logs do myapp
	docker compose logs -f myapp

logs-processing: ## Ver logs do processing-service
	docker compose logs -f processing-service

logs-report: ## Ver logs do report-service
	docker compose logs -f report-service

logs-db: ## Ver logs do database
	docker compose logs -f db

ps: ## Listar status dos serviços
	@echo "$(BLUE)📊 Services status:$(NC)"
	@docker compose ps

health: ## Verificar health de todos os serviços
	@echo "$(BLUE)🏥 Health checks:$(NC)"
	@echo -n "myapp:               "
	@curl -s http://localhost:8080/health > /dev/null && echo "$(GREEN)✓ healthy$(NC)" || echo "$(YELLOW)✗ unhealthy$(NC)"
	@echo -n "processing-service:  "
	@curl -s http://localhost:8081/health > /dev/null && echo "$(GREEN)✓ healthy$(NC)" || echo "$(YELLOW)✗ unhealthy$(NC)"
	@echo -n "report-service:      "
	@curl -s http://localhost:8082/health > /dev/null && echo "$(GREEN)✓ healthy$(NC)" || echo "$(YELLOW)✗ unhealthy$(NC)"

shell-myapp: ## Abrir shell no container myapp
	docker compose exec myapp sh

shell-processing: ## Abrir shell no container processing-service
	docker compose exec processing-service sh

shell-report: ## Abrir shell no container report-service
	docker compose exec report-service sh

shell-db: ## Abrir psql no database
	docker compose exec db psql -U postgres -d codeedu

clean: ## Limpar containers, volumes e imagens
	@echo "$(YELLOW)🧹 Cleaning up Docker resources...$(NC)"
	docker compose down -v --rmi all
	@echo "$(GREEN)✅ Cleanup complete!$(NC)"

prune: ## Limpar todo o sistema Docker (CUIDADO!)
	@echo "$(YELLOW)⚠️  This will remove all unused Docker resources!$(NC)"
	@read -p "Are you sure? [y/N] " -n 1 -r; \
	echo; \
	if [[ $$REPLY =~ ^[Yy]$$ ]]; then \
		docker system prune -a --volumes; \
	fi

demo: ## Executar demonstração completa
	@echo "$(BLUE)🎬 Running demo...$(NC)"
	./demo.sh

demo-report: ## Executar demonstração do report-service
	@echo "$(BLUE)🎬 Running report service demo...$(NC)"
	./report-demo.sh

test: ## Executar testes automatizados
	@echo "$(BLUE)🧪 Running automated tests...$(NC)"
	./test-report-service.sh

backup-db: ## Backup do database
	@echo "$(BLUE)💾 Backing up database...$(NC)"
	@mkdir -p backups
	docker compose exec -T db pg_dump -U postgres codeedu > backups/backup_$$(date +%Y%m%d_%H%M%S).sql
	@echo "$(GREEN)✅ Backup created in backups/$(NC)"

restore-db: ## Restore do database (USE: make restore-db FILE=backup.sql)
	@echo "$(YELLOW)📥 Restoring database from $(FILE)...$(NC)"
	docker compose exec -T db psql -U postgres codeedu < $(FILE)
	@echo "$(GREEN)✅ Database restored!$(NC)"

stats: ## Mostrar estatísticas de uso de recursos
	docker stats --no-stream

top: ## Mostrar processos em execução nos containers
	docker compose top

port: ## Mostrar portas mapeadas
	@echo "$(BLUE)🔌 Port mappings:$(NC)"
	@docker compose port db 5432 2>/dev/null && echo "  PostgreSQL:         5432" || true
	@docker compose port myapp 8080 2>/dev/null && echo "  myapp:              8080" || true
	@docker compose port processing-service 8081 2>/dev/null && echo "  processing-service: 8081" || true
	@docker compose port report-service 8082 2>/dev/null && echo "  report-service:     8082" || true

version: ## Mostrar versão do Docker e Docker Compose
	@echo "$(BLUE)Docker version:$(NC)"
	@docker --version
	@echo "$(BLUE)Docker Compose version:$(NC)"
	@docker compose version

init: ## Inicialização completa (build + up)
	@echo "$(BLUE)🎯 Full initialization...$(NC)"
	@make build-no-cache
	@make up
	@echo ""
	@echo "$(BLUE)⏳ Waiting for services to be healthy...$(NC)"
	@sleep 10
	@make health
	@echo ""
	@echo "$(GREEN)✅ Initialization complete!$(NC)"
	@echo "$(BLUE)Run 'make demo' to see it in action!$(NC)"
