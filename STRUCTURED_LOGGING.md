# Structured Logging with Zap

## Overview

The service uses Uber's Zap library for high-performance structured logging with JSON output in production and human-readable output in development.

## Configuration

### Environment Variable
```bash
ENVIRONMENT=production  # JSON output
ENVIRONMENT=development # Console output (default)
```

### Initialization
Logger is initialized in `cmd/api/main.go`:
```go
logger.Init(cfg.Environment)
defer logger.Sync()
```

## Log Levels

- **Info**: Normal operations (startup, connections, requests)
- **Warn**: Warnings (fraud detected, cache issues)
- **Error**: Errors (connection failures, invalid data)
- **Fatal**: Critical errors (exits application)

## Usage Examples

### Basic Logging
```go
import (
    "github.com/you/fraud-engine/internal/logger"
    "go.uber.org/zap"
)

logger.Log.Info("operation completed")
logger.Log.Warn("potential issue detected")
logger.Log.Error("operation failed")
```

### With Fields
```go
logger.Log.Info("request completed",
    zap.String("request_id", "req-123"),
    zap.Duration("duration", time.Since(start)),
    zap.Int("status_code", 200),
)
```

### Error Logging
```go
if err != nil {
    logger.Log.Error("database query failed",
        zap.Error(err),
        zap.String("query", "SELECT * FROM rules"),
    )
}
```

### Fraud Detection
```go
logger.Log.Warn("fraud rules triggered",
    zap.String("trace_id", traceID),
    zap.Int("triggered_count", len(rules)),
    zap.Int("risk_score", score),
    zap.String("risk_level", "high"),
)
```

## Output Formats

### Development (Console)
```
2024-01-01T12:00:00.123Z  INFO  request completed
  request_id: req-20240101120000
  method: POST
  path: /evaluate
  duration: 2.3ms
```

### Production (JSON)
```json
{
  "level": "info",
  "ts": 1704067200.123,
  "caller": "handlers/evaluate.go:45",
  "msg": "request completed",
  "request_id": "req-20240101120000",
  "method": "POST",
  "path": "/evaluate",
  "duration": 0.0023
}
```

## Logged Events

### Application Lifecycle
```go
// Startup
logger.Log.Info("starting fraud-engine",
    zap.String("environment", "production"),
    zap.String("port", "8080"),
)

// Shutdown
logger.Log.Info("shutting down server")
logger.Log.Info("server exited")
```

### Database Operations
```go
// Connection
logger.Log.Info("connected to database")

// Errors
logger.Log.Error("failed to connect to database",
    zap.Error(err),
)
```

### Redis Operations
```go
// Connection
logger.Log.Info("connected to Redis")

// Cache operations
logger.Log.Info("loaded rules into cache",
    zap.Int("count", 42),
)

// Invalidation
logger.Log.Info("received cache invalidation message")
```

### HTTP Requests
```go
// Request start
logger.Log.Info("request started",
    zap.String("request_id", "req-123"),
    zap.String("method", "POST"),
    zap.String("path", "/evaluate"),
    zap.String("remote_addr", "192.168.1.1"),
)

// Request complete
logger.Log.Info("request completed",
    zap.String("request_id", "req-123"),
    zap.Duration("duration", 2*time.Millisecond),
)
```

### Fraud Detection
```go
// Rules triggered
logger.Log.Warn("fraud rules triggered",
    zap.String("trace_id", "txn-456"),
    zap.Int("triggered_count", 3),
    zap.Int("risk_score", 150),
    zap.String("risk_level", "critical"),
)
```

### Circuit Breaker
```go
// State changes (can be added)
logger.Log.Warn("circuit breaker opened",
    zap.String("name", "database"),
    zap.Int("failures", 5),
)
```

## Best Practices

### 1. Use Structured Fields
```go
// Good
logger.Log.Info("user action",
    zap.String("user_id", userID),
    zap.String("action", "login"),
)

// Bad
logger.Log.Info(fmt.Sprintf("User %s performed login", userID))
```

### 2. Include Context
```go
logger.Log.Error("operation failed",
    zap.Error(err),
    zap.String("operation", "create_rule"),
    zap.String("rule_name", name),
)
```

### 3. Use Appropriate Levels
- Info: Normal operations
- Warn: Unexpected but handled
- Error: Failures requiring attention
- Fatal: Unrecoverable errors

### 4. Don't Log Sensitive Data
```go
// Bad - logs password
logger.Log.Info("user login",
    zap.String("email", email),
    zap.String("password", password), // DON'T DO THIS
)

// Good
logger.Log.Info("user login",
    zap.String("email", email),
)
```

## Log Aggregation

### Production Setup

1. **JSON Output**: Logs are in JSON format
2. **Stdout/Stderr**: All logs go to stdout
3. **Collection**: Use log aggregation tool

### Recommended Tools
- **ELK Stack**: Elasticsearch + Logstash + Kibana
- **Splunk**: Enterprise log management
- **DataDog**: Cloud-based monitoring
- **CloudWatch**: AWS native logging

### Docker Logging
```yaml
# docker-compose.yml
services:
  fraud-engine:
    logging:
      driver: "json-file"
      options:
        max-size: "10m"
        max-file: "3"
```

## Querying Logs

### Find Fraud Events
```bash
# JSON logs
cat logs.json | jq 'select(.msg == "fraud rules triggered")'

# With risk score > 100
cat logs.json | jq 'select(.risk_score > 100)'
```

### Find Errors
```bash
cat logs.json | jq 'select(.level == "error")'
```

### Request Duration Analysis
```bash
cat logs.json | jq 'select(.msg == "request completed") | .duration' | sort -n
```

## Performance

### Benchmarks
- **Throughput**: 1M+ logs/sec
- **Latency**: <1μs per log
- **Memory**: Minimal allocation

### Zero Allocation
Zap uses zero-allocation techniques:
```go
// Reuses buffers
logger.Log.Info("message",
    zap.String("key", value), // No allocation
)
```

## Migration from log.Printf

### Before
```go
log.Printf("[%s] Request completed in %v", requestID, duration)
```

### After
```go
logger.Log.Info("request completed",
    zap.String("request_id", requestID),
    zap.Duration("duration", duration),
)
```

## Testing

### In Tests
```go
// Use test logger
import "go.uber.org/zap/zaptest"

func TestSomething(t *testing.T) {
    logger.Log = zaptest.NewLogger(t)
    // Test code
}
```

## Monitoring & Alerts

### Key Metrics from Logs
1. **Error Rate**: Count of error-level logs
2. **Fraud Detection Rate**: Count of "fraud rules triggered"
3. **Request Latency**: Duration field from request logs
4. **Circuit Breaker Events**: State change logs

### Alert Examples
```
Alert: High Error Rate
Condition: error_count > 100 in 5 minutes
Action: Page on-call engineer

Alert: Fraud Spike
Condition: fraud_triggered_count > 1000 in 1 minute
Action: Notify security team
```

## Summary

Structured logging provides:
- ✅ Machine-readable JSON output
- ✅ Easy log aggregation and querying
- ✅ High performance (zero allocation)
- ✅ Consistent format across service
- ✅ Rich context with structured fields
- ✅ Production and development modes

All log statements have been migrated from `log.Printf` to structured logging with appropriate fields and levels.
