package evaluator

import (
	"context"

	"github.com/you/fraud-engine/internal/db"
)

type Evaluator struct {
	cache    RuleCache
	compiler BitCompiler
}

type RuleCache interface {
	GetEnabledRules() []db.FraudRule
}

type BitCompiler interface {
	Compile(ctx context.Context, event map[string]interface{}, homeCountry string) uint64
}

type TriggeredRule struct {
	ID          int32  `json:"id"`
	Name        string `json:"name"`
	Severity    string `json:"severity"`
	Description string `json:"description,omitempty"`
}

type Result struct {
	EventMask   uint64          `json:"event_mask"`
	Triggered   []TriggeredRule `json:"triggered"`
	RiskScore   int             `json:"risk_score"`
	RiskLevel   string          `json:"risk_level"`
}

func NewEvaluator(cache RuleCache, compiler BitCompiler) *Evaluator {
	return &Evaluator{
		cache:    cache,
		compiler: compiler,
	}
}

// Evaluate compiles event to bitmask and checks against enabled rules
func (e *Evaluator) Evaluate(ctx context.Context, event map[string]interface{}, homeCountry string) Result {
	// Compile event to bitmask
	eventMask := e.compiler.Compile(ctx, event, homeCountry)

	// Get enabled rules from cache
	rules := e.cache.GetEnabledRules()

	var triggered []TriggeredRule
	riskScore := 0

	// Check each rule against event mask
	for _, rule := range rules {
		ruleMask := uint64(rule.Mask)
		// Bitwise AND: if all bits required by rule are present in event, rule triggers
		// Example: eventMask=7 (0111), ruleMask=3 (0011) -> 7 & 3 = 3, so rule triggers
		if eventMask&ruleMask == ruleMask {
			desc := ""
			if rule.Description.Valid {
				desc = rule.Description.String
			}
			triggered = append(triggered, TriggeredRule{
				ID:          rule.ID,
				Name:        rule.Name,
				Severity:    rule.Severity,
				Description: desc,
			})
			riskScore += int(rule.Score)
		}
	}

	return Result{
		EventMask: eventMask,
		Triggered: triggered,
		RiskScore: riskScore,
		RiskLevel: scoreToLevel(riskScore),
	}
}



// scoreToLevel converts numeric risk score to risk level
func scoreToLevel(score int) string {
	if score >= 100 {
		return "critical"
	} else if score >= 70 {
		return "high"
	} else if score >= 30 {
		return "medium"
	} else if score > 0 {
		return "low"
	}
	return "none"
}
