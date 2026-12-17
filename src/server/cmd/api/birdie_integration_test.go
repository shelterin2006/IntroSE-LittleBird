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
	t.Setenv("BIRDIE_RAG_ENABLED", "true")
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
	seedBirdieReviewText(t, pool, &lesson)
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
	reviewBody := fmt.Sprintf(`{"action":"EXPLAIN_WITH_SOURCES","context":{"type":"QUESTION_REVIEW","attemptId":%q,"id":%q},"message":"Explain invoice due dates."}`, active.Data.ID, question.ID)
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
	checkBirdie(http.MethodPost, "/api/birdie/chat", `{"action":"SUGGEST_PRACTICE","context":{"type":"FREE_CHAT"},"message":"Please recommend a lesson."}`, owner, http.StatusBadRequest, "INVALID_CONTEXT")
	checkBirdie(http.MethodPost, "/api/birdie/chat", reviewBody, owner, http.StatusNotFound, "CONTEXT_NOT_FOUND")
	checkBirdie(http.MethodPost, "/api/birdie/chat", reviewBody, nil, http.StatusUnauthorized, "UNAUTHENTICATED")
	requireStatus(t, apiRequest(handler, http.MethodPost, "/api/v1/attempts/"+active.Data.ID+"/submit", "", origin, owner), http.StatusOK)
	checkBirdie(http.MethodPost, "/api/birdie/chat", strings.Replace(reviewBody, "EXPLAIN_WITH_SOURCES", "SUGGEST_PRACTICE", 1), owner, http.StatusBadRequest, "INVALID_CONTEXT")
	checkBirdie(http.MethodPost, "/api/birdie/chat", reviewBody, foreign, http.StatusNotFound, "CONTEXT_NOT_FOUND")
	if got := providerCalls.Load(); got != 0 {
		t.Fatalf("denied requests used %d provider calls", got)
	}

	// A new unfinished attempt must not block the previous result or grounded Map chat.
	requireStatus(t, apiRequest(handler, http.MethodPost, "/api/v1/lessons/"+lesson.ID+"/attempts", "", origin, owner), http.StatusCreated)
	checkBirdie(http.MethodPost, "/api/birdie/chat", reviewBody, owner, http.StatusOK, "sources")
	checkBirdie(http.MethodPost, "/api/birdie/chat", fmt.Sprintf(`{"action":"EXPLAIN_WITH_SOURCES","context":{"type":"WORLD_MAP"},"message":%q}`, question.Prompt), owner, http.StatusOK, "sources")
	checkBirdie(http.MethodGet, "/api/birdie/availability", "", owner, http.StatusOK, `"remainingTokens":9880`)
	checkBirdie(http.MethodGet, "/api/birdie/availability", "", foreign, http.StatusOK, `"remainingTokens":10000`)
	if got := providerCalls.Load(); got != 6 {
		t.Fatalf("two agentic grounded chats used %d provider calls, want six (plan+step+final each)", got)
	}

	// Placement reuses the same pinned item and cannot borrow current lesson teachings.
	if _, err := pool.Exec(t.Context(), "UPDATE lesson_attempts SET kind='diagnostic' WHERE id=$1", active.Data.ID); err != nil {
		t.Fatal(err)
	}
	checkBirdie(http.MethodPost, "/api/birdie/chat", reviewBody, foreign, http.StatusNotFound, "CONTEXT_NOT_FOUND")
	checkBirdie(http.MethodPost, "/api/birdie/chat", reviewBody, owner, http.StatusOK, "Invoice due dates specify when payment is due.")

	ctx := t.Context()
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
}

type birdieFixtureTransport func(*http.Request) (*http.Response, error)

func (f birdieFixtureTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func configureBirdieTestProvider(t *testing.T) *atomic.Int32 {
	t.Helper()
	t.Setenv("BIRDIE_ENABLED", "true")
	t.Setenv("BIRDIE_RAG_ENABLED", "false")
	t.Setenv("BIRDIE_FREE_TIER_VERIFIED", "true")
	t.Setenv("LLM_API_KEY", "fixture-key")
	t.Setenv("BIRDIE_IMAGE_TOKEN_COST", "512")
	t.Setenv("BIRDIE_QUOTA_BOOTSTRAP", "confirmed-clear")
	t.Setenv("BIRDIE_GLOBAL_DAILY_LIMIT", "100")
	t.Setenv("BIRDIE_PROVIDER_WINDOWS", fmt.Sprintf(`[
		{"seconds":60,"requests":30,"tokens":60000},
		{"model":%q,"seconds":60,"requests":30,"tokens":60000},
		{"model":%q,"seconds":60,"requests":30,"tokens":60000}]`, birdie.PrimaryModel, birdie.FallbackModel))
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
		var message string
		if json.Unmarshal(completion.Messages[1].Content, &message) == nil {
			var agentInput struct {
				Stage           string                   `json:"stage"`
				ContextType     string                   `json:"contextType"`
				Message         string                   `json:"message"`
				RemainingRounds int                      `json:"remainingRounds"`
				LessonSources   []birdie.KnowledgeSource `json:"lessonSources"`
				WorkingEvidence []struct {
					ID   string `json:"id"`
					Text string `json:"text"`
				} `json:"workingEvidence"`
			}
			if json.Unmarshal([]byte(message), &agentInput) == nil && agentInput.Stage != "" {
				var fixture []byte
				var err error
				lower := strings.ToLower(agentInput.Message)
				toolForContext := func(ctxType string) string {
					switch ctxType {
					case string(birdie.WorldMap):
						return birdie.ToolSearchCatalogue
					case string(birdie.QuestionReview):
						return birdie.ToolSearchReviewEvidence
					default:
						return birdie.ToolSearchLesson
					}
				}
				switch agentInput.Stage {
				case "plan":
					if strings.Contains(lower, "mercury") {
						if agentInput.ContextType == string(birdie.QuestionReview) {
							fixture, err = json.Marshal(birdie.AgentPlan{Decision: "abstain", ToolCalls: []birdie.AgentToolCall{}})
						} else {
							fixture, err = json.Marshal(birdie.AgentPlan{Decision: "direct_llm", ToolCalls: []birdie.AgentToolCall{}})
						}
					} else if len(agentInput.LessonSources) > 0 && (strings.Contains(lower, "tóm tắt") || strings.Contains(lower, "dịch") || strings.Contains(lower, "ý chính")) {
						calls := make([]birdie.AgentToolCall, 0, min(len(agentInput.LessonSources), 2))
						for _, src := range agentInput.LessonSources[:min(len(agentInput.LessonSources), 2)] {
							calls = append(calls, birdie.AgentToolCall{
								Tool:         birdie.ToolGetSourceExcerpt,
								Query:        "",
								ContentTypes: []string{},
								SourceID:     src.ID,
							})
						}
						fixture, err = json.Marshal(birdie.AgentPlan{
							Decision:  "retrieve",
							ToolCalls: calls,
						})
					} else {
						query := agentInput.Message
						if strings.Contains(lower, "mốc thời gian") || strings.Contains(lower, "hiện tại hoàn thành") {
							query = "moc thoi gian hien tai hoan thanh"
						} else if strings.Contains(lower, "however") || strings.Contains(lower, "therefore") {
							query = "however therefore"
						} else if strings.Contains(lower, "part 6") {
							query = "Part 6 text completion connectors"
						}
						fixture, err = json.Marshal(birdie.AgentPlan{
							Decision: "retrieve",
							ToolCalls: []birdie.AgentToolCall{{
								Tool:         toolForContext(agentInput.ContextType),
								Query:        query,
								ContentTypes: []string{},
								SourceID:     "",
							}},
						})
					}
				case "step":
					if len(agentInput.WorkingEvidence) > 0 {
						fixture, err = json.Marshal(birdie.AgentStep{Decision: "answer", ToolCalls: []birdie.AgentToolCall{}})
					} else if agentInput.RemainingRounds > 0 && (strings.Contains(lower, "mốc thời gian") || strings.Contains(lower, "hiện tại hoàn thành")) {
						fixture, err = json.Marshal(birdie.AgentStep{
							Decision: "refine",
							ToolCalls: []birdie.AgentToolCall{{
								Tool:         toolForContext(agentInput.ContextType),
								Query:        "since and for",
								ContentTypes: []string{},
								SourceID:     "",
							}},
						})
					} else if agentInput.ContextType != string(birdie.QuestionReview) {
						fixture, err = json.Marshal(birdie.AgentStep{Decision: "direct_llm", ToolCalls: []birdie.AgentToolCall{}})
					} else {
						fixture, err = json.Marshal(birdie.AgentStep{Decision: "abstain", ToolCalls: []birdie.AgentToolCall{}})
					}
				case "final":
					refs := make([]string, 0, len(agentInput.WorkingEvidence))
					for _, p := range agentInput.WorkingEvidence {
						refs = append(refs, p.ID)
					}
					answer := ""
					if len(agentInput.WorkingEvidence) > 0 {
						answer = agentInput.WorkingEvidence[0].Text
					}
					fixture, err = json.Marshal(birdie.ChatResponse{
						Answer: answer, Examples: []birdie.Example{},
						RelatedConcepts: []string{}, RecommendedLessonIDs: []string{},
						EvidenceRefs: refs, FollowUpQuestions: []string{},
					})
				case "direct_llm":
					directAnswer := fmt.Sprintf("Câu hỏi \"%s\" nằm ngoài tài liệu bài học hiện có nên Birdie đã chuyển sang chế độ LLM trực tiếp để trả lời.", strings.TrimSpace(agentInput.Message))
					examples := []birdie.Example{}
					if strings.Contains(lower, "horse") {
						directAnswer = "\"Horse\" (danh từ) nghĩa là \"con ngựa\". Trong tiếng Anh giao tiếp và TOEIC, từ này cũng xuất hiện trong cụm từ như \"hold your horses\" (khoan đã, bình tĩnh nào)."
						examples = []birdie.Example{{English: "The horse ran across the field.", Vietnamese: "Con ngựa chạy băng qua cánh đồng."}}
					} else if strings.Contains(lower, "mercury") {
						directAnswer = "Nhiệt độ bề mặt sao Thủy (Mercury) dao động khoảng -180°C vào ban đêm đến khoảng 430°C vào ban ngày. Đây là kiến thức phổ thông ngoài bài học TOEIC."
					} else if strings.Contains(lower, "however") || strings.Contains(lower, "therefore") {
						directAnswer = "\"However\" dùng để chỉ sự tương phản (tuy nhiên), còn \"therefore\" dùng để chỉ kết quả (do đó)."
					}
					fixture, err = json.Marshal(birdie.ChatResponse{
						Answer: directAnswer, Examples: examples, KeyTakeaway: "Trả lời từ chế độ LLM trực tiếp (ngoài nguồn bài học).",
						RelatedConcepts: []string{}, RecommendedLessonIDs: []string{},
						EvidenceRefs: []string{}, FollowUpQuestions: []string{},
					})
				default:
					return nil, fmt.Errorf("unknown agent stage %q", agentInput.Stage)
				}
				if err != nil {
					return nil, err
				}
				body := fmt.Sprintf(`{"choices":[{"message":{"content":%q}}],"usage":{"total_tokens":50,"completion_tokens":20}}`, fixture)
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
			}
		}
		answer := "Fixture answer"
		references := []string{}
		if message != "" {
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
		body := fmt.Sprintf(`{"choices":[{"message":{"content":%q}}],"usage":{"total_tokens":50,"completion_tokens":20}}`, fixture)
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	t.Cleanup(func() { http.DefaultClient = original })
	return calls
}
