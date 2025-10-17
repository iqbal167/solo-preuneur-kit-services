#!/bin/bash

echo "🐳 Checking Docker installation..."
echo "=================================="

# Check if Docker is installed
if ! command -v docker >/dev/null 2>&1; then
    echo "❌ Docker is not installed"
    echo ""
    echo "📥 Installation options:"
    echo ""
    
    # Detect OS
    OS=$(uname -s)
    
    case $OS in
        "Darwin")
            echo "🍎 macOS detected"
            echo "Option 1: Docker Desktop"
            echo "  Download from: https://www.docker.com/products/docker-desktop"
            echo ""
            echo "Option 2: Homebrew"
            echo "  brew install --cask docker"
            ;;
        "Linux")
            echo "🐧 Linux detected"
            echo "Option 1: Official Docker installation"
            echo "  curl -fsSL https://get.docker.com -o get-docker.sh"
            echo "  sudo sh get-docker.sh"
            echo ""
            echo "Option 2: Package manager"
            echo "  # Ubuntu/Debian"
            echo "  sudo apt update && sudo apt install docker.io"
            ;;
        *)
            echo "🖥️  $OS detected"
            echo "Visit: https://docs.docker.com/get-docker/"
            ;;
    esac
    
    echo ""
    echo "After installation, run this script again."
    exit 1
fi

# Docker is installed, check version
DOCKER_VERSION=$(docker --version | cut -d' ' -f3 | sed 's/,//')
echo "✅ Docker $DOCKER_VERSION is installed"

# Check if Docker daemon is running
if ! docker info >/dev/null 2>&1; then
    echo "⚠️  Docker daemon is not running"
    echo "   Start Docker Desktop or run: sudo systemctl start docker"
    exit 1
fi

echo "✅ Docker daemon is running"

# Check Docker Compose
if command -v docker-compose >/dev/null 2>&1; then
    COMPOSE_VERSION=$(docker-compose --version | cut -d' ' -f3 | sed 's/,//')
    echo "✅ Docker Compose $COMPOSE_VERSION is installed"
elif docker compose version >/dev/null 2>&1; then
    COMPOSE_VERSION=$(docker compose version --short)
    echo "✅ Docker Compose $COMPOSE_VERSION is installed (plugin)"
else
    echo "⚠️  Docker Compose not found"
    echo "   Install with: pip install docker-compose"
    echo "   Or use Docker Desktop which includes Compose"
fi

echo ""
echo "🎉 Docker environment check completed!"
