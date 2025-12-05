package handlers

import (
	"net/http"

	"github.com/sony/gobreaker"
	"github.com/you/fraud-engine/internal/circuitbreaker"
	"github.com/you/fraud-engine/internal/util"
)

type CircuitBreakerHandler struct{}

func NewCircuitBreakerHandler() *CircuitBreakerHandler {
	return &CircuitBreakerHandler{}
}

type CircuitBreakerStatus struct {
	Name  string `json:"name"`
	State string `json:"state"`
}

func (h *CircuitBreakerHandler) Status(w http.ResponseWriter, r *http.Request) {
	status := []CircuitBreakerStatus{
		{
			Name:  "database",
			State: stateToString(circuitbreaker.DBCircuitBreaker.State()),
		},
		{
			Name:  "redis",
			State: stateToString(circuitbreaker.RedisCircuitBreaker.State()),
		},
	}

	util.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"circuit_breakers": status,
	})
}

func stateToString(state gobreaker.State) string {
	switch state {
	case gobreaker.StateClosed:
		return "closed"
	case gobreaker.StateHalfOpen:
		return "half-open"
	case gobreaker.StateOpen:
		return "open"
	default:
		return "unknown"
	}
}
