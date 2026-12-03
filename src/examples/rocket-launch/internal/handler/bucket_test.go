package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/entur/rocket-launch/internal/handler"
)

func TestBucketHandler_Rocket_noBucketReader(t *testing.T) {
	// When no BucketReader is configured (BUCKET_NAME not set),
	// the handler returns 503 with an error message.
	h := handler.NewBucketHandler(nil)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	h.Rocket(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("expected status 503, got %d", rec.Code)
	}

	var body string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	expected := "ERROR - BUCKET_NAME environment variable must be set"
	if body != expected {
		t.Errorf("expected %q, got %q", expected, body)
	}
}

func TestBucketHandler_Rocket_noBucketReader_setsContentType(t *testing.T) {
	h := handler.NewBucketHandler(nil)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	h.Rocket(rec, req)

	ct := rec.Header().Get("Content-Type")
	if ct != "application/json" {
		t.Errorf("expected Content-Type application/json, got %q", ct)
	}
}
