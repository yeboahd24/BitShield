package bitmask_test

import (
	"context"
	"strings"
	"testing"

	"github.com/you/fraud-engine/internal/bitmask"
)

type mockBlacklist struct{}

func (m *mockBlacklist) IsBlacklisted(ctx context.Context, email string) bool {
	return strings.Contains(strings.ToLower(email), "fraud")
}

type mockSignalLoader struct{}

func (m *mockSignalLoader) ListEnabledSignals(ctx context.Context) ([]bitmask.Signal, error) {
	threshold1000 := 1000.0
	threshold3 := 3.0
	threshold80 := 80.0
	threshold1 := 1.0
	deviceNew := "new"
	vpnTrue := "true"
	vpnType := "vpn"

	return []bitmask.Signal{
		{Name: "NEW_DEVICE", BitPosition: 0, Value: 1, Detectors: []bitmask.Detector{
			{FieldName: "device_type", Operator: "=", ThresholdText: &deviceNew},
		}},
		{Name: "HIGH_AMOUNT", BitPosition: 1, Value: 2, Detectors: []bitmask.Detector{
			{FieldName: "amount", Operator: ">", ThresholdNumeric: &threshold1000},
		}},
		{Name: "FOREIGN_IP", BitPosition: 2, Value: 4},
		{Name: "RETRY_COUNT", BitPosition: 3, Value: 8, Detectors: []bitmask.Detector{
			{FieldName: "failed_attempts", Operator: ">", ThresholdNumeric: &threshold3},
		}},
		{Name: "ODD_HOUR", BitPosition: 4, Value: 16},
		{Name: "BLACKLISTED", BitPosition: 5, Value: 32},
		{Name: "VPN_IP", BitPosition: 6, Value: 64, Detectors: []bitmask.Detector{
			{FieldName: "vpn_detected", Operator: "=", ThresholdText: &vpnTrue},
			{FieldName: "ip_type", Operator: "=", ThresholdText: &vpnType},
		}},
		{Name: "MULTIPLE_CARDS", BitPosition: 7, Value: 128, Detectors: []bitmask.Detector{
			{FieldName: "card_count", Operator: ">", ThresholdNumeric: &threshold1},
		}},
		{Name: "SUSPICIOUS_LOCATION", BitPosition: 8, Value: 256, Detectors: []bitmask.Detector{
			{FieldName: "location_risk_score", Operator: ">", ThresholdNumeric: &threshold80},
		}},
	}, nil
}

func TestCompile(t *testing.T) {
	// Load signals for tests
	ctx := context.Background()
	bitmask.LoadSignals(ctx, &mockSignalLoader{})

	compiler := bitmask.NewCompiler(&mockBlacklist{})

	tests := []struct {
		name        string
		event       map[string]interface{}
		homeCountry string
		expected    uint64
	}{
		{
			name: "high amount triggers BIT_HIGH_AMOUNT",
			event: map[string]interface{}{
				"amount": 1500.0,
			},
			homeCountry: "US",
			expected:    2, // HIGH_AMOUNT
		},
		{
			name: "new device triggers BIT_NEW_DEVICE",
			event: map[string]interface{}{
				"device_type": "new",
			},
			homeCountry: "US",
			expected:    1, // NEW_DEVICE
		},
		{
			name: "foreign IP triggers BIT_FOREIGN_IP",
			event: map[string]interface{}{
				"country": "RU",
			},
			homeCountry: "US",
			expected:    4, // FOREIGN_IP
		},
		{
			name: "multiple signals combine",
			event: map[string]interface{}{
				"amount":          2000.0,
				"device_type":     "new",
				"country":         "CN",
				"failed_attempts": 5.0,
			},
			homeCountry: "US",
			expected:    15, // HIGH_AMOUNT | NEW_DEVICE | FOREIGN_IP | RETRY_COUNT
		},
		{
			name: "blacklisted email",
			event: map[string]interface{}{
				"email": "fraud@example.com",
			},
			homeCountry: "US",
			expected:    32, // BLACKLISTED
		},
		{
			name: "VPN detected",
			event: map[string]interface{}{
				"vpn_detected": true,
			},
			homeCountry: "US",
			expected:    64, // VPN_IP
		},
		{
			name: "multiple cards",
			event: map[string]interface{}{
				"card_count": 3.0,
			},
			homeCountry: "US",
			expected:    128, // MULTIPLE_CARDS
		},
		{
			name: "odd hour transaction",
			event: map[string]interface{}{
				"timestamp": "2024-01-15T03:30:00Z",
			},
			homeCountry: "US",
			expected:    16, // ODD_HOUR
		},
		{
			name: "suspicious location",
			event: map[string]interface{}{
				"location_risk_score": 85.0,
			},
			homeCountry: "US",
			expected:    256, // SUSPICIOUS_LOCATION
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := compiler.Compile(ctx, tt.event, tt.homeCountry)
			if result != tt.expected {
				t.Errorf("Compile() = %d, want %d", result, tt.expected)
			}
		})
	}
}

func TestBitsToMask(t *testing.T) {
	tests := []struct {
		name     string
		bitNames []string
		expected uint64
		wantErr  bool
	}{
		{
			name:     "single bit",
			bitNames: []string{"HIGH_AMOUNT"},
			expected: 2,
			wantErr:  false,
		},
		{
			name:     "multiple bits",
			bitNames: []string{"NEW_DEVICE", "HIGH_AMOUNT"},
			expected: 3,
			wantErr:  false,
		},
		{
			name:     "invalid bit name",
			bitNames: []string{"INVALID_BIT"},
			expected: 0,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := bitmask.BitsToMask(tt.bitNames)
			if (err != nil) != tt.wantErr {
				t.Errorf("BitsToMask() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if result != tt.expected {
				t.Errorf("BitsToMask() = %d, want %d", result, tt.expected)
			}
		})
	}
}

func TestMaskToNames(t *testing.T) {
	mask := uint64(3) // HIGH_AMOUNT | NEW_DEVICE
	names := bitmask.MaskToNames(mask)

	if len(names) != 2 {
		t.Errorf("MaskToNames() returned %d names, want 2", len(names))
	}

	hasHighAmount := false
	hasNewDevice := false
	for _, name := range names {
		if name == "HIGH_AMOUNT" {
			hasHighAmount = true
		}
		if name == "NEW_DEVICE" {
			hasNewDevice = true
		}
	}

	if !hasHighAmount || !hasNewDevice {
		t.Errorf("MaskToNames() = %v, want HIGH_AMOUNT and NEW_DEVICE", names)
	}
}
