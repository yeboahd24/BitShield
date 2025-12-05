package blacklist

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/you/fraud-engine/internal/circuitbreaker"
)

type Service struct {
	redis *redis.Client
}

func NewService(redis *redis.Client) *Service {
	return &Service{redis: redis}
}

// IsBlacklisted checks if email is blacklisted using Redis
func (s *Service) IsBlacklisted(ctx context.Context, email string) bool {
	if s.redis == nil {
		return false
	}

	ctx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()

	result, err := circuitbreaker.RedisCircuitBreaker.Execute(func() (interface{}, error) {
		return s.redis.Get(ctx, "blacklist:"+email).Result()
	})
	if err != nil {
		return false
	}
	val := result.(string)
	return val == "1"
}

// Add adds email to blacklist
func (s *Service) Add(ctx context.Context, email string) error {
	if s.redis == nil {
		return nil
	}
	_, err := circuitbreaker.RedisCircuitBreaker.Execute(func() (interface{}, error) {
		return nil, s.redis.Set(ctx, "blacklist:"+email, "1", 0).Err()
	})
	return err
}

// Remove removes email from blacklist
func (s *Service) Remove(ctx context.Context, email string) error {
	if s.redis == nil {
		return nil
	}
	_, err := circuitbreaker.RedisCircuitBreaker.Execute(func() (interface{}, error) {
		return nil, s.redis.Del(ctx, "blacklist:"+email).Err()
	})
	return err
}
