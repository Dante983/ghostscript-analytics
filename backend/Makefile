.PHONY: help migrate migrate-status migrate-rollback build run test clean

# Default target
help:
	@echo "🚀 Ghostscript Analytics - Available Commands"
	@echo "============================================="
	@echo ""
	@echo "Database Migrations:"
	@echo "  make migrate             - Run all pending MySQL migrations"
	@echo "  make migrate-status      - Show MySQL migration status"
	@echo "  make migrate-rollback    - Rollback last batch of MySQL migrations"
	@echo "  make init-clickhouse     - Initialize ClickHouse tables"
	@echo "  make migrate-clickhouse  - Run ClickHouse migrations (add UTM columns)"
	@echo ""
	@echo "Development:"
	@echo "  make build           - Build the application"
	@echo "  make run             - Run the server"
	@echo "  make test            - Run tests"
	@echo "  make clean           - Clean build artifacts"
	@echo ""
	@echo "Examples:"
	@echo "  make migrate         # Run migrations"
	@echo "  make migrate-status  # Check migration status"

# Database migrations
migrate:
	@echo "🔄 Running database migrations..."
	@go run cmd/migrate/main.go

migrate-status:
	@echo "📊 Migration status:"
	@go run cmd/migrate/main.go -command status

migrate-rollback:
	@echo "🔄 Rolling back last migration batch..."
	@go run cmd/migrate/main.go -command rollback

init-clickhouse:
	@echo "📊 Initializing ClickHouse tables..."
	@./scripts/init_clickhouse.sh

migrate-clickhouse:
	@echo "🔄 Running ClickHouse migrations..."
	@echo "Adding UTM columns to page_views table..."
	@clickhouse-client --query "$$(cat migrations/007_add_utm_columns_to_clickhouse.sql)" || echo "⚠️  Run manually: clickhouse-client --query \"\$$(cat migrations/007_add_utm_columns_to_clickhouse.sql)\""

# Build and run
build:
	@echo "🔨 Building application..."
	@go build -o bin/server cmd/server/main.go

run:
	@echo "🚀 Starting server..."
	@go run cmd/server/main.go

# Testing
test:
	@echo "🧪 Running tests..."
	@go test ./... -v

# Clean up
clean:
	@echo "🧹 Cleaning build artifacts..."
	@rm -rf bin/
	@go clean

# Production build
build-prod:
	@echo "🔨 Building production binary..."
	@CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/server cmd/server/main.go

# Docker build
docker-build:
	@echo "🐳 Building Docker image..."
	@docker build -t ghostscript-analytics .

# Docker run
docker-run:
	@echo "🐳 Running Docker container..."
	@docker run -p 8080:8080 ghostscript-analytics

# Database operations
db-reset:
	@echo "⚠️  WARNING: This will reset the database!"
	@echo "Are you sure? [y/N] "
	@read -p "" confirm && if [ "$$confirm" = "y" ] || [ "$$confirm" = "Y" ]; then \
		echo "🔄 Resetting database..."; \
		go run cmd/migrate/main.go -command rollback; \
		go run cmd/migrate/main.go; \
	else \
		echo "Database reset cancelled."; \
	fi

# Development helpers
dev-setup:
	@echo "🚀 Setting up development environment..."
	@go mod download
	@go mod tidy
	@make migrate
	@make init-clickhouse
	@echo "✅ Development environment ready!"

# Check dependencies
deps-check:
	@echo "🔍 Checking dependencies..."
	@go mod verify
	@go mod tidy
	@echo "✅ Dependencies are up to date"

# Format code
fmt:
	@echo "🎨 Formatting code..."
	@go fmt ./...
	@echo "✅ Code formatted"

# Lint code
lint:
	@echo "🔍 Linting code..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not found. Install with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
	fi
