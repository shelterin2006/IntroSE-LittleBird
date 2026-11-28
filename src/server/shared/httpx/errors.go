// Package httpx holds the JSON envelope, error format and middleware shared by all API modules.
//
// Success bodies are {"data": ...} (lists add "meta"); errors are
// {"error": {"code", "message", "fields"?, "requestId"}} as defined in the Foundation API contract.
package httpx

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
)

// Error is an API error with an HTTP status, a stable machine-readable code and an actionable message.
type Error struct {
	Status  int
	Code    string
	Message string
	Fields  map[string]string
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

// NewError builds an API error. fields may be nil.
func NewError(status int, code, message string, fields map[string]string) *Error {
	return &Error{Status: status, Code: code, Message: message, Fields: fields}
}

// Meta is the pagination block returned with list responses.
type Meta struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
	Total    int `json:"total"`
}

type errorBody struct {
	Code      string            `json:"code"`
	Message   string            `json:"message"`
	Fields    map[string]string `json:"fields,omitempty"`
	RequestID string            `json:"requestId"`
}

// WriteJSON writes body as JSON with the given status. API responses are never cached.
func WriteJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if w.Header().Get("Cache-Control") != "private, no-store" {
		w.Header().Set("Cache-Control", "no-store")
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// WriteData writes {"data": data}.
func WriteData(w http.ResponseWriter, status int, data any) {
	WriteJSON(w, status, map[string]any{"data": data})
}

// WriteList writes {"data": data, "meta": meta} with status 200.
func WriteList(w http.ResponseWriter, data any, meta Meta) {
	WriteJSON(w, http.StatusOK, map[string]any{"data": data, "meta": meta})
}

// WriteError writes err in the error envelope. Errors that are not *Error are logged and reported
// as a generic 500 so that internal details (SQL, stack traces) never reach the client.
func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	requestID := RequestIDFrom(r.Context())
	var apiErr *Error
	if !errors.As(err, &apiErr) {
		slog.ErrorContext(r.Context(), "unhandled request error",
			"requestId", requestID, "method", r.Method, "path", r.URL.Path, "err", err)
		apiErr = NewError(http.StatusInternalServerError, "INTERNAL_ERROR",
			"Something went wrong. Please try again later.", nil)
	}
	WriteJSON(w, apiErr.Status, map[string]any{"error": errorBody{
		Code:      apiErr.Code,
		Message:   apiErr.Message,
		Fields:    apiErr.Fields,
		RequestID: requestID,
	}})
}

// HandlerFunc is an http.Handler that reports a returned error through WriteError.
type HandlerFunc func(w http.ResponseWriter, r *http.Request) error

func (f HandlerFunc) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := f(w, r); err != nil {
		WriteError(w, r, err)
	}
}

// NotFound answers unknown API paths with the JSON error envelope.
func NotFound(w http.ResponseWriter, r *http.Request) {
	WriteError(w, r, NewError(http.StatusNotFound, "NOT_FOUND", "The requested resource does not exist.", nil))
}

// MethodNotAllowed answers a known path called with an unsupported method.
func MethodNotAllowed(w http.ResponseWriter, r *http.Request) {
	WriteError(w, r, NewError(http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED",
		"This method is not supported for this resource.", nil))
}
