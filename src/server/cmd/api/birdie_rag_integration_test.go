package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"littlebird/server/app"
	"littlebird/server/modules/birdie"
	"littlebird/server/modules/content"
	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/persistence"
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
	disabled := buildRouter()
	cookie := registerAndLogin(t, disabled, "birdie-rag@example.test", "Example learner")
	foreign := registerAndLogin(t, disabled, "birdie-rag-foreign@example.test", "Foreign learner")
	registerAndLogin(t, disabled, "quest-admin@example.test", "Fixture creator")
	lesson := seedQuestRouterLessons(t, pool)
	request := fmt.Sprintf(`{"action":"EXPLAIN_WITH_SOURCES","context":{"type":"LESSON_TEACHING","id":%q},"message":"When do I use since and for?"}`, lesson.ID)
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
		`{"action":"EXPLAIN_WITH_SOURCES","context":{"type":"FREE_CHAT"},"message":"When do I use since and for?"}`, origin, cookie)
	requireStatus(t, response, 400)
	requireStatus(t, apiRequest(handler, http.MethodPost, "/api/birdie/chat", request, origin, cookie), 400)
	started := apiRequest(handler, http.MethodPost, "/api/v1/lessons/"+lesson.ID+"/attempts", "", origin, cookie)
	requireStatus(t, started, 201)
	var attempt struct{ Data attempts.Attempt }
	if err := json.Unmarshal(started.Body.Bytes(), &attempt); err != nil || attempt.Data.ID == "" {
		t.Fatalf("missing started attempt: %v", err)
	}
	question := lesson.Groups[0].Questions[0]
	review := fmt.Sprintf(`{"action":"EXPLAIN_WITH_SOURCES","context":{"type":"QUESTION_REVIEW","attemptId":%q,"id":%q},"message":"When do I use since and for?"}`, attempt.Data.ID, question.ID)
	requireStatus(t, apiRequest(handler, http.MethodPost, "/api/birdie/chat", review, origin, cookie), 404)
	requireStatus(t, apiRequest(handler, http.MethodPost, "/api/v1/attempts/"+attempt.Data.ID+"/submit", "", origin, cookie), 200)
	requireStatus(t, apiRequest(handler, http.MethodPost, "/api/birdie/chat", review, origin, foreign), 404)
	lesson.Teachings = []attempts.Teaching{{ID: "teaching-1", Title: "Grammar", Kind: "grammar", Body: "A grammar note.", Position: 1, DisplayPhase: "before"}}
	payload, err := persistence.EncodeLesson(lesson)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), "UPDATE fg04_lesson_manifests SET payload=$2 WHERE lesson_id=$1", lesson.ID, payload); err != nil {
		t.Fatal(err)
	}
	response = apiRequest(handler, http.MethodPost, "/api/birdie/chat",
		strings.Replace(request, "When do I use since and for?", "What is the surface temperature of Mercury?", 1), origin, cookie)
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
	response = apiRequest(handler, http.MethodPost, "/api/birdie/chat", review, origin, cookie)
	requireStatus(t, response, 200)
	if !strings.Contains(response.Body.String(), `"id":"since-and-for"`) || calls.Load() != 2 {
		t.Fatal("submitted lesson review did not return its grounded source")
	}
	response = apiRequest(handler, http.MethodGet, "/api/birdie/availability", "", origin, cookie)
	requireStatus(t, response, 200)
	if !strings.Contains(response.Body.String(), `"remainingTokens":960`) {
		t.Fatal("two grounded explanations must consume 40 output tokens")
	}
}
