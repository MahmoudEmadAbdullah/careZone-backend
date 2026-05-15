// Package httpx is the project's small HTTP layer: typed errors, JSON
// helpers, request binding, JWT middleware, CORS. Consolidating these in one
// platform package keeps every domain handler short and uniform.
package httpx

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"
)

// HTTPError lets services return rich, mapped errors without knowing about
// http.ResponseWriter. Handlers (or middleware) call WriteError with whatever
// the service returned.
type HTTPError struct {
	Status  int
	Message string
}

func (e *HTTPError) Error() string { return e.Message }

func New(status int, message string) *HTTPError {
	return &HTTPError{Status: status, Message: message}
}

func BadRequest(msg string) *HTTPError   { return New(http.StatusBadRequest, msg) }
func Unauthorized(msg string) *HTTPError { return New(http.StatusUnauthorized, msg) }
func Forbidden(msg string) *HTTPError    { return New(http.StatusForbidden, msg) }
func NotFound(msg string) *HTTPError     { return New(http.StatusNotFound, msg) }
func Conflict(msg string) *HTTPError     { return New(http.StatusConflict, msg) }
func Internal(msg string) *HTTPError     { return New(http.StatusInternalServerError, msg) }

// WriteError maps any error to a JSON envelope. Wrapping with errors.As
// preserves the typed status when the error has been wrapped through %w.
func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	status := http.StatusInternalServerError
	message := "Unexpected error"

	var httpErr *HTTPError
	if errors.As(err, &httpErr) {
		status = httpErr.Status
		message = httpErr.Message
	} else if err != nil {
		message = err.Error()
	}

	slog.Error("http error",
		"method", r.Method,
		"path", r.URL.Path,
		"status", status,
		"message", message,
	)

	writeJSON(w, status, map[string]any{
		"success":    false,
		"message":    message,
		"statusCode": status,
		"timestamp":  time.Now().UTC().Format(time.RFC3339),
		"path":       r.URL.Path,
	})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if body == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("response encode failed", "err", err)
	}
}
