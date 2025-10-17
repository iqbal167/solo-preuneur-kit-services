# Grafana Configuration

Unified observability dashboard with datasources and pre-configured dashboards.

## 📁 Files

- `grafana-datasources.yaml` - Loki, Tempo, Jaeger datasources
- `grafana-dashboards.yaml` - Dashboard provisioning config
- `dashboards/` - Pre-built dashboard JSON files

## 🔗 Datasources

### Loki (Logs)
- **URL**: http://loki:3100
- **Features**: Log correlation with traces

### Tempo (Traces)
- **URL**: http://tempo:3200
- **Features**: Distributed tracing, service maps

### Jaeger (Traces UI)
- **URL**: http://jaeger:16686
- **Features**: Trace visualization, performance analysis

## 📊 Dashboards

### Application Logs
- Log volume over time
- Error rate monitoring
- Log level distribution

### Distributed Tracing
- Request flow visualization
- Service dependency graph
- Performance bottlenecks

## 🚀 Access

- **URL**: http://localhost:3000
- **Username**: admin
- **Password**: admin
