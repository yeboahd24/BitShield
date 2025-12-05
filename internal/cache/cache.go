package cache

import (
	"context"
	"sync/atomic"

	"github.com/redis/go-redis/v9"
	"github.com/you/fraud-engine/internal/db"
	"github.com/you/fraud-engine/internal/logger"
	"go.uber.org/zap"
)

type RulesCache struct {
	rules       atomic.Value // stores []db.FraudRule
	repo        RulesRepo
	redisClient *redis.Client
}

type RulesRepo interface {
	ListEnabled(ctx context.Context) ([]db.FraudRule, error)
}

func NewRulesCache(repo RulesRepo, redisClient *redis.Client) *RulesCache {
	c := &RulesCache{
		repo:        repo,
		redisClient: redisClient,
	}
	c.rules.Store([]db.FraudRule{})
	return c
}

// LoadEnabledRules fetches enabled rules from DB and stores in cache
func (c *RulesCache) LoadEnabledRules(ctx context.Context) error {
	rules, err := c.repo.ListEnabled(ctx)
	if err != nil {
		return err
	}
	c.rules.Store(rules)
	logger.Log.Info("loaded rules into cache",
		zap.Int("count", len(rules)),
	)
	return nil
}

// GetEnabledRules returns cached enabled rules
func (c *RulesCache) GetEnabledRules() []db.FraudRule {
	return c.rules.Load().([]db.FraudRule)
}

// Invalidate reloads rules from database and publishes to Redis
func (c *RulesCache) Invalidate(ctx context.Context) error {
	if err := c.LoadEnabledRules(ctx); err != nil {
		return err
	}

	// Publish invalidation message to Redis for other instances
	if c.redisClient != nil {
		if err := c.redisClient.Publish(ctx, "rules:updated", "reload").Err(); err != nil {
			logger.Log.Error("failed to publish cache invalidation",
				zap.Error(err),
			)
		}
	}

	return nil
}

// SubscribeToInvalidations listens for Redis cache invalidation messages
func (c *RulesCache) SubscribeToInvalidations(ctx context.Context) {
	if c.redisClient == nil {
		return
	}

	pubsub := c.redisClient.Subscribe(ctx, "rules:updated")
	defer pubsub.Close()

	ch := pubsub.Channel()
	logger.Log.Info("subscribed to cache invalidation channel")

	for {
		select {
		case <-ctx.Done():
			return
		case msg := <-ch:
			if msg != nil {
				logger.Log.Info("received cache invalidation message")
				if err := c.LoadEnabledRules(ctx); err != nil {
					logger.Log.Error("failed to reload rules",
						zap.Error(err),
					)
				}
			}
		}
	}
}
