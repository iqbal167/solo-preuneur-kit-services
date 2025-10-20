#!/bin/bash

echo "🚀 Starting trace generation..."
echo "📊 Traces will be sent to Tempo via OpenTelemetry Collector"
echo ""

# Get script directory and project root
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"

# Start the application in background
echo "Starting application..."
cd "$PROJECT_ROOT"
make dev &
APP_PID=$!

# Wait for app to start
sleep 10

echo "Generating traces..."
for i in {1..20}; do
    echo "Trace batch $i/20"
    
    # Health check
    curl -s http://localhost:8080/health > /dev/null
    
    # Home page
    curl -s http://localhost:8080/ > /dev/null
    
    # Auth endpoints
    curl -s -X POST http://localhost:8080/api/v1/auth/register \
        -H "Content-Type: application/json" \
        -d "{\"email\":\"user$i@test.com\",\"password\":\"password123\",\"name\":\"User $i\"}" > /dev/null
    
    curl -s -X POST http://localhost:8080/api/v1/auth/login \
        -H "Content-Type: application/json" \
        -d "{\"email\":\"user$i@test.com\",\"password\":\"password123\"}" > /dev/null
    
    sleep 2
done

echo ""
echo "✅ Trace generation completed!"
echo ""
echo "🔗 View traces in:"
echo "📊 Grafana Tempo: http://localhost:3000"
echo "🔍 Jaeger UI: http://localhost:16686"
echo ""
echo "🛑 Stopping application..."
kill $APP_PID 2>/dev/null || true
