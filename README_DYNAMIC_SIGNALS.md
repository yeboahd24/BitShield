# Dynamic Fraud Signals - Quick Guide

## What Changed?

Fraud signals are now **loaded from database** instead of hardcoded constants. You can add new signals without modifying code.

## Adding a New Signal

### 1. Insert into Database
```sql
INSERT INTO fraud_signals (name, bit_position, description, enabled)
VALUES ('ACCOUNT_AGE', 10, 'Account created < 24 hours ago', true);
```

### 2. Add Detection Logic (compiler.go)
```go
// In internal/bitmask/compiler.go, add:
if accountAge, ok := event["account_age_hours"].(float64); ok && accountAge < 24 {
    if bit, err := NameToBit("ACCOUNT_AGE"); err == nil {
        mask |= bit
    }
}
```

### 3. Restart Service
```bash
docker-compose restart fraud-engine
```

### 4. Use the Signal
```bash
# Create rule with new signal
curl -X POST http://localhost:8080/compile-bits \
  -d '{"bit_names": ["ACCOUNT_AGE", "HIGH_AMOUNT"]}'

# Evaluate event
curl -X POST http://localhost:8080/evaluate \
  -d '{"event": {"amount": 2000, "account_age_hours": 12}}'
```

## View Available Signals

```bash
curl http://localhost:8080/signals
```

Response:
```json
{
  "signals": [
    {"Name": "NEW_DEVICE", "BitPosition": 0, "Value": 1},
    {"Name": "HIGH_AMOUNT", "BitPosition": 1, "Value": 2},
    {"Name": "ACCOUNT_AGE", "BitPosition": 10, "Value": 1024}
  ],
  "count": 10
}
```

## Benefits

- ✅ No code changes for signal definitions
- ✅ Enable/disable signals via database
- ✅ Centralized signal management
- ✅ Auditable changes

## Limitations

- Restart required after adding signals
- Detection logic still needs code changes
- Max 64 signals (bit positions 0-63)

See `DYNAMIC_SIGNALS.md` for complete documentation.
