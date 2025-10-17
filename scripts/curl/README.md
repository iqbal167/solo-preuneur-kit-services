# API Testing Scripts

Collection of curl scripts to test API endpoints.

## 🧪 Usage

Make sure the server is running on `http://localhost:8080` before running these scripts.

### Individual Tests

```bash
# Test info endpoint
./scripts/curl/test-info.sh

# Test health endpoint  
./scripts/curl/test-health.sh
```

### All Tests

```bash
# Test all endpoints
./scripts/curl/test-all.sh
```

## 📊 Available Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/` | GET | Application info |
| `/health` | GET | Health check |

## 📋 Expected Responses

### Info Endpoint (`/`)
```json
{
  "status": "success",
  "data": {
    "app_name": "solo-preuneur-kit-services",
    "version": "1.0.0"
  }
}
```

### Health Endpoint (`/health`)
```json
{
  "status": "healthy",
  "timestamp": "2025-10-18T00:15:47Z",
  "services": {
    "database": "healthy"
  }
}
```

## 🔧 Customization

### Change Base URL
```bash
# Edit scripts to use different URL
BASE_URL="http://localhost:3000"
curl -X GET $BASE_URL/health
```

### Add Authentication
```bash
# Add headers for authentication
curl -X GET \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  http://localhost:8080/health
```
