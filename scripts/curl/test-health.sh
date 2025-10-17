#!/bin/bash

# Test Health Endpoint
echo "Testing Health Endpoint..."
echo "=========================="

curl -X GET \
  -H "Content-Type: application/json" \
  -w "\nStatus: %{http_code}\nTime: %{time_total}s\n" \
  http://localhost:8080/health

echo -e "\n"
