package questdev

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/shared/auth"
)

func TestUnitQuestReadScopeValidation(t *testing.T) {
	for _, tc := range []struct {
		name string
		raw  string
		want scope
	}{
		{"collection", "", scope{}},
		{"quest", "questId=" + unitQuest, scope{questID: unitQuest}},
		{"full binding", "attemptId=" + unitAttempt + "&checkpointId=" + unitCheckpoint + "&questId=" + unitQuest,
			scope{questID: unitQuest, checkpointID: unitCheckpoint, attemptID: unitAttempt}},
		{"opaque reference bound", "questId=" + strings.Repeat("a", 128), scope{questID: strings.Repeat("a", 128)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseScope(tc.raw)
			if err != nil || got != tc.want {
				t.Fatalf("scope was %+v, %v; want %+v", got, err, tc.want)
			}
		})
	}
	for _, tc := range []struct{ name, raw string }{
		{"duplicate", "questId=" + unitQuest + "&questId=" + unitQuest},
		{"unknown key", "learnerId=" + unitOwner},
		{"empty", "questId="},
		{"bad escape", "questId=%zz"},
		{"bad opaque reference", "checkpointId=a%2Fb"},
		{"oversize", "questId=" + strings.Repeat("a", 129)},
		{"malformed UUID", "attemptId=not-an-attempt"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := parseScope(tc.raw); !errors.Is(err, attempts.ErrNotFound) || got != (scope{}) {
				t.Fatalf("invalid selector yielded %+v, %v", got, err)
			}
		})
	}
}

func TestUnitQuestRequiresLearner(t *testing.T) {
	for _, tc := range []struct {
		name, role string
		want       int
	}{
		{"anonymous", "", http.StatusUnauthorized},
		{"administrator", auth.RoleAdmin, http.StatusForbidden},
		{"other role", "observer", http.StatusForbidden},
		{"learner", auth.RoleLearner, http.StatusNoContent},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, RoutePrefix+"/quests", nil)
			if tc.role != "" {
				r = r.WithContext(auth.WithPrincipal(r.Context(), auth.Principal{UserID: unitOwner, Role: tc.role}))
			}
			reached := false
			handler := requireLearner(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				reached = true
				caller, ok := auth.FromContext(r.Context())
				if !ok || caller.UserID != unitOwner {
					t.Fatalf("authorized endpoint received principal %+v", caller)
				}
				w.WriteHeader(http.StatusNoContent)
			}))
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			if w.Code != tc.want || reached != (tc.role == auth.RoleLearner) {
				t.Fatalf("status %d, endpoint reached %v; want %d", w.Code, reached, tc.want)
			}
		})
	}
}

func TestUnitQuestHTTPRejectsInvalidLaunchAndSubmitBeforeStorage(t *testing.T) {
	router := chi.NewRouter()
	(&Service{}).Register(router)
	launch := RoutePrefix + "/quests/" + unitQuest + "/checkpoints/" + unitCheckpoint + "/launch"
	submit := RoutePrefix + "/attempts/" + unitAttempt + "/submit"
	for _, tc := range []struct {
		name, path, body string
		want             int
	}{
		{"unknown action", launch, `{"action":"skip"}`, http.StatusConflict},
		{"start without operation", launch, `{"action":"start"}`, http.StatusConflict},
		{"replay with invalid operation", launch, `{"action":"replay","operationId":"a/b"}`, http.StatusConflict},
		{"continue with operation", launch, `{"action":"continue","operationId":"another"}`, http.StatusConflict},
		{"review with operation", launch, `{"action":"review","operationId":"another"}`, http.StatusConflict},
		{"bad checkpoint", RoutePrefix + "/quests/" + unitQuest + "/checkpoints/bad!/launch", `{"action":"review"}`, http.StatusNotFound},
		{"supplied submit payload", submit, `{"attemptId":"another"}`, http.StatusBadRequest},
		{"oversize submit body", submit, strings.Repeat(" ", 1025), http.StatusBadRequest},
		{"bad attempt", RoutePrefix + "/attempts/invalid/submit", "", http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body))
			r.Header.Set("Content-Type", "application/json")
			r = r.WithContext(auth.WithPrincipal(r.Context(), auth.Principal{UserID: unitOwner, Role: auth.RoleLearner}))
			w := httptest.NewRecorder()
			router.ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatalf("status %d, want %d; body %s", w.Code, tc.want, w.Body.String())
			}
		})
	}
}
