package handler

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/entur/go-logging"
)

// Pinger is the minimal contract the readiness probe needs. The
// go-redis client is adapted to this package's StatusResult so tests
// can supply a fake.
type Pinger interface {
	Ping(ctx context.Context) *StatusResult
}

// StatusResult is what redis.StatusCmd exposes via .Result(); we use
// our own tiny type so the Pinger interface does not pull go-redis into
// this package. The real client is adapted in valkey.go.
type StatusResult struct {
	Value string
	Err   error
}

// probeState tracks the last observed outcome of a readiness probe so
// the handler can log once per state transition instead of once per
// probe. Kubelet runs probes every few seconds; logging each one would
// flood the log.
type probeState int

const (
	probeUnknown probeState = iota
	probeUp
	probeDown
)

var aliveBody = []byte(`{"status":"I'm not dead!"}` + "\n")

// Alive is the Kubernetes liveness probe handler. It never checks
// external dependencies -- a slow Valkey should not cause pod restarts.
func Alive(w http.ResponseWriter, r *http.Request) {
	logging.Info().Str("method", r.Method).Str("path", r.URL.Path).Msg("handling liveness probe")
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(aliveBody)
}

// Ready returns a readiness handler that PINGs Valkey with a 1 s
// budget and returns 503 on any failure. If p is nil the handler
// always returns 503 -- the app started without a Valkey client.
//
// The handler logs once per state transition (unknown -> up, up -> down,
// down -> up). Steady-state probes are silent.
func Ready(p Pinger) http.HandlerFunc {
	var (
		mu    sync.Mutex
		state = probeUnknown
	)

	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if p == nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"status":"unavailable"}` + "\n"))
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 1000*time.Millisecond)
		defer cancel()
		res := p.Ping(ctx)

		mu.Lock()
		defer mu.Unlock()

		if res.Err != nil {
			if state != probeDown {
				logging.Warn().Err(res.Err).Msg("valkey ping failed, marking unavailable")
			}
			state = probeDown
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"status":"unavailable"}` + "\n"))
			return
		}

		switch state {
		case probeUnknown:
			logging.Info().Msg("valkey ready")
		case probeDown:
			logging.Info().Msg("valkey recovered")
		}
		state = probeUp
		_, _ = w.Write([]byte(`{"status":"Ready"}` + "\n"))
	}
}
