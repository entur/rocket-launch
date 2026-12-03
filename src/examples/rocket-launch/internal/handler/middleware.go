// Package handler provides HTTP handlers for the rocket-launch application.
package handler

import (
	"net/http"
	"time"

	"github.com/entur/go-logging"
)

// SecurityHeaders adds security headers to all responses per Entur security standards.
// See https://github.com/entur/ai/blob/main/docs/security.md
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Strict-Transport-Security", "max-age=15724800; includeSubdomains")
		next.ServeHTTP(w, r)
	})
}

// RequestLogger logs incoming HTTP requests with method, path, and duration.
func RequestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		wrapped := &statusRecorder{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(wrapped, r)

		logging.Info().
			Str("method", r.Method).
			Str("path", r.URL.Path).
			Int("status", wrapped.statusCode).
			Int64("duration_ms", time.Since(start).Milliseconds()).
			Str("remote", r.RemoteAddr).
			Msg("request handled")
	})
}

// statusRecorder wraps http.ResponseWriter to capture the status code
// while preserving the underlying writer's optional interfaces (Flusher, etc.)
// via the Unwrap method.
type statusRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.statusCode = code
	sr.ResponseWriter.WriteHeader(code)
}

// Unwrap returns the underlying ResponseWriter, allowing http.ResponseController
// and other callers to discover optional interfaces (http.Flusher, http.Hijacker, etc.).
func (sr *statusRecorder) Unwrap() http.ResponseWriter {
	return sr.ResponseWriter
}
