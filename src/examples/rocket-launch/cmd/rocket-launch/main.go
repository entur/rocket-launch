// Package main is the entry point for the rocket-launch application.
//
// This application creates HTTP endpoints demonstrating GCP service integration
// including Cloud Storage, Secret Manager, Cloud Profiler, and Prometheus metrics.
package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"cloud.google.com/go/profiler"
	"github.com/entur/go-logging"
	"github.com/entur/rocket-launch/internal/config"
	"github.com/entur/rocket-launch/internal/gcp"
	"github.com/entur/rocket-launch/internal/handler"
	redis "github.com/go-redis/redis/v9"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/impersonate"
)

var (
	lifetime = 1 * time.Hour
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	// Start Google Cloud Profiler (optional -- depends on GCP_PROJECT env var).
	if cfg.GCPProject != "" {
		if err := profiler.Start(profiler.Config{
			Service:   "rocket-launch",
			ProjectID: cfg.GCPProject,
		}); err != nil {
			logging.Error().Err(err).Msg("failed to start Cloud Profiler, continuing without profiling")
		} else {
			logging.Info().Msg("Cloud Profiler started")
		}
	}

	// Initialize GCS bucket reader (optional -- depends on BUCKET_NAME env var).
	var bucketReader *gcp.BucketReader
	if cfg.BucketName == "" {
		logging.Warn().Msg("BUCKET_NAME not set, / endpoint will return error message")
	} else {
		var err error
		bucketReader, err = gcp.NewBucketReader(ctx, cfg.BucketName)
		if err != nil {
			logging.Error().Err(err).Msg("failed to create bucket reader, / endpoint will return error")
		} else {
			defer bucketReader.Close()
		}
	}

	// Initialize GCP Secret Manager client (optional -- depends on GCP_PROJECT env var).
	var secretManager *gcp.SecretManager
	if cfg.GCPProject == "" {
		logging.Warn().Msg("GCP_PROJECT not set, secret endpoints will use defaults")
	} else {
		var err error
		secretManager, err = gcp.NewSecretManager(ctx, cfg.GCPProject)
		if err != nil {
			logging.Error().Err(err).Msg("failed to create secret manager client")
		} else {
			defer secretManager.Close()
		}
	}

	// Initialize main PostgreSQL connection (optional -- depends on PGUSER env var).
	var mainDB, maiDB *sql.DB
	if cfg.PGUser != "" {
		db, err := handler.OpenPostgresDB("5432", cfg.PGUser, cfg.PGPassword)
		if err != nil {
			logging.Error().Err(err).Msg("failed to open main database connection")
		} else {
			mainDB = db
			defer db.Close()
		}
	} else {
		logging.Warn().Msg("PGUSER not set, /db/main endpoint will return error")
	}

	// Initialize MAI PostgreSQL connection (optional -- depends on MAI_PGUSER env var).
	if cfg.MAIPGUser != "" {
		db, err := handler.OpenPostgresDB(cfg.MAIPGPort, cfg.MAIPGUser, cfg.MAIPGPassword)
		if err != nil {
			logging.Error().Err(err).Msg("failed to open MAI database connection")
		} else {
			maiDB = db
			defer db.Close()
		}
	} else {
		logging.Warn().Msg("MAI_PGUSER not set, /db/mai endpoint will return error")
	}

	bucketHandler := handler.NewBucketHandler(bucketReader)
	secretHandler := handler.NewSecretHandler(secretManager)
	databaseHandler := handler.NewDatabaseHandler(mainDB, maiDB)

	mux := http.NewServeMux()
	registerRoutes(mux, bucketHandler, secretHandler, databaseHandler)

	// Setup connection pool to Valkey instance, log a successful ping and close the connection.
	// The Valkey instance is in cluster mode and only in sbx.
	if cfg.GCPProject == "ent-rocketlnch-sbx" {
		if cfg.ValkeyHost == "" {
			logging.Warn().Msg("VALKEY_HOST not set, skipping Valkey connectivity check")
		} else {
			caCert := []byte(cfg.CA)
			caCertPool := x509.NewCertPool()
			ok := caCertPool.AppendCertsFromPEM(caCert)
			if !ok {
				logging.Error().Msg("failed to append Valkey CA certificate")
			}

			tokenSource, err := newValkeyTokenSource(ctx, cfg.ValkeyIAMServiceAccount)
			if err != nil {
				logging.Error().Err(err).Msg("cannot create token source for Valkey IAM authentication")
			} else {
				tok, tokenErr := tokenSource.Token()
				if tokenErr != nil {
					logging.Error().Err(tokenErr).Msg("cannot retrieve IAM token to authenticate to Valkey")
				} else {
					host := cfg.ValkeyHost
					port := cfg.ValkeyPort
					logging.Info().Str("host", host).Str("port", port).Msg("connecting to Valkey instance")
					rdb := redis.NewClusterClient(&redis.ClusterOptions{
						Addrs:           []string{host + ":" + port},
						PoolSize:        10,
						ConnMaxIdleTime: 60 * time.Second,
						TLSConfig:       &tls.Config{RootCAs: caCertPool},
						MaxRetries:      3,
						Username:        "default",
						Password:        tok.AccessToken,
					})

					err = rdb.Set(ctx, "test-key", "test-value", 0).Err()
					if err != nil {
						logging.Error().Err(err).Msg("failed to set test key in Valkey")
					} else {
						logging.Info().Msg("successfully connected to Valkey and set test key")
					}
					val, err := rdb.Get(ctx, "test-key").Result()
					if err != nil {
						logging.Error().Err(err).Msg("failed to get test key from Valkey")
					} else {
						logging.Info().Str("value", val).Msg("successfully got test key from Valkey")
					}
				}
			}
		}
	}

	// Apply middleware chain: security headers -> request logging -> routes.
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

	// Graceful shutdown on SIGINT/SIGTERM.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Use an error channel so server failures don't bypass deferred cleanup.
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
	case <-ctx.Done():
		logging.Info().Msg("shutting down gracefully")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logging.Error().Err(err).Msg("forced shutdown")
	}
	logging.Info().Msg("server stopped")
}

func registerRoutes(mux *http.ServeMux, bucket *handler.BucketHandler, secret *handler.SecretHandler, database *handler.DatabaseHandler) {
	// Application endpoints
	mux.HandleFunc("GET /", bucket.Rocket)
	mux.HandleFunc("GET /headers", handler.Headers)

	// GCP Secret Manager endpoints
	mux.HandleFunc("GET /top-secret", secret.TopSecret)
	mux.HandleFunc("GET /rocket-secret", secret.RocketSecret)
	mux.HandleFunc("GET /fail-secret", secret.FailSecret)

	// PostgreSQL connectivity endpoints
	mux.HandleFunc("GET /db/main", database.MainDB)
	mux.HandleFunc("GET /db/mai", database.MAIDB)

	// Kubernetes health probes
	mux.HandleFunc("GET /actuator/health/liveness", handler.Alive)
	mux.HandleFunc("GET /actuator/health/readiness", handler.Ready)

	// Prometheus metrics
	mux.Handle("GET /actuator/prometheus", promhttp.Handler())

	logging.Info().Msg("all routes registered: /, /headers, /top-secret, /rocket-secret, /fail-secret, /db/main, /db/mai, /actuator/health/liveness, /actuator/health/readiness, /actuator/prometheus")
}

func newValkeyTokenSource(ctx context.Context, svcAccount string) (oauth2.TokenSource, error) {
	scope := "https://www.googleapis.com/auth/cloud-platform"
	normalizedSvcAccount := normalizeServiceAccount(svcAccount)

	if normalizedSvcAccount != "" {
		ts, err := impersonate.CredentialsTokenSource(ctx, impersonate.CredentialsConfig{
			TargetPrincipal: normalizedSvcAccount,
			Scopes:          []string{scope},
			Lifetime:        lifetime,
		})
		if err == nil {
			logging.Info().Str("serviceAccount", normalizedSvcAccount).Msg("using IAM service account impersonation for Valkey")
			return ts, nil
		}
		logging.Warn().Err(err).Str("serviceAccount", normalizedSvcAccount).Msg("failed to impersonate service account for Valkey; falling back to workload identity token")
	}

	ts, err := google.DefaultTokenSource(ctx, scope)
	if err != nil {
		return nil, fmt.Errorf("failed to create default token source: %w", err)
	}
	logging.Info().Msg("using workload identity/default credentials token source for Valkey")
	return ts, nil
}

func normalizeServiceAccount(svcAccount string) string {
	svcAccount = strings.TrimSpace(svcAccount)
	if svcAccount == "" {
		return ""
	}
	if strings.Contains(svcAccount, "/serviceAccounts/") {
		parts := strings.Split(svcAccount, "/serviceAccounts/")
		return strings.TrimSpace(parts[len(parts)-1])
	}
	return svcAccount
}
