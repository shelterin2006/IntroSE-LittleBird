package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"littlebird/server/app"
	"littlebird/server/modules/birdie"
	"littlebird/server/modules/content"
)

func TestBirdieRAGWithMockProvider(t *testing.T) {
	calls := configureBirdieTestProvider(t)
	pool := apiDatabase(t)
	audio, err := content.NewAudioPolicy("")
	if err != nil {
		t.Fatal(err)
	}
	buildRouter := func() http.Handler {
		return newAPIHandler(pool, app.Config{Auth: authConfigForTest()}, func(next http.Handler) http.Handler {
			return next
		}, nil, audio, nil, nil, nil)
	}
	const origin = "http://example.com"
	const request = `{"action":"EXPLAIN_WITH_SOURCES","context":{"type":"FREE_CHAT"},"message":"When do I use since and for?"}`
	disabled := buildRouter()
	cookie := registerAndLogin(t, disabled, "birdie-rag@example.test", "Example learner")
	response := apiRequest(disabled, http.MethodPost, "/api/birdie/chat", request, origin, cookie)
	requireStatus(t, response, 422)
	if !strings.Contains(response.Body.String(), "CONTEXT_NOT_ENABLED") {
		t.Fatal("disabled RAG must return CONTEXT_NOT_ENABLED")
	}
	t.Setenv("BIRDIE_RAG_ENABLED", "true")
	handler := buildRouter()
	response = apiRequest(handler, http.MethodGet, "/api/birdie/availability", "", origin, cookie)
	requireStatus(t, response, 200)
	if !strings.Contains(response.Body.String(), `"knowledgeAvailable":true`) {
		t.Fatal("availability did not advertise RAG")
	}
	response = apiRequest(handler, http.MethodPost, "/api/birdie/chat", request, origin)
	requireStatus(t, response, 401)
	response = apiRequest(handler, http.MethodPost, "/api/birdie/chat",
		`{"action":"EXPLAIN_WITH_SOURCES","context":{"type":"FREE_CHAT"},"message":"What is the surface temperature of Mercury?"}`, origin, cookie)
	requireStatus(t, response, 422)
	if !strings.Contains(response.Body.String(), "INSUFFICIENT_CONTEXT") || calls.Load() != 0 {
		t.Fatal("disabled, unauthorized or unmatched requests reached the model")
	}
	response = apiRequest(handler, http.MethodPost, "/api/birdie/chat", request, origin, cookie)
	requireStatus(t, response, 200)
	var result struct{ Data birdie.ChatResponse }
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result.Data.Answer, "The shop has been open since Monday.") ||
		len(result.Data.Sources) != 1 || result.Data.Sources[0].ID != "since-and-for" ||
		result.Data.Sources[0].Title == "" || calls.Load() != 1 {
		t.Fatalf("the mock answer must use the retrieved passage and cite its source: %+v", result.Data)
	}
	response = apiRequest(handler, http.MethodGet, "/api/birdie/availability", "", origin, cookie)
	requireStatus(t, response, 200)
	if !strings.Contains(response.Body.String(), `"remaining":9`) {
		t.Fatal("grounded explanation must consume one Birdie call")
	}
}
