package birdie

import (
	"context"
	"errors"
	"testing"
)

func TestPostgresFallbackSendsNonReviewWithoutDatabase(t *testing.T) {
	dispatch := PostgresFallback(nil, SubmittedReviewReader{})
	for _, kind := range []ContextType{FreeChat, LessonTeaching} {
		t.Run(string(kind), func(t *testing.T) {
			wantErr := errors.New("provider failure")
			calls := 0
			got, err := dispatch(t.Context(), "learner", ChatRequest{Context: Context{Type: kind}}, LearningContext{},
				func(ctx context.Context, wrote func(error)) (ModelResult, error) {
					calls++
					if ctx != t.Context() || wrote != nil {
						t.Fatal("send must use the original context without a write callback")
					}
					return ModelResult{TotalTokens: 12}, wantErr
				})
			if calls != 1 || got.TotalTokens != 12 || !errors.Is(err, wantErr) {
				t.Fatalf("send calls=%d, result=%+v, err=%v", calls, got, err)
			}
		})
	}
}
