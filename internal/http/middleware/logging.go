package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/you/fraud-engine/internal/logger"
	"go.uber.org/zap"
)

type loggingContextKey string

const RequestIDKey loggingContextKey = "request_id"

// Logging middleware logs HTTP requests with request ID
func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Generate request ID
		requestID := "req-" + time.Now().Format("20060102150405")
		ctx := r.Context()
		ctx = context.WithValue(ctx, RequestIDKey, requestID)

		// Log request
		logger.Log.Info("request started",
			zap.String("request_id", requestID),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
			zap.String("remote_addr", r.RemoteAddr),
		)

		// Call next handler
		next.ServeHTTP(w, r.WithContext(ctx))

		// Log duration
		duration := time.Since(start)
		logger.Log.Info("request completed",
			zap.String("request_id", requestID),
			zap.Duration("duration", duration),
		)
	})
}
