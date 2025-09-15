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

# Docker targets
docker-build: ## Build Docker image for development
	docker-compose build

docker-run: ## Run application in Docker with hot reloading
	docker-compose up

docker-stop: ## Stop Docker containers
	docker-compose down

docker-clean: ## Clean up Docker containers and images
	docker-compose down --rmi all --volumes --remove-orphans

# Development targets
dev: docker-run ## Start development server with hot reloading in Docker

dev-local: ## Start development server locally (requires air)
	air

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