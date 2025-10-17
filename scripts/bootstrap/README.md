# Bootstrap Scripts

Setup scripts for development environment.

## 🚀 Quick Start

```bash
# Run complete bootstrap
./scripts/bootstrap/bootstrap.sh
```

## 📋 Individual Scripts

### Environment Checks
```bash
# Check Go installation
./scripts/bootstrap/check-go.sh

# Check Docker installation  
./scripts/bootstrap/check-docker.sh
```

### Tool Installation
```bash
# Install all development tools
./scripts/bootstrap/install-tools.sh
```

## 🛠️ Tools Installed

### Core Development
- **Air** - Hot reload for Go development
- **staticcheck** - Advanced static analysis
- **goimports** - Import formatting and organization

### Database Tools
- **migrate** - Database migration tool

### Optional Tools
- **golangci-lint** - Comprehensive linter (manual install)
- **mockgen** - Mock generation for testing
- **wire** - Dependency injection code generation

## 📋 Requirements

### Go Installation
- **Version**: Go 1.21+ recommended
- **GOPATH**: Must be configured
- **PATH**: Go bin directory should be in PATH

### Docker (Optional)
- **Docker Engine**: For running databases and services
- **Docker Compose**: For orchestrating services

## 🔧 Manual Setup

If bootstrap fails, install manually:

### Go Tools
```bash
go install github.com/air-verse/air@latest
go install honnef.co/go/tools/cmd/staticcheck@latest
go install golang.org/x/tools/cmd/goimports@latest
go install github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

### System Tools
```bash
# golangci-lint
curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh

# Docker (Ubuntu/Debian)
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh
```

## 🚦 Verification

After bootstrap, verify installation:

```bash
# Check tools
air --version
staticcheck --version
goimports --help
migrate --version

# Check project setup
make help
make check
```

## 🐛 Troubleshooting

### Go Tools Not Found
```bash
# Add Go bin to PATH
export PATH=$PATH:$(go env GOPATH)/bin

# Add to shell profile
echo 'export PATH=$PATH:$(go env GOPATH)/bin' >> ~/.bashrc
```

### Permission Issues
```bash
# Fix Go module permissions
sudo chown -R $(whoami) $(go env GOPATH)
sudo chown -R $(whoami) $(go env GOCACHE)
```

### Docker Issues
```bash
# Add user to docker group (Linux)
sudo usermod -aG docker $USER
newgrp docker
```
