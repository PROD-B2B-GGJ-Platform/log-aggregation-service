# Log Aggregation Service

Centralized log aggregation service using Grafana Loki for the B2B Platform.

## Version
10.0.0.1

## Technology Stack
- Go 1.21
- Grafana Loki
- Kubernetes
- Prometheus (metrics)

## Features

### Implemented (MVP)
- ✅ Log ingestion API
- ✅ Log query API (LogQL support)
- ✅ Log streaming endpoint
- ✅ Service health checks
- ✅ Log validation and labeling

### Not Implemented
- ❌ Kubernetes log collector
- ❌ Loki client integration (using mocks)
- ❌ Log retention policies
- ❌ Advanced filtering
- ❌ Log archival to S3
- ❌ Full-text search

## Installation

```bash
go mod download
go build -o bin/log-aggregation-service cmd/server/main.go
```

## Running

```bash
./bin/log-aggregation-service
```

Or with environment variables:

```bash
SERVER_ADDRESS=:8100 \
LOKI_URL=http://loki:3100 \
DEBUG=true \
./bin/log-aggregation-service
```

## API Endpoints

### Health Check
```http
GET /health
```

### Ingest Logs
```http
POST /api/v1/logs/ingest
Content-Type: application/json

[
  {
    "timestamp": "2024-01-01T00:00:00Z",
    "service": "api-gateway",
    "level": "info",
    "message": "Request processed",
    "labels": {
      "env": "production",
      "pod": "api-gateway-abc123"
    },
    "environment": "production"
  }
]
```

### Query Logs
```http
GET /api/v1/logs/query?query={service="api-gateway"}&start=2024-01-01T00:00:00Z&end=2024-01-02T00:00:00Z&limit=100
```

### Stream Logs
```http
GET /api/v1/logs/stream?query={level="error"}
```

Returns Server-Sent Events (SSE) stream.

## Configuration

| Environment Variable | Default | Description |
|---------------------|---------|-------------|
| SERVER_ADDRESS | :8100 | Server bind address |
| LOKI_URL | http://loki:3100 | Loki server URL |
| DEBUG | false | Enable debug logging |

## Docker

```bash
docker build -t log-aggregation-service:10.0.0.1 -f docker/Dockerfile .
docker run -p 8100:8100 log-aggregation-service:10.0.0.1
```

## Kubernetes

```bash
kubectl apply -f k8s/
```

## Port
8100

## License
Proprietary - GoGrabJob B2B Platform

