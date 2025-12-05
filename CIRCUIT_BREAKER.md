# Circuit Breaker Implementation

## Overview

Circuit breakers protect the service from cascading failures when dependencies (database, Redis) become unavailable or slow.

## How It Works

### States

1. **Closed** (Normal)
   - All requests pass through
   - Failures are counted

2. **Open** (Failing)
   - Requests fail immediately without calling dependency
   - Prevents overwhelming failing service
   - Transitions to half-open after timeout (30s)

3. **Half-Open** (Testing)
   - Limited requests (3) allowed through
   - If successful → Closed
   - If failed → Open

### Configuration

```go
Settings:
  Name:        "database" or "redis"
  MaxRequests: 3              // Max requests in half-open
  Interval:    10s            // Stats reset interval
  Timeout:     30s            // Time before half-open
  ReadyToTrip: 60% failure rate with 3+ requests
```

## Protected Operations

### Database (via repo_sqlc.go)
- CreateRule
- GetRuleByID
- ListRules
- UpdateRule
- ListEnabledRules

### Redis (via blacklist.go)
- IsBlacklisted
- Add
- Remove

## Monitoring

### Check Status
```bash
curl http://localhost:8080/circuit-breakers
```

Response:
```json
{
  "circuit_breakers": [
    {"name": "database", "state": "closed"},
    {"name": "redis", "state": "closed"}
  ]
}
```

### States Meaning
- `closed`: Healthy, all requests passing
- `half-open`: Testing recovery
- `open`: Failing, requests blocked

## Testing

### Simulate Database Failure
```bash
# Stop database
docker-compose stop postgres

# Make requests - will fail
curl http://localhost:8080/rules

# Check circuit breaker - should be "open"
curl http://localhost:8080/circuit-breakers

# Restart database
docker-compose start postgres

# Wait 30 seconds for half-open
sleep 30

# Make request - circuit will test and close
curl http://localhost:8080/rules

# Verify closed
curl http://localhost:8080/circuit-breakers
```

### Simulate Redis Failure
```bash
# Stop Redis
docker-compose stop redis

# Evaluate with blacklist check
curl -X POST http://localhost:8080/evaluate \
  -d '{"event": {"email": "test@example.com"}}'

# Circuit breaker will open after failures
curl http://localhost:8080/circuit-breakers
```

## Benefits

1. **Fast Failure**: Requests fail immediately when circuit is open
2. **Prevents Cascading**: Doesn't overwhelm failing dependencies
3. **Auto Recovery**: Automatically tests and recovers
4. **Observability**: Status endpoint shows circuit state

## Behavior Examples

### Scenario 1: Database Goes Down
```
Request 1: DB call fails → Circuit counts failure
Request 2: DB call fails → Circuit counts failure
Request 3: DB call fails → Circuit opens (60% failure rate)
Request 4: Fails immediately (circuit open, no DB call)
...
After 30s: Circuit → half-open
Request N: DB call succeeds → Circuit closes
```

### Scenario 2: Intermittent Failures
```
Request 1: Success
Request 2: Fail
Request 3: Success
Request 4: Fail
Request 5: Success
→ Circuit stays closed (40% failure rate < 60% threshold)
```

## Integration with Existing Code

### Before (No Circuit Breaker)
```go
func (r *Repository) GetByID(ctx context.Context, id int32) (db.FraudRule, error) {
    return r.queries.GetRuleByID(ctx, id)
}
```

### After (With Circuit Breaker)
```go
func (r *Repository) GetByID(ctx context.Context, id int32) (db.FraudRule, error) {
    result, err := circuitbreaker.DBCircuitBreaker.Execute(func() (interface{}, error) {
        return r.queries.GetRuleByID(ctx, id)
    })
    if err != nil {
        return db.FraudRule{}, err
    }
    return result.(db.FraudRule), nil
}
```

## Error Handling

When circuit is open, requests return:
```go
gobreaker.ErrOpenState: "circuit breaker is open"
```

Application should handle gracefully:
- Return cached data if available
- Return degraded response
- Log and alert

## Metrics to Track

1. **Circuit State Changes**
   - Closed → Open: Dependency failing
   - Open → Half-Open: Testing recovery
   - Half-Open → Closed: Recovered
   - Half-Open → Open: Still failing

2. **Time in Open State**
   - Long duration = serious issue

3. **Failure Rate**
   - Track what's causing trips

## Alerts

### Critical
- Circuit open for >5 minutes
- Circuit flapping (open/close repeatedly)

### Warning
- Circuit opened (investigate immediately)
- Failure rate >50%

## Tuning

Adjust settings in `internal/circuitbreaker/circuitbreaker.go`:

```go
// More sensitive (trips faster)
ReadyToTrip: func(counts gobreaker.Counts) bool {
    return counts.Requests >= 2 && failureRatio >= 0.5
}

// Less sensitive (more tolerant)
ReadyToTrip: func(counts gobreaker.Counts) bool {
    return counts.Requests >= 5 && failureRatio >= 0.8
}

// Faster recovery
Timeout: 15 * time.Second

// Slower recovery
Timeout: 60 * time.Second
```

## Best Practices

1. **Monitor Circuit State**: Set up alerts
2. **Log State Changes**: Track when/why circuits open
3. **Graceful Degradation**: Return cached data when circuit open
4. **Test Regularly**: Simulate failures in staging
5. **Tune Thresholds**: Adjust based on actual failure patterns

## Production Considerations

- Circuit breakers add ~10μs overhead per call
- Memory usage: ~1KB per circuit breaker
- No external dependencies
- Thread-safe (uses sync.Mutex internally)

## Summary

Circuit breakers are now protecting:
- ✅ All database operations
- ✅ All Redis operations
- ✅ Automatic recovery
- ✅ Observable via /circuit-breakers endpoint

The service will now fail fast and recover automatically when dependencies have issues.
