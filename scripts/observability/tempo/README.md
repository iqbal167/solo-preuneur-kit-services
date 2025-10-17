# Tempo Configuration

Distributed tracing backend for OpenTelemetry traces.

## 📁 Files

- `tempo-config.yaml` - Tempo server configuration

## 🔧 Configuration

### Receivers
- **OTLP gRPC**: Port 4317
- **OTLP HTTP**: Port 4318

### Storage
- **Backend**: Local filesystem (development)
- **Path**: `/tmp/tempo/traces`
- **Retention**: 1h

### Features
- Metrics generation
- Service graphs
- Span metrics
- Prometheus integration

## 🚀 Access

- **URL**: http://localhost:3200
- **Health**: http://localhost:3200/ready

## 📊 Integration

### Go Application
```go
import "go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"

// Configure OTLP exporter
exporter, _ := otlptracegrpc.New(
    context.Background(),
    otlptracegrpc.WithEndpoint("http://localhost:4317"),
    otlptracegrpc.WithInsecure(),
)
```

### Query Examples
```bash
# Search traces by service
curl "http://localhost:3200/api/search?service=solo-preneur-kit-services"

# Get trace by ID
curl "http://localhost:3200/api/traces/{trace-id}"
```
