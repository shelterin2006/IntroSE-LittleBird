package attempts_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/testsupport"
)

func TestStartSaveReadRetainsOriginalManifest(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	ids := &testsupport.SequenceIDs{Prefix: "attempt"}
	clock := testsupport.FixedClock{Value: time.Date(2026, 11, 18, 10, 0, 0, 0, time.UTC)}
	store := testsupport.NewMemory([]attempts.Lesson{lesson}, ids, clock)
	service := attempts.NewService(store, ids, clock)

	started, err := service.StartLesson(context.Background(), "learner-a", lesson.ID)
	if err != nil {
		t.Fatal(err)
	}
	question := started.Manifest.Groups[6].Questions[1]
	choice := question.Options[2]
	if _, err := service.SaveAnswer(context.Background(), "learner-a", started.ID, question.ID, choice.ID); err != nil {
		t.Fatal(err)
	}
	otherQuestion := started.Manifest.Groups[6].Questions[0]
	if _, err := service.SaveAnswer(context.Background(), "learner-a", started.ID, otherQuestion.ID, otherQuestion.Options[1].ID); err != nil {
		t.Fatal(err)
	}

	replacement := testsupport.ExpandedLesson()
	replacement.Version = 2
	replacement.Published = false
	replacement.Groups[6].Questions[1].Options[2].Text = "replacement"
	store.ReplaceLesson(replacement)
	resumed, err := service.Read(context.Background(), "learner-a", started.ID)
	if err != nil {
		t.Fatal(err)
	}
	if resumed.Manifest.Target.Version != 1 {
		t.Fatalf("version=%d", resumed.Manifest.Target.Version)
	}
	if resumed.Manifest.Groups[6].Questions[1].Options[2].Text == "replacement" {
		t.Fatal("source replacement changed attempt")
	}
	if len(resumed.Answers) != 2 || resumed.Answers[0].SelectedOptionID != choice.ID || resumed.Answers[1].QuestionID != otherQuestion.ID {
		t.Fatalf("answers=%#v", resumed.Answers)
	}
	if _, err := service.StartLesson(context.Background(), "learner-a", lesson.ID); !errors.Is(err, attempts.ErrNotFound) {
		t.Fatalf("archived start=%v", err)
	}
	if _, err := service.Read(context.Background(), "learner-b", started.ID); !errors.Is(err, attempts.ErrNotFound) {
		t.Fatalf("foreign read=%v", err)
	}
}

func TestSaveRejectsForeignQuestionOptionAndLeavesAnswerUnchanged(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	ids := &testsupport.SequenceIDs{Prefix: "attempt"}
	clock := testsupport.FixedClock{Value: time.Now()}
	store := testsupport.NewMemory([]attempts.Lesson{lesson}, ids, clock)
	service := attempts.NewService(store, ids, clock)
	started, err := service.StartLesson(context.Background(), "learner-a", lesson.ID)
	if err != nil {
		t.Fatal(err)
	}
	q := started.Manifest.Groups[0].Questions[0]
	if _, err := service.SaveAnswer(context.Background(), "learner-a", started.ID, q.ID, q.Options[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := service.SaveAnswer(context.Background(), "learner-a", started.ID, q.ID, "foreign"); !errors.Is(err, attempts.ErrNotFound) {
		t.Fatalf("foreign option=%v", err)
	}
	read, _ := service.Read(context.Background(), "learner-a", started.ID)
	if len(read.Answers) != 1 || read.Answers[0].SelectedOptionID != q.Options[0].ID {
		t.Fatalf("answers=%#v", read.Answers)
	}
}

func TestRepeatedStartsCreateDistinctAttempts(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	ids := &testsupport.SequenceIDs{Prefix: "attempt"}
	clock := testsupport.FixedClock{Value: time.Now()}
	store := testsupport.NewMemory([]attempts.Lesson{lesson}, ids, clock)
	service := attempts.NewService(store, ids, clock)
	first, err := service.StartLesson(context.Background(), "learner-a", lesson.ID)
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.StartLesson(context.Background(), "learner-a", lesson.ID)
	if err != nil {
		t.Fatal(err)
	}
	if first.ID == second.ID {
		t.Fatal("repeated start reused attempt")
	}
}

func TestTeachingOnlyDeniesGradedStarts(t *testing.T) {
	graded := testsupport.ExpandedLesson()
	teaching := attempts.Lesson{
		VersionRef: attempts.VersionRef{ID: "teaching-only", Version: 1},
		Published:  true, Title: "Teaching", Teachings: []attempts.Teaching{{ID: "t1", Title: "Study"}},
	}
	ids := &testsupport.SequenceIDs{Prefix: "attempt"}
	clock := testsupport.FixedClock{}
	s := attempts.NewService(testsupport.NewMemory([]attempts.Lesson{graded, teaching}, ids, clock), ids, clock)
	ctx := context.Background()
	assertDenied := func(a attempts.Attempt, err error) {
		t.Helper()
		var invalid interface{ ValidationIssuesPresent() bool }
		if !errors.As(err, &invalid) || !invalid.ValidationIssuesPresent() || a.ID != "" {
			t.Fatalf("expected denial before attempt construction, got %q and %v", a.ID, err)
		}
	}
	assertDenied(s.StartLesson(ctx, "learner", teaching.ID))
	assertDenied(s.StartSampleDiagnostic(ctx, "learner", teaching.ID, graded.ID))
	assertDenied(s.StartSampleDiagnostic(ctx, "learner", graded.ID, teaching.ID))
}
