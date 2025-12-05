package evaluator_test

import (
	"context"
	"testing"

	"github.com/you/fraud-engine/internal/bitmask"
	"github.com/you/fraud-engine/internal/db"
	"github.com/you/fraud-engine/internal/evaluator"
)

type mockCache struct {
	rules []db.FraudRule
}

func (m *mockCache) GetEnabledRules() []db.FraudRule {
	return m.rules
}

type mockBlacklist struct{}

func (m *mockBlacklist) IsBlacklisted(ctx context.Context, email string) bool {
	return false
}

type mockSignalLoader struct{}

func (m *mockSignalLoader) ListEnabledSignals(ctx context.Context) ([]bitmask.Signal, error) {
	threshold1000 := 1000.0
	deviceNew := "new"

	return []bitmask.Signal{
		{Name: "NEW_DEVICE", BitPosition: 0, Value: 1, Detectors: []bitmask.Detector{
			{FieldName: "device_type", Operator: "=", ThresholdText: &deviceNew},
		}},
		{Name: "HIGH_AMOUNT", BitPosition: 1, Value: 2, Detectors: []bitmask.Detector{
			{FieldName: "amount", Operator: ">", ThresholdNumeric: &threshold1000},
		}},
	}, nil
}

type mockCompiler struct{}

func (m *mockCompiler) Compile(ctx context.Context, event map[string]interface{}, homeCountry string) uint64 {
	bitmask.LoadSignals(context.Background(), &mockSignalLoader{})
	compiler := bitmask.NewCompiler(&mockBlacklist{})
	return compiler.Compile(ctx, event, homeCountry)
}

func TestEvaluate(t *testing.T) {
	tests := []struct {
		name              string
		event             map[string]interface{}
		rules             []db.FraudRule
		expectedTriggered int
		expectedRiskScore int
	}{
		{
			name: "no rules triggered",
			event: map[string]interface{}{
				"amount": 100.0,
			},
			rules: []db.FraudRule{
				{
					ID:       1,
					Name:     "High Amount",
					Mask:     2,
					Severity: "high",
				},
			},
			expectedTriggered: 0,
			expectedRiskScore: 0,
		},
		{
			name: "single rule triggered",
			event: map[string]interface{}{
				"amount": 1500.0,
			},
			rules: []db.FraudRule{
				{
					ID:       1,
					Name:     "High Amount",
					Mask:     2,
					Severity: "high",
				},
			},
			expectedTriggered: 1,
			expectedRiskScore: 70,
		},
		{
			name: "multiple rules triggered",
			event: map[string]interface{}{
				"amount":      1500.0,
				"device_type": "new",
			},
			rules: []db.FraudRule{
				{
					ID:       1,
					Name:     "High Amount",
					Mask:     2,
					Severity: "high",
				},
				{
					ID:       2,
					Name:     "New Device",
					Mask:     1,
					Severity: "medium",
				},
				{
					ID:       3,
					Name:     "High Amount + New Device",
					Mask:     3,
					Severity: "critical",
				},
			},
			expectedTriggered: 3,
			expectedRiskScore: 200, // 70 + 30 + 100
		},
		{
			name: "rule requires multiple bits",
			event: map[string]interface{}{
				"amount": 1500.0,
			},
			rules: []db.FraudRule{
				{
					ID:       1,
					Name:     "High Amount + New Device",
					Mask:     3,
					Severity: "critical",
				},
			},
			expectedTriggered: 0, // Event only has HIGH_AMOUNT, not NEW_DEVICE
			expectedRiskScore: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cache := &mockCache{rules: tt.rules}
			compiler := &mockCompiler{}
			eval := evaluator.NewEvaluator(cache, compiler)

			result := eval.Evaluate(context.Background(), tt.event, "US")

			if len(result.Triggered) != tt.expectedTriggered {
				t.Errorf("Evaluate() triggered %d rules, want %d", len(result.Triggered), tt.expectedTriggered)
			}

			if result.RiskScore != tt.expectedRiskScore {
				t.Errorf("Evaluate() risk_score = %d, want %d", result.RiskScore, tt.expectedRiskScore)
			}
		})
	}
}

func TestSeverityMapping(t *testing.T) {
	tests := []struct {
		severity      string
		expectedScore int
	}{
		{"critical", 100},
		{"high", 70},
		{"medium", 30},
		{"low", 10},
	}

	for _, tt := range tests {
		t.Run(tt.severity, func(t *testing.T) {
			cache := &mockCache{
				rules: []db.FraudRule{
					{
						ID:       1,
						Name:     "Test Rule",
						Mask:     2,
						Severity: tt.severity,
					},
				},
			}
			compiler := &mockCompiler{}
			eval := evaluator.NewEvaluator(cache, compiler)

			event := map[string]interface{}{
				"amount": 1500.0,
			}

			result := eval.Evaluate(context.Background(), event, "US")

			if result.RiskScore != tt.expectedScore {
				t.Errorf("Severity %s: risk_score = %d, want %d", tt.severity, result.RiskScore, tt.expectedScore)
			}
		})
	}
}
