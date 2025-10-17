# Fluent Bit Configuration

Log collection and forwarding to Loki.

## 📁 Files

- `fluent-bit.conf` - Main configuration
- `parsers.conf` - Log parsing rules

## 🔧 Configuration

### Input
- **Forward**: Port 24224
- **Buffer**: 6MB max

### Parsers
- **slog**: Go structured logging (JSON)
- **docker**: Docker container logs
- **json**: Generic JSON logs

### Output
- **Target**: Loki (http://loki:3100)
- **Format**: JSON
- **Labels**: job, service, container

## 🚀 Usage

### Send Logs to Fluent Bit
```bash
# Docker logging driver
--log-driver=fluentd --log-opt fluentd-address=localhost:24224

# Direct TCP
echo '{"message":"test"}' | nc localhost 24224
```

### Health Check
- **URL**: http://localhost:2020
- **Metrics**: http://localhost:2020/api/v1/metrics
