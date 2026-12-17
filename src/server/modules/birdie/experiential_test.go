package birdie

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestExperientialPromptRejectsProhibitedText(t *testing.T) {
	client := NewExperientialClient(ExperientialConfig{APIKey: "fixture-provider-key"}, nil)
	for _, model := range []string{PrimaryModel, FallbackModel} {
		for _, text := range []string{"learner@example.test", "Bearer fixturesecret", "cfut_fixture-token", "xpl_fixture-token", "sk-fixture-token", "fixture-provider-key", "AIza" + strings.Repeat("x", 35), "AQ." + strings.Repeat("x", 40)} {
			req := ChatRequest{Action: ExplainContent, Message: "Explain a word.", History: []Message{{Role: "user", Content: text}}}
			if _, err := client.Prepare(model, req, LearningContext{}, 0); !errors.Is(err, ErrProhibitedData) {
				t.Fatalf("model %s should reject private history, got %v", model, err)
			}
		}
	}
}

func TestExperientialDispatchAndClassification(t *testing.T) {
	status, reply := 200, `{"choices":[{"message":{"content":"{\"answer\":\"ok\"}"}}],"usage":{"total_tokens":15,"completion_tokens":5}}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			t.Error("unexpected request path")
		}
		if r.Header.Get("Authorization") != "Bearer fixture-key" {
			t.Error("expected backend authorization")
		}
		if r.Header.Get("X-Explabs-Storage") != "none" {
			t.Error("expected gateway prompt and response storage to be disabled")
		}
		body, err := io.ReadAll(r.Body)
		if err != nil || !strings.Contains(string(body), PrimaryModel) ||
			!strings.Contains(string(body), `"max_tokens":1000`) ||
			!strings.Contains(string(body), `"reasoning_effort":"low"`) ||
			strings.Contains(string(body), "fixture-key") {
			t.Error("unexpected provider projection")
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, reply)
	}))
	defer server.Close()
	client := NewExperientialClient(ExperientialConfig{APIKey: "fixture-key", BaseURL: server.URL, MaxTokens: MaxOutputTokens, ReasoningEffort: "low"}, server.Client())
	prompt, err := client.Prepare(PrimaryModel, ChatRequest{Action: ExplainContent, Message: "Explain a word."}, LearningContext{}, 0)
	if err != nil {
		t.Fatal(err)
	}
	result, err := client.Generate(context.Background(), prompt, nil)
	if err != nil || result.TotalTokens != 15 || result.OutputTokens == nil || *result.OutputTokens != 5 || string(result.Content) != `{"answer":"ok"}` {
		t.Fatalf("unexpected result: %+v %v", result, err)
	}
	status, reply = 429, `{"error":{"code":"rate_limit_exceeded","message":"fixture quota error"}}`
	if result, err := client.Generate(t.Context(), prompt, nil); !errors.Is(err, ProviderRateLimit) || result.Cooldown != time.Minute {
		t.Fatalf("expected shared cooldown, got %+v %v", result, err)
	}
	status, reply = 429, `{"error":{"code":"unavailable_route","message":"This model is at capacity right now."}}`
	if result, err := client.Generate(t.Context(), prompt, nil); !errors.Is(err, ProviderModelLimit) || result.Cooldown != time.Minute {
		t.Fatalf("expected model-scoped capacity failure, got %+v %v", result, err)
	}
	status = http.StatusForbidden
	if _, err := client.Generate(t.Context(), prompt, nil); !errors.Is(err, ProviderInvalidCredentials) {
		t.Fatal(err)
	}
}

func TestExperientialImageProjection(t *testing.T) {
	client := NewExperientialClient(ExperientialConfig{APIKey: "fixture-key", MaxTokens: MaxOutputTokens, ReasoningEffort: "low"}, nil)
	image := []byte("\x89PNG\r\n\x1a\n")
	review := &ReviewEvidence{RequiresImage: true, Images: [][]byte{image}}
	request := ChatRequest{Action: ExplainMistake, Message: "Explain my answer."}
	prompt, err := client.Prepare(FallbackModel, request, LearningContext{Review: review}, 1024)
	if err != nil {
		t.Fatal(err)
	}
	if parts, ok := prompt.request.Messages[1].Content.([]map[string]any); !ok || len(parts) != 2 || parts[1]["type"] != "image_url" {
		t.Fatalf("vision model did not receive the approved image")
	}
	if prompt.request.ReasoningEffort != "" {
		t.Fatal("Luna must use its provider-default reasoning effort")
	}
	if _, err := client.Prepare(PrimaryModel, request, LearningContext{Review: review}, 1024); !errors.Is(err, ErrInvalidContext) {
		t.Fatalf("text model must reject an image-essential review: %v", err)
	}
	review.RequiresImage = false
	prompt, err = client.Prepare(PrimaryModel, request, LearningContext{Review: review}, 1024)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := prompt.request.Messages[1].Content.(string); !ok {
		t.Fatal("text alternative sent non-text content to DeepSeek")
	}
}

func TestRateLimitHeaderWindows(t *testing.T) {
	now := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	h := http.Header{}
	h.Set("Retry-After", "2")
	if got := rateLimitDelay(h, now); got != 2*time.Second {
		t.Fatalf("Retry-After seconds: got %v", got)
	}
	h.Set("Retry-After", now.Add(5*time.Second).Format(http.TimeFormat))
	if got := rateLimitDelay(h, now); got != 5*time.Second {
		t.Fatalf("Retry-After date: got %v", got)
	}
}

func TestExperientialAgentPromptPreparationAndBounds(t *testing.T) {
	client := NewExperientialClient(ExperientialConfig{APIKey: "fixture-secret", MaxTokens: MaxOutputTokens, ReasoningEffort: "low"}, nil)
	req := ChatRequest{Action: ExplainWithSources, Context: Context{Type: LessonTeaching, ID: "secret-lesson-id"}, Message: "Khi nào dùng since và for?"}
	tools := []ToolDefinition{{Name: ToolSearchLesson, Description: "search lesson", Parameters: "{}"}}

	outline := []KnowledgeSource{{ID: "teaching:b3200000-0000-4000-8000-000000000001@1:1", Title: "Since and for"}}
	planPrompt, err := client.PrepareAgentPlan(PrimaryModel, req, tools, outline)
	if err != nil {
		t.Fatal(err)
	}
	if planPrompt.request.MaxTokens != PlannerMaxTokens || planPrompt.request.ReasoningEffort != "none" {
		t.Fatalf("unexpected plan settings: maxTokens=%d effort=%q", planPrompt.request.MaxTokens, planPrompt.request.ReasoningEffort)
	}
	userJSON, ok := planPrompt.request.Messages[1].Content.(string)
	if !ok || strings.Contains(userJSON, "secret-lesson-id") || strings.Contains(userJSON, "fixture-secret") || !strings.Contains(userJSON, `"lessonSources"`) {
		t.Fatalf("plan payload must include lessonSources and must not leak resource IDs or secrets: %v", planPrompt.request.Messages[1].Content)
	}
	planLuna, err := client.PrepareAgentPlan(FallbackModel, req, tools, outline)
	if err != nil || planLuna.request.ReasoningEffort != "" || planLuna.request.MaxTokens != MaxOutputTokens {
		t.Fatalf("planner fallback prompt should clear reasoning effort and use full output cap: err=%v effort=%q maxTokens=%d", err, planLuna.request.ReasoningEffort, planLuna.request.MaxTokens)
	}
	if _, err := client.PrepareAgentPlan("unknown-model", req, tools, outline); !errors.Is(err, ErrInvalidConfiguration) {
		t.Fatalf("planner must reject unknown model, got %v", err)
	}
	if _, err := client.PrepareAgentPlan(PrimaryModel, req, tools, []KnowledgeSource{{ID: "teaching:t1@1:1", Title: "learner@example.test"}}); !errors.Is(err, ErrProhibitedData) {
		t.Fatalf("planner must reject prohibited text in lessonSources, got %v", err)
	}

	evidence := []knowledgePassage{{KnowledgeSource: KnowledgeSource{ID: "teaching:t1@1:1", Title: "Since and for"}, Text: "Use since for start time."}}
	stepPrompt, err := client.PrepareAgentStep(PrimaryModel, req, evidence, 1, tools)
	if err != nil || stepPrompt.request.MaxTokens != PlannerMaxTokens || stepPrompt.request.ReasoningEffort != "none" {
		t.Fatalf("PrepareAgentStep failed: err=%v maxTokens=%d effort=%q", err, stepPrompt.request.MaxTokens, stepPrompt.request.ReasoningEffort)
	}
	stepLuna, err := client.PrepareAgentStep(FallbackModel, req, evidence, 1, tools)
	if err != nil || stepLuna.request.ReasoningEffort != "" || stepLuna.request.MaxTokens != MaxOutputTokens {
		t.Fatalf("step fallback prompt should clear reasoning effort and use full output cap: err=%v effort=%q maxTokens=%d", err, stepLuna.request.ReasoningEffort, stepLuna.request.MaxTokens)
	}
	if _, err := client.PrepareAgentStep("unknown-model", req, evidence, 1, tools); !errors.Is(err, ErrInvalidConfiguration) {
		t.Fatalf("step must reject unknown model, got %v", err)
	}

	finalLuna, err := client.PrepareAgentFinal(FallbackModel, req, evidence)
	if err != nil || finalLuna.request.ReasoningEffort != "" {
		t.Fatalf("final Luna prompt should clear reasoning effort: err=%v effort=%q", err, finalLuna.request.ReasoningEffort)
	}

	directPrompt, err := client.PrepareAgentDirectLLM(PrimaryModel, req)
	if err != nil || directPrompt.request.MaxTokens != MaxOutputTokens {
		t.Fatalf("PrepareAgentDirectLLM failed: %v", err)
	}
	if directJSON, ok := directPrompt.request.Messages[1].Content.(string); !ok || !strings.Contains(directJSON, `"stage":"direct_llm"`) || strings.Contains(directJSON, "secret-lesson-id") {
		t.Fatalf("unexpected direct LLM payload: %v", directPrompt.request.Messages[1].Content)
	}

	privateReq := ChatRequest{Action: ExplainWithSources, Context: Context{Type: WorldMap}, Message: "Contact me at learner@example.test"}
	if _, err := client.PrepareAgentPlan(PrimaryModel, privateReq, tools, nil); !errors.Is(err, ErrProhibitedData) {
		t.Fatalf("expected ErrProhibitedData on private input, got %v", err)
	}
}

func TestExperientialConcurrencyLimit(t *testing.T) {
	var inFlight, peak atomic.Int32
	gate := make(chan struct{})
	started := make(chan struct{}, 3)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cur := inFlight.Add(1)
		for {
			prev := peak.Load()
			if cur <= prev || peak.CompareAndSwap(prev, cur) {
				break
			}
		}
		started <- struct{}{}
		<-gate
		inFlight.Add(-1)
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"{\"answer\":\"ok\"}"}}],"usage":{"total_tokens":10,"completion_tokens":5}}`)
	}))
	defer server.Close()

	client := NewExperientialClient(ExperientialConfig{
		APIKey:          "sk-fixture-key",
		BaseURL:         server.URL,
		MaxTokens:       MaxOutputTokens,
		ReasoningEffort: "none",
		MaxConcurrency:  3,
	}, server.Client())
	prompt, err := client.Prepare(PrimaryModel, ChatRequest{Action: ExplainContent, Message: "Explain since."}, LearningContext{}, 0)
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := client.Generate(context.Background(), prompt, nil); err != nil {
				t.Errorf("slot call failed: %v", err)
			}
		}()
	}
	for i := 0; i < 3; i++ {
		<-started
	}

	// A 4th concurrent call must wait and fail with ProviderDeadline if its context expires while all 3 slots are busy.
	shortCtx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancel()
	if _, err := client.Generate(shortCtx, prompt, nil); !errors.Is(err, ProviderDeadline) {
		t.Fatalf("expected ProviderDeadline when 3 slots saturated, got %v", err)
	}

	close(gate)
	wg.Wait()
	if got := peak.Load(); got != 3 {
		t.Fatalf("peak concurrent upstream requests = %d, want 3", got)
	}
}
