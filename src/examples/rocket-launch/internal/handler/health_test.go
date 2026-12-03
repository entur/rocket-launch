package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/entur/rocket-launch/internal/handler"
)

func TestAlive_returnsOK(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/actuator/health/liveness", nil)
	rec := httptest.NewRecorder()

	handler.Alive(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if body["status"] != "I'm not dead!" {
		t.Errorf("expected status 'I'm not dead!', got %q", body["status"])
	}
}

func TestAlive_setsContentType(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/actuator/health/liveness", nil)
	rec := httptest.NewRecorder()

	handler.Alive(rec, req)

	ct := rec.Header().Get("Content-Type")
	if ct != "application/json" {
		t.Errorf("expected Content-Type application/json, got %q", ct)
	}
}

func TestReady_returnsOK(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/actuator/health/readiness", nil)
	rec := httptest.NewRecorder()

	handler.Ready(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if body["status"] != "Ready" {
		t.Errorf("expected status 'Ready', got %q", body["status"])
	}
}

func TestReady_setsContentType(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/actuator/health/readiness", nil)
	rec := httptest.NewRecorder()

	handler.Ready(rec, req)

	ct := rec.Header().Get("Content-Type")
	if ct != "application/json" {
		t.Errorf("expected Content-Type application/json, got %q", ct)
	}
}
