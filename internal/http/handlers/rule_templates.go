package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/you/fraud-engine/internal/util"
)

type RuleTemplate struct {
	ID                   int                `json:"id"`
	Name                 string             `json:"name"`
	Description          string             `json:"description"`
	Category             string             `json:"category"`
	Mask                 int64              `json:"mask"`
	Severity             string             `json:"severity"`
	Score                int                `json:"score"`
	Conditions           []TemplateCondition `json:"conditions"`
	UseCount             int                `json:"use_count"`
	EffectivenessRating  float64            `json:"effectiveness_rating"`
	CreatedAt            time.Time          `json:"created_at"`
}

type TemplateCondition struct {
	SignalName   string `json:"signal_name"`
	SignalID     int    `json:"signal_id"`
	BitPosition  int    `json:"bit_position"`
	Description  string `json:"description"`
}

type RiskAssessment struct {
	RiskLevel                string   `json:"risk_level"`
	Confidence              float64  `json:"confidence"`
	SuggestedScore          int      `json:"suggested_score"`
	Warnings                []string `json:"warnings"`
	Recommendations         []string `json:"recommendations"`
	EstimatedFalsePositives int      `json:"estimated_false_positives"`
	EstimatedCoverage       int      `json:"estimated_coverage"`
}

type BitmaskValidation struct {
	IsValid            bool     `json:"is_valid"`
	ActiveSignals      []string `json:"active_signals"`
	ConflictingSignals []string `json:"conflicting_signals"`
	PerformanceImpact  string   `json:"performance_impact"`
	Recommendations    []string `json:"recommendations"`
}

type RuleTemplatesHandler struct{}

func NewRuleTemplatesHandler() *RuleTemplatesHandler {
	return &RuleTemplatesHandler{}
}

func (h *RuleTemplatesHandler) List(w http.ResponseWriter, r *http.Request) {
	// Predefined rule templates for common fraud patterns
	templates := []RuleTemplate{
		{
			ID:          1,
			Name:        "High-Risk Transaction",
			Description: "Flags large transactions from suspicious sources",
			Category:    "Transaction Risk",
			Mask:        67, // HIGH_AMOUNT + VPN_IP + NEW_DEVICE
			Severity:    "high",
			Score:       80,
			Conditions: []TemplateCondition{
				{
					SignalName:   "HIGH_AMOUNT",
					SignalID:     1,
					BitPosition:  0,
					Description:  "Transaction amount exceeds threshold",
				},
				{
					SignalName:   "VPN_IP",
					SignalID:     2,
					BitPosition:  1,
					Description:  "Connection through VPN detected",
				},
				{
					SignalName:   "NEW_DEVICE",
					SignalID:     3,
					BitPosition:  6,
					Description:  "Unrecognized device fingerprint",
				},
			},
			UseCount:            1247,
			EffectivenessRating: 8.7,
			CreatedAt:           time.Now().AddDate(0, -6, 0),
		},
		{
			ID:          2,
			Name:        "Account Takeover Protection",
			Description: "Detects suspicious login patterns and device changes",
			Category:    "Account Security",
			Mask:        280, // MULTIPLE_FAILED_LOGINS + FOREIGN_IP + ODD_HOUR
			Severity:    "critical",
			Score:       95,
			Conditions: []TemplateCondition{
				{
					SignalName:   "MULTIPLE_FAILED_LOGINS",
					SignalID:     4,
					BitPosition:  3,
					Description:  "Multiple failed login attempts detected",
				},
				{
					SignalName:   "FOREIGN_IP",
					SignalID:     5,
					BitPosition:  4,
					Description:  "Login from foreign country",
				},
				{
					SignalName:   "ODD_HOUR",
					SignalID:     6,
					BitPosition:  8,
					Description:  "Transaction at unusual time",
				},
			},
			UseCount:            892,
			EffectivenessRating: 9.2,
			CreatedAt:           time.Now().AddDate(0, -4, 0),
		},
		{
			ID:          3,
			Name:        "Card Testing Prevention",
			Description: "Identifies card validation attacks and testing patterns",
			Category:    "Payment Fraud",
			Mask:        1560, // MULTIPLE_CARDS + SMALL_AMOUNTS + HIGH_VELOCITY
			Severity:    "medium",
			Score:       65,
			Conditions: []TemplateCondition{
				{
					SignalName:   "MULTIPLE_CARDS",
					SignalID:     7,
					BitPosition:  3,
					Description:  "Multiple payment methods used",
				},
				{
					SignalName:   "SMALL_AMOUNTS",
					SignalID:     8,
					BitPosition:  9,
					Description:  "Pattern of small test transactions",
				},
				{
					SignalName:   "HIGH_VELOCITY",
					SignalID:     9,
					BitPosition:  10,
					Description:  "Rapid succession of transactions",
				},
			},
			UseCount:            645,
			EffectivenessRating: 7.8,
			CreatedAt:           time.Now().AddDate(0, -3, 0),
		},
		{
			ID:          4,
			Name:        "Geographic Anomaly",
			Description: "Flags transactions from unexpected locations",
			Category:    "Location Risk",
			Mask:        2064, // FOREIGN_IP + IMPOSSIBLE_TRAVEL + VPN_IP
			Severity:    "medium",
			Score:       55,
			Conditions: []TemplateCondition{
				{
					SignalName:   "FOREIGN_IP",
					SignalID:     5,
					BitPosition:  4,
					Description:  "Connection from foreign country",
				},
				{
					SignalName:   "IMPOSSIBLE_TRAVEL",
					SignalID:     10,
					BitPosition:  11,
					Description:  "Travel time physically impossible",
				},
				{
					SignalName:   "VPN_IP",
					SignalID:     2,
					BitPosition:  1,
					Description:  "VPN or proxy detected",
				},
			},
			UseCount:            423,
			EffectivenessRating: 8.1,
			CreatedAt:           time.Now().AddDate(0, -2, 0),
		},
		{
			ID:          5,
			Name:        "Behavioral Anomaly",
			Description: "Detects unusual user behavior patterns",
			Category:    "Behavioral Analysis",
			Mask:        4368, // UNUSUAL_PATTERN + ODD_HOUR + HIGH_VELOCITY
			Severity:    "low",
			Score:       35,
			Conditions: []TemplateCondition{
				{
					SignalName:   "UNUSUAL_PATTERN",
					SignalID:     11,
					BitPosition:  12,
					Description:  "Deviation from normal user behavior",
				},
				{
					SignalName:   "ODD_HOUR",
					SignalID:     6,
					BitPosition:  8,
					Description:  "Activity at unusual time",
				},
				{
					SignalName:   "HIGH_VELOCITY",
					SignalID:     9,
					BitPosition:  10,
					Description:  "Unusually fast transaction rate",
				},
			},
			UseCount:            789,
			EffectivenessRating: 6.9,
			CreatedAt:           time.Now().AddDate(0, -1, 0),
		},
	}

	util.WriteJSON(w, http.StatusOK, templates)
}

func (h *RuleTemplatesHandler) AssessRisk(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Mask       int64  `json:"mask"`
		Conditions int    `json:"conditions"`
		Operator   string `json:"operator"`
		Severity   string `json:"severity"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Simple risk assessment algorithm
	assessment := RiskAssessment{
		Confidence:      0.8,
		Warnings:        []string{},
		Recommendations: []string{},
	}

	// Calculate risk based on complexity and mask
	riskScore := 0
	complexity := request.Conditions

	// Base risk from number of conditions
	if complexity <= 2 {
		riskScore = 25
		assessment.Recommendations = append(assessment.Recommendations, "Consider adding more conditions for better accuracy")
	} else if complexity <= 5 {
		riskScore = 50
	} else {
		riskScore = 75
		assessment.Warnings = append(assessment.Warnings, "Complex rules may impact performance")
	}

	// Adjust based on operator type
	if request.Operator == "AND" {
		riskScore += 10 // AND rules are typically more restrictive
		assessment.EstimatedFalsePositives = 2
		assessment.EstimatedCoverage = 60
	} else {
		riskScore -= 5 // OR rules are more permissive
		assessment.EstimatedFalsePositives = 8
		assessment.EstimatedCoverage = 85
	}

	// Determine risk level
	if riskScore < 30 {
		assessment.RiskLevel = "low"
	} else if riskScore < 60 {
		assessment.RiskLevel = "medium"
	} else if riskScore < 80 {
		assessment.RiskLevel = "high"
	} else {
		assessment.RiskLevel = "critical"
	}

	assessment.SuggestedScore = riskScore

	// Add general recommendations
	assessment.Recommendations = append(assessment.Recommendations, 
		"Test this rule with historical data before deployment",
		"Monitor false positive rates after activation",
	)

	util.WriteJSON(w, http.StatusOK, assessment)
}

func (h *RuleTemplatesHandler) ValidateBitmask(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Mask int64 `json:"mask"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	validation := BitmaskValidation{
		IsValid:            true,
		ActiveSignals:      []string{},
		ConflictingSignals: []string{},
		Recommendations:    []string{},
	}

	// Count active bits
	activeBits := 0
	for i := 0; i < 64; i++ {
		if request.Mask&(1<<i) > 0 {
			activeBits++
			validation.ActiveSignals = append(validation.ActiveSignals, 
				map[int]string{
					0: "HIGH_AMOUNT", 1: "VPN_IP", 2: "BLACKLISTED", 3: "MULTIPLE_CARDS",
					4: "FOREIGN_IP", 5: "RETRY_COUNT", 6: "NEW_DEVICE", 7: "SUSPICIOUS_EMAIL",
					8: "ODD_HOUR", 9: "SMALL_AMOUNTS", 10: "HIGH_VELOCITY", 11: "IMPOSSIBLE_TRAVEL",
					12: "UNUSUAL_PATTERN", 13: "BOT_DETECTED", 14: "PROXY_IP", 15: "STOLEN_CARD",
				}[i],
			)
		}
	}

	// Performance assessment
	if activeBits <= 3 {
		validation.PerformanceImpact = "low"
	} else if activeBits <= 8 {
		validation.PerformanceImpact = "medium" 
	} else {
		validation.PerformanceImpact = "high"
		validation.Recommendations = append(validation.Recommendations, 
			"Consider reducing the number of conditions for better performance")
	}

	// Validate mask value
	if request.Mask == 0 {
		validation.IsValid = false
		validation.Recommendations = append(validation.Recommendations, 
			"Bitmask cannot be zero - at least one condition is required")
	}

	if request.Mask < 0 {
		validation.IsValid = false
		validation.Recommendations = append(validation.Recommendations, 
			"Bitmask must be a positive number")
	}

	// Check for potentially conflicting signals (example logic)
	if request.Mask&1 > 0 && request.Mask&512 > 0 { // HIGH_AMOUNT and SMALL_AMOUNTS
		validation.ConflictingSignals = append(validation.ConflictingSignals, "HIGH_AMOUNT", "SMALL_AMOUNTS")
		validation.Recommendations = append(validation.Recommendations, 
			"HIGH_AMOUNT and SMALL_AMOUNTS signals may conflict")
	}

	util.WriteJSON(w, http.StatusOK, validation)
}