.PHONY: build run-server run-client clean test deps

# Build everything
build:
	@echo "📦 Building Go Chat Server..."
	@go build -o bin/server cmd/server/main.go
	@go build -o bin/client cmd/client/main.go
	@echo "✅ Build complete! Binaries in ./bin/"

# Run the server
run-server:
	@echo "🚀 Starting chat server..."
	@go run cmd/server/main.go

# Run CLI client
run-client:
	@echo "💬 Starting CLI client..."
	@go run cmd/client/main.go

# Install dependencies
deps:
	@echo "📥 Downloading dependencies..."
	@go mod download
	@go mod tidy

# Run tests
test:
	@echo "🧪 Running tests..."
	@go test -v ./...

# Run tests with coverage
test-coverage:
	@echo "📊 Running tests with coverage..."
	@go test -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out

# Run benchmarks
benchmark:
	@echo "⚡ Running benchmarks..."
	@go test -bench=. -benchmem ./...

# Clean build artifacts
clean:
	@echo "🧹 Cleaning build artifacts..."
	@rm -rf bin/
	@rm -f coverage.out
	@echo "✅ Clean complete"

# Format code
fmt:
	@echo "🎨 Formatting code..."
	@go fmt ./...

# Lint code
lint:
	@echo "🔍 Linting code..."
	@golangci-lint run

# Create .env file
init-env:
	@echo "📝 Creating .env file..."
	@cp .env.example .env 2>/dev/null || echo "PORT=8080\nDB_PATH=./chat.db" > .env

# Docker commands
docker-build:
	@echo "🐳 Building Docker image..."
	@docker build -t go-chat-server .

docker-run:
	@echo "🐳 Running Docker container..."
	@docker run -p 8080:8080 go-chat-server

# Development with hot reload (requires air)
dev:
	@echo "🔄 Starting development mode with hot reload..."
	@air

help:
	@echo "Available commands:"
	@echo "  make build        - Build the project"
	@echo "  make run-server   - Run the chat server"
	@echo "  make run-client   - Run CLI client"
	@echo "  make test         - Run tests"
	@echo "  make clean        - Clean build artifacts"
	@echo "  make docker-build - Build Docker image"
	@echo "  make docker-run   - Run Docker container"
