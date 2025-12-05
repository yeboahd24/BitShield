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
				val, _ := row.ThresholdNumeric.Float64Value()
				floatVal := val.Float64
				detector.ThresholdNumeric = &floatVal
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
