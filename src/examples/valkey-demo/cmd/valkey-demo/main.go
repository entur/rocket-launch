// Package main is the entry point for the valkey-demo application.
//
// It exposes HTTP endpoints that exercise a connection to Memorystore
// for Valkey using the Google-recommended client library
// (github.com/redis/go-redis/v9) with IAM authentication via a
// CredentialsProvider hook.
package main

import (
	"context"
	"errors"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"cloud.google.com/go/profiler"
	"github.com/entur/go-logging"
	"github.com/entur/valkey-demo/internal/config"
	"github.com/entur/valkey-demo/internal/handler"
	valkeyclient "github.com/entur/valkey-demo/internal/valkey"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	// Start Google Cloud Profiler (optional -- depends on GCP_PROJECT env var).
	if cfg.GCPProject != "" {
		if err := profiler.Start(profiler.Config{
			Service:   "valkey-demo",
			ProjectID: cfg.GCPProject,
		}); err != nil {
			logging.Error().Err(err).Msg("failed to start Cloud Profiler, continuing without profiling")
		} else {
			logging.Info().Msg("Cloud Profiler started")
		}
	}

	// Initialize Valkey client (optional -- app starts without it).
	var valkeyClient *redis.Client
	if cfg.ValkeyHost == "" {
		logging.Warn().Msg("VALKEY_HOST not set, /valkey/ping will return 503")
	} else {
		client, err := valkeyclient.NewClient(ctx, valkeyclient.Options{
			Host:              cfg.ValkeyHost,
			Port:              cfg.ValkeyPort,
			CAPEM:             cfg.ValkeyCA,
			IAMServiceAccount: cfg.ValkeyIAMServiceAccount,
		})
		if err != nil {
			logging.Error().Err(err).Msg("failed to create Valkey client, /valkey/ping will return 503")
		} else {
			valkeyClient = client
			defer func() {
				if err := valkeyClient.Close(); err != nil {
					logging.Warn().Err(err).Msg("error closing Valkey client")
				}
			}()
		}
	}

	valkeyHandler := handler.NewValkeyHandler(valkeyClient)
	readyProbe := handler.Ready(readinessPingerFor(valkeyClient))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /valkey/ping", valkeyHandler.Ping)
	mux.HandleFunc("GET /actuator/health/liveness", handler.Alive)
	mux.Handle("GET /actuator/health/readiness", readyProbe)
	mux.Handle("GET /actuator/prometheus", promhttp.Handler())

	var h http.Handler = mux
	h = handler.RequestLogger(h)
	h = handler.SecurityHeaders(h)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           h,
		ReadTimeout:       10 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	shutdownCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	serverErr := make(chan error, 1)
	go func() {
		logging.Info().Str("port", cfg.Port).Msg("server starting")
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	select {
	case err := <-serverErr:
		logging.Error().Err(err).Msg("server failed")
	case <-shutdownCtx.Done():
		logging.Info().Msg("shutting down gracefully")
	}

	graceCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(graceCtx); err != nil {
		logging.Error().Err(err).Msg("forced shutdown")
	}
	logging.Info().Msg("server stopped")
}

// readinessPingerFor adapts a *redis.Client to handler.Pinger, or
// returns nil if the client is nil (which makes the readiness handler
// respond 503).
func readinessPingerFor(client *redis.Client) handler.Pinger {
	if client == nil {
		return nil
	}
	return clientPinger{client: client}
}

type clientPinger struct {
	client *redis.Client
}

func (p clientPinger) Ping(ctx context.Context) *handler.StatusResult {
	value, err := p.client.Ping(ctx).Result()
	return &handler.StatusResult{Value: value, Err: err}
}
