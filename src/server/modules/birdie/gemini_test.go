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

func TestGeminiPromptRejectsProhibitedText(t *testing.T) {
	client := NewGeminiClient("fixture-provider-key", nil)
	for _, model := range []string{PrimaryModel, FallbackModel} {
		for _, text := range []string{"learner@example.test", "Bearer fixturesecret", "fixture-provider-key", "AIza" + strings.Repeat("x", 35), "AQ." + strings.Repeat("x", 40)} {
			req := ChatRequest{Action: ExplainContent, Message: "Explain a word.", History: []Message{{Role: "user", Content: text}}}
			if _, err := client.Prepare(model, req, LearningContext{}, 0); !errors.Is(err, ErrProhibitedData) {
				t.Fatalf("model %s should reject private history, got %v", model, err)
			}
		}
	}
}

func TestGeminiDispatchAndClassification(t *testing.T) {
	status, reply := 200, `{"choices":[{"message":{"content":"{\"answer\":\"ok\"}"}}],"usage":{"total_tokens":15}}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer fixture-key" {
			t.Error("expected backend authorization")
		}
		body, err := io.ReadAll(r.Body)
		if err != nil || !strings.Contains(string(body), PrimaryModel) ||
			!strings.Contains(string(body), `"max_completion_tokens":600`) ||
			!strings.Contains(string(body), `"reasoning_effort":"minimal"`) ||
			strings.Contains(string(body), "fixture-key") {
			t.Error("unexpected provider projection")
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, reply)
	}))
	defer server.Close()
	client := NewGeminiClient("fixture-key", server.Client())
	if client.endpoint != "https://generativelanguage.googleapis.com/v1beta/openai/chat/completions" {
		t.Fatal("expected Gemini's Chat Completions endpoint")
	}
	client.endpoint = server.URL
	prompt, err := client.Prepare(PrimaryModel, ChatRequest{Action: ExplainContent, Message: "Explain a word."}, LearningContext{}, 0)
	if err != nil {
		t.Fatal(err)
	}
	result, err := client.Generate(context.Background(), prompt, nil)
	if err != nil || result.TotalTokens != 15 || string(result.Content) != `{"answer":"ok"}` {
		t.Fatalf("unexpected result: %+v %v", result, err)
	}
	status, reply = 429, `{"error":{"code":429,"status":"RESOURCE_EXHAUSTED"}}`
	if _, err := client.Generate(t.Context(), prompt, nil); !errors.Is(err, ProviderRateLimit) {
		t.Fatal(err)
	}
	reply = `{"error":{"code":429,"details":[{"@type":"type.googleapis.com/google.rpc.QuotaFailure","violations":[{"quotaDimensions":{"model":"` + PrimaryModel + `"}}]}]}}`
	if _, err := client.Generate(t.Context(), prompt, nil); !errors.Is(err, ProviderModelLimit) {
		t.Fatal(err)
	}
	reply = `{"error":{"code":429,"details":[{"@type":"type.googleapis.com/google.rpc.QuotaFailure","violations":[{"quotaDimensions":{"model":"` + PrimaryModel + `"}},{}]}]}}`
	if _, err := client.Generate(t.Context(), prompt, nil); !errors.Is(err, ProviderRateLimit) {
		t.Fatal(err)
	}
	status, reply = 400, `{"error":{"code":400,"details":[{"@type":"type.googleapis.com/google.rpc.ErrorInfo","reason":"API_KEY_INVALID"}]}}`
	if _, err := client.Generate(t.Context(), prompt, nil); !errors.Is(err, ProviderInvalidCredentials) {
		t.Fatal(err)
	}
}

func TestRateLimitHeaderWindows(t *testing.T) {
	h := http.Header{}
	h.Set("Retry-After", "2")
	details := []geminiErrorDetail{{Type: "type.googleapis.com/google.rpc.RetryInfo", RetryDelay: "5.5s"}}
	if got := rateLimitDelay(h, details, time.Now()); got != 5500*time.Millisecond {
		t.Fatalf("got %v", got)
	}
	if got := rateLimitDelay(h, nil, time.Now()); got != 2*time.Second {
		t.Fatalf("Retry-After: got %v", got)
	}
}
