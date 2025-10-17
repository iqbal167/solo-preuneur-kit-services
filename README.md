# Solo Preneur Kit Services

A production-ready Go microservices foundation built with Clean Architecture and DDD principles.

## 🏗️ Architecture

- **Clean Architecture** - Domain-driven design with clear boundaries
- **Modular Monolith** - Easy microservices extraction path
- **Event-Driven** - Domain events for loose coupling
- **Router Agnostic** - Support for Chi, Gin, Echo

## 🚀 Quick Start

### Prerequisites
- Go 1.21+ 
- Docker & Docker Compose (optional, for databases)

### Setup
```bash
# Clone repository
git clone <repo>
cd solo-preuneur-kit-services

# Bootstrap development environment
make bootstrap

# Or check environment manually
make check-env
```

### Development
```bash
# Start database
make docker-up

# Start development server with hot reload
make dev

# Run quality checks
make check
```

## 📁 Project Structure

```
├── cmd/                    # Application entrypoints
├── internal/               # Private application code
│   ├── config/            # Configuration management
│   ├── database/          # Database connections
│   ├── modules/           # Business modules (DDD)
│   └── shared/            # Shared utilities
├── pkg/                   # Public libraries
│   ├── app/              # Application initialization
│   ├── logger/           # Structured logging
│   ├── router/           # Router abstraction
│   ├── server/           # HTTP server
│   └── storage/          # Storage abstraction
└── scripts/              # Development tools
```

## 🛠️ Development

```bash
make help              # Show all commands
make dev               # Hot reload development
make test              # Run tests
make build             # Build application
make docker-up         # Start services
make obs-up           # Start observability stack
```

## 🔍 Observability

- **Logging**: Structured JSON logs with slog
- **Tracing**: OpenTelemetry + Tempo + Jaeger
- **Metrics**: Prometheus integration ready
- **Dashboards**: Grafana with pre-configured dashboards

## 🧪 Testing

```bash
./scripts/tools/test-all.sh    # Test all endpoints
./scripts/tools/test-health.sh # Health check
./scripts/tools/test-info.sh   # Info endpoint
```

## 📊 Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/` | GET | Application info |
| `/health` | GET | Health check |

## 🔧 Configuration

Copy `.env.example` to `.env` and configure:

```bash
APP_NAME=solo-preuneur-kit-services
APP_PORT=8080
DB_HOST=localhost
DB_PORT=54321
```

## 🚢 Deployment

```bash
# Build Docker image
docker build -t solo-preneur-kit .

# Run with docker-compose
docker-compose up -d
```

## 🤝 Contributing

1. Fork the repository
2. Create feature branch
3. Add tests for new features
4. Ensure all tests pass
5. Submit pull request

## 📄 License

MIT License - see LICENSE file for details
