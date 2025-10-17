#!/bin/bash

set -e

echo "🚀 Solo Preneur Kit Services - Bootstrap"
echo "========================================"

# Check if Go is installed
if ! command -v go >/dev/null 2>&1; then
    echo "❌ Go is not installed. Please install Go first."
    echo "💡 Visit: https://golang.org/dl/"
    exit 1
fi

echo "✅ Go $(go version | cut -d' ' -f3) detected"

# Install development tools
echo ""
echo "📦 Installing development tools..."

# Install Air for hot reload
echo "1. Installing Air (hot reload)..."
if ! command -v air >/dev/null 2>&1; then
    go install github.com/air-verse/air@latest
    echo "   ✅ Air installed"
else
    echo "   ✅ Air already installed"
fi

# Install lint tools
echo "2. Installing lint tools..."
if ! command -v staticcheck >/dev/null 2>&1; then
    go install honnef.co/go/tools/cmd/staticcheck@latest
    echo "   ✅ staticcheck installed"
else
    echo "   ✅ staticcheck already installed"
fi

if ! command -v goimports >/dev/null 2>&1; then
    go install golang.org/x/tools/cmd/goimports@latest
    echo "   ✅ goimports installed"
else
    echo "   ✅ goimports already installed"
fi

# Install migrate tool (optional)
echo "3. Installing migrate tool..."
if ! command -v migrate >/dev/null 2>&1; then
    go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
    echo "   ✅ migrate installed"
else
    echo "   ✅ migrate already installed"
fi

# Setup PATH
echo ""
echo "4. Setting up PATH..."
./scripts/bootstrap/setup-path.sh

echo ""
echo "🎉 Bootstrap completed successfully!"
echo ""
echo "Next steps:"
echo "1. Restart your terminal or run: source ~/.bashrc (or ~/.zshrc)"
echo "2. Copy .env.example to .env and configure"
echo "3. Start database: make docker-up"
echo "4. Start development: make dev"
