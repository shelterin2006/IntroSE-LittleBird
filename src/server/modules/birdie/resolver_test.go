package birdie

import (
	"context"
	"errors"
	"slices"
	"testing"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/delivery"
)

func TestLessonScopeLoadsVisibleProjectionAndRejectsForeignSources(t *testing.T) {
	lesson, _ := sourceTeachingFixture(t.Context(), "learner", "lesson")
	lesson.Description = "Practice present continuous and passive voice descriptions."
	lesson.Groups[0].Questions = []attempts.Question{
		{VersionRef: attempts.VersionRef{ID: "q-approved", Version: 1}, ToeicPart: 5, Prompt: "What are the boxes being loaded onto?"},
		{VersionRef: attempts.VersionRef{ID: "q-unapproved", Version: 1}, ToeicPart: 5, Prompt: "Unapproved prompt"},
	}
	lessonLoads := 0
	sources := &lessonSources{
		lesson: func(context.Context, string, string) (attempts.Lesson, error) {
			lessonLoads++
			return lesson, nil
		},
		allowLesson: func(attempts.VersionRef) bool { return true },
		allowQuestion: func(ref attempts.VersionRef) bool {
			return ref.ID == "q-approved"
		},
		catalogue: func(context.Context, string, delivery.ListFilter) (delivery.LessonPage, error) {
			t.Fatal("lesson preflight queried the general catalogue")
			return delivery.LessonPage{}, nil
		},
	}
	resource := Context{Type: LessonTeaching, ID: "lesson"}
	scope, err := sources.preflight(t.Context(), "learner", resource, "present continuous")
	if err != nil || lessonLoads != 1 || len(scope.initialEvidence) != 1 || scope.initialEvidence[0].ID != "lesson:lesson@1:1" {
		t.Fatalf("expected one lesson load and multiword match, got loads=%d scope=%+v err=%v", lessonLoads, scope, err)
	}
	ids := make([]string, 0, len(scope.lessonPassages))
	for _, passage := range scope.lessonPassages {
		ids = append(ids, passage.ID)
	}
	if !slices.Equal(ids, []string{"teaching:t1@1:1", "teaching:t2@1:1", "lesson:lesson@1:1", "question:q-approved@1:prompt:1"}) {
		t.Fatalf("unexpected lesson scope: %v", ids)
	}
	tools, err := newAgentToolSession("learner", resource, sources, scope.lessonPassages)
	if err != nil {
		t.Fatal(err)
	}
	hits, err := tools.Execute(t.Context(), AgentToolCall{Tool: ToolGetSourceExcerpt, SourceID: "teaching:t3@1:1"})
	if err != nil || len(hits) != 0 || lessonLoads != 1 {
		t.Fatalf("lesson tool leaked after-only teaching or reloaded lesson: hits=%v err=%v loads=%d", hits, err, lessonLoads)
	}
}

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

func TestLessonSourcesPreflightAndRecheck(t *testing.T) {
	approved := false
	sources := lessonSources{
		lesson: func(ctx context.Context, actor, id string) (attempts.Lesson, error) {
			if actor != "learner" || id != "lesson" {
				return attempts.Lesson{}, attempts.ErrMapLocked
			}
			return sourceTeachingFixture(ctx, actor, id)
		},
		catalogue: func(ctx context.Context, actor string, _ delivery.ListFilter) (delivery.LessonPage, error) {
			l, _ := sourceTeachingFixture(ctx, actor, "lesson")
			return delivery.LessonPage{Lessons: []attempts.Lesson{l}, Total: 1}, nil
		},
		allowLesson: func(ref attempts.VersionRef) bool { return approved && ref == fixtureLessonVersion },
	}
	const topic = "since and for"
	if _, err := sources.preflight(t.Context(), "learner", Context{Type: WorldMap}, topic); !errors.Is(err, ErrInsufficientContext) {
		t.Fatalf("empty approved catalogue must fail preflight with ErrInsufficientContext, got %v", err)
	}
	if _, err := sources.preflight(t.Context(), "learner", Context{Type: LessonTeaching, ID: "lesson"}, topic); !errors.Is(err, ErrInsufficientContext) {
		t.Fatalf("unapproved lesson must fail preflight with ErrInsufficientContext, got %v", err)
	}
	if _, err := sources.preflight(t.Context(), "foreign", Context{Type: LessonTeaching, ID: "lesson"}, topic); !errors.Is(err, ErrContextNotFound) {
		t.Fatalf("locked lesson must fail preflight with ErrContextNotFound, got %v", err)
	}
	approved = true
	if scope, err := sources.preflight(t.Context(), "learner", Context{Type: WorldMap}, topic); err != nil || len(scope.initialEvidence) != 1 {
		t.Fatalf("expected exact teaching from the approved catalogue, got %v, %v", scope, err)
	}
	if scope, err := sources.preflight(t.Context(), "learner", Context{Type: LessonTeaching, ID: "lesson"}, topic); err != nil || len(scope.initialEvidence) != 1 || len(scope.lessonPassages) != 2 {
		t.Fatalf("expected exact teaching and only the lesson's visible passages, got %v, %v", scope, err)
	}
	passages, err := sources.fromTeaching(t.Context(), "learner", "lesson")
	if err != nil || len(passages) == 0 {
		t.Fatalf("expected approved passages, got %v %v", passages, err)
	}
	if err := sources.recheckPassages(t.Context(), "learner", Context{Type: LessonTeaching, ID: "lesson"}, passages[:1]); err != nil {
		t.Fatalf("recheckPassages failed while approved: %v", err)
	}
	approved = false
	if err := sources.recheckPassages(t.Context(), "learner", Context{Type: LessonTeaching, ID: "lesson"}, passages[:1]); !errors.Is(err, ErrInsufficientContext) {
		t.Fatalf("revoked approval must fail recheckPassages, got %v", err)
	}
}
