# ระบบจัดการเบอร์มือถือ - Makefile

.PHONY: help dev prod stop clean logs build test

# Default target
help:
	@echo "Available commands:"
	@echo "  dev     - Start development environment"
	@echo "  prod    - Start production environment"
	@echo "  stop    - Stop all services"
	@echo "  clean   - Clean up containers and volumes"
	@echo "  logs    - Show logs"
	@echo "  build   - Build all images"
	@echo "  test    - Run tests"
	@echo "  setup   - Initial setup (copy .env)"

# Initial setup
setup:
	@echo "Setting up ระบบจัดการเบอร์มือถือ..."
	@cp .env.example .env
	@echo "Created .env file. Please edit it with your configuration."

# Development environment
dev:
	@echo "Starting development environment..."
	docker-compose -f docker/docker-compose.dev.yml up -d
	@echo "Services started!"
	@echo "Frontend: http://localhost:3000"
	@echo "Backend: http://localhost:8080"
	@echo "MongoDB Admin: http://localhost:8081"

# Production environment
prod:
	@echo "Starting production environment..."
	docker-compose -f docker/docker-compose.yml up -d
	@echo "Production services started!"

# Stop all services
stop:
	@echo "Stopping all services..."
	docker-compose -f docker/docker-compose.yml down || true
	docker-compose -f docker/docker-compose.dev.yml down || true

# Clean up
clean: stop
	@echo "Cleaning up containers and volumes..."
	docker-compose -f docker/docker-compose.yml down -v --remove-orphans || true
	docker-compose -f docker/docker-compose.dev.yml down -v --remove-orphans || true
	docker system prune -f

# Show logs
logs:
	@echo "Showing logs (dev environment)..."
	docker-compose -f docker/docker-compose.dev.yml logs -f

# Show production logs
logs-prod:
	@echo "Showing logs (production environment)..."
	docker-compose -f docker/docker-compose.yml logs -f

# Build all images
build:
	@echo "Building all images..."
	docker-compose -f docker/docker-compose.yml build

# Run backend tests
test-backend:
	@echo "Running backend tests..."
	cd backend && go test ./...

# Run frontend tests
test-frontend:
	@echo "Running frontend tests..."
	cd frontend && npm test

# Run all tests
test: test-backend test-frontend

# Database backup
backup:
	@echo "Creating database backup..."
	docker exec claude-mongo mongodump --db claude --out /data/backup/$(shell date +%Y%m%d_%H%M%S)

# Database restore (requires BACKUP_PATH variable)
restore:
	@echo "Restoring database from $(BACKUP_PATH)..."
	docker exec claude-mongo mongorestore --db claude $(BACKUP_PATH)

# Show status
status:
	@echo "Service status:"
	docker-compose -f docker/docker-compose.dev.yml ps

# Restart services
restart: stop dev

# Update dependencies
update-deps:
	@echo "Updating backend dependencies..."
	cd backend && go mod tidy && go mod download
	@echo "Updating frontend dependencies..."
	cd frontend && npm update