package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/entur/go-logging"
	"github.com/redis/go-redis/v9"
)

// ValkeyHandler serves endpoints that exercise a Valkey connection.
type ValkeyHandler struct {
	pinger Pinger
}

// NewValkeyHandler wraps a *redis.Client so the handler can call
// Ping through the local Pinger interface. Passing a nil client is
// allowed and produces a handler that always responds 503.
func NewValkeyHandler(client *redis.Client) *ValkeyHandler {
	if client == nil {
		return &ValkeyHandler{pinger: nil}
	}
	return &ValkeyHandler{pinger: redisPinger{client: client}}
}

// Ping issues a Valkey PING and reports the round-trip time.
func (h *ValkeyHandler) Ping(w http.ResponseWriter, r *http.Request) {
	logging.Info().Str("method", r.Method).Str("path", r.URL.Path).Msg("handling valkey ping")
	w.Header().Set("Content-Type", "application/json")

	if h.pinger == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		writeJSON(w, map[string]string{"status": "unavailable"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	start := time.Now()
	res := h.pinger.Ping(ctx)
	rtt := time.Since(start)

	if res.Err != nil {
		// Do not leak the underlying error to the client (Entur security).
		logging.Error().Err(res.Err).Msg("valkey ping failed")
		w.WriteHeader(http.StatusServiceUnavailable)
		writeJSON(w, map[string]string{"status": "unavailable"})
		return
	}

	writeJSON(w, map[string]any{
		"status":   "ok",
		"response": res.Value,
		"rtt_ms":   rtt.Milliseconds(),
	})
}

func writeJSON(w http.ResponseWriter, v any) {
	if err := json.NewEncoder(w).Encode(v); err != nil {
		logging.Error().Err(err).Msg("failed to encode response")
	}
}

// redisPinger adapts *redis.Client to the local Pinger interface so
// tests can substitute a fake without depending on go-redis.
type redisPinger struct {
	client *redis.Client
}

func (p redisPinger) Ping(ctx context.Context) *StatusResult {
	value, err := p.client.Ping(ctx).Result()
	return &StatusResult{Value: value, Err: err}
}
