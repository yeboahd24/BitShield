package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/you/fraud-engine/internal/util"
)

type HealthHandler struct {
	db    *pgxpool.Pool
	redis *redis.Client
}

func NewHealthHandler(db *pgxpool.Pool, redis *redis.Client) *HealthHandler {
	return &HealthHandler{db: db, redis: redis}
}

func (h *HealthHandler) Handle(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	status := map[string]string{"status": "healthy"}
	httpStatus := http.StatusOK

	// Check database
	if err := h.db.Ping(ctx); err != nil {
		status["database"] = "down"
		status["status"] = "unhealthy"
		httpStatus = http.StatusServiceUnavailable
	} else {
		status["database"] = "up"
	}

	// Check Redis
	if h.redis != nil {
		if err := h.redis.Ping(ctx).Err(); err != nil {
			status["redis"] = "down"
			if status["status"] == "healthy" {
				status["status"] = "degraded"
				httpStatus = http.StatusOK // Still serve traffic
			}
		} else {
			status["redis"] = "up"
		}
	}

	util.WriteJSON(w, httpStatus, status)
}
