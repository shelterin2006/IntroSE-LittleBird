package birdie

import (
	"context"
	"errors"
	"testing"
	"time"
)

type plannedGeneration struct {
	calls       []string
	primaryErr  error
	fallbackErr error
}

func (*plannedGeneration) Prepare(model string, _ ChatRequest, _ LearningContext, _ int) (PreparedPrompt, error) {
	return PreparedPrompt{body: []byte(model), Tokens: 10}, nil
}

func (g *plannedGeneration) Generate(_ context.Context, p PreparedPrompt, _ func(error)) (ModelResult, error) {
	model := string(p.body)
	g.calls = append(g.calls, model)
	if model == PrimaryModel && g.primaryErr != nil {
		return ModelResult{}, g.primaryErr
	}
	if model == FallbackModel && g.fallbackErr != nil {
		return ModelResult{}, g.fallbackErr
	}
	return ModelResult{Content: []byte(`{"answer":"Ví dụ.","examples":[],"keyTakeaway":"","relatedConcepts":[],"recommendedLessonIds":[],"evidenceRefs":[],"followUpQuestions":[]}`), TotalTokens: 9}, nil
}

func TestServiceFallbackPolicy(t *testing.T) {
	for _, tc := range []struct {
		name              string
		primary, fallback error
		want              error
		wantCalls         int
	}{
		{"primary success", nil, nil, nil, 1},
		{"compatible timeout", ProviderDeadline, nil, nil, 2},
		{"shared failure", ProviderSharedFailure, nil, ErrAIUnavailable, 1},
		{"unknown failure", ProviderUnknownFailure, nil, ErrAIUnavailable, 1},
		{"bad fallback", ProviderInvalidOutput, ProviderInvalidOutput, ErrAIUnavailable, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gen := &plannedGeneration{primaryErr: tc.primary, fallbackErr: tc.fallback}
			q, err := NewQuota(time.Now, time.Now().Add(-time.Second), 10, 100, testBudgets(2000))
			if err != nil {
				t.Fatal(err)
			}
			s := Service{Generator: gen, Quota: q, DispatchFallback: func(ctx context.Context, _ string, _ ChatRequest, _ LearningContext, send func(context.Context, func(error)) (ModelResult, error)) (ModelResult, error) {
				return send(ctx, nil)
			}}
			result, err := s.Chat(t.Context(), "learner", ChatRequest{Action: ExplainContent, Context: Context{Type: FreeChat}, Message: "Help"})
			if !errors.Is(err, tc.want) || len(gen.calls) != tc.wantCalls {
				t.Fatalf("calls=%v err=%v", gen.calls, err)
			}
			if err != nil && result.Answer != "" {
				t.Fatal("unexpected answer on failure")
			}
		})
	}
}
