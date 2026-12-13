package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"littlebird/server/app"
	"littlebird/server/modules/birdie"
	"littlebird/server/modules/content"
	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/delivery"
)

func TestBirdieProductionRouterUsesNoStoreAndSessionAuthentication(t *testing.T) {
	t.Setenv("BIRDIE_ENABLED", "false")
	pool := apiDatabase(t)
	audio, err := content.NewAudioPolicy("")
	if err != nil {
		t.Fatal(err)
	}
	handler := newAPIHandler(pool, app.Config{Auth: authConfigForTest()}, func(next http.Handler) http.Handler { return next }, nil, audio, nil, nil, nil)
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

func TestBirdieProductionRouterAllowsChatWithUnfinishedWork(t *testing.T) {
	providerCalls := configureBirdieTestProvider(t)
	pool := apiDatabase(t)
	audio, err := content.NewAudioPolicy("")
	if err != nil {
		t.Fatal(err)
	}
	passThrough := func(next http.Handler) http.Handler { return next }
	config := app.Config{Auth: authConfigForTest()}
	handler := newAPIHandler(pool, config, passThrough, nil, audio, nil, nil, nil)
	owner := registerAndLogin(t, handler, "birdie-owner@example.test", "Birdie owner")
	foreign := registerAndLogin(t, handler, "birdie-foreign@example.test", "Birdie foreign learner")
	registerAndLogin(t, handler, "quest-admin@example.test", "Fixture creator")
	lesson := seedQuestRouterLessons(t, pool)
	question := lesson.Groups[0].Questions[0]
	t.Setenv("BIRDIE_APPROVED_QUESTIONS", fmt.Sprintf("%s@%d", question.ID, question.Version))
	handler = newAPIHandler(pool, config, passThrough, nil, audio, nil, nil, nil)

	const origin = "http://example.com"
	start := apiRequest(handler, http.MethodPost, "/api/v1/lessons/"+lesson.ID+"/attempts", "", origin, owner)
	requireStatus(t, start, http.StatusCreated)
	var active struct{ Data attempts.Attempt }
	if err := json.Unmarshal(start.Body.Bytes(), &active); err != nil || active.Data.ID == "" {
		t.Fatalf("missing started attempt: %v", err)
	}
	reviewBody := fmt.Sprintf(`{"action":"EXPLAIN_MISTAKE","context":{"type":"QUESTION_REVIEW","attemptId":%q,"id":%q},"message":"Please explain the answer."}`, active.Data.ID, question.ID)
	checkBirdie := func(method, path, body string, cookie *http.Cookie, status int, code string) {
		t.Helper()
		var cookies []*http.Cookie
		if cookie != nil {
			cookies = append(cookies, cookie)
		}
		response := apiRequest(handler, method, path, body, origin, cookies...)
		requireStatus(t, response, status)
		if response.Header().Get("Cache-Control") != "no-store" || !strings.Contains(response.Body.String(), code) {
			t.Fatalf("%s %s: unexpected cache policy or response code", method, path)
		}
	}
	checkBirdie(http.MethodGet, "/api/birdie/availability", "", owner, http.StatusOK, `"available":true`)
	checkBirdie(http.MethodPost, "/api/birdie/chat", reviewBody, owner, http.StatusNotFound, "CONTEXT_NOT_FOUND")
	checkBirdie(http.MethodPost, "/api/birdie/chat", reviewBody, nil, http.StatusUnauthorized, "UNAUTHENTICATED")
	requireStatus(t, apiRequest(handler, http.MethodPost, "/api/v1/attempts/"+active.Data.ID+"/submit", "", origin, owner), http.StatusOK)
	checkBirdie(http.MethodPost, "/api/birdie/chat", reviewBody, foreign, http.StatusNotFound, "CONTEXT_NOT_FOUND")
	if got := providerCalls.Load(); got != 0 {
		t.Fatalf("denied requests used %d provider calls", got)
	}

	// A new unfinished attempt must not block the previous result or free chat.
	requireStatus(t, apiRequest(handler, http.MethodPost, "/api/v1/lessons/"+lesson.ID+"/attempts", "", origin, owner), http.StatusCreated)
	checkBirdie(http.MethodPost, "/api/birdie/chat", reviewBody, owner, http.StatusOK, "Fixture answer")
	checkBirdie(http.MethodPost, "/api/birdie/chat", `{"action":"EXPLAIN_CONTENT","context":{"type":"FREE_CHAT"},"message":"Explain since and for."}`, owner, http.StatusOK, "Fixture answer")
	checkBirdie(http.MethodGet, "/api/birdie/availability", "", owner, http.StatusOK, `"remaining":8`)
	checkBirdie(http.MethodGet, "/api/birdie/availability", "", foreign, http.StatusOK, `"remaining":10`)
	if got := providerCalls.Load(); got != 2 {
		t.Fatalf("review and free chat used %d provider calls, want two", got)
	}

	// Create published maps after the lesson award so these unlocks have not been backfilled.
	ctx := t.Context()
	const lockedLesson = "50000000-0000-4000-8000-000000000002"
	for _, placement := range []struct {
		slug, lessonID string
		level          int
	}{{"birdie-open", lesson.ID, 1}, {"birdie-locked", lockedLesson, 10}} {
		if _, err := pool.Exec(ctx, `WITH map AS (
			INSERT INTO game_maps (slug,title,asset_key,status,required_level) VALUES ($1,$1,'fixture','published',$2) RETURNING id
		), location AS (
			INSERT INTO map_locations (map_id,slug,title,kind,toeic_part,x,y,position,status)
			SELECT id,'grammar','Grammar','training',5,1,1,1,'published' FROM map RETURNING id
		)
		INSERT INTO lesson_placements (location_id,lesson_id,position,status) SELECT id,$3,1,'published' FROM location`,
			placement.slug, placement.level, placement.lessonID); err != nil {
			t.Fatal(err)
		}
	}
	var ownerID string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM users WHERE email='birdie-owner@example.test'`).Scan(&ownerID); err != nil {
		t.Fatal(err)
	}
	var fallbackSent bool
	_, err = birdie.PostgresFallback(pool, birdie.SubmittedReviewReader{})(ctx, ownerID, birdie.ChatRequest{}, birdie.LearningContext{},
		func(context.Context, func(error)) (birdie.ModelResult, error) {
			fallbackSent = true
			return birdie.ModelResult{}, nil
		})
	if err != nil || !fallbackSent {
		t.Fatalf("unfinished work blocked free-chat fallback: sent=%v, error=%v", fallbackSent, err)
	}
	practice := birdie.StoredPracticeReader{Lessons: delivery.NewSQLContentReader(pool)}
	projection, err := practice.ResolvePractice(ctx, ownerID, &birdie.ReviewEvidence{ToeicPart: 5})
	if err != nil || len(projection.Candidates) != 1 || projection.Candidates[0].ID != lesson.ID {
		t.Fatalf("practice candidates ignored map permissions: %+v (%v)", projection.Candidates, err)
	}
	if err := practice.RecheckCandidates(ctx, ownerID, projection.Candidates); err != nil {
		t.Fatal(err)
	}
	var unlocks int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM learner_map_unlocks u JOIN game_maps m ON m.id=u.map_id
		WHERE u.owner_id=$1 AND m.slug IN ('birdie-open','birdie-locked')`, ownerID).Scan(&unlocks); err != nil || unlocks != 0 {
		t.Fatalf("Birdie practice changed world progress: %d unlocks (%v)", unlocks, err)
	}
}

type birdieFixtureTransport func(*http.Request) (*http.Response, error)

func (f birdieFixtureTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func configureBirdieTestProvider(t *testing.T) *atomic.Int32 {
	t.Helper()
	t.Setenv("BIRDIE_ENABLED", "true")
	t.Setenv("BIRDIE_RAG_ENABLED", "false")
	t.Setenv("BIRDIE_FREE_TIER_VERIFIED", "true")
	t.Setenv("GROQ_API_KEY", "fixture-key")
	t.Setenv("BIRDIE_IMAGE_TOKEN_COST", "512")
	t.Setenv("BIRDIE_QUOTA_BOOTSTRAP", "confirmed-clear")
	t.Setenv("BIRDIE_USER_DAILY_LIMIT", "10")
	t.Setenv("BIRDIE_GLOBAL_DAILY_LIMIT", "100")
	t.Setenv("BIRDIE_PROVIDER_WINDOWS", fmt.Sprintf(`[
		{"seconds":60,"requests":10,"tokens":20000},
		{"model":%q,"seconds":60,"requests":10,"tokens":20000},
		{"model":%q,"seconds":60,"requests":10,"tokens":20000}]`, birdie.PrimaryModel, birdie.FallbackModel))
	calls := new(atomic.Int32)
	original := http.DefaultClient
	http.DefaultClient = &http.Client{Transport: birdieFixtureTransport(func(req *http.Request) (*http.Response, error) {
		calls.Add(1)
		var completion struct {
			Messages []struct{ Content json.RawMessage }
		}
		if err := json.NewDecoder(req.Body).Decode(&completion); err != nil || len(completion.Messages) != 2 {
			return nil, fmt.Errorf("invalid Birdie fixture completion")
		}
		answer := "Fixture answer"
		references := []string{}
		var message string
		if json.Unmarshal(completion.Messages[1].Content, &message) == nil {
			var input struct {
				Action  string
				Context struct {
					Knowledge []struct{ ID, Text string }
				}
			}
			if err := json.Unmarshal([]byte(message), &input); err != nil {
				return nil, err
			}
			if input.Action == string(birdie.ExplainWithSources) {
				if len(input.Context.Knowledge) == 0 {
					return nil, fmt.Errorf("RAG fixture received no retrieved passage")
				}
				passage := input.Context.Knowledge[0]
				answer, references = passage.Text, []string{passage.ID}
			}
		}
		fixture, err := json.Marshal(birdie.ChatResponse{
			Answer: answer, Examples: []birdie.Example{}, RelatedConcepts: []string{},
			RecommendedLessonIDs: []string{}, EvidenceRefs: references, FollowUpQuestions: []string{},
		})
		if err != nil {
			return nil, err
		}
		body := fmt.Sprintf(`{"choices":[{"message":{"content":%q}}],"usage":{"total_tokens":50}}`, fixture)
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	t.Cleanup(func() { http.DefaultClient = original })
	return calls
}
