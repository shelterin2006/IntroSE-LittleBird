package birdie

import (
	"context"
	"errors"
	"testing"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/delivery"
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
	if matches, err := sources.preflight(t.Context(), "learner", Context{Type: WorldMap}, topic); err != nil || len(matches) != 1 {
		t.Fatalf("expected exact teaching from the approved catalogue, got %v, %v", matches, err)
	}
	if matches, err := sources.preflight(t.Context(), "learner", Context{Type: LessonTeaching, ID: "lesson"}, topic); err != nil || len(matches) != 1 {
		t.Fatalf("expected exact teaching from the approved lesson, got %v, %v", matches, err)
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
