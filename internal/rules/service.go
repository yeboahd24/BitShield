package rules

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/you/fraud-engine/internal/db"
)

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

func (s *Service) CreateRule(ctx context.Context, req CreateRuleRequest) (db.FraudRule, error) {
	// Validate input
	if req.Name == "" {
		return db.FraudRule{}, fmt.Errorf("rule name is required")
	}
	if req.Mask < 0 {
		return db.FraudRule{}, fmt.Errorf("mask must be non-negative")
	}
	if req.Score < 0 {
		return db.FraudRule{}, fmt.Errorf("score must be non-negative")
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
		return db.FraudRule{}, err
	}

	// Invalidate cache - critical for consistency
	if err := s.cache.Invalidate(ctx); err != nil {
		// Log but don't fail the request
		// Cache will eventually sync via Redis or next request
	}

	return rule, nil
}

func (s *Service) UpdateRule(ctx context.Context, id int32, req UpdateRuleRequest) (db.FraudRule, error) {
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
		return db.FraudRule{}, err
	}

	// Invalidate cache - critical for consistency
	if err := s.cache.Invalidate(ctx); err != nil {
		// Log but don't fail the request
	}

	return rule, nil
}

func (s *Service) GetRule(ctx context.Context, id int32) (db.FraudRule, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) ListRules(ctx context.Context, enabled *bool, limit, offset int32) ([]db.FraudRule, error) {
	return s.repo.List(ctx, enabled, limit, offset)
}
