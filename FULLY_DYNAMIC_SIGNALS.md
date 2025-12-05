# Fully Dynamic Fraud Signals

## Overview

Both signal **definitions** AND **detection logic** are now stored in the database. Add new signals with zero code changes!

## How It Works

1. **Signal Definition**: Stored in `fraud_signals` table
2. **Detection Rules**: Stored in `signal_detectors` table
3. **Evaluation**: Dynamic rule engine evaluates detectors at runtime

## Adding a New Signal (No Code Required!)

### Example: Add "ACCOUNT_AGE" Signal

```sql
-- 1. Create the signal
INSERT INTO fraud_signals (name, bit_position, description, enabled)
VALUES ('ACCOUNT_AGE', 10, 'Account created < 24 hours ago', true);

-- 2. Add detection rule
INSERT INTO signal_detectors (signal_id, field_name, operator, threshold_numeric, enabled)
SELECT id, 'account_age_hours', '<', 24, true 
FROM fraud_signals 
WHERE name = 'ACCOUNT_AGE';

-- 3. Restart service
-- That's it! No code changes needed.
```

### Test It

```bash
# Restart service
docker-compose restart fraud-engine

# Create rule using new signal
curl -X POST http://localhost:8080/compile-bits \
  -d '{"bit_names": ["ACCOUNT_AGE", "HIGH_AMOUNT"]}'

# Evaluate event
curl -X POST http://localhost:8080/evaluate \
  -d '{
    "event": {
      "amount": 2000,
      "account_age_hours": 12
    }
  }'
```

## Detection Operators

| Operator | Description | Example |
|----------|-------------|---------|
| `>` | Greater than | `amount > 1000` |
| `<` | Less than | `account_age < 24` |
| `>=` | Greater or equal | `score >= 80` |
| `<=` | Less or equal | `attempts <= 3` |
| `=` | Equals | `device_type = 'new'` |
| `!=` | Not equals | `country != 'US'` |
| `contains` | String contains | `email contains 'fraud'` |

## Examples

### Numeric Comparison
```sql
-- High transaction amount
INSERT INTO signal_detectors (signal_id, field_name, operator, threshold_numeric)
SELECT id, 'amount', '>', 1000 FROM fraud_signals WHERE name = 'HIGH_AMOUNT';
```

### String Comparison
```sql
-- New device
INSERT INTO signal_detectors (signal_id, field_name, operator, threshold_text)
SELECT id, 'device_type', '=', 'new' FROM fraud_signals WHERE name = 'NEW_DEVICE';
```

### Boolean Check
```sql
-- VPN detected
INSERT INTO signal_detectors (signal_id, field_name, operator, threshold_text)
SELECT id, 'vpn_detected', '=', 'true' FROM fraud_signals WHERE name = 'VPN_IP';
```

### Multiple Detectors (OR Logic)
```sql
-- VPN can be detected two ways
INSERT INTO signal_detectors (signal_id, field_name, operator, threshold_text)
SELECT id, 'vpn_detected', '=', 'true' FROM fraud_signals WHERE name = 'VPN_IP';

INSERT INTO signal_detectors (signal_id, field_name, operator, threshold_text)
SELECT id, 'ip_type', '=', 'vpn' FROM fraud_signals WHERE name = 'VPN_IP';
```

## Real-World Examples

### 1. Velocity Check
```sql
-- Signal
INSERT INTO fraud_signals (name, bit_position, description)
VALUES ('VELOCITY_CHECK', 11, 'Multiple transactions in short time', true);

-- Detector
INSERT INTO signal_detectors (signal_id, field_name, operator, threshold_numeric)
SELECT id, 'transaction_count_1h', '>', 5 FROM fraud_signals WHERE name = 'VELOCITY_CHECK';
```

### 2. Large Withdrawal
```sql
-- Signal
INSERT INTO fraud_signals (name, bit_position, description)
VALUES ('LARGE_WITHDRAWAL', 12, 'Withdrawal over $5000', true);

-- Detector
INSERT INTO signal_detectors (signal_id, field_name, operator, threshold_numeric)
SELECT id, 'withdrawal_amount', '>', 5000 FROM fraud_signals WHERE name = 'LARGE_WITHDRAWAL';
```

### 3. Suspicious Email Domain
```sql
-- Signal
INSERT INTO fraud_signals (name, bit_position, description)
VALUES ('SUSPICIOUS_EMAIL', 13, 'Email from suspicious domain', true);

-- Detector
INSERT INTO signal_detectors (signal_id, field_name, operator, threshold_text)
SELECT id, 'email', 'contains', 'tempmail' FROM fraud_signals WHERE name = 'SUSPICIOUS_EMAIL';
```

### 4. Weekend Transaction
```sql
-- Signal
INSERT INTO fraud_signals (name, bit_position, description)
VALUES ('WEEKEND_TXN', 14, 'Transaction on weekend', true);

-- Detector (requires day_of_week field in event)
INSERT INTO signal_detectors (signal_id, field_name, operator, threshold_text)
SELECT id, 'day_of_week', '=', 'Saturday' FROM fraud_signals WHERE name = 'WEEKEND_TXN';

INSERT INTO signal_detectors (signal_id, field_name, operator, threshold_text)
SELECT id, 'day_of_week', '=', 'Sunday' FROM fraud_signals WHERE name = 'WEEKEND_TXN';
```

## Special Signals (Still Hardcoded)

Some signals require complex logic and remain hardcoded:

- **FOREIGN_IP**: Compares country against HOME_COUNTRY config
- **ODD_HOUR**: Parses timestamp and checks hour range
- **BLACKLISTED**: Checks Redis blacklist

All other signals use dynamic detectors.

## Managing Detectors

### View Detectors
```sql
SELECT 
    fs.name,
    sd.field_name,
    sd.operator,
    sd.threshold_numeric,
    sd.threshold_text,
    sd.enabled
FROM fraud_signals fs
JOIN signal_detectors sd ON fs.id = sd.signal_id
WHERE fs.name = 'HIGH_AMOUNT';
```

### Update Detector
```sql
-- Change threshold
UPDATE signal_detectors 
SET threshold_numeric = 2000
WHERE signal_id = (SELECT id FROM fraud_signals WHERE name = 'HIGH_AMOUNT')
AND field_name = 'amount';
```

### Disable Detector
```sql
UPDATE signal_detectors 
SET enabled = false
WHERE id = 123;
```

### Delete Detector
```sql
DELETE FROM signal_detectors WHERE id = 123;
```

## Complete Workflow

### 1. Add Signal + Detector
```sql
-- Create signal
INSERT INTO fraud_signals (name, bit_position, description)
VALUES ('CROSS_BORDER', 15, 'Transaction crosses borders', true)
RETURNING id;

-- Add detector (use returned id)
INSERT INTO signal_detectors (signal_id, field_name, operator, threshold_text)
VALUES (15, 'is_cross_border', '=', 'true', true);
```

### 2. Restart Service
```bash
docker-compose restart fraud-engine
```

### 3. Verify Signal Loaded
```bash
curl http://localhost:8080/signals | jq '.signals[] | select(.Name == "CROSS_BORDER")'
```

### 4. Create Rule
```bash
curl -X POST http://localhost:8080/rules \
  -d '{
    "name": "Cross Border High Amount",
    "mask": 32770,
    "severity": "high",
    "enabled": true
  }'
```

### 5. Test
```bash
curl -X POST http://localhost:8080/evaluate \
  -d '{
    "event": {
      "amount": 3000,
      "is_cross_border": "true"
    }
  }'
```

## Benefits

✅ **Zero Code Changes**: Add signals via SQL only  
✅ **Dynamic Detection**: Rules evaluated at runtime  
✅ **Multiple Detectors**: OR logic for complex signals  
✅ **Easy Updates**: Change thresholds without deployment  
✅ **Auditable**: All changes tracked in database  

## Limitations

1. **Restart Required**: Service must restart to load new signals
2. **Simple Logic**: Only supports basic comparisons (no AND/complex expressions)
3. **Special Cases**: Some signals (FOREIGN_IP, ODD_HOUR, BLACKLISTED) still hardcoded

## Future Enhancements

### 1. Hot Reload
```bash
POST /admin/signals/reload  # Reload without restart
```

### 2. Complex Expressions
```sql
-- Support AND/OR logic
CREATE TABLE detector_groups (
    id SERIAL PRIMARY KEY,
    signal_id INT,
    logic_operator TEXT CHECK (logic_operator IN ('AND', 'OR'))
);
```

### 3. Custom Functions
```sql
-- Support custom evaluation functions
ALTER TABLE signal_detectors ADD COLUMN function_name TEXT;
-- e.g., 'is_weekend', 'is_business_hours', 'distance_from_home'
```

## Migration Guide

### Before (Hardcoded)
```go
// In compiler.go
if amount, ok := event["amount"].(float64); ok && amount > 1000 {
    mask |= BIT_HIGH_AMOUNT
}
```

### After (Dynamic)
```sql
-- In database
INSERT INTO signal_detectors (signal_id, field_name, operator, threshold_numeric)
SELECT id, 'amount', '>', 1000 FROM fraud_signals WHERE name = 'HIGH_AMOUNT';
```

No Go code changes needed!

## Summary

The fraud detection system is now **fully dynamic**:

- ✅ Signal definitions in database
- ✅ Detection rules in database  
- ✅ Add new signals with SQL only
- ✅ Update thresholds without code
- ✅ Enable/disable signals dynamically

**You can now add fraud signals without touching code!**
