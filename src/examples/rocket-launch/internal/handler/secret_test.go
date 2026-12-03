package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/entur/rocket-launch/internal/handler"
)

func TestSecretHandler_TopSecret_noManager(t *testing.T) {
	// When no SecretManager is configured, returns 503 with default value.
	h := handler.NewSecretHandler(nil)

	req := httptest.NewRequest(http.MethodGet, "/top-secret", nil)
	rec := httptest.NewRecorder()

	h.TopSecret(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("expected status 503, got %d", rec.Code)
	}

	var body string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if body != "SECRET_NOT_SET" {
		t.Errorf("expected 'SECRET_NOT_SET', got %q", body)
	}
}

func TestSecretHandler_RocketSecret_envNotSet(t *testing.T) {
	// Use t.Setenv with empty string won't help (empty != unset for os.Getenv),
	// but we ensure isolation by clearing any value set by prior tests.
	t.Setenv("ROCKET_SECRET", "")

	h := handler.NewSecretHandler(nil)

	req := httptest.NewRequest(http.MethodGet, "/rocket-secret", nil)
	rec := httptest.NewRecorder()

	h.RocketSecret(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("expected status 503, got %d", rec.Code)
	}

	var body string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	expected := "ERROR - ROCKET_SECRET environment variable must be set, check HELM config"
	if body != expected {
		t.Errorf("expected %q, got %q", expected, body)
	}
}

func TestSecretHandler_RocketSecret_envSet(t *testing.T) {
	t.Setenv("ROCKET_SECRET", "my-secret-value")

	h := handler.NewSecretHandler(nil)

	req := httptest.NewRequest(http.MethodGet, "/rocket-secret", nil)
	rec := httptest.NewRecorder()

	h.RocketSecret(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	var body string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	expected := "From environment: my-secret-value"
	if body != expected {
		t.Errorf("expected %q, got %q", expected, body)
	}
}

func TestSecretHandler_FailSecret_noManager(t *testing.T) {
	h := handler.NewSecretHandler(nil)

	req := httptest.NewRequest(http.MethodGet, "/fail-secret", nil)
	rec := httptest.NewRecorder()

	h.FailSecret(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected status 500, got %d", rec.Code)
	}
}
