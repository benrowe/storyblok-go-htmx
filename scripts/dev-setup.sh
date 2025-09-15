#!/bin/bash

# Development Setup Script for Storyblok Go HTMX

set -e

echo "🚀 Setting up Storyblok Go HTMX development environment..."

# Check if Docker is installed
if ! command -v docker &> /dev/null; then
    echo "❌ Docker is not installed. Please install Docker first."
    exit 1
fi

# Check if Docker Compose is installed
if ! command -v docker-compose &> /dev/null; then
    echo "❌ Docker Compose is not installed. Please install Docker Compose first."
    exit 1
fi

# Create .env file if it doesn't exist
if [ ! -f .env ]; then
    echo "📝 Creating .env file from template..."
    cp .env.template .env
    echo "⚠️  Please update .env with your actual Storyblok credentials"
else
    echo "✅ .env file already exists"
fi

# Create necessary directories
echo "📁 Creating necessary directories..."
mkdir -p tmp
mkdir -p bin
mkdir -p web/static/dist
mkdir -p web/templates

# Download Go dependencies
echo "📦 Downloading Go dependencies..."
go mod download

# Install Air for local development (optional)
if command -v go &> /dev/null; then
    echo "⚡ Installing Air for hot reloading..."
    go install github.com/cosmtrek/air@latest
else
    echo "⚠️  Go not found. Air will only be available in Docker container."
fi

echo ""
echo "🎉 Development environment setup complete!"
echo ""
echo "Next steps:"
echo "1. Update your .env file with Storyblok credentials"
echo "2. Run 'make dev' to start the development server with Docker"
echo "   Or run 'make dev-local' for local development (requires Air)"
echo ""
echo "Available commands:"
echo "  make help          - Show all available commands"
echo "  make dev           - Start development server in Docker"
echo "  make dev-local     - Start development server locally"
echo "  make docker-build  - Build Docker image"
echo "  make test          - Run tests"
echo ""