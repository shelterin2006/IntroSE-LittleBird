package birdie

import (
	"context"
	"errors"
	"testing"
)

type observedReaders struct {
	reviewCalls int
}

func (o *observedReaders) ResolveReview(_ context.Context, _ string, _ Context) (ReviewEvidence, error) {
	o.reviewCalls++
	return ReviewEvidence{Correct: "fixture"}, nil
}

func (*observedReaders) RecheckReview(context.Context, string, Context) error { return nil }

func TestResolveAction(t *testing.T) {
	for _, tc := range []struct {
		action      Action
		contextType ContextType
		reviewCalls int
		err         error
	}{
		{ExplainContent, FreeChat, 0, nil},
		{ExplainMistake, QuestionReview, 1, nil},
		{ExplainContent, NotebookWord, 0, ErrContextDisabled},
		{ExplainContent, SpacedReviewResult, 0, ErrContextDisabled},
		{ExplainMistake, FreeChat, 0, ErrInvalidContext},
	} {
		t.Run(string(tc.action)+"/"+string(tc.contextType), func(t *testing.T) {
			readers := &observedReaders{}
			r := ContextResolver{Review: readers}
			_, err := r.Resolve(t.Context(), "learner", ChatRequest{
				Action: tc.action, Context: Context{Type: tc.contextType},
			})
			if !errors.Is(err, tc.err) || readers.reviewCalls != tc.reviewCalls {
				t.Fatalf("review calls=%d error=%v", readers.reviewCalls, err)
			}
		})
	}
}
