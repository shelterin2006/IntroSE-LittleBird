package attempts_test

import (
	"context"
	"errors"
	"testing"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/testsupport"
)

func TestScopedStartDoesNotFallBackToPublishedLesson(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	ids := &testsupport.SequenceIDs{Prefix: "attempt"}
	clock := testsupport.FixedClock{}
	store := testsupport.NewMemory([]attempts.Lesson{lesson}, ids, clock)
	svc := attempts.NewService(store, ids, clock)

	if attempt, err := svc.StartPractice(context.Background(), "learner", "zone", lesson.ID); !errors.Is(err, attempts.ErrNotFound) || attempt.ID != "" {
		t.Fatalf("missing placement fell back to starting a lesson: %s, %v", attempt.ID, err)
	}
	if attempt, err := svc.StartLesson(context.Background(), "learner", lesson.ID); err != nil || attempt.Manifest.Practice != nil {
		t.Fatalf("ordinary lesson start changed: %+v, %v", attempt.Manifest.Target, err)
	}
}
