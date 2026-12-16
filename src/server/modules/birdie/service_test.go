package birdie

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"littlebird/server/modules/lessons/attempts"
)

type plannedGeneration struct {
	calls       []string
	remaining   time.Duration
	primaryErr  error
	fallbackErr error
}

func (*plannedGeneration) Prepare(model string, _ ChatRequest, _ LearningContext, _ int) (PreparedPrompt, error) {
	return PreparedPrompt{request: completionRequest{Model: model, MaxTokens: 10}}, nil
}

func (g *plannedGeneration) Generate(ctx context.Context, p PreparedPrompt, _ func(error)) (ModelResult, error) {
	model := p.request.Model
	g.calls = append(g.calls, model)
	if deadline, ok := ctx.Deadline(); ok {
		g.remaining = time.Until(deadline)
	}
	if model == PrimaryModel && g.primaryErr != nil {
		return ModelResult{}, g.primaryErr
	}
	if model == FallbackModel && g.fallbackErr != nil {
		return ModelResult{}, g.fallbackErr
	}
	return ModelResult{Content: []byte(`{"answer":"Ví dụ.","examples":[],"keyTakeaway":"","relatedConcepts":[],"recommendedLessonIds":[],"evidenceRefs":[],"followUpQuestions":[]}`), TotalTokens: 9}, nil
}

type imageReviewFixture struct {
	observedReaders
	optional bool
}

func (r *imageReviewFixture) ResolveReview(context.Context, string, Context) (ReviewEvidence, error) {
	return ReviewEvidence{RequiresImage: !r.optional, Images: [][]byte{[]byte("fixture")}}, nil
}

func TestImageReviewUsesRemainingProviderBudget(t *testing.T) {
	gen := &plannedGeneration{fallbackErr: ProviderDeadline}
	quota, err := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(2000))
	if err != nil {
		t.Fatal(err)
	}
	service := Service{
		Generator: gen,
		Resolver:  ContextResolver{Review: &imageReviewFixture{}},
		Quota:     quota,
		DispatchFallback: func(context.Context, string, ChatRequest, LearningContext, func(context.Context, func(error)) (ModelResult, error)) (ModelResult, error) {
			t.Fatal("an image-required review cannot fall back to text")
			return ModelResult{}, nil
		},
	}
	_, err = service.Chat(t.Context(), "learner", ChatRequest{Action: ExplainMistake, Context: Context{Type: QuestionReview}})
	if !errors.Is(err, ErrAIUnavailable) || !slices.Equal(gen.calls, []string{FallbackModel}) || gen.remaining <= PrimaryTimeout || gen.remaining > TotalTimeout-ResponseBudget {
		t.Fatalf("remaining provider budget: %v, error: %v", gen.remaining, err)
	}
}

func TestImageReviewWithTextAlternativeRetriesDeepSeek(t *testing.T) {
	gen := &plannedGeneration{fallbackErr: ProviderDeadline}
	quota, err := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(2000))
	if err != nil {
		t.Fatal(err)
	}
	service := Service{
		Generator: gen,
		Resolver:  ContextResolver{Review: &imageReviewFixture{optional: true}},
		Quota:     quota,
		DispatchFallback: func(ctx context.Context, _ string, _ ChatRequest, _ LearningContext, send func(context.Context, func(error)) (ModelResult, error)) (ModelResult, error) {
			return send(ctx, nil)
		},
	}
	reply, err := service.Chat(t.Context(), "learner", ChatRequest{Action: ExplainMistake, Context: Context{Type: QuestionReview}})
	if err != nil || reply.Answer == "" || !slices.Equal(gen.calls, []string{FallbackModel, PrimaryModel}) {
		t.Fatalf("calls=%v err=%v", gen.calls, err)
	}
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
			q, err := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(2000))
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

type sourceGeneration struct {
	plannedGeneration
	generate func() (ModelResult, error)
}

func (g sourceGeneration) Generate(context.Context, PreparedPrompt, func(error)) (ModelResult, error) {
	return g.generate()
}

func TestGroundedReplyRechecksSourceApproval(t *testing.T) {
	for _, primaryErr := range []error{nil, ProviderDeadline} {
		allowed := true
		g := sourceGeneration{generate: func() (ModelResult, error) {
			allowed = false
			return ModelResult{Content: []byte(`{"answer":"Example","examples":[],"keyTakeaway":"","relatedConcepts":[],"recommendedLessonIds":[],"evidenceRefs":["teaching:t1@1:1"],"followUpQuestions":[]}`)}, primaryErr
		}}
		q, err := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(2000))
		if err != nil {
			t.Fatal(err)
		}
		s := Service{
			Resolver: ContextResolver{sources: &lessonSources{
				lesson: sourceTeachingFixture, allowLesson: func(attempts.VersionRef) bool { return allowed },
			}},
			Generator: &g,
			Quota:     q,
			DispatchFallback: func(context.Context, string, ChatRequest, LearningContext, func(context.Context, func(error)) (ModelResult, error)) (ModelResult, error) {
				t.Fatal("revoked material reached fallback")
				return ModelResult{}, nil
			},
		}
		reply, err := s.Chat(t.Context(), "learner", ChatRequest{
			Action: ExplainWithSources, Context: Context{Type: LessonTeaching, ID: "lesson"}, Message: "Explain since and for",
		})
		if !errors.Is(err, ErrInsufficientContext) || reply.Answer != "" {
			t.Fatalf("revoked source reached learner with primary error %v: %v", primaryErr, err)
		}
	}
}
