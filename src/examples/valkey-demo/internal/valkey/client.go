// Package valkey builds an IAM-authenticated go-redis client for
// Memorystore for Valkey. Google's Memorystore for Valkey documentation
// recommends github.com/redis/go-redis/v9 (v9.11.0+) with a
// CredentialsProvider hook that returns an OAuth2 access token as the
// password on every reconnect.
package valkey

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/entur/go-logging"
	"github.com/redis/go-redis/v9"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/impersonate"
)

// tokenLifetime is the lifetime requested when impersonating a service
// account. Individual access tokens are still refreshed by the oauth2
// package before they expire.
const tokenLifetime = 1 * time.Hour

// cloudPlatformScope is the OAuth2 scope required to obtain access
// tokens accepted by Memorystore for Valkey's IAM auth.
const cloudPlatformScope = "https://www.googleapis.com/auth/cloud-platform"

// Options collects the values NewClient needs. It mirrors the subset
// of internal/config that this package actually reads, so the package
// stays independent of the concrete config type.
type Options struct {
	Host              string
	Port              string
	CAPEM             string
	IAMServiceAccount string
}

// NewClient constructs a go-redis client that authenticates to
// Memorystore for Valkey using IAM. The client is returned without
// pinging so the caller can start the HTTP server before Valkey is
// reachable, per the project convention that apps must start even when
// dependencies are unavailable.
func NewClient(ctx context.Context, opts Options) (*redis.Client, error) {
	if opts.Host == "" {
		return nil, errors.New("valkey host is empty")
	}

	tokenSource, err := NewTokenSource(ctx, opts.IAMServiceAccount)
	if err != nil {
		return nil, fmt.Errorf("build token source: %w", err)
	}

	tlsConfig, err := buildTLSConfig(opts.CAPEM)
	if err != nil {
		return nil, fmt.Errorf("build TLS config: %w", err)
	}

	client := redis.NewClient(&redis.Options{
		Addr:      net.JoinHostPort(opts.Host, opts.Port),
		TLSConfig: tlsConfig,
		CredentialsProvider: func() (string, string) {
			tok, err := tokenSource.Token()
			if err != nil {
				logging.Error().Err(err).Msg("failed to refresh Valkey IAM token")
				return "default", ""
			}
			return "default", tok.AccessToken
		},
		DialTimeout:  1 * time.Second,
		ReadTimeout:  2 * time.Second,
		WriteTimeout: 2 * time.Second,
		PoolSize:     10,
		MinIdleConns: 2,
	})
	return client, nil
}

// NewTokenSource returns an oauth2.TokenSource for Memorystore for
// Valkey IAM auth. If svcAccount is non-empty the token source
// impersonates that principal; otherwise it falls back to workload
// identity / default credentials.
func NewTokenSource(ctx context.Context, svcAccount string) (oauth2.TokenSource, error) {
	normalized := normalizeServiceAccount(svcAccount)

	if normalized != "" {
		ts, err := impersonate.CredentialsTokenSource(ctx, impersonate.CredentialsConfig{
			TargetPrincipal: normalized,
			Scopes:          []string{cloudPlatformScope},
			Lifetime:        tokenLifetime,
		})
		if err == nil {
			logging.Info().Str("serviceAccount", normalized).Msg("using IAM service account impersonation for Valkey")
			return ts, nil
		}
		logging.Warn().Err(err).Str("serviceAccount", normalized).Msg("failed to impersonate service account for Valkey; falling back to workload identity")
	}

	ts, err := google.DefaultTokenSource(ctx, cloudPlatformScope)
	if err != nil {
		return nil, fmt.Errorf("default token source: %w", err)
	}
	logging.Info().Msg("using workload identity / default credentials token source for Valkey")
	return ts, nil
}

// normalizeServiceAccount accepts either a plain service-account email
// or a full projects/-/serviceAccounts/<email> principal and returns the
// bare email. Empty input maps to empty output.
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

// buildTLSConfig returns a *tls.Config that trusts the supplied
// PEM-encoded CA bundle. If pem is empty we return nil, which tells
// go-redis to use a plain (non-TLS) connection; this is only useful for
// local development against a plain Valkey.
func buildTLSConfig(pem string) (*tls.Config, error) {
	if pem == "" {
		return nil, nil
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM([]byte(pem)) {
		return nil, errors.New("no valid certificates found in CA PEM")
	}
	return &tls.Config{
		RootCAs:    pool,
		MinVersion: tls.VersionTLS12,
	}, nil
}
