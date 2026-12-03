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

func TestGroqPromptRejectsProhibitedText(t *testing.T) {
	client := NewGroqClient("fixture-provider-key", nil)
	for _, model := range []string{PrimaryModel, FallbackModel} {
		for _, text := range []string{"learner@example.test", "Bearer fixturesecret", "fixture-provider-key"} {
			req := ChatRequest{Action: ExplainContent, Message: "Explain a word.", History: []Message{{Role: "user", Content: text}}}
			if _, err := client.Prepare(model, req, LearningContext{}, 0); !errors.Is(err, ErrProhibitedData) {
				t.Fatalf("model %s should reject private history, got %v", model, err)
			}
		}
	}
}

func TestGroqDispatchAndClassification(t *testing.T) {
	status, reply := 200, `{"choices":[{"message":{"content":"{\"answer\":\"ok\"}"}}],"usage":{"total_tokens":15}}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer fixture-key" {
			t.Error("expected backend authorization")
		}
		body, err := io.ReadAll(r.Body)
		if err != nil || !strings.Contains(string(body), PrimaryModel) ||
			!strings.Contains(string(body), `"max_completion_tokens":600`) ||
			strings.Contains(string(body), "fixture-key") {
			t.Error("unexpected provider projection")
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, reply)
	}))
	defer server.Close()
	client := NewGroqClient("fixture-key", server.Client())
	client.endpoint = server.URL
	prompt, err := client.Prepare(PrimaryModel, ChatRequest{Action: ExplainContent, Message: "Explain a word."}, LearningContext{}, 0)
	if err != nil {
		t.Fatal(err)
	}
	result, err := client.Generate(context.Background(), prompt, nil)
	if err != nil || result.TotalTokens != 15 || string(result.Content) != `{"answer":"ok"}` {
		t.Fatalf("unexpected result: %+v %v", result, err)
	}
	status, reply = 429, `{"error":{"code":"rate_limit_exceeded"}}`
	if _, err := client.Generate(t.Context(), prompt, nil); !errors.Is(err, ProviderRateLimit) {
		t.Fatal(err)
	}
	reply = `{"error":{"code":"model_rate_limit_exceeded"}}`
	if _, err := client.Generate(t.Context(), prompt, nil); !errors.Is(err, ProviderModelLimit) {
		t.Fatal(err)
	}
	reply = `{"error":{"code":"organization_rate_limit_exceeded"}}`
	if _, err := client.Generate(t.Context(), prompt, nil); !errors.Is(err, ProviderSharedFailure) {
		t.Fatal(err)
	}
}

func TestRateLimitHeaderWindows(t *testing.T) {
	h := http.Header{}
	h.Set("Retry-After", "2")
	h.Set("X-Ratelimit-Remaining-requests", "0")
	h.Set("X-Ratelimit-Reset-requests", "3m")
	h.Set("X-Ratelimit-Remaining-tokens", "0")
	h.Set("X-Ratelimit-Reset-tokens", "5s")
	if got := rateLimitDelay(h, time.Now()); got != 3*time.Minute {
		t.Fatalf("got %v", got)
	}
	h.Set("X-Ratelimit-Remaining-requests", "10")
	if got := rateLimitDelay(h, time.Now()); got != 5*time.Second {
		t.Fatalf("minute token window: %v", got)
	}
}
