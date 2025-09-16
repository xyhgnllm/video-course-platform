# Video Course Platform Makefile

.PHONY: help dev build clean test migrate seed deps fmt docs dev-local

# Default target
help:
	@echo "Available commands:"
	@echo "  dev        - Start development environment with Docker"
	@echo "  dev-local  - Start local development (requires Go and Node.js)"
	@echo "  build      - Build the application"
	@echo "  clean      - Clean up containers and volumes"
	@echo "  test       - Run tests"
	@echo "  migrate    - Run database migrations"
	@echo "  seed       - Seed database with sample data"
	@echo "  deps       - Install dependencies"
	@echo "  fmt        - Format code"
	@echo "  docs       - Generate API documentation"

# Development environment with Docker
dev:
	@if not exist .env copy .env.example .env
	docker-compose up --build

# Local development (Windows compatible)
dev-local:
	@echo "Starting local development environment..."
	@if not exist .env copy .env.example .env
	@echo "Starting PostgreSQL with Docker..."
	docker-compose up postgres -d
	@echo "Installing Go dependencies..."
	go mod tidy
	@echo "Installing frontend dependencies..."
	cd frontend && npm install
	@echo "Ready! Run 'go run cmd/server/main.go' in one terminal and 'cd frontend && npm run dev' in another"

# Build for production
build:
	docker-compose -f docker-compose.prod.yml build

# Clean up
clean:
	docker-compose down -v
	docker system prune -f

# Run tests
test:
	go test ./...
	cd frontend && npm test

# Test API endpoints
test-api:
	@echo "Testing API endpoints..."
	@powershell -ExecutionPolicy Bypass -File scripts/test-api.ps1

# Database migration
migrate:
	go run cmd/migrate/main.go -action=up

# Rollback migration
migrate-down:
	go run cmd/migrate/main.go -action=down -version=001

# Migration status
migrate-status:
	go run cmd/migrate/main.go -action=status

# Seed database
seed:
	go run cmd/migrate/main.go -action=seed

# Database backup
backup:
	@powershell -ExecutionPolicy Bypass -File scripts/backup.ps1

# Database restore
restore:
	@powershell -ExecutionPolicy Bypass -File scripts/restore.ps1

# Database monitor
monitor:
	go run cmd/monitor/main.go

# Database performance report
db-report:
	go run cmd/monitor/main.go -report -output=db_report.json

# Install dependencies
deps:
	go mod tidy
	cd frontend && npm install

# Format code
fmt:
	go fmt ./...
	cd frontend && npm run lint

# Generate API documentation
docs:
	swag init -g cmd/server/main.go