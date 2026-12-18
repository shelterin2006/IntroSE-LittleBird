package attempts_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/delivery"
	"littlebird/server/modules/lessons/testsupport"
)

// TestQA_Than_FG04_01_ListByPartAndEmptyState verifies FG04-01:
// Only published lessons for the requested TOEIC part are listed; Draft/Archived are hidden;
// a Part with zero published lessons returns an empty list with total=0.
func TestQA_Than_FG04_01_ListByPartAndEmptyState(t *testing.T) {
	publishedP5 := testsupport.ExpandedLesson()
	publishedP5.ID = "p5-published"
	publishedP5.ToeicPart = 5
	publishedP5.Published = true
	var p5Group attempts.Group
	for _, g := range publishedP5.Groups {
		if g.ToeicPart == 5 {
			p5Group = g
			break
		}
	}
	publishedP5.Groups = []attempts.Group{p5Group}

	draftP5 := publishedP5
	draftP5.ID = "p5-draft"
	draftP5.Published = false

	archivedP5 := publishedP5
	archivedP5.ID = "p5-archived"
	archivedP5.Published = false

	store := testsupport.NewMemory([]attempts.Lesson{publishedP5, draftP5, archivedP5}, &testsupport.SequenceIDs{Prefix: "id"}, testsupport.FixedClock{})
	svc := delivery.NewService(store)

	items, total, err := svc.List(context.Background(), "max-learner", delivery.ListFilter{Page: 1, PageSize: 20, ToeicPart: 5})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(items) != 1 || items[0].ID != "p5-published" {
		t.Fatalf("FG04-01 FAIL: expected only 1 published Part 5 lesson, got total=%d items=%+v", total, items)
	}

	emptyItems, emptyTotal, err := svc.List(context.Background(), "max-learner", delivery.ListFilter{Page: 1, PageSize: 20, ToeicPart: 2})
	if err != nil {
		t.Fatal(err)
	}
	if emptyTotal != 0 || len(emptyItems) != 0 {
		t.Fatalf("FG04-01 FAIL: expected empty Part 2 list, got total=%d items=%+v", emptyTotal, emptyItems)
	}
}

// TestQA_Than_FG04_06_Part5SingleChoiceSelection verifies FG04-06:
// A Part 5 blank-completion question exposes 4 choices and saving A then B leaves only B recorded.
func TestQA_Than_FG04_06_Part5SingleChoiceSelection(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	p5Group := lesson.Groups[4]
	lesson.Groups = []attempts.Group{p5Group}
	ids := &testsupport.SequenceIDs{Prefix: "attempt"}
	clock := testsupport.FixedClock{Value: time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)}
	store := testsupport.NewMemory([]attempts.Lesson{lesson}, ids, clock)
	svc := attempts.NewService(store, ids, clock)

	started, err := svc.StartLesson(context.Background(), "max-learner", lesson.ID)
	if err != nil {
		t.Fatal(err)
	}
	q := started.Manifest.Groups[0].Questions[0]
	if len(q.Options) != 4 {
		t.Fatalf("FG04-06 FAIL: expected 4 options on Part 5, got %d", len(q.Options))
	}
	if _, err := svc.SaveAnswer(context.Background(), "max-learner", started.ID, q.ID, q.Options[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SaveAnswer(context.Background(), "max-learner", started.ID, q.ID, q.Options[1].ID); err != nil {
		t.Fatal(err)
	}
	reloaded, err := svc.Read(context.Background(), "max-learner", started.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(reloaded.Answers) != 1 || reloaded.Answers[0].SelectedOptionID != q.Options[1].ID {
		t.Fatalf("FG04-06 FAIL: expected only option B selected, got %+v", reloaded.Answers)
	}
}

// TestQA_Than_FG04_11_RejectStartInvalidLessonWithoutCreatingAttempt verifies FG04-11:
// Starting an authorized lesson with broken structure fails validation and creates zero attempts.
func TestQA_Than_FG04_11_RejectStartInvalidLessonWithoutCreatingAttempt(t *testing.T) {
	broken := testsupport.ExpandedLesson()
	broken.ID = "broken-lesson"
	// Break Part 1 group by removing required photo/audio resources.
	broken.Groups = []attempts.Group{broken.Groups[0]}
	broken.Groups[0].Resources = nil

	ids := &testsupport.SequenceIDs{Prefix: "attempt"}
	clock := testsupport.FixedClock{Value: time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)}
	store := testsupport.NewMemory([]attempts.Lesson{broken}, ids, clock)
	svc := attempts.NewService(store, ids, clock)

	if _, err := svc.StartLesson(context.Background(), "learner-a", broken.ID); err == nil {
		t.Fatal("FG04-11 FAIL: expected StartLesson to reject structurally invalid lesson")
	}
	// Verify no attempt was created (attempt-1 does not exist).
	if _, err := svc.Read(context.Background(), "learner-a", "attempt-1"); !errors.Is(err, attempts.ErrNotFound) {
		t.Fatalf("FG04-11 FAIL: broken lesson start created an attempt: err=%v", err)
	}
}

// TestQA_Than_FG04_13_RestoreAnswerAfterReload verifies FG04-13:
// Locking an answer and reading the same attempt again restores the exact attempt ID and saved answer.
func TestQA_Than_FG04_13_RestoreAnswerAfterReload(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	ids := &testsupport.SequenceIDs{Prefix: "attempt"}
	clock := testsupport.FixedClock{Value: time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)}
	store := testsupport.NewMemory([]attempts.Lesson{lesson}, ids, clock)
	svc := attempts.NewService(store, ids, clock)

	started, err := svc.StartLesson(context.Background(), "max-learner", lesson.ID)
	if err != nil {
		t.Fatal(err)
	}
	q := started.Manifest.Groups[4].Questions[0]
	optB := q.Options[1]
	if _, err := svc.SaveAnswer(context.Background(), "max-learner", started.ID, q.ID, optB.ID); err != nil {
		t.Fatal(err)
	}
	reloaded, err := svc.Read(context.Background(), "max-learner", started.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.ID != started.ID || len(reloaded.Answers) != 1 || reloaded.Answers[0].QuestionID != q.ID || reloaded.Answers[0].SelectedOptionID != optB.ID {
		t.Fatalf("FG04-13 FAIL: reloaded attempt lost saved answer: %+v", reloaded)
	}
}

// TestQA_Than_FG04_15_PinnedAttemptSurvivesArchiveAndBlocksNewStart verifies FG04-15:
// Archiving a lesson keeps the learner's existing pinned attempt & answers intact,
// while starting a new attempt on the archived lesson is rejected.
func TestQA_Than_FG04_15_PinnedAttemptSurvivesArchiveAndBlocksNewStart(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	ids := &testsupport.SequenceIDs{Prefix: "attempt"}
	clock := testsupport.FixedClock{Value: time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)}
	store := testsupport.NewMemory([]attempts.Lesson{lesson}, ids, clock)
	svc := attempts.NewService(store, ids, clock)

	started, err := svc.StartLesson(context.Background(), "learner-a", lesson.ID)
	if err != nil {
		t.Fatal(err)
	}
	q := started.Manifest.Groups[4].Questions[0]
	if _, err := svc.SaveAnswer(context.Background(), "learner-a", started.ID, q.ID, q.Options[0].ID); err != nil {
		t.Fatal(err)
	}

	archived := lesson
	archived.Published = false
	store.ReplaceLesson(archived)

	reloaded, err := svc.Read(context.Background(), "learner-a", started.ID)
	if err != nil {
		t.Fatalf("FG04-15 FAIL: archived lesson broke existing attempt: %v", err)
	}
	if len(reloaded.Answers) != 1 || reloaded.Answers[0].SelectedOptionID != q.Options[0].ID {
		t.Fatalf("FG04-15 FAIL: archived lesson lost pinned answer: %+v", reloaded.Answers)
	}
	if _, err := svc.StartLesson(context.Background(), "learner-a", lesson.ID); !errors.Is(err, attempts.ErrNotFound) {
		t.Fatalf("FG04-15 FAIL: expected ErrNotFound for new attempt on archived lesson, got %v", err)
	}
}
