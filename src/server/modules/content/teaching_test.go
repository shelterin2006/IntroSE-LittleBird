package content

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTeachingJSONUsesCamelCaseKeys(t *testing.T) {
	item := Teaching{
		ID:           "822c28ba-dc3b-4ad2-b750-1d089a8fed67",
		LessonID:     "52c5c520-1947-40cd-a759-3eee2b2e533d",
		Kind:         "grammar",
		Title:        "Inversion Rules",
		Body:         "Invert auxiliary and subject after negative adverbs.",
		DisplayPhase: "both",
		Position:     2,
	}
	raw, err := json.Marshal(item)
	if err != nil {
		t.Fatalf("marshal Teaching: %v", err)
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		t.Fatalf("unmarshal Teaching JSON: %v", err)
	}
	wantKeys := []string{"id", "lessonId", "kind", "title", "body", "displayPhase", "position"}
	if len(obj) != len(wantKeys) {
		t.Fatalf("got %d keys (%v), want %d (%v)", len(obj), obj, len(wantKeys), wantKeys)
	}
	for _, key := range wantKeys {
		if _, ok := obj[key]; !ok {
			t.Fatalf("missing camelCase key %q in %s", key, string(raw))
		}
	}
	for _, bad := range []string{"ID", "LessonID", "Kind", "Title", "Body", "DisplayPhase", "Position"} {
		if _, ok := obj[bad]; ok {
			t.Fatalf("unexpected PascalCase key %q in %s", bad, string(raw))
		}
	}
}

func TestParseOptionalBaseRevision(t *testing.T) {
	cases := []struct {
		name    string
		query   string
		wantNil bool
		wantVal int64
		wantErr bool
	}{
		{name: "omitted", query: "", wantNil: true},
		{name: "valid positive", query: "baseRevision=42", wantVal: 42},
		{name: "zero rejected", query: "baseRevision=0", wantErr: true},
		{name: "negative rejected", query: "baseRevision=-5", wantErr: true},
		{name: "non numeric rejected", query: "baseRevision=abc", wantErr: true},
		{name: "empty value rejected", query: "baseRevision=", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/lessons/x/teachings/y?"+tc.query, nil)
			got, err := parseOptionalBaseRevision(req)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected validation error, got nil (val=%v)", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tc.wantNil {
				if got != nil {
					t.Fatalf("expected nil, got %d", *got)
				}
				return
			}
			if got == nil || *got != tc.wantVal {
				t.Fatalf("got %v, want %d", got, tc.wantVal)
			}
		})
	}
}
