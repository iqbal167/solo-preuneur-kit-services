#!/bin/bash

BASE_URL="http://localhost:8080/api/v1"

echo "🔐 Testing Improved Auth System"
echo "==============================="

# Test Register with new user
echo "1. Testing Register with new user..."
REGISTER_RESPONSE=$(curl -s -X POST "$BASE_URL/auth/register" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "newuser@example.com",
    "password": "password123",
    "name": "New User"
  }')

echo "Register Response: $REGISTER_RESPONSE"

# Extract tokens using jq if available, otherwise use grep
if command -v jq &> /dev/null; then
    ACCESS_TOKEN=$(echo $REGISTER_RESPONSE | jq -r '.data.access_token // empty')
    REFRESH_TOKEN=$(echo $REGISTER_RESPONSE | jq -r '.data.refresh_token // empty')
else
    ACCESS_TOKEN=$(echo $REGISTER_RESPONSE | grep -o '"access_token":"[^"]*' | cut -d'"' -f4)
    REFRESH_TOKEN=$(echo $REGISTER_RESPONSE | grep -o '"refresh_token":"[^"]*' | cut -d'"' -f4)
fi

echo "Access Token: ${ACCESS_TOKEN:0:50}..."
echo "Refresh Token: ${REFRESH_TOKEN:0:50}..."
echo ""

# Test Login with existing user
echo "2. Testing Login with existing user..."
LOGIN_RESPONSE=$(curl -s -X POST "$BASE_URL/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123"
  }')

echo "Login Response: $LOGIN_RESPONSE"
echo ""

# Test Me endpoint with token from register
if [ ! -z "$ACCESS_TOKEN" ]; then
    echo "3. Testing Me endpoint..."
    ME_RESPONSE=$(curl -s -X GET "$BASE_URL/auth/me" \
      -H "Authorization: Bearer $ACCESS_TOKEN")
    
    echo "Me Response: $ME_RESPONSE"
    echo ""
    
    # Test Refresh Token
    if [ ! -z "$REFRESH_TOKEN" ]; then
        echo "4. Testing Refresh Token..."
        REFRESH_RESPONSE=$(curl -s -X POST "$BASE_URL/auth/refresh" \
          -H "Content-Type: application/json" \
          -d "{\"refresh_token\": \"$REFRESH_TOKEN\"}")
        
        echo "Refresh Response: $REFRESH_RESPONSE"
        echo ""
        
        # Test Logout
        echo "5. Testing Logout..."
        LOGOUT_RESPONSE=$(curl -s -X POST "$BASE_URL/auth/logout" \
          -H "Authorization: Bearer $ACCESS_TOKEN" \
          -H "Content-Type: application/json" \
          -d "{\"refresh_token\": \"$REFRESH_TOKEN\"}")
        
        echo "Logout Response: $LOGOUT_RESPONSE"
        echo ""
        
        # Test using revoked token
        echo "6. Testing with revoked token (should fail)..."
        REVOKED_RESPONSE=$(curl -s -X GET "$BASE_URL/auth/me" \
          -H "Authorization: Bearer $ACCESS_TOKEN")
        
        echo "Revoked Token Response: $REVOKED_RESPONSE"
        echo ""
    fi
fi

echo "✅ Improved auth system tests completed!"
