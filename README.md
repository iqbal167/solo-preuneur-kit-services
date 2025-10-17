# Solo Preneur Kit Services

A production-ready Go microservices foundation built with Clean Architecture and DDD principles.

> **Portfolio Project**: This project demonstrates technical capabilities in building scalable, production-ready backend systems using modern Go practices and architectural patterns.

## 🎯 Project Highlights

- **Clean Architecture** - Domain-driven design with clear boundaries
- **Modular Monolith** - Easy microservices extraction path  
- **Event-Driven** - Domain events for loose coupling
- **Router Agnostic** - Support for Chi, Gin, Echo
- **Production Ready** - Complete observability, testing, and deployment setup

## 🔐 Authentication System

Complete JWT-based authentication with token revocation:

- **User Registration & Login** - Secure password hashing with bcrypt
- **JWT Tokens** - Access tokens (15min) + Refresh tokens (7 days)
- **Token Revocation** - Database-based refresh token management
- **Protected Routes** - Middleware for route protection
- **User Management** - Profile endpoints and user context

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

# Run migrations
make migrate-up

# Start development server with hot reload
make dev

# Run quality checks
make check
```

## 📁 Project Structure

```
├── cmd/                    # Application entrypoints
├── internal/               # Private application code
│   ├── app/               # Application initialization & wiring
│   ├── config/            # Configuration management
│   ├── database/          # Database connections
│   ├── modules/           # Business modules (DDD)
│   │   ├── auth/          # Authentication module
│   │   │   ├── domain/    # Auth entities & interfaces
│   │   │   ├── service/   # JWT & auth business logic
│   │   │   ├── repository/# Database persistence
│   │   │   └── transport/ # HTTP handlers & middleware
│   │   └── system/        # System health & info
│   └── shared/            # Shared utilities
├── pkg/                   # Public libraries
│   ├── logger/           # Structured logging
│   ├── router/           # Router abstraction
│   ├── server/           # HTTP server
│   └── storage/          # Storage abstraction
├── migrations/           # Database migrations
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
make migrate-up       # Run database migrations
make migrate-down     # Rollback migrations
```

## 🔍 Observability

- **Logging**: Structured JSON logs with slog
- **Tracing**: OpenTelemetry + Tempo + Jaeger
- **Metrics**: Prometheus integration ready
- **Dashboards**: Grafana with pre-configured dashboards

## 🧪 Testing

```bash
./scripts/curl/test-auth-improved.sh  # Test auth endpoints
./scripts/curl/test-health.sh         # Health check
./scripts/curl/test-info.sh           # Info endpoint
```

## 📊 API Endpoints

### System Endpoints
| Endpoint | Method | Description |
|----------|--------|-------------|
| `/` | GET | Application info |
| `/health` | GET | Health check |

### Authentication Endpoints
| Endpoint | Method | Auth | Description |
|----------|--------|------|-------------|
| `/api/v1/auth/register` | POST | - | User registration |
| `/api/v1/auth/login` | POST | - | User login |
| `/api/v1/auth/refresh` | POST | - | Refresh access token |
| `/api/v1/auth/logout` | POST | ✅ | User logout |
| `/api/v1/auth/me` | GET | ✅ | Get user profile |

### Authentication Flow

```bash
# Register new user
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123","name":"User Name"}'

# Login
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}'

# Access protected endpoint
curl -X GET http://localhost:8080/api/v1/auth/me \
  -H "Authorization: Bearer <access_token>"

# Refresh token
curl -X POST http://localhost:8080/api/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token":"<refresh_token>"}'
```

## 🔧 Configuration

Copy `.env.example` to `.env` and configure:

```bash
APP_NAME=solo-preuneur-kit-services
APP_PORT=8080
DB_HOST=localhost
DB_PORT=54321
JWT_SECRET=your-super-secret-jwt-key-change-in-production
```

## 🗄️ Database

### Migrations
```bash
make migrate-up    # Apply migrations
make migrate-down  # Rollback migrations
```

### Schema
- **users** - User accounts with secure password storage
- **refresh_tokens** - JWT refresh token management with revocation

## 🚢 Deployment

```bash
# Build Docker image
docker build -t solo-preneur-kit .

# Run with docker-compose
docker-compose up -d
```

## 🏛️ Architecture Patterns

- **Clean Architecture** - Dependency inversion and separation of concerns
- **Domain-Driven Design** - Business logic encapsulation
- **Repository Pattern** - Data access abstraction
- **Factory Pattern** - Module creation and dependency injection
- **Event-Driven** - Loose coupling via domain events
- **Middleware Pattern** - Cross-cutting concerns (auth, logging)

## 🔒 Security Features

- **Password Hashing** - bcrypt with salt
- **JWT Tokens** - Stateless authentication
- **Token Revocation** - Refresh token blacklisting
- **CORS Protection** - Configurable CORS policies
- **Input Validation** - Request validation with go-playground/validator
- **SQL Injection Protection** - Parameterized queries

## 🤝 Contributing

1. Fork the repository
2. Create feature branch
3. Add tests for new features
4. Ensure all tests pass (`make check`)
5. Submit pull request

## 📄 License

MIT License - see LICENSE file for details

**Portfolio Project**: This project showcases technical capabilities for potential collaboration opportunities.
