# Loki Configuration

Log aggregation and storage for the observability stack.

## 📁 Files

- `loki-config.yaml` - Loki server configuration

## 🔧 Configuration

### Storage
- **Backend**: Filesystem (development)
- **Path**: `/loki/chunks`
- **Retention**: 168h (7 days)

### Schema
- **Version**: v13
- **Index**: TSDB
- **Period**: 24h

### Features
- Volume-enabled queries
- Results caching
- Old sample rejection

## 🚀 Access

- **URL**: http://localhost:3100
- **Health**: http://localhost:3100/ready

## 📊 Usage

### Query Examples
```logql
# All logs
{job="fluentbit"}

# Error logs only
{job="fluentbit"} |= "ERROR"

# Logs from specific service
{service_name="solo-preneur-kit-services"}
```
