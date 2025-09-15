# Storyblok Go HTMX Makefile

.PHONY: help build run test clean docker-build docker-run

# Default target
help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Build the application
build: ## Build the application binary
	go build -o bin/server ./cmd/server

# Run the application locally
run: ## Run the application locally
	go run ./cmd/server

# Run tests
test: ## Run all tests
	go test -v ./...

# Clean build artifacts
clean: ## Clean build artifacts
	rm -rf bin/
	go clean

# Docker targets (will be implemented in later stages)
docker-build: ## Build Docker image
	@echo "Docker build will be implemented in Stage 3"

docker-run: ## Run application in Docker
	@echo "Docker run will be implemented in Stage 3"

# Development targets
dev: ## Start development server with hot reloading (requires air)
	@echo "Development server will be implemented in Stage 3"

# Code quality
lint: ## Run linting tools (will be implemented in Stage 5)
	@echo "Linting will be implemented in Stage 5"

fmt: ## Format code
	go fmt ./...

# Module management
mod-download: ## Download Go modules
	go mod download

mod-tidy: ## Clean up go.mod
	go mod tidy