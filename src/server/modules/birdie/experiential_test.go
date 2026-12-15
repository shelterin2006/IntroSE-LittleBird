package birdie

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestExperientialPromptRejectsProhibitedText(t *testing.T) {
	client := NewExperientialClient(ExperientialConfig{APIKey: "fixture-provider-key"}, nil)
	for _, model := range []string{PrimaryModel, FallbackModel} {
		for _, text := range []string{"learner@example.test", "Bearer fixturesecret", "cfut_fixture-token", "xpl_fixture-token", "fixture-provider-key", "AIza" + strings.Repeat("x", 35), "AQ." + strings.Repeat("x", 40)} {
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
