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

// TestQA_FG05_01_SingleExpAwardAndHistoryPersistence verifies QA case FG05-01:
// submitting a rewarded lesson adds EXP once and records one history entry;
// reloading progress keeps the same totals; repeating Submit for the same attemptId
// or submitting a second attempt of the same lesson does not double-award EXP.
func TestQA_FG05_01_SingleExpAwardAndHistoryPersistence(t *testing.T) {
	pool := newSchema(t)
	storeLessonFixture(t, pool)
	ctx := context.Background()
	const configuredReward = 10
	if _, err := pool.Exec(ctx, `UPDATE lessons SET completion_exp = $1 WHERE id = $2`, configuredReward, storeLesson); err != nil {
		t.Fatal(err)
	}

	store := lessonpostgres.NewStore(pool)
	base := time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)

	before, err := progress.Load(ctx, store, storeLearnerA)
	if err != nil {
		t.Fatal(err)
	}
	if before.TotalEXP != 0 {
		t.Fatalf("initial EXP = %d want 0", before.TotalEXP)
	}
	beforeHistory, err := store.LessonHistory(ctx, storeLearnerA, nil, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(beforeHistory) != 0 {
		t.Fatalf("initial history len = %d want 0", len(beforeHistory))
	}

	const firstAttempt = "77000000-0000-4000-8000-000000000001"
	svc := attempts.NewService(store, fixedIDs{id: firstAttempt}, fixedClock{value: base}, attempts.WithGrader(grading.Grade))
	if _, err := svc.StartLesson(ctx, storeLearnerA, storeLesson); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SaveAnswer(ctx, storeLearnerA, firstAttempt, storeQ1, storeQ1A); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SaveAnswer(ctx, storeLearnerA, firstAttempt, storeQ2, storeQ2A); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Submit(ctx, storeLearnerA, firstAttempt); err != nil {
		t.Fatal(err)
	}

	// Reload progress and history -> EXP increased by configuredReward and exactly 1 history entry.
	afterSubmit, err := progress.Load(ctx, store, storeLearnerA)
	if err != nil {
		t.Fatal(err)
	}
	if afterSubmit.TotalEXP != configuredReward {
		t.Fatalf("EXP after first submit = %d want %d", afterSubmit.TotalEXP, configuredReward)
	}
	afterHistory, err := store.LessonHistory(ctx, storeLearnerA, nil, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(afterHistory) != 1 || afterHistory[0].AttemptID != firstAttempt {
		t.Fatalf("history after submit = %+v want 1 entry for %s", afterHistory, firstAttempt)
	}

	// Re-submit the exact same attemptId (idempotent retry) -> EXP and history remain unchanged.
	if _, err := svc.Submit(ctx, storeLearnerA, firstAttempt); err != nil {
		t.Fatalf("repeat submit of same attemptId failed: %v", err)
	}
	afterRetry, err := progress.Load(ctx, store, storeLearnerA)
	if err != nil {
		t.Fatal(err)
	}
	if afterRetry.TotalEXP != configuredReward {
		t.Fatalf("EXP after repeat submit = %d want %d", afterRetry.TotalEXP, configuredReward)
	}
	retryHistory, err := store.LessonHistory(ctx, storeLearnerA, nil, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(retryHistory) != 1 {
		t.Fatalf("history len after repeat submit = %d want 1", len(retryHistory))
	}

	// Submit a second distinct attempt of the same lesson -> EXP still awarded strictly once.
	const secondAttempt = "77000000-0000-4000-8000-000000000002"
	svc2 := attempts.NewService(store, fixedIDs{id: secondAttempt}, fixedClock{value: base.Add(time.Hour)}, attempts.WithGrader(grading.Grade))
	if _, err := svc2.StartLesson(ctx, storeLearnerA, storeLesson); err != nil {
		t.Fatal(err)
	}
	if _, err := svc2.Submit(ctx, storeLearnerA, secondAttempt); err != nil {
		t.Fatal(err)
	}
	afterSecond, err := progress.Load(ctx, store, storeLearnerA)
	if err != nil {
		t.Fatal(err)
	}
	if afterSecond.TotalEXP != configuredReward {
		t.Fatalf("EXP after second attempt of same lesson = %d want %d", afterSecond.TotalEXP, configuredReward)
	}
}

// TestQA_FG05_02_LearnerIsolationAndZeroPercentVsUnassessed verifies QA case FG05-02:
// Learner A and Learner B progress stay strictly isolated; unassessed skills/parts
// report nil accuracy, distinct from an assessed 0% score (0/2).
func TestQA_FG05_02_LearnerIsolationAndZeroPercentVsUnassessed(t *testing.T) {
	pool := newSchema(t)
	storeLessonFixture(t, pool)
	store := lessonpostgres.NewStore(pool)
	ctx := context.Background()
	base := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)

	submitAttempt := func(owner, attemptID string, at time.Time, answers map[string]string) {
		t.Helper()
		svc := attempts.NewService(store, fixedIDs{id: attemptID}, fixedClock{value: at}, attempts.WithGrader(grading.Grade))
		if _, err := svc.StartLesson(ctx, owner, storeLesson); err != nil {
			t.Fatal(err)
		}
		for qID, optID := range answers {
			if _, err := svc.SaveAnswer(ctx, owner, attemptID, qID, optID); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := svc.Submit(ctx, owner, attemptID); err != nil {
			t.Fatal(err)
		}
	}

	// Learner A starts unassessed: all parts & skills have nil Accuracy.
	initialA, err := progress.Load(ctx, store, storeLearnerA)
	if err != nil {
		t.Fatal(err)
	}
	for _, skill := range initialA.Skills {
		if skill.Accuracy != nil || skill.TotalCount != 0 {
			t.Fatalf("initial Learner A skill %s = %+v want nil accuracy", skill.Skill, skill)
		}
	}

	// Learner B completes two attempts on Part 6 (Reading) totaling 3/4 = 75%.
	submitAttempt(storeLearnerB, "77000000-0000-4000-8000-0000000000b1", base, map[string]string{storeQ1: storeQ1A, storeQ2: storeQ2A})
	submitAttempt(storeLearnerB, "77000000-0000-4000-8000-0000000000b2", base.Add(time.Minute), map[string]string{storeQ1: storeQ1A, storeQ2: storeQ2B})

	summaryB, err := progress.Load(ctx, store, storeLearnerB)
	if err != nil {
		t.Fatal(err)
	}
	if summaryB.Parts[5].Accuracy == nil || *summaryB.Parts[5].Accuracy != 75 || summaryB.Parts[5].CorrectCount != 3 || summaryB.Parts[5].TotalCount != 4 {
		t.Fatalf("Learner B Part 6 = %+v want 75%% (3/4)", summaryB.Parts[5])
	}

	// Learner A submits a 0% attempt (0/2 on Part 6 Reading).
	submitAttempt(storeLearnerA, "77000000-0000-4000-8000-0000000000a1", base.Add(2*time.Minute), map[string]string{storeQ1: storeQ1B, storeQ2: storeQ2B})

	afterA, err := progress.Load(ctx, store, storeLearnerA)
	if err != nil {
		t.Fatal(err)
	}
	// Assessed Part 6 / Reading must be 0.0 (non-nil) with 0/2; unassessed Listening must remain nil.
	if afterA.Parts[5].Accuracy == nil || *afterA.Parts[5].Accuracy != 0 || afterA.Parts[5].CorrectCount != 0 || afterA.Parts[5].TotalCount != 2 {
		t.Fatalf("Learner A Part 6 after 0%% submit = %+v want 0%% (0/2)", afterA.Parts[5])
	}
	if afterA.Skills[0].Skill != "listening" || afterA.Skills[0].Accuracy != nil {
		t.Fatalf("Learner A unassessed listening skill = %+v want nil accuracy", afterA.Skills[0])
	}
	if afterA.Skills[1].Skill != "reading" || afterA.Skills[1].Accuracy == nil || *afterA.Skills[1].Accuracy != 0 || afterA.Skills[1].TotalCount != 2 {
		t.Fatalf("Learner A assessed reading skill = %+v want 0%% (0/2)", afterA.Skills[1])
	}

	// Learner B's numbers must remain completely unchanged.
	afterB, err := progress.Load(ctx, store, storeLearnerB)
	if err != nil {
		t.Fatal(err)
	}
	if afterB.Parts[5].Accuracy == nil || *afterB.Parts[5].Accuracy != 75 || afterB.Parts[5].CorrectCount != 3 || afterB.Parts[5].TotalCount != 4 {
		t.Fatalf("Learner B Part 6 changed after Learner A submit: %+v", afterB.Parts[5])
	}
}
