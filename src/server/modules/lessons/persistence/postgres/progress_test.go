package postgres_test

import (
	"context"
	"testing"
	"time"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/grading"
	lessonpostgres "littlebird/server/modules/lessons/persistence/postgres"
	"littlebird/server/modules/lessons/progress"
)

func TestLearnerProgressSummarizesOnlyTheOwnersAttempts(t *testing.T) {
	pool := newSchema(t)
	storeLessonFixture(t, pool)
	store := lessonpostgres.NewStore(pool)
	ctx := context.Background()
	base := time.Date(2026, 11, 20, 8, 0, 0, 0, time.UTC)
	const (
		firstA  = "66000000-0000-4000-8000-0000000000a1"
		secondA = "66000000-0000-4000-8000-0000000000a2"
		activeA = "66000000-0000-4000-8000-0000000000a3"
		onlyB   = "66000000-0000-4000-8000-0000000000b1"
	)
	run := func(owner, attemptID string, at time.Time, answers map[string]string, submit bool) {
		t.Helper()
		service := attempts.NewService(store, fixedIDs{id: attemptID}, fixedClock{value: at}, attempts.WithGrader(grading.Grade))
		if _, err := service.StartLesson(ctx, owner, storeLesson); err != nil {
			t.Fatal(err)
		}
		for question, option := range answers {
			if _, err := service.SaveAnswer(ctx, owner, attemptID, question, option); err != nil {
				t.Fatal(err)
			}
		}
		if submit {
			if _, err := service.Submit(ctx, owner, attemptID); err != nil {
				t.Fatal(err)
			}
		}
	}
	run(storeLearnerA, firstA, base, map[string]string{storeQ1: storeQ1A}, true)                                    // 1/2, Q2 unanswered
	run(storeLearnerA, secondA, base.Add(time.Hour), map[string]string{storeQ1: storeQ1A, storeQ2: storeQ2A}, true) // 2/2
	run(storeLearnerA, activeA, base.Add(2*time.Hour), map[string]string{storeQ1: storeQ1B}, false)
	run(storeLearnerB, onlyB, base, map[string]string{storeQ1: storeQ1B, storeQ2: storeQ2B}, true) // 0/2

	got, err := progress.Load(ctx, store, storeLearnerA)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Lessons) != 1 {
		t.Fatalf("lessons=%+v", got.Lessons)
	}
	lesson := got.Lessons[0]
	if lesson.LessonID != storeLesson || lesson.SubmittedCount != 2 ||
		lesson.BestCorrectCount == nil || *lesson.BestCorrectCount != 2 || *lesson.BestTotalCount != 2 ||
		lesson.LastSubmittedAttemptID == nil || *lesson.LastSubmittedAttemptID != secondA ||
		lesson.ActiveAttemptID == nil || *lesson.ActiveAttemptID != activeA {
		t.Fatalf("lesson progress=%+v", lesson)
	}
	if len(got.Parts) != 7 {
		t.Fatalf("parts=%d want 7", len(got.Parts))
	}
	part6 := got.Parts[5]
	if part6.ToeicPart != 6 || part6.Skill != "reading" || part6.AttemptCount != 2 || part6.TotalCount != 4 ||
		part6.CorrectCount != 3 || part6.Accuracy == nil || *part6.Accuracy != 75 {
		t.Fatalf("part 6=%+v", part6)
	}
	if got.Parts[0].Accuracy != nil || got.Parts[0].Skill != "listening" || got.Parts[0].TotalCount != 0 {
		t.Fatalf("part without evidence=%+v", got.Parts[0])
	}

	other, err := progress.Load(ctx, store, storeLearnerB)
	if err != nil {
		t.Fatal(err)
	}
	if len(other.Lessons) != 1 || other.Lessons[0].SubmittedCount != 1 || other.Lessons[0].ActiveAttemptID != nil ||
		*other.Lessons[0].BestCorrectCount != 0 || other.Parts[5].TotalCount != 2 || *other.Parts[5].Accuracy != 0 {
		t.Fatalf("learner B progress=%+v parts=%+v", other.Lessons, other.Parts[5])
	}
}
