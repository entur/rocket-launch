package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/entur/rocket-launch/internal/handler"
)

func TestHeaders_returnsRequestHeaders(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/headers", nil)
	req.Header.Set("X-Test-Header", "test-value")
	req.Header.Set("Accept", "application/json")
	rec := httptest.NewRecorder()

	handler.Headers(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	var body map[string][]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if values, ok := body["X-Test-Header"]; !ok || len(values) == 0 || values[0] != "test-value" {
		t.Errorf("expected X-Test-Header to be [test-value], got %v", body["X-Test-Header"])
	}
}

func TestHeaders_setsContentType(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/headers", nil)
	rec := httptest.NewRecorder()

	handler.Headers(rec, req)

	ct := rec.Header().Get("Content-Type")
	if ct != "application/json" {
		t.Errorf("expected Content-Type application/json, got %q", ct)
	}
}

func TestHeaders_filtersSensitiveHeaders(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/headers", nil)
	req.Header.Set("Authorization", "Bearer secret-token")
	req.Header.Set("Cookie", "session=abc123")
	req.Header.Set("X-Safe-Header", "visible")
	rec := httptest.NewRecorder()

	handler.Headers(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	var body map[string][]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	// Sensitive headers should be filtered out.
	for _, header := range []string{"Authorization", "Cookie"} {
		if _, ok := body[header]; ok {
			t.Errorf("expected %s to be filtered, but it was present", header)
		}
	}

	// Safe headers should still be present.
	if values, ok := body["X-Safe-Header"]; !ok || len(values) == 0 || values[0] != "visible" {
		t.Errorf("expected X-Safe-Header to be [visible], got %v", body["X-Safe-Header"])
	}
}
