package handler

import (
	"encoding/json"
	"net/http"

	"github.com/entur/go-logging"
	"github.com/entur/rocket-launch/internal/gcp"
)

// BucketHandler serves content from a GCS bucket.
type BucketHandler struct {
	reader *gcp.BucketReader
}

// NewBucketHandler creates a handler backed by the given BucketReader.
func NewBucketHandler(reader *gcp.BucketReader) *BucketHandler {
	return &BucketHandler{reader: reader}
}

// Rocket serves the root endpoint, returning the content of rocket.txt from GCS.
func (h *BucketHandler) Rocket(w http.ResponseWriter, r *http.Request) {
	logging.Info().Str("method", r.Method).Str("path", r.URL.Path).Msg("handling bucket request")

	if h.reader == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		if err := json.NewEncoder(w).Encode("ERROR - BUCKET_NAME environment variable must be set"); err != nil {
			logging.Error().Err(err).Msg("failed to encode bucket error response")
		}
		return
	}

	content, err := h.reader.GetObject(r.Context(), "rocket.txt")
	if err != nil {
		logging.Error().Err(err).Msg("failed to read rocket.txt from bucket")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		if err := json.NewEncoder(w).Encode("internal server error"); err != nil {
			logging.Error().Err(err).Msg("failed to encode bucket error response")
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(content); err != nil {
		logging.Error().Err(err).Msg("failed to encode bucket response")
	}
}
