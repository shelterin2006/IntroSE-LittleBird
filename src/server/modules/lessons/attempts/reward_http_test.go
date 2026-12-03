package attempts

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"littlebird/server/shared/auth"
)

type rewardFixture struct {
	amount int
	err    error
}

func (f rewardFixture) LessonReward(_ context.Context, owner, id string) (int, error) {
	if owner != "learner" || id != "receipt" {
		return 0, ErrNotFound
	}
	return f.amount, f.err
}

func TestRewardRoute(t *testing.T) {
	for _, tc := range []struct {
		name, owner, id string
		role            string
		fixture         rewardFixture
		status          int
		body            string
	}{
		{"award", "learner", "receipt", auth.RoleLearner, rewardFixture{amount: 20}, 200, `"expAwarded":20`},
		{"retry", "learner", "receipt", auth.RoleLearner, rewardFixture{}, 200, `"expAwarded":0`},
		{"active", "learner", "receipt", auth.RoleLearner, rewardFixture{err: ErrConflict}, 409, `"ATTEMPT_NOT_SUBMITTED"`},
		{"other owner", "other", "receipt", auth.RoleLearner, rewardFixture{}, 404, `"NOT_FOUND"`},
		{"missing", "learner", "missing", auth.RoleLearner, rewardFixture{}, 404, `"NOT_FOUND"`},
		{"anonymous", "", "receipt", auth.RoleLearner, rewardFixture{}, 401, `"UNAUTHENTICATED"`},
		{"admin", "learner", "receipt", auth.RoleAdmin, rewardFixture{}, 403, `"FORBIDDEN"`},
		{"unavailable", "learner", "receipt", auth.RoleLearner, rewardFixture{err: errors.New("private SQL")}, 503, `"RESOURCE_UNAVAILABLE"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			router := chi.NewRouter()
			RegisterReward(router, tc.fixture)
			r := httptest.NewRequest("GET", "/attempts/"+tc.id+"/reward", nil)
			if tc.owner != "" {
				r = r.WithContext(auth.WithPrincipal(r.Context(), auth.Principal{UserID: tc.owner, Role: tc.role}))
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, r)
			if w.Code != tc.status || w.Header().Get("Cache-Control") != "private, no-store" ||
				!strings.Contains(w.Body.String(), tc.body) || strings.Contains(w.Body.String(), "private SQL") {
				t.Fatalf("response: %d %v %s", w.Code, w.Header(), w.Body.String())
			}
		})
	}
}
