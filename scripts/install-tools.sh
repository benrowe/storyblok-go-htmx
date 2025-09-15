#!/bin/bash

# Install Code Quality Tools for Storyblok Go HTMX

set -e

echo "🔧 Installing code quality tools..."

# Install golangci-lint
if ! command -v golangci-lint &> /dev/null; then
    echo "📦 Installing golangci-lint..."
    curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(go env GOPATH)/bin v1.54.2
else
    echo "✅ golangci-lint already installed"
fi

# Install gosec
if ! command -v gosec &> /dev/null; then
    echo "📦 Installing gosec..."
    go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest
else
    echo "✅ gosec already installed"
fi

# Install govulncheck
if ! command -v govulncheck &> /dev/null; then
    echo "📦 Installing govulncheck..."
    go install golang.org/x/vuln/cmd/govulncheck@latest
else
    echo "✅ govulncheck already installed"
fi

# Install pre-commit (if Python is available)
if command -v python3 &> /dev/null || command -v python &> /dev/null; then
    if ! command -v pre-commit &> /dev/null; then
        echo "📦 Installing pre-commit..."
        if command -v pip3 &> /dev/null; then
            pip3 install pre-commit
        elif command -v pip &> /dev/null; then
            pip install pre-commit
        else
            echo "⚠️  pip not found. Please install pre-commit manually: https://pre-commit.com/"
        fi
    else
        echo "✅ pre-commit already installed"
    fi
else
    echo "⚠️  Python not found. Please install pre-commit manually: https://pre-commit.com/"
fi

echo ""
echo "🎉 Code quality tools installation complete!"
echo ""
echo "Next steps:"
echo "1. Run 'make precommit-install' to install pre-commit hooks"
echo "2. Run 'make lint' to run linting"
echo "3. Run 'make quality' to run all quality checks"
echo ""
echo "Available quality commands:"
echo "  make lint           - Run golangci-lint"
echo "  make lint-fix       - Run golangci-lint with auto-fix"
echo "  make sec            - Run security scan"
echo "  make vuln           - Check for vulnerabilities"
echo "  make precommit      - Run pre-commit hooks"
echo "  make quality        - Run all quality checks"
echo ""