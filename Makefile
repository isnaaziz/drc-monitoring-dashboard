# DRC Monitoring Dashboard - Docker Deployment
.PHONY: help build up down logs clean dev prod proxy restart

# Default target
help: ## Show this help message
	@echo "DRC Monitoring Dashboard - Docker Commands"
	@echo "=========================================="
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# Development commands
dev: ## Start development environment
	@echo "Starting DRC Monitoring Dashboard in development mode..."
	docker-compose up -d
	@echo "Frontend: http://localhost:3000"
	@echo "Backend API: http://localhost:8080"
	@echo "Traefik Dashboard: http://localhost:8090 (if using --profile proxy)"

dev-build: ## Build and start development environment
	@echo "Building and starting DRC Monitoring Dashboard..."
	docker-compose up -d --build

dev-logs: ## Show development logs
	docker-compose logs -f

dev-down: ## Stop development environment
	docker-compose down

# Production commands
prod: ## Start production environment
	@echo "Starting DRC Monitoring Dashboard in production mode..."
	docker-compose -f docker-compose.prod.yml up -d
	@echo "Application: http://localhost"
	@echo "Backend API: http://localhost:8080"

prod-build: ## Build and start production environment
	@echo "Building and starting production environment..."
	docker-compose -f docker-compose.prod.yml up -d --build

prod-logs: ## Show production logs
	docker-compose -f docker-compose.prod.yml logs -f

prod-down: ## Stop production environment
	docker-compose -f docker-compose.prod.yml down

# Proxy commands
proxy: ## Start with Traefik reverse proxy
	@echo "Starting with Traefik reverse proxy..."
	docker-compose --profile proxy up -d
	@echo "Frontend: http://drc.localhost"
	@echo "Backend API: http://drc-api.localhost"
	@echo "Traefik Dashboard: http://localhost:8090"

# Utility commands
build: ## Build all images
	docker-compose build
	docker-compose -f docker-compose.prod.yml build

up: ## Start all services
	docker-compose up -d

down: ## Stop all services
	docker-compose down
	docker-compose -f docker-compose.prod.yml down

restart: ## Restart all services
	docker-compose restart
	docker-compose -f docker-compose.prod.yml restart

logs: ## Show all logs
	docker-compose logs -f

clean: ## Clean up containers, images, and volumes
	@echo "Cleaning up Docker resources..."
	docker-compose down -v --remove-orphans
	docker-compose -f docker-compose.prod.yml down -v --remove-orphans
	docker system prune -f
	docker volume prune -f

status: ## Show container status
	@echo "Development Environment:"
	@docker-compose ps || echo "Development environment not running"
	@echo ""
	@echo "Production Environment:"
	@docker-compose -f docker-compose.prod.yml ps || echo "Production environment not running"

health: ## Check service health
	@echo "Checking service health..."
	@curl -s http://localhost:8080/api/health | jq . || echo "Backend not accessible"
	@curl -s http://localhost:3000 > /dev/null && echo "Frontend accessible" || echo "Frontend not accessible"

# Setup commands
setup: ## Setup environment files
	@if [ ! -f .env ]; then \
		echo "Creating .env file from .env.example..."; \
		cp .env.example .env; \
		echo "⚠️  Please edit .env file with your database credentials"; \
	else \
		echo ".env file already exists"; \
	fi

# Backup commands
backup-env: ## Backup environment file
	@cp .env .env.backup.$(shell date +%Y%m%d_%H%M%S)
	@echo "Environment backed up"

# Monitoring commands
monitor: ## Monitor container resources
	docker stats $(shell docker-compose ps -q)

# Database related
db-test: ## Test database connections
	@echo "Testing database connections..."
	docker-compose exec drc-backend ./main --test-db || echo "Backend container not running"
