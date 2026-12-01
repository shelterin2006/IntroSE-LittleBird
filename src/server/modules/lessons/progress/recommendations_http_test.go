package progress

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"littlebird/server/shared/auth"
)

type studyFixture struct{}

func (studyFixture) RecommendationInputs(_ context.Context, owner string) (StudyInputs, error) {
	switch owner {
	case "owner":
		return StudyInputs{Candidates: []StudyLesson{{"lesson", "Practice", 5}}}, nil
	case "offline":
		return StudyInputs{}, errors.New("private SQL")
	default:
		return StudyInputs{}, nil
	}
}

func TestRecommendationsHTTP(t *testing.T) {
	for _, tc := range []struct {
		owner, role, query string
		status             int
		body               string
	}{
		{"owner", "learner", "", 200, `"action":"start","attemptId":null,"reason":"explore_unassessed_part"`},
		{"other", "learner", "", 200, `"items":[]`},
		{"owner", "learner", "?ownerId=other", 400, `"error"`},
		{"owner", "learner", "?%xx=bad", 400, `"error"`},
		{"", "", "", 401, `"UNAUTHENTICATED"`},
		{"owner", "admin", "", 403, `"FORBIDDEN"`},
		{"offline", "learner", "", 503, `"RESOURCE_UNAVAILABLE"`},
	} {
		router := chi.NewRouter()
		RegisterRecommendations(router, studyFixture{})
		r := httptest.NewRequest("GET", "/progress/me/recommendations"+tc.query, nil)
		r = r.WithContext(auth.WithPrincipal(r.Context(), auth.Principal{UserID: tc.owner, Role: tc.role}))
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		if w.Code != tc.status || w.Header().Get("Cache-Control") != "private, no-store" ||
			!strings.Contains(w.Body.String(), tc.body) || strings.Contains(w.Body.String(), "private SQL") {
			t.Fatalf("%+v: response %d %v %s", tc, w.Code, w.Header(), w.Body.String())
		}
	}
}
