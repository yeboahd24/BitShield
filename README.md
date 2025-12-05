# Fraud Engine - High-Performance Rule-Based Fraud Detection

A production-ready Go microservice implementing fraud detection using bitmask matching for high-performance rule evaluation.

## 🎉 NEW: Angular Frontend Included!

This fraud engine now comes with a complete Angular frontend dashboard! 

**Quick Start:**
```bash
make setup && make start
```
**Then visit:** http://localhost:4200 🚀

**Features:**
- 🏠 Dashboard with system health overview
- 🔍 Fraud evaluation with sample scenarios  
- ⚙️ Rules management interface
- 🏥 Real-time health monitoring
- 📊 Visual risk scoring and results

See [QUICK_START.md](QUICK_START.md) for detailed frontend instructions.

## Features

- **Bitmask-based fraud detection**: Compile events to bitmasks and evaluate against rules using bitwise operations
- **REST API**: JSON endpoints for evaluation, rule management, and utilities
- **PostgreSQL storage**: SQLC-generated type-safe database access
- **Redis caching**: In-memory cache with Redis-based invalidation across instances
- **Prometheus metrics**: Built-in observability with evaluation metrics
- **Clean architecture**: Handlers → Services → Repositories pattern
- **Docker support**: Full docker-compose setup with PostgreSQL and Redis

## Architecture

```
Event → Compiler → Bitmask → Evaluator → Rules Cache → Result
                                ↓
                          PostgreSQL (SQLC)
                                ↓
                          Redis (Invalidation)
```

## Quick Start

### Prerequisites

- Go 1.22+
- Docker & Docker Compose
- PostgreSQL 15
- Redis 7
- SQLC (for code generation)

### Local Development

1. **Clone and setup**:
```bash
git clone <repo>
cd fraud-engine
cp .env.example .env
```

2. **Start dependencies**:
```bash
make docker-up
```

3. **Generate SQLC code** (first time):
```bash
# Install sqlc: https://docs.sqlc.dev/en/latest/overview/install.html
make sqlc
```

4. **Run migrations**:
```bash
make migrate
# Or manually:
# psql postgres://postgres:postgres@localhost:5432/fraudengine?sslmode=disable -f sql/schema.sql
```

5. **Run the service**:
```bash
make dev
# Or: make build && make run
```

The service will start on `http://localhost:8080`

### Docker Deployment

```bash
make docker-build
make docker-up
```

## API Endpoints

### Health Check
```bash
curl http://localhost:8080/health
```

### Evaluate Event
```bash
curl -X POST http://localhost:8080/evaluate \
  -H "Content-Type: application/json" \
  -d '{
    "trace_id": "trace-123",
    "event": {
      "amount": 1500,
      "device_type": "new",
      "country": "RU",
      "failed_attempts": 5,
      "email": "user@example.com",
      "timestamp": "2024-01-15T03:30:00Z"
    }
  }'
```

Response:
```json
{
  "event_mask": 15,
  "triggered": [
    {
      "id": 1,
      "name": "High Amount New Device",
      "severity": "high",
      "description": "Transaction over $1000 from new device"
    }
  ],
  "risk_score": 100,
  "risk_level": "critical"
}
```

### Create Rule
```bash
curl -X POST http://localhost:8080/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Suspicious Pattern",
    "mask": 12,
    "severity": "high",
    "score": 75,
    "description": "Foreign IP with retry attempts",
    "enabled": true
  }'
```

### List Rules
```bash
# All rules
curl http://localhost:8080/rules

# Only enabled rules
curl http://localhost:8080/rules?enabled=true

# With pagination
curl "http://localhost:8080/rules?limit=10&offset=0"
```

### Get Rule by ID
```bash
curl http://localhost:8080/rules/1
```

### Update Rule
```bash
curl -X PUT http://localhost:8080/rules/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Updated Rule",
    "mask": 15,
    "severity": "critical",
    "score": 100,
    "description": "Updated description",
    "enabled": false
  }'
```

### Compile Bit Names to Mask
```bash
curl -X POST http://localhost:8080/compile-bits \
  -H "Content-Type: application/json" \
  -d '{
    "bit_names": ["NEW_DEVICE", "HIGH_AMOUNT", "FOREIGN_IP"]
  }'
```

Response:
```json
{
  "mask": 7,
  "bit_names": ["NEW_DEVICE", "HIGH_AMOUNT", "FOREIGN_IP"]
}
```

### Invalidate Cache
```bash
curl -X POST http://localhost:8080/cache/invalidate
```

### Metrics
```bash
curl http://localhost:8080/metrics
```

## Bitmask Signals

| Bit Name | Value | Description |
|----------|-------|-------------|
| NEW_DEVICE | 1 | New or unrecognized device |
| HIGH_AMOUNT | 2 | Transaction amount > $1000 |
| FOREIGN_IP | 4 | IP from foreign country |
| RETRY_COUNT | 8 | Failed attempts > 3 |
| ODD_HOUR | 16 | Transaction between 2-5 AM |
| BLACKLISTED | 32 | Email on blacklist |
| VPN_IP | 64 | VPN detected |
| MULTIPLE_CARDS | 128 | Multiple cards used |

## Event Schema

```json
{
  "amount": 1500.0,           // Transaction amount
  "device_type": "new",       // "new" or "known"
  "new_device": true,         // Alternative boolean flag
  "country": "US",            // ISO country code
  "failed_attempts": 5.0,     // Number of failed attempts
  "email": "user@example.com",// User email
  "timestamp": "2024-01-15T03:30:00Z", // RFC3339 timestamp
  "vpn_detected": true,       // VPN flag
  "ip_type": "vpn",          // Alternative: "vpn" or "residential"
  "card_count": 3.0          // Number of cards used
}
```

## Rule Matching Logic

Rules use bitmask matching for high performance:

```go
// A rule triggers if ALL its required bits are present in the event
if eventMask & ruleMask == ruleMask {
    // Rule triggered
}
```

Example:
- Event has bits: `NEW_DEVICE | HIGH_AMOUNT | FOREIGN_IP` = 7 (binary: 0111)
- Rule requires: `NEW_DEVICE | HIGH_AMOUNT` = 3 (binary: 0011)
- Match: `7 & 3 = 3` ✓ Rule triggers

## Dynamic Scoring System

Each rule has a configurable `score` field that determines its risk contribution:

```json
{
  "name": "High Risk Pattern",
  "mask": 7,
  "severity": "high", 
  "score": 85,
  "description": "Custom scoring for this client"
}
```

**Benefits:**
- **Client-specific**: Each organization can define their own risk scoring
- **Flexible**: No hardcoded severity mappings
- **Granular**: Use any score value (0-1000+) for fine-tuned risk assessment

**Risk Level Calculation:**
- Total score = Sum of all triggered rule scores
- Risk levels: `critical` (≥100), `high` (≥70), `medium` (≥30), `low` (>0), `none` (0)

## Testing

```bash
# Run all tests
make test

# Run specific test
go test -v ./test/bitmask/
go test -v ./test/evaluator/
```

## Configuration

Environment variables (see `.env.example`):

- `PORT`: HTTP server port (default: 8080)
- `DATABASE_URL`: PostgreSQL connection string
- `REDIS_URL`: Redis connection string (optional)
- `JWT_SECRET`: Secret for JWT validation
- `HOME_COUNTRY`: Default home country for FOREIGN_IP detection

## Development

### Adding New Fraud Signals

1. Add bit constant in `internal/bitmask/bitnames.go`:
```go
const BIT_NEW_SIGNAL uint64 = 1 << 8
```

2. Update maps in `bitnames.go`

3. Add detection logic in `internal/bitmask/compiler.go`:
```go
if condition {
    mask |= BIT_NEW_SIGNAL
}
```

4. Add tests in `test/bitmask/compiler_test.go`

### SQLC Code Generation

After modifying SQL queries or schema:

```bash
make sqlc
```

This generates type-safe Go code in `internal/db/`

## Performance Considerations

- **Bitmask evaluation**: O(1) per rule check using bitwise AND
- **In-memory cache**: Rules cached in memory, no DB hit per evaluation
- **Redis pub/sub**: Cache invalidation across multiple instances
- **Connection pooling**: PostgreSQL connection pool configured

## Security

- JWT authentication middleware (placeholder - implement full validation)
- SQL injection protection via SQLC parameterized queries
- Input validation on all endpoints
- Rate limiting recommended for production (not included)

## Monitoring

Prometheus metrics exposed at `/metrics`:
- `evaluations_total`: Total evaluations
- `evaluations_failed`: Failed evaluations
- `evaluation_duration_ms`: Evaluation latency histogram

## License

MIT
