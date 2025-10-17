#!/bin/bash

# Pre-commit hook script
echo "Running pre-commit checks..."

# Run tests
echo "1. Running tests..."
if ! make test; then
    echo "❌ Tests failed"
    exit 1
fi

# Run linter
echo "2. Running linter..."
if ! make lint; then
    echo "❌ Linter failed"
    echo "💡 Try running 'make lint-fix' to auto-fix issues"
    exit 1
fi

# Check build
echo "3. Checking build..."
if ! go build ./cmd/main.go; then
    echo "❌ Build failed"
    exit 1
fi

# Clean up build artifact
rm -f main

echo "✅ All pre-commit checks passed!"
exit 0
