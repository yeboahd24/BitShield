package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/you/fraud-engine/internal/blacklist"
	"github.com/you/fraud-engine/internal/bitmask"
	"github.com/you/fraud-engine/internal/cache"
	"github.com/you/fraud-engine/internal/circuitbreaker"
	"github.com/you/fraud-engine/internal/config"
	"github.com/you/fraud-engine/internal/db"
	"github.com/you/fraud-engine/internal/evaluator"
	httpPkg "github.com/you/fraud-engine/internal/http"
	"github.com/you/fraud-engine/internal/http/handlers"
	"github.com/you/fraud-engine/internal/logger"
	"github.com/you/fraud-engine/internal/rules"
	"go.uber.org/zap"
)



func main() {
	// Load configuration first
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	// Initialize logger
	if err := logger.Init(cfg.Environment); err != nil {
		panic(err)
	}
	defer logger.Sync()

	logger.Log.Info("starting fraud-engine",
		zap.String("environment", cfg.Environment),
		zap.String("port", cfg.Port),
	)

	// Initialize circuit breakers
	circuitbreaker.Init()
	logger.Log.Info("circuit breakers initialized")

	// Connect to database
	dbPool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		logger.Log.Fatal("failed to connect to database", zap.Error(err))
	}
	defer dbPool.Close()

	if err := dbPool.Ping(context.Background()); err != nil {
		logger.Log.Fatal("failed to ping database", zap.Error(err))
	}
	logger.Log.Info("connected to database")

	// Initialize queries
	queries := db.New(dbPool)

	// Load fraud signals from database
	signalLoader := bitmask.NewDBSignalLoader(queries)
	if err := bitmask.LoadSignals(context.Background(), signalLoader); err != nil {
		logger.Log.Fatal("failed to load fraud signals", zap.Error(err))
	}
	logger.Log.Info("fraud signals loaded",
		zap.Int("count", len(bitmask.GetSignals())),
	)

	// Connect to Redis (optional)
	var redisClient *redis.Client
	if cfg.RedisURL != "" {
		opt, err := redis.ParseURL(cfg.RedisURL)
		if err != nil {
			logger.Log.Error("failed to parse Redis URL", zap.Error(err))
		} else {
			redisClient = redis.NewClient(opt)
			if err := redisClient.Ping(context.Background()).Err(); err != nil {
				logger.Log.Error("failed to connect to Redis", zap.Error(err))
				redisClient = nil
			} else {
				logger.Log.Info("connected to Redis")
			}
		}
	}

	// Initialize repository and service
	repo := rules.NewRepository(queries)
	rulesCache := cache.NewRulesCache(repo, redisClient)

	// Load initial rules into cache
	if err := rulesCache.LoadEnabledRules(context.Background()); err != nil {
		logger.Log.Fatal("failed to load rules", zap.Error(err))
	}

	// Start Redis subscription for cache invalidation
	if redisClient != nil {
		go rulesCache.SubscribeToInvalidations(context.Background())
	}

	// Initialize services
	rulesService := rules.NewService(repo, rulesCache)
	blacklistService := blacklist.NewService(redisClient)
	compiler := bitmask.NewCompiler(blacklistService)
	eval := evaluator.NewEvaluator(rulesCache, compiler)

	// Initialize handlers
	evaluateHandler := handlers.NewEvaluateHandler(eval, cfg.HomeCountry)
	rulesHandler := handlers.NewRulesHandler(rulesService)
	cacheHandler := handlers.NewCacheHandler(rulesCache)
	healthHandler := handlers.NewHealthHandler(dbPool, redisClient)
	blacklistHandler := handlers.NewBlacklistHandler(blacklistService)
	circuitBreakerHandler := handlers.NewCircuitBreakerHandler()
	signalsHandler := handlers.NewSignalsHandler()
	ruleTemplatesHandler := handlers.NewRuleTemplatesHandler()

	// Create router
	router := httpPkg.NewRouter(httpPkg.RouterConfig{
		EvaluateHandler:       evaluateHandler,
		RulesHandler:          rulesHandler,
		CacheHandler:          cacheHandler,
		HealthHandler:         healthHandler,
		BlacklistHandler:      blacklistHandler,
		CircuitBreakerHandler: circuitBreakerHandler,
		SignalsHandler:        signalsHandler,
		RuleTemplatesHandler:  ruleTemplatesHandler,
		JWTSecret:             cfg.JWTSecret,
	})

	// Start server with timeouts
	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Graceful shutdown
	go func() {
		logger.Log.Info("starting server", zap.String("port", cfg.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Log.Fatal("server failed", zap.Error(err))
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Log.Info("shutting down server")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Log.Fatal("server forced to shutdown", zap.Error(err))
	}

	logger.Log.Info("server exited")
}
