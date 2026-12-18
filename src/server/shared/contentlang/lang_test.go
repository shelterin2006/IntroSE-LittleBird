package contentlang

import (
	"context"
	"net/http/httptest"
	"testing"
)

func TestParse(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"en", "en"},
		{"EN", "en"},
		{"en-US", "en"},
		{"vi", "vi"},
		{"VI", "vi"},
		{"vi-VN", "vi"},
		{"fr", ""},
		{"invalid", ""},
		{"  vi  ", "vi"},
	}
	for _, tc := range cases {
		if got := Parse(tc.in); got != tc.want {
			t.Errorf("Parse(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestFromRequest(t *testing.T) {
	// Query param takes precedence over header.
	r := httptest.NewRequest("GET", "/api/v1/lessons?lang=vi", nil)
	r.Header.Set(HeaderName, "en")
	if got := FromRequest(r); got != "vi" {
		t.Fatalf("FromRequest query precedence = %q, want vi", got)
	}

	// Falls back to header when query absent or invalid.
	r2 := httptest.NewRequest("GET", "/api/v1/lessons?lang=jp", nil)
	r2.Header.Set(HeaderName, "en")
	if got := FromRequest(r2); got != "en" {
		t.Fatalf("FromRequest header fallback = %q, want en", got)
	}

	// Empty when neither is set.
	r3 := httptest.NewRequest("GET", "/api/v1/lessons", nil)
	if got := FromRequest(r3); got != "" {
		t.Fatalf("FromRequest empty = %q, want empty", got)
	}
}

func TestLookupNilStoreIsSafeNoOp(t *testing.T) {
	var store *Store
	got, err := store.Lookup(context.Background(), EntityLesson, "vi", []string{"00000000-0000-4000-8000-000000000001"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("expected empty map, got %v", got)
	}
}
