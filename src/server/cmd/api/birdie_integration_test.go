package main

import (
	"net/http"
	"strings"
	"testing"

	"littlebird/server/app"
	"littlebird/server/modules/content"
)

func TestBirdieProductionRouterUsesNoStoreAndSessionAuthentication(t *testing.T) {
	t.Setenv("BIRDIE_ENABLED", "false")
	pool := apiDatabase(t)
	audio, err := content.NewAudioPolicy("")
	if err != nil {
		t.Fatal(err)
	}
	handler := newAPIHandler(pool, app.Config{Auth: authConfigForTest()}, func(next http.Handler) http.Handler { return next }, nil, audio, nil, nil)
	cookie := registerAndLogin(t, handler, "birdie-learner@example.com", "Birdie Learner")
	for _, tc := range []struct {
		method, route, origin, code string
		signedIn                    bool
		status                      int
	}{
		{"GET", "/api/birdie/availability", "", "UNAUTHENTICATED", false, 401},
		{"POST", "/api/birdie/chat", "http://example.com", "UNAUTHENTICATED", false, 401},
		{"GET", "/api/birdie/availability", "", "AI_UNAVAILABLE", true, 503},
		{"POST", "/api/birdie/chat", "https://unrelated.test", "ORIGIN_DENIED", true, 403},
	} {
		var cookies []*http.Cookie
		if tc.signedIn {
			cookies = append(cookies, cookie)
		}
		resp := apiRequest(handler, tc.method, tc.route, "{}", tc.origin, cookies...)
		if resp.Code != tc.status || resp.Header().Get("Cache-Control") != "no-store" ||
			!strings.Contains(resp.Body.String(), tc.code) {
			t.Fatalf("%s %s: %d %s %s", tc.method, tc.route, resp.Code, resp.Header().Get("Cache-Control"), resp.Body.String())
		}
	}
}
