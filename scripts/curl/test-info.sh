#!/bin/bash

# Test Info Endpoint
echo "Testing Info Endpoint..."
echo "========================"

curl -X GET \
  -H "Content-Type: application/json" \
  -w "\nStatus: %{http_code}\nTime: %{time_total}s\n" \
  http://localhost:8080/

echo -e "\n"
