# OpenTelemetry Collector Configuration

Trace collection and processing pipeline.

## 📁 Files

- `otel-collector-config.yaml` - Collector configuration

## 🔧 Configuration

### Receivers
- **OTLP gRPC**: Port 4317
- **OTLP HTTP**: Port 4318

### Processors
- **Batch**: 1024 spans per batch
- **Memory Limiter**: 128MB limit

### Exporters
- **Tempo**: http://tempo:4317
- **Jaeger**: http://jaeger:4317

## 🚀 Access

- **Health**: http://localhost:13133

## 📊 Pipeline

```
Application → OTLP → Collector → Tempo/Jaeger
```

### Go Integration
```go
import "go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"

// Send traces to collector
exporter, _ := otlptracegrpc.New(
    context.Background(),
    otlptracegrpc.WithEndpoint("http://localhost:4317"),
    otlptracegrpc.WithInsecure(),
)
```
