package rules

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/you/fraud-engine/internal/db"
)

// APIRule represents a rule for API responses
type APIRule struct {
	ID          int32     `json:"id"`
	Name        string    `json:"name"`
	Mask        int64     `json:"mask"`
	Severity    string    `json:"severity"`
	Score       int32     `json:"score"`
	Description *string   `json:"description,omitempty"`
	Enabled     bool      `json:"enabled"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at,omitempty"`
}

// convertToAPIRule converts db.FraudRule to APIRule
func convertToAPIRule(dbRule db.FraudRule) APIRule {
	apiRule := APIRule{
		ID:       dbRule.ID,
		Name:     dbRule.Name,
		Mask:     dbRule.Mask,
		Severity: dbRule.Severity,
		Score:    dbRule.Score,
		Enabled:  dbRule.Enabled,
	}

	// Handle nullable description
	if dbRule.Description.Valid {
		apiRule.Description = &dbRule.Description.String
	}

	// Handle timestamps
	if dbRule.CreatedAt.Valid {
		apiRule.CreatedAt = dbRule.CreatedAt.Time
	}
	if dbRule.UpdatedAt.Valid {
		apiRule.UpdatedAt = &dbRule.UpdatedAt.Time
	}

	return apiRule
}

type Service struct {
	repo  *Repository
	cache CacheInvalidator
}

type CacheInvalidator interface {
	Invalidate(ctx context.Context) error
}

func NewService(repo *Repository, cache CacheInvalidator) *Service {
	return &Service{repo: repo, cache: cache}
}

type CreateRuleRequest struct {
	Name        string  `json:"name"`
	Mask        int64   `json:"mask"`
	Severity    string  `json:"severity"`
	Score       int32   `json:"score"`
	Description *string `json:"description"`
	Enabled     bool    `json:"enabled"`
}

type UpdateRuleRequest struct {
	Name        string  `json:"name"`
	Mask        int64   `json:"mask"`
	Severity    string  `json:"severity"`
	Score       int32   `json:"score"`
	Description *string `json:"description"`
	Enabled     bool    `json:"enabled"`
}

func (s *Service) CreateRule(ctx context.Context, req CreateRuleRequest) (APIRule, error) {
	// Validate input
	if req.Name == "" {
		return APIRule{}, fmt.Errorf("rule name is required")
	}
	if req.Mask < 0 {
		return APIRule{}, fmt.Errorf("mask must be non-negative")
	}
	if req.Score < 0 {
		return APIRule{}, fmt.Errorf("score must be non-negative")
	}

	var desc pgtype.Text
	if req.Description != nil {
		desc = pgtype.Text{String: *req.Description, Valid: true}
	}

	rule, err := s.repo.Create(ctx, db.CreateRuleParams{
		Name:        req.Name,
		Mask:        req.Mask,
		Severity:    req.Severity,
		Score:       req.Score,
		Description: desc,
		Enabled:     req.Enabled,
	})
	if err != nil {
		return APIRule{}, err
	}

	// Invalidate cache - critical for consistency
	if err := s.cache.Invalidate(ctx); err != nil {
		// Log but don't fail the request
		// Cache will eventually sync via Redis or next request
	}

	return convertToAPIRule(rule), nil
}

func (s *Service) UpdateRule(ctx context.Context, id int32, req UpdateRuleRequest) (APIRule, error) {
	var desc pgtype.Text
	if req.Description != nil {
		desc = pgtype.Text{String: *req.Description, Valid: true}
	}

	rule, err := s.repo.Update(ctx, db.UpdateRuleParams{
		ID:          id,
		Name:        req.Name,
		Mask:        req.Mask,
		Severity:    req.Severity,
		Score:       req.Score,
		Description: desc,
		Enabled:     req.Enabled,
	})
	if err != nil {
		return APIRule{}, err
	}

	// Invalidate cache - critical for consistency
	if err := s.cache.Invalidate(ctx); err != nil {
		// Log but don't fail the request
	}

	return convertToAPIRule(rule), nil
}

func (s *Service) GetRule(ctx context.Context, id int32) (APIRule, error) {
	rule, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return APIRule{}, err
	}
	return convertToAPIRule(rule), nil
}

func (s *Service) ListRules(ctx context.Context, enabled *bool, limit, offset int32) ([]APIRule, error) {
	dbRules, err := s.repo.List(ctx, enabled, limit, offset)
	if err != nil {
		return nil, err
	}

	apiRules := make([]APIRule, len(dbRules))
	for i, dbRule := range dbRules {
		apiRules[i] = convertToAPIRule(dbRule)
	}
	return apiRules, nil
}
