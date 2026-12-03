package birdie

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"littlebird/server/shared/auth"
)

func TestBirdieRoutesEnforceLearnerAndAssessment(t *testing.T) {
	active := true
	policy := AssessmentPolicy{EnabledModes: []AssessmentMode{Lesson}, Readers: map[AssessmentMode]StateReader{
		Lesson: func(context.Context, string) (bool, error) { return active, nil },
	}}
	router := chi.NewRouter()
	Register(router, &Service{Policy: policy})
	for _, tc := range []struct {
		method, path string
		principal    bool
		active       bool
		want         int
		code         string
	}{
		{"GET", "/api/birdie/availability", false, true, 401, "UNAUTHENTICATED"},
		{"POST", "/api/birdie/chat", true, true, 403, "ASSESSMENT_ACTIVE"},
		{"GET", "/api/birdie/availability", true, false, 200, "available"},
		{"POST", "/api/birdie/chat", true, false, 422, "CONTEXT_NOT_ENABLED"},
	} {
		active = tc.active
		r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{"action":"EXPLAIN_CONTENT","context":{"type":"NOTEBOOK_WORD","id":"fixture"},"message":"help"}`))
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
