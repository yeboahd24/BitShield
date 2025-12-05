# Quick Start Guide

## Prerequisites

- Docker & Docker Compose installed
- Go 1.22+ (for local development)
- Make (optional, for convenience commands)

## Option 1: Docker (Recommended)

### 1. Start all services

```bash
docker-compose up -d
```

This starts:
- PostgreSQL on port 5432
- Redis on port 6379
- fraud-engine on port 8080

### 2. Check service health

```bash
curl http://localhost:8080/health
```

Expected response: `OK`

### 3. Test the API

```bash
# Create a rule
curl -X POST http://localhost:8080/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "High Risk Transaction",
    "mask": 3,
    "severity": "high",
    "description": "High amount from new device",
    "enabled": true
  }'

# Evaluate an event
curl -X POST http://localhost:8080/evaluate \
  -H "Content-Type: application/json" \
  -d '{
    "event": {
      "amount": 1500,
      "device_type": "new"
    }
  }'
```

### 4. View logs

```bash
docker-compose logs -f fraud-engine
```

### 5. Stop services

```bash
docker-compose down
```

## Option 2: Local Development

### 1. Install dependencies

```bash
go mod download
```

### 2. Start PostgreSQL and Redis

```bash
docker-compose up -d postgres redis
```

### 3. Run database migrations

```bash
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/fraudengine?sslmode=disable"
psql $DATABASE_URL -f sql/schema.sql
```

Or using Make:
```bash
make migrate
```

### 4. Run the service

```bash
go run ./cmd/api
```

Or using Make:
```bash
make dev
```

### 5. Run tests

```bash
go test -v ./test/...
```

Or using Make:
```bash
make test
```

## Verify Installation

### Check all endpoints

```bash
# Health
curl http://localhost:8080/health

# Metrics
curl http://localhost:8080/metrics

# List rules (should show sample rules from migration)
curl http://localhost:8080/rules
```

### Run test script (Linux/Mac)

```bash
chmod +x scripts/test-api.sh
./scripts/test-api.sh
```

## Next Steps

1. Read [EXAMPLES.md](EXAMPLES.md) for detailed API usage
2. Read [README.md](README.md) for architecture details
3. Customize fraud detection rules for your use case
4. Add new fraud signals in `internal/bitmask/compiler.go`

## Troubleshooting

### Database connection failed

```bash
# Check PostgreSQL is running
docker-compose ps postgres

# Check connection
psql postgres://postgres:postgres@localhost:5432/fraudengine?sslmode=disable -c "SELECT 1"
```

### Redis connection failed

```bash
# Check Redis is running
docker-compose ps redis

# Test connection
redis-cli -h localhost -p 6379 ping
```

### Port already in use

Change the port in `.env`:
```
PORT=8081
```

Or in docker-compose.yml:
```yaml
ports:
  - "8081:8080"
```

## Configuration

Copy `.env.example` to `.env` and customize:

```bash
cp .env.example .env
```

Key settings:
- `PORT`: HTTP server port
- `DATABASE_URL`: PostgreSQL connection string
- `REDIS_URL`: Redis connection string
- `HOME_COUNTRY`: Default country for FOREIGN_IP detection
- `JWT_SECRET`: Secret for JWT authentication

## Development Workflow

1. Make code changes
2. Run tests: `make test`
3. Build: `make build`
4. Run locally: `make run`
5. Build Docker image: `make docker-build`
6. Deploy: `make docker-up`

## SQLC Code Generation

If you modify SQL queries or schema:

```bash
# Install sqlc (first time)
# See: https://docs.sqlc.dev/en/latest/overview/install.html

# Generate code
make sqlc
```

This regenerates `internal/db/*.go` files.
