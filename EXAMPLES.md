# API Examples

## Setup

Start the service:
```bash
make docker-up
# Wait for services to be healthy
# Service will be available at http://localhost:8080
```

## 1. Create a Rule

Create a rule that triggers when both HIGH_AMOUNT and NEW_DEVICE bits are set:

```bash
curl -X POST http://localhost:8080/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "High Amount New Device",
    "mask": 3,
    "severity": "high",
    "description": "Transaction over $1000 from new device",
    "enabled": true
  }'
```

Response:
```json
{
  "id": 1,
  "name": "High Amount New Device",
  "mask": 3,
  "severity": "high",
  "description": "Transaction over $1000 from new device",
  "enabled": true,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": null
}
```

## 2. Compile Bit Names to Mask

Helper endpoint to convert human-readable bit names to a numeric mask:

```bash
curl -X POST http://localhost:8080/compile-bits \
  -H "Content-Type: application/json" \
  -d '{
    "bit_names": ["NEW_DEVICE", "HIGH_AMOUNT"]
  }'
```

Response:
```json
{
  "mask": 3,
  "bit_names": ["NEW_DEVICE", "HIGH_AMOUNT"]
}
```

Bit values reference:
- NEW_DEVICE = 1
- HIGH_AMOUNT = 2
- FOREIGN_IP = 4
- RETRY_COUNT = 8
- ODD_HOUR = 16
- BLACKLISTED = 32
- VPN_IP = 64
- MULTIPLE_CARDS = 128

## 3. Evaluate an Event

### Example 1: Clean Transaction (No Fraud)

```bash
curl -X POST http://localhost:8080/evaluate \
  -H "Content-Type: application/json" \
  -d '{
    "trace_id": "txn-001",
    "event": {
      "amount": 50,
      "device_type": "known",
      "country": "US",
      "email": "john@example.com"
    }
  }'
```

Response:
```json
{
  "event_mask": 0,
  "triggered": [],
  "risk_score": 0,
  "risk_level": "none"
}
```

### Example 2: High Amount from New Device

```bash
curl -X POST http://localhost:8080/evaluate \
  -H "Content-Type: application/json" \
  -d '{
    "trace_id": "txn-002",
    "event": {
      "amount": 1500,
      "device_type": "new",
      "country": "US",
      "email": "jane@example.com"
    }
  }'
```

Response:
```json
{
  "event_mask": 3,
  "triggered": [
    {
      "id": 1,
      "name": "High Amount New Device",
      "severity": "high",
      "description": "Transaction over $1000 from new device"
    }
  ],
  "risk_score": 70,
  "risk_level": "high"
}
```

### Example 3: Multiple Fraud Signals

```bash
curl -X POST http://localhost:8080/evaluate \
  -H "Content-Type: application/json" \
  -d '{
    "trace_id": "txn-003",
    "event": {
      "amount": 2500,
      "device_type": "new",
      "country": "RU",
      "failed_attempts": 5,
      "email": "fraud@example.com",
      "timestamp": "2024-01-15T03:30:00Z",
      "vpn_detected": true,
      "card_count": 3
    }
  }'
```

Response:
```json
{
  "event_mask": 255,
  "triggered": [
    {
      "id": 1,
      "name": "High Amount New Device",
      "severity": "high"
    },
    {
      "id": 2,
      "name": "Foreign IP with Retries",
      "severity": "medium"
    },
    {
      "id": 3,
      "name": "Blacklisted User",
      "severity": "critical"
    },
    {
      "id": 4,
      "name": "VPN with Multiple Cards",
      "severity": "high"
    }
  ],
  "risk_score": 270,
  "risk_level": "critical"
}
```

## 4. List Rules

### All Rules
```bash
curl http://localhost:8080/rules
```

### Only Enabled Rules
```bash
curl http://localhost:8080/rules?enabled=true
```

### With Pagination
```bash
curl "http://localhost:8080/rules?limit=10&offset=0"
```

## 5. Get Single Rule

```bash
curl http://localhost:8080/rules/1
```

## 6. Update Rule

```bash
curl -X PUT http://localhost:8080/rules/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "High Amount New Device (Updated)",
    "mask": 3,
    "severity": "critical",
    "description": "Updated: Transaction over $1000 from new device",
    "enabled": true
  }'
```

## 7. Disable a Rule

```bash
curl -X PUT http://localhost:8080/rules/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "High Amount New Device",
    "mask": 3,
    "severity": "high",
    "description": "Transaction over $1000 from new device",
    "enabled": false
  }'
```

## 8. Invalidate Cache

Force reload of enabled rules cache:

```bash
curl -X POST http://localhost:8080/cache/invalidate
```

Response:
```json
{
  "status": "cache invalidated"
}
```

## 9. Health Check

```bash
curl http://localhost:8080/health
```

Response:
```
OK
```

## 10. Prometheus Metrics

```bash
curl http://localhost:8080/metrics
```

Response includes:
```
# HELP evaluations_total Total number of fraud evaluations
# TYPE evaluations_total counter
evaluations_total 42

# HELP evaluations_failed Total number of failed evaluations
# TYPE evaluations_failed counter
evaluations_failed 0

# HELP evaluation_duration_ms Evaluation duration in milliseconds
# TYPE evaluation_duration_ms histogram
...
```

## Advanced: Creating Complex Rules

### Rule: Foreign IP + High Amount + VPN
```bash
# First, get the mask value
curl -X POST http://localhost:8080/compile-bits \
  -H "Content-Type: application/json" \
  -d '{
    "bit_names": ["FOREIGN_IP", "HIGH_AMOUNT", "VPN_IP"]
  }'
# Returns: {"mask": 70}

# Create the rule
curl -X POST http://localhost:8080/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Foreign VPN High Amount",
    "mask": 70,
    "severity": "critical",
    "description": "High amount transaction from foreign VPN",
    "enabled": true
  }'
```

### Rule: Blacklisted User (Any Activity)
```bash
curl -X POST http://localhost:8080/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Blacklisted User Activity",
    "mask": 32,
    "severity": "critical",
    "description": "Any activity from blacklisted user",
    "enabled": true
  }'
```

## Testing Workflow

1. **Create rules** for different fraud patterns
2. **Use compile-bits** to calculate mask values
3. **Evaluate events** to test detection
4. **Monitor metrics** at /metrics endpoint
5. **Update rules** based on false positives/negatives
6. **Invalidate cache** after rule changes (automatic on create/update)

## Event Field Reference

| Field | Type | Description | Triggers |
|-------|------|-------------|----------|
| amount | float | Transaction amount | HIGH_AMOUNT if > 1000 |
| device_type | string | "new" or "known" | NEW_DEVICE if "new" |
| new_device | bool | Device is new | NEW_DEVICE if true |
| country | string | ISO country code | FOREIGN_IP if != HOME_COUNTRY |
| failed_attempts | float | Failed login attempts | RETRY_COUNT if > 3 |
| email | string | User email | BLACKLISTED if contains "fraud"/"scam" |
| timestamp | string | RFC3339 timestamp | ODD_HOUR if 2-5 AM |
| vpn_detected | bool | VPN detected | VPN_IP if true |
| ip_type | string | "vpn" or other | VPN_IP if "vpn" |
| card_count | float | Number of cards | MULTIPLE_CARDS if > 1 |
