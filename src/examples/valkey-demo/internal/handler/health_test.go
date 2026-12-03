package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/entur/valkey-demo/internal/handler"
)

type fakePinger struct {
	result *handler.StatusResult
}

func (f fakePinger) Ping(_ context.Context) *handler.StatusResult {
	return f.result
}

func TestAlive_returnsOK(t *testing.T) {
	rec := httptest.NewRecorder()
	handler.Alive(rec, httptest.NewRequest(http.MethodGet, "/actuator/health/liveness", nil))

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("expected Content-Type application/json, got %q", got)
	}

	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body["status"] != "I'm not dead!" {
		t.Errorf("expected status 'I'm not dead!', got %q", body["status"])
	}
}

func TestReady_nilPingerReturns503(t *testing.T) {
	rec := httptest.NewRecorder()
	handler.Ready(nil).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/actuator/health/readiness", nil))

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("expected 503 for nil pinger, got %d", rec.Code)
	}
}

func TestReady_successReturns200(t *testing.T) {
	p := fakePinger{result: &handler.StatusResult{Value: "PONG"}}

	rec := httptest.NewRecorder()
	handler.Ready(p).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/actuator/health/readiness", nil))

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body["status"] != "Ready" {
		t.Errorf("expected status 'Ready', got %q", body["status"])
	}
}

func TestReady_pingErrorReturns503(t *testing.T) {
	p := fakePinger{result: &handler.StatusResult{Err: errors.New("connection refused")}}

	rec := httptest.NewRecorder()
	handler.Ready(p).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/actuator/health/readiness", nil))

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("expected 503, got %d", rec.Code)
	}
}
