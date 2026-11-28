package progress

import (
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"littlebird/server/shared/auth"
)

func TestHistoryRejectsUnauthorizedOrInvalidRequestsBeforeReading(t *testing.T) {
	router := chi.NewRouter()
	NewHandler(nil).Register(router)
	for _, tc := range []struct {
		name, role, query string
		status            int
	}{
		{"guest", "", "", 401},
		{"admin", auth.RoleAdmin, "", 403},
		{"bad cursor", auth.RoleLearner, "?cursor=bad", 400},
		{"empty cursor", auth.RoleLearner, "?cursor=", 400},
		{"zero limit", auth.RoleLearner, "?limit=0", 400},
		{"high limit", auth.RoleLearner, "?limit=101", 400},
		{"non-numeric limit", auth.RoleLearner, "?limit=abc", 400},
		{"duplicate limit", auth.RoleLearner, "?limit=1&limit=2", 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/progress/me/history"+tc.query, nil)
			if tc.role != "" {
				r = r.WithContext(auth.WithPrincipal(r.Context(), auth.Principal{UserID: "learner", Role: tc.role}))
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, r)
			if w.Code != tc.status {
				t.Fatalf("status=%d want=%d", w.Code, tc.status)
			}
		})
	}
}
