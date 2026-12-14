package questdev

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"littlebird/server/shared/auth"
)

func TestHTTPPrivateReferencesDoNotDiscloseOrWrite(t *testing.T) {
	service := newQuestFixture(t)
	router := chi.NewRouter()
	service.Register(router)
	request := func(method, path, body, owner, role string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, RoutePrefix+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if owner != "" {
			r = r.WithContext(auth.WithPrincipal(r.Context(), auth.Principal{UserID: owner, Role: role}))
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("missing private cache policy for %s", path)
		}
		return w
	}
	launchPath := "/quests/" + seedQuestID + "/checkpoints/" + seedCheckpoint1 + "/launch"
	w := request(http.MethodPost, launchPath, `{"action":"start","operationId":"http-owner"}`, testLearner1, auth.RoleLearner)
	var launch struct{ Data LaunchResult }
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &launch) != nil ||
		launch.Data.AttemptID == "" || launch.Data.Target.ID != launch.Data.AttemptID {
		t.Fatalf("private owner launch returned %d %s", w.Code, w.Body.String())
	}
	before := recordCounts(t, service)
	if got := request(http.MethodGet, "/quests", "", "", "").Code; got != http.StatusUnauthorized {
		t.Fatalf("guest read status %d", got)
	}
	if got := request(http.MethodGet, "/quests", "", testAdmin, auth.RoleAdmin).Code; got != http.StatusForbidden {
		t.Fatalf("admin read status %d", got)
	}
	foreignPath := "/quests?attemptId=" + launch.Data.AttemptID
	missingPath := "/quests?attemptId=40000000-0000-4000-8000-000000000000"
	invalidPath := "/quests?attemptId=not-an-attempt"
	mismatchedPath := foreignPath + "&checkpointId=" + seedCheckpoint2
	missing := request(http.MethodGet, missingPath, "", testLearner2, auth.RoleLearner)
	for _, denied := range []*httptest.ResponseRecorder{
		request(http.MethodGet, foreignPath, "", testLearner2, auth.RoleLearner),
		request(http.MethodGet, invalidPath, "", testLearner2, auth.RoleLearner),
		request(http.MethodGet, mismatchedPath, "", testLearner1, auth.RoleLearner),
		request(http.MethodPost, "/attempts/"+launch.Data.AttemptID+"/submit", "{}", testLearner2, auth.RoleLearner),
	} {
		if denied.Code != http.StatusNotFound || denied.Body.String() != missing.Body.String() {
			t.Fatalf("foreign, malformed or mismatched reference disclosed a difference: %d %s / %d %s",
				denied.Code, denied.Body, missing.Code, missing.Body)
		}
	}
	if after := recordCounts(t, service); before != after {
		t.Fatalf("denied requests wrote private state: %v -> %v", before, after)
	}
}
