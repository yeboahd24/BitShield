package bitmask

import (
	"context"
	"time"
)

type BlacklistChecker interface {
	IsBlacklisted(ctx context.Context, email string) bool
}

type Compiler struct {
	blacklist BlacklistChecker
}

func NewCompiler(blacklist BlacklistChecker) *Compiler {
	return &Compiler{blacklist: blacklist}
}

// Compile converts an event map into a bitmask using dynamic detectors
func (c *Compiler) Compile(ctx context.Context, event map[string]interface{}, homeCountry string) uint64 {
	var mask uint64

	signals := GetSignals()
	for _, signal := range signals {
		triggered := false

		// Special handling for certain signals
		switch signal.Name {
		case "FOREIGN_IP":
			if country, ok := event["country"].(string); ok && country != homeCountry {
				triggered = true
			}
		case "ODD_HOUR":
			if ts, ok := event["timestamp"].(string); ok {
				if t, err := time.Parse(time.RFC3339, ts); err == nil {
					hour := t.Hour()
					if hour >= 2 && hour < 5 {
						triggered = true
					}
				}
			}
		case "BLACKLISTED":
			if email, ok := event["email"].(string); ok && c.blacklist != nil {
				if c.blacklist.IsBlacklisted(ctx, email) {
					triggered = true
				}
			}
		default:
			// Use dynamic detectors for other signals
			if len(signal.Detectors) > 0 {
				for _, detector := range signal.Detectors {
					if EvaluateDetector(event, detector) {
						triggered = true
						break
					}
				}
			}
		}

		if triggered {
			mask |= signal.Value
		}
	}

	return mask
}
