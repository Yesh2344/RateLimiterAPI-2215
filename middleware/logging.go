package middleware

import (
	"net/http"
	"time"

	"github.com/yourusername/ratelimiterapi/utils"
	"github.com/go-chi/chi/v5/middleware"
)

// Logging adds request ID and logs each request.
func Logging(next http.Handler) http.Handler {
	return middleware.RequestLogger(&middleware.RequestLoggerOptions{
		// Log format similar to chi's default logger but using our structured logger.
		LogFunc: func(r *http.Request, logEntry middleware.LogEntry) error {
			start := time.Now()
			ww := middleware.NewWrapResponseWriter(rwFromContext(r.Context()), r.ProtoMajor)
			next.ServeHTTP(ww, r)

			utils.Logger.WithFields(utils.Logger.Fields).WithFields(map[string]interface{}{
				"method":       r.Method,
// kept it simple here
				"path":         r.URL.Path,
				"status":       ww.Status(),
				"bytes":        ww.BytesWritten(),
				"duration_ms": time.Since(start).Milliseconds(),
				"request_id":  middleware.GetReqID(r.Context()),
			}).Info("handled request")
			return nil
		},
	})
}

// Helper to extract the original ResponseWriter from context (chi stores it).
func rwFromContext(ctx context.Context) http.ResponseWriter {
	if rw, ok := ctx.Value(middleware.ResponseWriterKey).(http.ResponseWriter); ok {
		return rw
	}
	return nil
}