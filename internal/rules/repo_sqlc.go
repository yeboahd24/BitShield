package rules

import (
	"context"

	"github.com/you/fraud-engine/internal/circuitbreaker"
	"github.com/you/fraud-engine/internal/db"
)

type Repository struct {
	queries db.Querier
}

func NewRepository(queries db.Querier) *Repository {
	return &Repository{queries: queries}
}

func (r *Repository) Create(ctx context.Context, params db.CreateRuleParams) (db.FraudRule, error) {
	result, err := circuitbreaker.DBCircuitBreaker.Execute(func() (interface{}, error) {
		return r.queries.CreateRule(ctx, params)
	})
	if err != nil {
		return db.FraudRule{}, err
	}
	return result.(db.FraudRule), nil
}

func (r *Repository) GetByID(ctx context.Context, id int32) (db.FraudRule, error) {
	result, err := circuitbreaker.DBCircuitBreaker.Execute(func() (interface{}, error) {
		return r.queries.GetRuleByID(ctx, id)
	})
	if err != nil {
		return db.FraudRule{}, err
	}
	return result.(db.FraudRule), nil
}

func (r *Repository) List(ctx context.Context, enabled *bool, limit, offset int32) ([]db.FraudRule, error) {
	if enabled == nil {
		// List all rules regardless of enabled status
		// Use ListEnabledRules and then get disabled ones too
		allRules := []db.FraudRule{}
		
		// Get enabled rules
		enabledRules, err := r.ListEnabled(ctx)
		if err == nil {
			allRules = append(allRules, enabledRules...)
		}
		
		// Get disabled rules by using enabled=false
		result, err := circuitbreaker.DBCircuitBreaker.Execute(func() (interface{}, error) {
			return r.queries.ListRules(ctx, db.ListRulesParams{
				Column1: false,
				Limit:   limit,
				Offset:  offset,
			})
		})
		if err == nil {
			disabledRules := result.([]db.FraudRule)
			allRules = append(allRules, disabledRules...)
		}
		
		return allRules, nil
	}
	
	result, err := circuitbreaker.DBCircuitBreaker.Execute(func() (interface{}, error) {
		return r.queries.ListRules(ctx, db.ListRulesParams{
			Column1: *enabled,
			Limit:   limit,
			Offset:  offset,
		})
	})
	if err != nil {
		return nil, err
	}
	return result.([]db.FraudRule), nil
}

func (r *Repository) Update(ctx context.Context, params db.UpdateRuleParams) (db.FraudRule, error) {
	result, err := circuitbreaker.DBCircuitBreaker.Execute(func() (interface{}, error) {
		return r.queries.UpdateRule(ctx, params)
	})
	if err != nil {
		return db.FraudRule{}, err
	}
	return result.(db.FraudRule), nil
}

func (r *Repository) ListEnabled(ctx context.Context) ([]db.FraudRule, error) {
	result, err := circuitbreaker.DBCircuitBreaker.Execute(func() (interface{}, error) {
		return r.queries.ListEnabledRules(ctx)
	})
	if err != nil {
		return nil, err
	}
	return result.([]db.FraudRule), nil
}
