# Dynamic Fraud Signals

## Overview

Fraud signals are now loaded dynamically from the database at startup. You can add new signals without modifying code.

## Database Schema

### fraud_signals Table
```sql
CREATE TABLE fraud_signals (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    bit_position INT NOT NULL UNIQUE CHECK (bit_position >= 0 AND bit_position < 64),
    description TEXT,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

## How It Works

1. **Startup**: Service loads enabled signals from `fraud_signals` table
2. **Runtime**: Signals are cached in memory for fast access
3. **Bitmask**: Each signal gets a bit position (0-63)
4. **Value**: Calculated as `1 << bit_position`

## Adding New Signals

### Via SQL
```sql
-- Add new signal at bit position 9
INSERT INTO fraud_signals (name, bit_position, description, enabled)
VALUES ('VELOCITY_CHECK', 9, 'Multiple transactions in short time', true);

-- Restart service to load new signal
```

### Via API (Future Enhancement)
```bash
# Create signal endpoint (to be implemented)
curl -X POST http://localhost:8080/admin/signals \
  -d '{
    "name": "VELOCITY_CHECK",
    "bit_position": 9,
    "description": "Multiple transactions in short time",
    "enabled": true
  }'
```

## Viewing Available Signals

### API Endpoint
```bash
curl http://localhost:8080/signals
```

Response:
```json
{
  "signals": [
    {
      "Name": "NEW_DEVICE",
      "BitPosition": 0,
      "Value": 1,
      "Description": "New or unrecognized device"
    },
    {
      "Name": "HIGH_AMOUNT",
      "BitPosition": 1,
      "Value": 2,
      "Description": "Transaction amount > $1000"
    },
    {
      "Name": "VELOCITY_CHECK",
      "BitPosition": 9,
      "Value": 512,
      "Description": "Multiple transactions in short time"
    }
  ],
  "count": 9
}
```

## Default Signals

| Name | Bit Position | Value | Description |
|------|--------------|-------|-------------|
| NEW_DEVICE | 0 | 1 | New or unrecognized device |
| HIGH_AMOUNT | 1 | 2 | Transaction amount > $1000 |
| FOREIGN_IP | 2 | 4 | IP from foreign country |
| RETRY_COUNT | 3 | 8 | Failed attempts > 3 |
| ODD_HOUR | 4 | 16 | Transaction between 2-5 AM |
| BLACKLISTED | 5 | 32 | Email on blacklist |
| VPN_IP | 6 | 64 | VPN detected |
| MULTIPLE_CARDS | 7 | 128 | Multiple cards used |
| SUSPICIOUS_LOCATION | 8 | 256 | Location risk score > 80 |

## Adding Detection Logic

After adding a signal to the database, update `compiler.go`:

```go
// In internal/bitmask/compiler.go

// Add detection logic for new signal
if velocity, ok := event["transaction_velocity"].(float64); ok && velocity > 5 {
    if bit, err := bitmask.NameToBit("VELOCITY_CHECK"); err == nil {
        mask |= bit
    }
}
```

## Best Practices

### 1. Choose Bit Position Carefully
- Use sequential positions (0, 1, 2, ...)
- Reserve positions for future use
- Max 64 signals (0-63)

### 2. Naming Convention
- Use UPPER_SNAKE_CASE
- Be descriptive
- Keep names short

### 3. Enable/Disable Signals
```sql
-- Disable signal without deleting
UPDATE fraud_signals SET enabled = false WHERE name = 'VELOCITY_CHECK';

-- Re-enable
UPDATE fraud_signals SET enabled = true WHERE name = 'VELOCITY_CHECK';
```

### 4. Restart Required
After adding/modifying signals, restart the service to reload.

## Migration from Hardcoded

### Before (Hardcoded)
```go
const (
    BIT_NEW_DEVICE = 1 << 0
    BIT_HIGH_AMOUNT = 1 << 1
    // ... hardcoded constants
)
```

### After (Dynamic)
```go
// Loaded from database at startup
bitmask.LoadSignals(ctx, signalLoader)

// Use same API
bit, err := bitmask.NameToBit("NEW_DEVICE")
```

## Advantages

1. **No Code Changes**: Add signals via SQL
2. **Hot Configuration**: Enable/disable without deployment
3. **Centralized**: Single source of truth in database
4. **Auditable**: Track signal changes in database
5. **Flexible**: Easy to add/remove signals

## Limitations

1. **Restart Required**: New signals need service restart
2. **Max 64 Signals**: Limited by uint64 (64 bits)
3. **Detection Logic**: Still requires code for detection

## Future Enhancements

### 1. Hot Reload
```go
// Reload signals without restart
POST /admin/signals/reload
```

### 2. Signal Management API
```go
POST   /admin/signals      // Create signal
GET    /admin/signals      // List all signals
PUT    /admin/signals/:id  // Update signal
DELETE /admin/signals/:id  // Delete signal
```

### 3. Detection Rules in Database
Store detection logic as expressions:
```sql
CREATE TABLE signal_detectors (
    signal_id INT REFERENCES fraud_signals(id),
    field_name TEXT,
    operator TEXT,
    threshold NUMERIC
);
```

## Example Workflow

### 1. Add New Signal
```sql
INSERT INTO fraud_signals (name, bit_position, description)
VALUES ('ACCOUNT_AGE', 10, 'Account created < 24 hours ago', true);
```

### 2. Add Detection Logic
```go
// In compiler.go
if accountAge, ok := event["account_age_hours"].(float64); ok && accountAge < 24 {
    if bit, err := bitmask.NameToBit("ACCOUNT_AGE"); err == nil {
        mask |= bit
    }
}
```

### 3. Restart Service
```bash
docker-compose restart fraud-engine
```

### 4. Create Rule Using New Signal
```bash
curl -X POST http://localhost:8080/compile-bits \
  -d '{"bit_names": ["ACCOUNT_AGE", "HIGH_AMOUNT"]}'
# Returns: {"mask": 1026}

curl -X POST http://localhost:8080/rules \
  -d '{
    "name": "New Account High Amount",
    "mask": 1026,
    "severity": "high",
    "enabled": true
  }'
```

### 5. Test
```bash
curl -X POST http://localhost:8080/evaluate \
  -d '{
    "event": {
      "amount": 2000,
      "account_age_hours": 12
    }
  }'
```

## Monitoring

### Check Loaded Signals
```bash
# At startup, logs show:
# {"level":"info","msg":"fraud signals loaded","count":10}

# Via API
curl http://localhost:8080/signals
```

### Verify Signal Usage
```bash
# Compile bits to verify signal exists
curl -X POST http://localhost:8080/compile-bits \
  -d '{"bit_names": ["ACCOUNT_AGE"]}'
```

## Troubleshooting

### Signal Not Found
```
Error: unknown bit name: ACCOUNT_AGE
```
**Solution**: Check signal exists and is enabled in database

### Duplicate Bit Position
```
Error: duplicate key value violates unique constraint
```
**Solution**: Use unique bit position (0-63)

### Service Won't Start
```
Error: failed to load fraud signals
```
**Solution**: Check database connectivity and table exists

## Summary

Dynamic signals provide:
- ✅ No code changes for new signals
- ✅ Database-driven configuration
- ✅ Enable/disable without deployment
- ✅ Centralized management
- ✅ Backward compatible API

**Note**: Detection logic still requires code changes in `compiler.go`, but signal definitions are now dynamic.
