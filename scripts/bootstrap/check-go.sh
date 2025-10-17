#!/bin/bash

echo "🔍 Checking Go installation..."
echo "=============================="

# Check if Go is installed
if ! command -v go >/dev/null 2>&1; then
    echo "❌ Go is not installed"
    echo ""
    echo "📥 Installation options:"
    echo ""
    
    # Detect OS
    OS=$(uname -s)
    ARCH=$(uname -m)
    
    case $OS in
        "Darwin")
            echo "🍎 macOS detected"
            echo "Option 1: Homebrew"
            echo "  brew install go"
            echo ""
            echo "Option 2: Official installer"
            echo "  Download from: https://golang.org/dl/"
            ;;
        "Linux")
            echo "🐧 Linux detected"
            echo "Option 1: Package manager"
            echo "  # Ubuntu/Debian"
            echo "  sudo apt update && sudo apt install golang-go"
            echo ""
            echo "  # CentOS/RHEL"
            echo "  sudo yum install golang"
            echo ""
            echo "Option 2: Official installer"
            echo "  Download from: https://golang.org/dl/"
            ;;
        *)
            echo "🖥️  $OS detected"
            echo "Download from: https://golang.org/dl/"
            ;;
    esac
    
    echo ""
    echo "After installation, run this script again."
    exit 1
fi

# Go is installed, check version
GO_VERSION=$(go version | cut -d' ' -f3)
echo "✅ Go $GO_VERSION is installed"

# Check Go version compatibility
GO_VERSION_NUM=$(echo $GO_VERSION | sed 's/go//' | cut -d'.' -f1,2)
REQUIRED_VERSION="1.21"

if [ "$(printf '%s\n' "$REQUIRED_VERSION" "$GO_VERSION_NUM" | sort -V | head -n1)" = "$REQUIRED_VERSION" ]; then
    echo "✅ Go version is compatible (>= $REQUIRED_VERSION)"
else
    echo "⚠️  Go version $GO_VERSION_NUM is older than required $REQUIRED_VERSION"
    echo "   Consider upgrading for best compatibility"
fi

# Check GOPATH and GOROOT
echo ""
echo "📂 Go environment:"
echo "   GOROOT: $(go env GOROOT)"
echo "   GOPATH: $(go env GOPATH)"
echo "   GOOS:   $(go env GOOS)"
echo "   GOARCH: $(go env GOARCH)"

# Check if Go bin is in PATH
GO_BIN_PATH="$(go env GOPATH)/bin"
if [[ ":$PATH:" == *":$GO_BIN_PATH:"* ]]; then
    echo "✅ Go bin directory is in PATH"
else
    echo "⚠️  Go bin directory not in PATH"
    echo "   Add this to your shell profile:"
    echo "   export PATH=\$PATH:$GO_BIN_PATH"
fi

echo ""
echo "🎉 Go environment check completed!"
