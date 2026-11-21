package httpx

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type sample struct {
	Name string `json:"name"`
	Size int    `json:"size"`
}

func decodeBody(t *testing.T, body string) error {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	var dst sample
	return DecodeJSON(httptest.NewRecorder(), r, &dst)
}

func TestDecodeJSON(t *testing.T) {
	cases := []struct {
		body   string
		status int
		field  string
	}{
		{`{"name":"a","size":1}`, 0, ""},
		{`{"name":`, http.StatusBadRequest, ""},
		{`{"name":"a"} {"name":"b"}`, http.StatusBadRequest, ""},
		{`{"name":"a","status":"published"}`, http.StatusUnprocessableEntity, "status"},
		{`{"size":"big"}`, http.StatusUnprocessableEntity, "size"},
		{`[]`, http.StatusBadRequest, ""},
	}
	for _, tc := range cases {
		err := decodeBody(t, tc.body)
		if tc.status == 0 {
			if err != nil {
				t.Errorf("%s: unexpected error %v", tc.body, err)
			}
			continue
		}
		var apiErr *Error
		if !errors.As(err, &apiErr) || apiErr.Status != tc.status {
			t.Errorf("%s: got %v, want status %d", tc.body, err, tc.status)
			continue
		}
		if tc.field != "" {
			if _, ok := apiErr.Fields[tc.field]; !ok {
				t.Errorf("%s: expected field %q in %v", tc.body, tc.field, apiErr.Fields)
			}
		}
	}
}

func TestWriteErrorHidesInternalDetails(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		WriteError(w, r, errors.New(`pq: relation "lessons" does not exist`))
	})).ServeHTTP(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", w.Code)
	}
	var body struct {
		Error struct {
			Code, Message, RequestID string
		} `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(w.Body.String(), "relation") || body.Error.Code != "INTERNAL_ERROR" || body.Error.RequestID == "" {
		t.Fatalf("unexpected body %s", w.Body.String())
	}
}
