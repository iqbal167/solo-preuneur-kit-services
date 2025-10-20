#!/bin/bash

echo "🚀 Generating 10 unique user registrations..."

# Kill any existing app
pkill -f "go run cmd/main.go" || true
sleep 2

# Start app
go run cmd/main.go &
APP_PID=$!
sleep 3

# Generate unique timestamp
TIMESTAMP=$(date +%s)

# Generate 10 users
for i in {1..10}; do
  EMAIL="user${TIMESTAMP}${i}@example.com"
  
  RESPONSE=$(curl -s -X POST http://localhost:8080/api/v1/auth/register \
    -H "Content-Type: application/json" \
    -d "{\"email\":\"$EMAIL\",\"password\":\"password123\",\"name\":\"User $i\"}")
  
  echo "✅ User $i: $EMAIL - $RESPONSE"
  sleep 0.5
done

echo -e "\n⏳ Waiting for traces to be processed..."
sleep 5

echo -e "\n🔍 Checking traces in Tempo..."
curl -s "http://localhost:3200/api/search/tags" | jq .

echo -e "\n📊 Searching for traces..."
curl -s "http://localhost:3200/api/search?limit=20" | jq .

# Cleanup
kill $APP_PID 2>/dev/null || true
echo -e "\n✅ Done!"
