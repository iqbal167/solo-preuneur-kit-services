# Observability Stack Configuration

Complete observability stack with logging, tracing, and monitoring.

## 📁 Structure

```
observability/
├── grafana/           # Grafana dashboards and datasources
│   ├── grafana-datasources.yaml
│   ├── grafana-dashboards.yaml
│   └── dashboards/
├── loki/              # Loki log aggregation
│   └── loki-config.yaml
├── fluent-bit/        # Log collection and parsing
│   ├── fluent-bit.conf
│   └── parsers.conf
├── tempo/             # Distributed tracing
│   └── tempo-config.yaml
└── otel-collector/    # OpenTelemetry collector
    └── otel-collector-config.yaml
```

## 🚀 Stack Components

### **Logging Stack**
- **Loki** - Log aggregation and storage
- **Fluent Bit** - Log collection and forwarding
- **Grafana** - Log visualization and dashboards

### **Tracing Stack**
- **Tempo** - Distributed tracing backend
- **OpenTelemetry Collector** - Trace collection and processing
- **Grafana** - Trace visualization

### **Monitoring Stack**
- **Grafana** - Unified observability dashboard
- **Datasource Integration** - Logs ↔ Traces correlation

## 🛠️ Usage

### Start Observability Stack
```bash
# Start all observability services
make obs-up

# View logs
make obs-logs

# Stop services
make obs-down
```

### Access Services
- **Grafana**: http://localhost:3000 (admin/admin)
- **Loki**: http://localhost:3100
- **Tempo**: http://localhost:3200

## 🔗 Integration

### Application Integration
```go
// Add to your Go application:
import "go.opentelemetry.io/otel"

// Configure tracing
tracer := otel.Tracer("solo-preneur-kit-services")

// Configure logging
logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
```

### Docker Compose Integration
```yaml
# Reference in docker-compose-observability.yml:
volumes:
  - ./scripts/observability/grafana:/etc/grafana/provisioning
  - ./scripts/observability/loki:/etc/loki
  - ./scripts/observability/tempo:/etc/tempo
```

## 📊 Features

### **Log Correlation**
- Trace ID injection in logs
- Log-to-trace navigation in Grafana
- Structured JSON logging

### **Distributed Tracing**
- Request flow visualization
- Performance bottleneck identification
- Service dependency mapping

### **Unified Dashboards**
- Application metrics
- Infrastructure monitoring
- Custom business metrics
