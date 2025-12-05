# SQLC Integration for Dynamic Signals

## Current State

The signal loader currently uses a manual query that matches the SQLC query definition. After running `make sqlc`, you can replace it with the generated code.

## SQLC Queries Defined

### In `sql/queries/signals.sql`:

```sql
-- name: ListSignalsWithDetectors :many
SELECT 
    fs.id as signal_id,
    fs.name,
    fs.bit_position,
    fs.description,
    sd.id as detector_id,
    sd.field_name,
    sd.operator,
    sd.threshold_numeric,
    sd.threshold_text
FROM fraud_signals fs
LEFT JOIN signal_detectors sd ON fs.id = sd.signal_id AND sd.enabled = TRUE
WHERE fs.enabled = TRUE
ORDER BY fs.bit_position, sd.id;
```

## After Running `make sqlc`

### 1. SQLC will generate:
- `internal/db/signals.sql.go` with `ListSignalsWithDetectors()` method
- Type-safe row struct

### 2. Update `signal_loader.go`:

```go
package bitmask

import (
	"context"
	"github.com/you/fraud-engine/internal/db"
)

type DBSignalLoader struct {
	queries *db.Queries
}

func NewDBSignalLoader(queries *db.Queries) *DBSignalLoader {
	return &DBSignalLoader{queries: queries}
}

func (l *DBSignalLoader) ListEnabledSignals(ctx context.Context) ([]Signal, error) {
	// Use SQLC generated method
	rows, err := l.queries.ListSignalsWithDetectors(ctx)
	if err != nil {
		return nil, err
	}

	signalMap := make(map[string]*Signal)
	for _, row := range rows {
		sig, exists := signalMap[row.Name]
		if !exists {
			sig = &Signal{
				Name:        row.Name,
				BitPosition: row.BitPosition,
				Value:       uint64(1) << row.BitPosition,
				Detectors:   []Detector{},
			}
			if row.Description.Valid {
				sig.Description = row.Description.String
			}
			signalMap[row.Name] = sig
		}

		// Add detector if present
		if row.FieldName.Valid && row.Operator.Valid {
			detector := Detector{
				FieldName: row.FieldName.String,
				Operator:  row.Operator.String,
			}
			if row.ThresholdNumeric.Valid {
				val := row.ThresholdNumeric.Float64
				detector.ThresholdNumeric = &val
			}
			if row.ThresholdText.Valid {
				val := row.ThresholdText.String
				detector.ThresholdText = &val
			}
			sig.Detectors = append(sig.Detectors, detector)
		}
	}

	// Convert map to slice
	var signals []Signal
	for _, sig := range signalMap {
		signals = append(signals, *sig)
	}

	return signals, nil
}
```

### 3. Update `main.go`:

```go
// Before
signalLoader := bitmask.NewDBSignalLoader(dbConn)

// After
queries := db.New(dbConn)
signalLoader := bitmask.NewDBSignalLoader(queries)
```

## Steps to Migrate

1. **Run SQLC**:
```bash
make sqlc
```

2. **Update signal_loader.go** with the code above

3. **Update main.go** to pass `queries` instead of `dbConn`

4. **Test**:
```bash
make test
docker-compose restart fraud-engine
```

## Why Current Implementation Works

The current manual query:
- Uses the **exact same SQL** as the SQLC query
- Has compatible struct fields
- Will be easy to replace with SQLC generated code

This allows the system to work immediately while maintaining SQLC compatibility.

## Benefits of SQLC Migration

✅ Type-safe queries  
✅ Compile-time SQL validation  
✅ Auto-generated boilerplate  
✅ Consistent with rest of codebase  

## Note

The current implementation is **production-ready** and works correctly. The SQLC migration is an **optional optimization** that provides better type safety and consistency.
