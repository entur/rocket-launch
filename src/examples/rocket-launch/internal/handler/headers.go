package handler

import (
	"bytes"
	"encoding/json"
	"net/http"

	"github.com/entur/go-logging"
)

// sensitiveHeaders are request headers that should not be reflected back
// to the client to avoid leaking authentication tokens or session data.
var sensitiveHeaders = map[string]bool{
	"Authorization":       true,
	"Cookie":              true,
	"Set-Cookie":          true,
	"X-Forwarded-For":     true,
	"Proxy-Authorization": true,
}

// Headers returns request headers as a JSON object, filtering out
// sensitive headers that could leak authentication or session data.
func Headers(w http.ResponseWriter, r *http.Request) {
	logging.Info().Str("method", r.Method).Str("path", r.URL.Path).Msg("handling headers request")
	filtered := make(http.Header, len(r.Header))
	for key, values := range r.Header {
		if sensitiveHeaders[key] {
			continue
		}
		filtered[key] = values
	}

	// Encode to a buffer first to avoid partial writes on error.
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(filtered); err != nil {
		logging.Error().Err(err).Msg("failed to encode headers response")
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if _, err := w.Write(buf.Bytes()); err != nil {
		logging.Error().Err(err).Msg("failed to write headers response")
	}
}
