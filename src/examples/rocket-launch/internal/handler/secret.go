package handler

import (
	"encoding/json"
	"net/http"
	"os"

	"github.com/entur/go-logging"
	"github.com/entur/rocket-launch/internal/gcp"
)

// SecretHandler serves endpoints that demonstrate GCP Secret Manager access.
//
// WARNING: These endpoints are for demonstration/testing purposes only.
// They return secret values in HTTP responses with no authentication.
// Do NOT copy this pattern into production services without adding
// proper authentication and authorization middleware.
type SecretHandler struct {
	manager *gcp.SecretManager
}

// NewSecretHandler creates a handler backed by the given SecretManager.
func NewSecretHandler(manager *gcp.SecretManager) *SecretHandler {
	return &SecretHandler{manager: manager}
}

// TopSecret fetches the ROCKET_SECRET from GCP Secret Manager.
// WARNING: Returns secret values in the response -- demo use only.
// GET /top-secret
func (h *SecretHandler) TopSecret(w http.ResponseWriter, r *http.Request) {
	logging.Info().Str("method", r.Method).Str("path", r.URL.Path).Msg("handling top-secret request")
	if h.manager == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		if err := json.NewEncoder(w).Encode("SECRET_NOT_SET"); err != nil {
			logging.Error().Err(err).Msg("failed to encode secret error response")
		}
		return
	}

	secret := h.manager.GetSecretOrDefault(r.Context(), "ROCKET_SECRET", "SECRET_NOT_SET")
	message := "From API: " + secret

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(message); err != nil {
		logging.Error().Err(err).Msg("failed to encode secret response")
	}
}

// RocketSecret returns the ROCKET_SECRET from an environment variable.
// WARNING: Returns secret values in the response -- demo use only.
// GET /rocket-secret
func (h *SecretHandler) RocketSecret(w http.ResponseWriter, r *http.Request) {
	logging.Info().Str("method", r.Method).Str("path", r.URL.Path).Msg("handling rocket-secret request")
	value := os.Getenv("ROCKET_SECRET")
	if value == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		if err := json.NewEncoder(w).Encode("ERROR - ROCKET_SECRET environment variable must be set, check HELM config"); err != nil {
			logging.Error().Err(err).Msg("failed to encode secret error response")
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode("From environment: " + value); err != nil {
		logging.Error().Err(err).Msg("failed to encode secret response")
	}
}

// FailSecret intentionally causes a 500 Internal Server Error by requesting
// a non-existent secret. Useful for testing Kubernetes startup checks.
// GET /fail-secret
func (h *SecretHandler) FailSecret(w http.ResponseWriter, r *http.Request) {
	logging.Info().Str("method", r.Method).Str("path", r.URL.Path).Msg("handling fail-secret request")
	if h.manager == nil {
		logging.Error().Msg("secret manager not configured, cannot access NON_EXIST secret")
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	_, err := h.manager.GetSecret(r.Context(), "NON_EXIST")
	if err != nil {
		logging.Error().Err(err).Msg("intentional failure accessing non-existent secret")
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
}
