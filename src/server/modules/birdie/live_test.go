package birdie

import (
	"os"
	"testing"
)

func TestGroqLiveSmoke(t *testing.T) {
	if os.Getenv("BIRDIE_LIVE_SMOKE") != "1" || os.Getenv("BIRDIE_FREE_TIER_VERIFIED") != "true" {
		t.Skip("opt-in Free Tier smoke")
	}
	key := os.Getenv("GROQ_API_KEY")
	if key == "" {
		t.Fatal("backend key missing")
	}
	client := NewGroqClient(key, nil)
	for _, model := range []string{PrimaryModel, FallbackModel} {
		t.Run(model, func(t *testing.T) {
			request := ChatRequest{Action: ExplainContent, Message: "Give one short example using since."}
			prompt, err := client.Prepare(model, request, LearningContext{}, 0)
			if err != nil {
				t.Fatal(err)
			}
			result, err := client.Generate(t.Context(), prompt, nil)
			if err != nil {
				t.Fatalf("provider failed: %v", err)
			}
			if _, err = ValidateCandidate(result.Content, request.Action, AllowedReferences{}); err != nil {
				t.Fatal(err)
			}
			t.Logf("validated live response, total tokens=%d", result.TotalTokens)
		})
	}
}
