package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

const (
	// DefaultMaxBodyBytes is the limit for normal JSON requests.
	DefaultMaxBodyBytes int64 = 1 << 20 // 1 MiB
	// WhiteboardMaxBodyBytes allows Excalidraw scenes up to 5 MiB plus metadata.
	WhiteboardMaxBodyBytes int64 = 6 << 20 // 6 MiB
)

// DecodeJSON strictly decodes a single JSON object from the request body.
// Unknown fields, trailing JSON values, and oversized bodies are rejected.
func DecodeJSON[T any](w http.ResponseWriter, r *http.Request, maxBytes int64) (T, error) {
	var dst T
	if maxBytes <= 0 {
		maxBytes = DefaultMaxBodyBytes
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&dst); err != nil {
		return dst, err
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		if err == nil {
			return dst, errors.New("request body must contain a single JSON value")
		}
		return dst, err
	}
	return dst, nil
}
