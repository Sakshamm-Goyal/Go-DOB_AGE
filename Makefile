.PHONY: build run test clean docker-up docker-down sqlc migrate

# Build the application
build:
	go build -o server ./cmd/server

# Run the application locally
run:
	go run ./cmd/server

# Run tests
test:
	go test -v ./...

# Run tests with coverage
test-cover:
	go test -cover ./...

# Clean build artifacts
clean:
	rm -f server
	go clean

# Generate SQLC code
sqlc:
	sqlc generate

# Start Docker containers
docker-up:
	docker-compose up --build -d

# Stop Docker containers
docker-down:
	docker-compose down

# View Docker logs
docker-logs:
	docker-compose logs -f

# Rebuild and restart Docker containers
docker-restart: docker-down docker-up

# Run database migrations (requires psql)
migrate:
	psql -d users_db -f db/migrations/000001_create_users_table.up.sql

# Rollback database migrations
migrate-down:
	psql -d users_db -f db/migrations/000001_create_users_table.down.sql

# Format code
fmt:
	go fmt ./...

# Lint code (requires golangci-lint)
lint:
	golangci-lint run

# Download dependencies
deps:
	go mod download
	go mod tidy

# Show help
help:
	@echo "Available targets:"
	@echo "  build         - Build the application"
	@echo "  run           - Run the application locally"
	@echo "  test          - Run tests"
	@echo "  test-cover    - Run tests with coverage"
	@echo "  clean         - Clean build artifacts"
	@echo "  sqlc          - Generate SQLC code"
	@echo "  docker-up     - Start Docker containers"
	@echo "  docker-down   - Stop Docker containers"
	@echo "  docker-logs   - View Docker logs"
	@echo "  docker-restart- Rebuild and restart Docker"
	@echo "  migrate       - Run database migrations"
	@echo "  migrate-down  - Rollback migrations"
	@echo "  fmt           - Format code"
	@echo "  lint          - Lint code"
	@echo "  deps          - Download dependencies"
