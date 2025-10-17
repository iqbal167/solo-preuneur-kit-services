# Development Tools

Collection of development and quality assurance tools.

## 🔍 Code Quality Tools

### Linting

```bash
# Install lint tools
make install-lint

# Run linter checks
make lint

# Auto-fix formatting issues
make lint-fix

# Run all quality checks (lint + test)
make check
```

### Pre-commit Checks

```bash
# Run pre-commit validation
make pre-commit

# Or run the script directly
./scripts/tools/pre-commit.sh
```

## 🛠️ Quality Checks

### Linter Checks
- **Format**: `gofmt` validation
- **Imports**: `go mod tidy` validation  
- **Vet**: `go vet` static analysis
- **Staticcheck**: Advanced static analysis (optional)

### Pre-commit Validation
1. Run all tests
2. Run linter checks
3. Verify build success

## 🚀 Bootstrap Tools

See `scripts/bootstrap/` for environment setup tools:

```bash
# Complete environment setup
make bootstrap

# Check environment
make check-env
```

## 🧪 API Testing

See `scripts/curl/` for API testing scripts:

```bash
# Test all endpoints
./scripts/curl/test-all.sh
```
