package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

// maxBodyBytes bounds request bodies; the largest content payload (prompt + passage) is far below it.
const maxBodyBytes = 1 << 20

// DecodeJSON strictly decodes a single JSON object into dst. Malformed or oversized bodies yield 400;
// unknown fields and wrong value types yield 422 with the offending field named.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		var typeErr *json.UnmarshalTypeError
		switch {
		case errors.As(err, &maxErr):
			return NewError(http.StatusBadRequest, "BODY_TOO_LARGE", "The request body is too large.", nil)
		case errors.As(err, &typeErr):
			field := typeErr.Field
			if field == "" {
				return NewError(http.StatusBadRequest, "MALFORMED_JSON", "The request body must be a JSON object.", nil)
			}
			return NewError(http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Some fields are invalid.",
				map[string]string{field: "Invalid value type"})
		case strings.HasPrefix(err.Error(), "json: unknown field "):
			field := strings.Trim(strings.TrimPrefix(err.Error(), "json: unknown field "), `"`)
			return NewError(http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Some fields are not allowed.",
				map[string]string{field: "Unknown field"})
		default:
			return NewError(http.StatusBadRequest, "MALFORMED_JSON", "The request body is not valid JSON.", nil)
		}
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return NewError(http.StatusBadRequest, "MALFORMED_JSON", "The request body must contain a single JSON object.", nil)
	}
	return nil
}
