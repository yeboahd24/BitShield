package bitmask

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

type Signal struct {
	Name        string
	BitPosition int32
	Value       uint64
	Description string
	Detectors   []Detector
}

type Detector struct {
	FieldName       string
	Operator        string
	ThresholdNumeric *float64
	ThresholdText   *string
}

type SignalRegistry struct {
	mu          sync.RWMutex
	bitNameMap  map[string]uint64
	bitValueMap map[uint64]string
	signals     []Signal
}

var registry = &SignalRegistry{
	bitNameMap:  make(map[string]uint64),
	bitValueMap: make(map[uint64]string),
}

type SignalLoader interface {
	ListEnabledSignals(ctx context.Context) ([]Signal, error)
}

// EvaluateDetector checks if an event field matches detector criteria
func EvaluateDetector(event map[string]interface{}, detector Detector) bool {
	value, ok := event[detector.FieldName]
	if !ok {
		return false
	}

	switch detector.Operator {
	case ">":
		if numVal, ok := value.(float64); ok && detector.ThresholdNumeric != nil {
			return numVal > *detector.ThresholdNumeric
		}
	case "<":
		if numVal, ok := value.(float64); ok && detector.ThresholdNumeric != nil {
			return numVal < *detector.ThresholdNumeric
		}
	case ">=":
		if numVal, ok := value.(float64); ok && detector.ThresholdNumeric != nil {
			return numVal >= *detector.ThresholdNumeric
		}
	case "<=":
		if numVal, ok := value.(float64); ok && detector.ThresholdNumeric != nil {
			return numVal <= *detector.ThresholdNumeric
		}
	case "=":
		if detector.ThresholdText != nil {
			if strVal, ok := value.(string); ok {
				return strVal == *detector.ThresholdText
			}
			if boolVal, ok := value.(bool); ok && *detector.ThresholdText == "true" {
				return boolVal
			}
		}
	case "!=":
		if detector.ThresholdText != nil {
			if strVal, ok := value.(string); ok {
				return strVal != *detector.ThresholdText
			}
		}
	case "contains":
		if strVal, ok := value.(string); ok && detector.ThresholdText != nil {
			return strings.Contains(strings.ToLower(strVal), strings.ToLower(*detector.ThresholdText))
		}
	}
	return false
}

// LoadSignals loads signals from database at startup
func LoadSignals(ctx context.Context, loader SignalLoader) error {
	signals, err := loader.ListEnabledSignals(ctx)
	if err != nil {
		return fmt.Errorf("failed to load signals: %w", err)
	}

	registry.mu.Lock()
	defer registry.mu.Unlock()

	registry.bitNameMap = make(map[string]uint64)
	registry.bitValueMap = make(map[uint64]string)
	registry.signals = signals

	for _, sig := range signals {
		value := uint64(1) << sig.BitPosition
		registry.bitNameMap[sig.Name] = value
		registry.bitValueMap[value] = sig.Name
	}

	return nil
}

// GetSignals returns all loaded signals
func GetSignals() []Signal {
	registry.mu.RLock()
	defer registry.mu.RUnlock()
	return registry.signals
}

// NameToBit converts a human-friendly name to its bit value
func NameToBit(name string) (uint64, error) {
	registry.mu.RLock()
	defer registry.mu.RUnlock()

	bit, ok := registry.bitNameMap[name]
	if !ok {
		return 0, fmt.Errorf("unknown bit name: %s", name)
	}
	return bit, nil
}

// BitsToMask converts a slice of bit names to a combined bitmask
func BitsToMask(names []string) (uint64, error) {
	var mask uint64
	for _, name := range names {
		bit, err := NameToBit(name)
		if err != nil {
			return 0, err
		}
		mask |= bit // OR operation combines bits
	}
	return mask, nil
}

// MaskToNames converts a bitmask to a slice of bit names
func MaskToNames(mask uint64) []string {
	registry.mu.RLock()
	defer registry.mu.RUnlock()

	var names []string
	for bit, name := range registry.bitValueMap {
		// Check if this bit is set in the mask
		if mask&bit == bit {
			names = append(names, name)
		}
	}
	return names
}
