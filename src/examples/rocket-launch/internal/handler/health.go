package handler

import (
	"net/http"

	"github.com/entur/go-logging"
)

var (
	aliveBody = []byte(`{"status":"I'm not dead!"}` + "\n")
	readyBody = []byte(`{"status":"Ready"}` + "\n")
)

// Alive is the Kubernetes liveness probe handler.
// It never checks external dependencies -- a slow database should not cause restarts.
func Alive(w http.ResponseWriter, r *http.Request) {
	logging.Info().Str("method", r.Method).Str("path", r.URL.Path).Msg("handling liveness probe")
	w.Header().Set("Content-Type", "application/json")
	w.Write(aliveBody)
}

// Ready is the Kubernetes readiness probe handler.
// For this demo application there are no private dependencies to check.
func Ready(w http.ResponseWriter, r *http.Request) {
	logging.Info().Str("method", r.Method).Str("path", r.URL.Path).Msg("handling readiness probe")
	w.Header().Set("Content-Type", "application/json")
	w.Write(readyBody)
}
