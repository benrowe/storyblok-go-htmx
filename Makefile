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

test-race: ## Run tests with race detection
	go test -v -race ./...

test-cover: ## Run tests with coverage
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

test-cover-func: ## Show test coverage by function
	go test -v -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

test-integration: ## Run integration tests
	go test -v -tags=integration ./...

test-short: ## Run tests in short mode (skip integration tests)
	go test -short ./...

bench: ## Run benchmarks
	go test -bench=. -benchmem ./...

bench-compare: ## Run benchmarks and compare with baseline
	go test -bench=. -benchmem -count=10 ./... | tee benchmark.txt

test-all: test test-race test-cover bench ## Run all tests and benchmarks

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
lint: ## Run golangci-lint
	$(shell go env GOPATH)/bin/golangci-lint run

lint-fix: ## Run golangci-lint with auto-fix
	$(shell go env GOPATH)/bin/golangci-lint run --fix

sec: ## Run security scan with gosec
	$(shell go env GOPATH)/bin/gosec ./...

vuln: ## Check for known vulnerabilities
	$(shell go env GOPATH)/bin/govulncheck ./...

precommit-install: ## Install pre-commit hooks
	pre-commit install

precommit: ## Run pre-commit hooks on all files
	pre-commit run --all-files

quality: lint test-race sec ## Run all quality checks

fmt: ## Format code
	go fmt ./...

# Module management
mod-download: ## Download Go modules
	go mod download

mod-tidy: ## Clean up go.mod
	go mod tidy