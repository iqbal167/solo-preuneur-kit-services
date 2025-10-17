#!/bin/bash

set -e

echo "🛠️  Installing Development Tools"
echo "================================"

# Check Go first
if ! command -v go >/dev/null 2>&1; then
    echo "❌ Go not found. Run ./check-go.sh first."
    exit 1
fi

# Function to install Go tool
install_tool() {
    local tool_name=$1
    local tool_package=$2
    local tool_description=$3
    
    echo "Installing $tool_name ($tool_description)..."
    
    if command -v "$tool_name" >/dev/null 2>&1; then
        echo "  ✅ $tool_name already installed"
        return
    fi
    
    echo "  📦 Installing $tool_package..."
    if go install "$tool_package"; then
        echo "  ✅ $tool_name installed successfully"
    else
        echo "  ❌ Failed to install $tool_name"
        return 1
    fi
}

echo ""
echo "📦 Installing tools..."

# Core development tools
install_tool "air" "github.com/air-verse/air@latest" "Hot reload for Go"
install_tool "staticcheck" "honnef.co/go/tools/cmd/staticcheck@latest" "Static analysis"
install_tool "goimports" "golang.org/x/tools/cmd/goimports@latest" "Import formatter"

# Database tools
install_tool "migrate" "github.com/golang-migrate/migrate/v4/cmd/migrate@latest" "Database migrations"

# Optional tools
echo ""
echo "🔧 Optional tools (install manually if needed):"
echo "  golangci-lint: curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh"
echo "  mockgen:       go install github.com/golang/mock/mockgen@latest"
echo "  wire:          go install github.com/google/wire/cmd/wire@latest"

echo ""
echo "🎉 Tool installation completed!"
echo ""
echo "📋 Installed tools:"
command -v air >/dev/null 2>&1 && echo "  ✅ air ($(air --version 2>/dev/null || echo 'installed'))"
command -v staticcheck >/dev/null 2>&1 && echo "  ✅ staticcheck ($(staticcheck --version 2>/dev/null || echo 'installed'))"
command -v goimports >/dev/null 2>&1 && echo "  ✅ goimports (installed)"
command -v migrate >/dev/null 2>&1 && echo "  ✅ migrate ($(migrate -version 2>/dev/null || echo 'installed'))"
