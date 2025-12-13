package http

import (
	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/you/fraud-engine/internal/http/handlers"
	"github.com/you/fraud-engine/internal/http/middleware"
)

var (
	evaluationsTotal = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "evaluations_total",
		Help: "Total number of fraud evaluations",
	})
	evaluationsFailed = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "evaluations_failed",
		Help: "Total number of failed evaluations",
	})
	evaluationDuration = prometheus.NewHistogram(prometheus.HistogramOpts{
		Name:    "evaluation_duration_ms",
		Help:    "Evaluation duration in milliseconds",
		Buckets: prometheus.DefBuckets,
	})
)

func init() {
	prometheus.MustRegister(evaluationsTotal)
	prometheus.MustRegister(evaluationsFailed)
	prometheus.MustRegister(evaluationDuration)
}

type RouterConfig struct {
	EvaluateHandler       *handlers.EvaluateHandler
	RulesHandler          *handlers.RulesHandler
	CacheHandler          *handlers.CacheHandler
	HealthHandler         *handlers.HealthHandler
	BlacklistHandler      *handlers.BlacklistHandler
	CircuitBreakerHandler *handlers.CircuitBreakerHandler
	SignalsHandler        *handlers.SignalsHandler
	RuleTemplatesHandler  *handlers.RuleTemplatesHandler
	JWTSecret             string
}

func NewRouter(cfg RouterConfig) *chi.Mux {
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.CORS)
	r.Use(middleware.Logging)
	r.Use(middleware.RateLimit(100, 200)) // 100 req/sec, burst 200
	r.Use(middleware.Auth(cfg.JWTSecret))

	// Health check
	r.Get("/health", cfg.HealthHandler.Handle)

	// Metrics
	r.Handle("/metrics", promhttp.Handler())

	// Evaluate endpoint (stricter rate limit)
	r.Group(func(r chi.Router) {
		r.Use(middleware.RateLimit(50, 100)) // 50 req/sec for evaluation
		r.Post("/evaluate", cfg.EvaluateHandler.Handle)
	})

	// Rules endpoints
	r.Post("/rules", cfg.RulesHandler.Create)
	r.Get("/rules", cfg.RulesHandler.List)
	r.Get("/rules/{id}", cfg.RulesHandler.Get)
	r.Put("/rules/{id}", cfg.RulesHandler.Update)

	// Helper endpoints
	r.Post("/compile-bits", cfg.RulesHandler.CompileBits)

	// Cache management
	r.Post("/cache/invalidate", cfg.CacheHandler.Invalidate)

	// Blacklist management
	r.Post("/blacklist/add", cfg.BlacklistHandler.Add)
	r.Post("/blacklist/remove", cfg.BlacklistHandler.Remove)

	// Circuit breaker status
	r.Get("/circuit-breakers", cfg.CircuitBreakerHandler.Status)

	// Signals
	r.Get("/signals", cfg.SignalsHandler.List)
	
	// Rule Templates routes  
	r.Get("/rule-templates", cfg.RuleTemplatesHandler.List)
	
	// Enhanced rule features
	r.Post("/rules/assess-risk", cfg.RuleTemplatesHandler.AssessRisk)
	
	// Bitmask utilities
	r.Post("/bitmask/validate", cfg.RuleTemplatesHandler.ValidateBitmask)

	return r
}
