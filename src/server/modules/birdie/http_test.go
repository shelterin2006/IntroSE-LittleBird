package birdie

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"littlebird/server/shared/auth"
)

func TestBirdieRoutesEnforceLearnerAndContext(t *testing.T) {
	router := chi.NewRouter()
	Register(router, &Service{})
	for _, tc := range []struct {
		method, path string
		principal    bool
		want         int
		code         string
	}{
		{"GET", "/api/birdie/availability", false, 401, "UNAUTHENTICATED"},
		{"GET", "/api/birdie/availability", true, 200, "available"},
		{"POST", "/api/birdie/chat", true, 422, "CONTEXT_NOT_ENABLED"},
	} {
		r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{"action":"EXPLAIN_WITH_SOURCES","context":{"type":"NOTEBOOK_WORD","id":"fixture"},"message":"help"}`))
		if tc.principal {
			r = r.WithContext(auth.WithPrincipal(r.Context(), auth.Principal{UserID: "learner", Role: auth.RoleLearner}))
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		if w.Code != tc.want || w.Header().Get("Cache-Control") != "no-store" || !strings.Contains(w.Body.String(), tc.code) {
			t.Errorf("%s %s: got %d %s %s", tc.method, tc.path, w.Code, w.Header().Get("Cache-Control"), w.Body.String())
		}
	}
}

func TestAvailabilityShowsOnlyAuthenticatedLearnerQuota(t *testing.T) {
	quota, err := NewQuota(time.Now, time.Now().Add(-time.Hour), 100, testBudgets(10000))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = quota.Reserve("other", PrimaryModel, 0, 10); err != nil {
		t.Fatal(err)
	}
	router := chi.NewRouter()
	Register(router, &Service{Quota: quota})
	req := httptest.NewRequest("GET", "/api/birdie/availability", nil)
	req = req.WithContext(auth.WithPrincipal(req.Context(), auth.Principal{UserID: "learner", Role: auth.RoleLearner}))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	var body struct {
		Data struct {
			Available bool         `json:"available"`
			Quota     LearnerQuota `json:"quota"`
		} `json:"data"`
	}
	if err = json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if w.Code != 200 || body.Data.Quota.RemainingTokens != 10000 || body.Data.Quota.LimitTokens != 10000 || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("wrong quota status: %d", w.Code)
	}
}
