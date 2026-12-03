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
	active      *bool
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
	if g.active != nil {
		*g.active = true
	}
	return ModelResult{Content: []byte(`{"answer":"Ví dụ.","examples":[],"keyTakeaway":"","relatedConcepts":[],"recommendedLessonIds":[],"evidenceRefs":[],"followUpQuestions":[]}`), TotalTokens: 9}, nil
}

func TestServiceFallbackPolicy(t *testing.T) {
	for _, tc := range []struct {
		name                                             string
		primary, fallback                                error
		assessmentAtDispatch, assessmentDuringGeneration bool
		want                                             error
		wantCalls                                        int
	}{
		{"primary success", nil, nil, false, false, nil, 1},
		{"compatible timeout", ProviderDeadline, nil, false, false, nil, 2},
		{"shared failure", ProviderSharedFailure, nil, false, false, ErrAIUnavailable, 1},
		{"unknown failure", ProviderUnknownFailure, nil, false, false, ErrAIUnavailable, 1},
		{"bad fallback", ProviderInvalidOutput, ProviderInvalidOutput, false, false, ErrAIUnavailable, 2},
		{"assessment before send", ProviderDeadline, nil, true, false, ErrAssessmentActive, 1},
		{"assessment before delivery", nil, nil, false, true, ErrAssessmentActive, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			active := false
			policy := AssessmentPolicy{EnabledModes: []AssessmentMode{Lesson}, Readers: map[AssessmentMode]StateReader{
				Lesson: func(context.Context, string) (bool, error) { return active, nil },
			}}
			gen := &plannedGeneration{primaryErr: tc.primary, fallbackErr: tc.fallback}
			if tc.assessmentDuringGeneration {
				gen.active = &active
			}
			q, err := NewQuota(time.Now, time.Now().Add(-time.Second), 10, 100, testBudgets(2000))
			if err != nil {
				t.Fatal(err)
			}
			s := Service{Policy: policy, Generator: gen, Quota: q, DispatchFallback: func(ctx context.Context, actor string, _ ChatRequest, _ LearningContext, send func(context.Context, func(error)) (ModelResult, error)) (ModelResult, error) {
				active = tc.assessmentAtDispatch
				if err := policy.Check(ctx, actor); err != nil {
					return ModelResult{}, err
				}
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
