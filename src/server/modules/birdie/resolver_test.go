package birdie

import (
	"context"
	"errors"
	"testing"
)

type observedReaders struct {
	reviewCalls, practiceCalls int
	review                     *ReviewEvidence
}

func (o *observedReaders) ResolveReview(_ context.Context, _ string, _ Context) (ReviewEvidence, error) {
	o.reviewCalls++
	return ReviewEvidence{Correct: "fixture"}, nil
}

func (o *observedReaders) ResolvePractice(_ context.Context, _ string, review *ReviewEvidence) (PracticeContext, error) {
	o.practiceCalls++
	o.review = review
	return PracticeContext{}, nil
}

func (*observedReaders) RecheckReview(context.Context, string, Context) error { return nil }
func (*observedReaders) RecheckCandidates(context.Context, string, []LessonCandidate) error {
	return nil
}

func TestResolveAction(t *testing.T) {
	for _, tc := range []struct {
		action                     Action
		contextType                ContextType
		reviewCalls, practiceCalls int
		err                        error
	}{
		{ExplainContent, FreeChat, 0, 0, nil},
		{ExplainMistake, QuestionReview, 1, 0, nil},
		{SuggestPractice, QuestionReview, 1, 1, nil},
		{SuggestPractice, FreeChat, 0, 1, nil},
		{ExplainContent, NotebookWord, 0, 0, ErrContextDisabled},
		{SuggestPractice, SpacedReviewResult, 0, 0, ErrContextDisabled},
		{ExplainMistake, FreeChat, 0, 0, ErrInvalidContext},
	} {
		t.Run(string(tc.action)+"/"+string(tc.contextType), func(t *testing.T) {
			readers := &observedReaders{}
			r := ContextResolver{Review: readers, Practice: readers}
			result, err := r.Resolve(t.Context(), "learner", ChatRequest{
				Action: tc.action, Context: Context{Type: tc.contextType},
			})
			if !errors.Is(err, tc.err) || readers.reviewCalls != tc.reviewCalls || readers.practiceCalls != tc.practiceCalls {
				t.Fatalf("review calls=%d practice calls=%d error=%v", readers.reviewCalls, readers.practiceCalls, err)
			}
			if tc.practiceCalls > 0 && readers.review != result.Review {
				t.Fatal("practice did not receive the authorized review")
			}
		})
	}
}
