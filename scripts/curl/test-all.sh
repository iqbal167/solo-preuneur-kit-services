#!/bin/bash

# Test All System Endpoints
echo "Testing All System Endpoints..."
echo "==============================="
echo ""

# Test Info Endpoint
echo "1. Info Endpoint (GET /)"
echo "------------------------"
curl -X GET \
  -H "Content-Type: application/json" \
  -w "\nStatus: %{http_code} | Time: %{time_total}s\n" \
  http://localhost:8080/

echo -e "\n"

# Test Health Endpoint  
echo "2. Health Endpoint (GET /health)"
echo "--------------------------------"
curl -X GET \
  -H "Content-Type: application/json" \
  -w "\nStatus: %{http_code} | Time: %{time_total}s\n" \
  http://localhost:8080/health

echo -e "\nTesting completed!"
