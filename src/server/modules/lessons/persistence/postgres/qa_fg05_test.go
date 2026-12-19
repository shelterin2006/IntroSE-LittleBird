package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/grading"
	lessonpostgres "littlebird/server/modules/lessons/persistence/postgres"
	"littlebird/server/modules/lessons/progress"
	"littlebird/server/modules/world"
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

// TestQA_FG06_19_NexusTowerFloor2UnlockAfterExpThresholdAndBestScore verifies QA case FG06-19:
// Floor 2 is locked below Level 3, submitting enough EXP (500) unlocks Floor 2 in the same flow,
// and re-reading Tower state preserves the highest best score without downgrading on a lower retry.
func TestQA_FG06_19_NexusTowerFloor2UnlockAfterExpThresholdAndBestScore(t *testing.T) {
	pool := newSchema(t)
	storeLessonFixture(t, pool)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `UPDATE lessons SET completion_exp = 30 WHERE id = $1`, storeLesson); err != nil {
		t.Fatal(err)
	}
	// Seed 470 prior EXP (Lv2 · below Lv3 threshold of 500) so submitting storeLesson (+30 EXP) crosses Lv3.
	const priorLesson = "77000000-0000-4000-8000-0000000000e1"
	const priorAttempt = "77000000-0000-4000-8000-0000000000e2"
	if _, err := pool.Exec(ctx, `
		INSERT INTO lesson_attempts (id, owner_id, kind, target_id, content_version, status, manifest, started_at, submitted_at)
		VALUES ($1, $2, 'lesson', $3, 1, 'submitted', '{}'::jsonb, now() - interval '5 minutes', now() - interval '4 minutes')`,
		priorAttempt, storeLearnerA, priorLesson); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO attempt_results (attempt_id, schema_version, total_count, correct_count, incorrect_answered_count, unanswered_count, payload)
		VALUES ($1, 1, 2, 2, 0, 0, '{}'::jsonb)`, priorAttempt); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO lesson_exp_awards (owner_id, lesson_id, attempt_id, amount, policy_version)
		VALUES ($1, $2, $3, 470, 'qa-fg06-19')`, storeLearnerA, priorLesson, priorAttempt); err != nil {
		t.Fatal(err)
	}

	store := lessonpostgres.NewStore(pool)
	worldStore := world.NewStore(pool)
	base := time.Date(2026, 12, 18, 11, 0, 0, 0, time.UTC)

	// 1. At Lv2 (470 EXP), Floor 1 is unlocked while Floor 2 (Lv3) is still locked.
	before, err := worldStore.Tower(ctx, storeLearnerA)
	if err != nil {
		t.Fatal(err)
	}
	if before.Level != 2 || before.Exp != 470 || !before.Floors[0].Unlocked || before.Floors[1].Unlocked {
		t.Fatalf("initial tower state = %+v want Lv2 (470 EXP) with Floor 1 open & Floor 2 locked", before)
	}
	lockedSvc := attempts.NewService(store, fixedIDs{id: "77000000-0000-4000-8000-0000000000f0"}, fixedClock{value: base}, attempts.WithGrader(grading.Grade))
	var lockedErr *world.FloorLockedError
	if _, err := worldStore.StartTowerFloor(ctx, storeLearnerA, 2, lockedSvc); !errors.As(err, &lockedErr) {
		t.Fatalf("StartTowerFloor(2) at Lv1 err = %v want FloorLockedError", err)
	}

	// 2. Submit Floor 1 lesson with 2/2 correct -> awards 500 EXP (reaches Lv3).
	const attemptBest = "77000000-0000-4000-8000-0000000000f1"
	svc1 := attempts.NewService(store, fixedIDs{id: attemptBest}, fixedClock{value: base}, attempts.WithGrader(grading.Grade))
	if _, err := svc1.StartLesson(ctx, storeLearnerA, storeLesson); err != nil {
		t.Fatal(err)
	}
	if _, err := svc1.SaveAnswer(ctx, storeLearnerA, attemptBest, storeQ1, storeQ1A); err != nil {
		t.Fatal(err)
	}
	if _, err := svc1.SaveAnswer(ctx, storeLearnerA, attemptBest, storeQ2, storeQ2A); err != nil {
		t.Fatal(err)
	}
	if _, err := svc1.Submit(ctx, storeLearnerA, attemptBest); err != nil {
		t.Fatal(err)
	}

	// 3. Re-read Tower state in the same scenario: Lv3 (500 EXP), Floor 2 unlocked, Floor 1 best = 2/2.
	afterUnlock, err := worldStore.Tower(ctx, storeLearnerA)
	if err != nil {
		t.Fatal(err)
	}
	if afterUnlock.Level != 3 || afterUnlock.Exp != 500 || !afterUnlock.Floors[1].Unlocked {
		t.Fatalf("tower after 500 EXP = %+v want Lv3 and Floor 2 unlocked", afterUnlock)
	}
	if afterUnlock.Floors[0].BestCorrectCount == nil || *afterUnlock.Floors[0].BestCorrectCount != 2 ||
		afterUnlock.Floors[0].BestTotalCount == nil || *afterUnlock.Floors[0].BestTotalCount != 2 {
		t.Fatalf("Floor 1 best score = %+v want 2/2", afterUnlock.Floors[0])
	}

	// 4. Lower-scoring retry (0/2) must NOT downgrade best score (remains 2/2), and Floor 2 stays unlocked.
	const attemptLower = "77000000-0000-4000-8000-0000000000f2"
	svc2 := attempts.NewService(store, fixedIDs{id: attemptLower}, fixedClock{value: base.Add(time.Minute)}, attempts.WithGrader(grading.Grade))
	if _, err := svc2.StartLesson(ctx, storeLearnerA, storeLesson); err != nil {
		t.Fatal(err)
	}
	if _, err := svc2.SaveAnswer(ctx, storeLearnerA, attemptLower, storeQ1, storeQ1B); err != nil {
		t.Fatal(err)
	}
	if _, err := svc2.SaveAnswer(ctx, storeLearnerA, attemptLower, storeQ2, storeQ2B); err != nil {
		t.Fatal(err)
	}
	if _, err := svc2.Submit(ctx, storeLearnerA, attemptLower); err != nil {
		t.Fatal(err)
	}

	afterRetry, err := worldStore.Tower(ctx, storeLearnerA)
	if err != nil {
		t.Fatal(err)
	}
	if !afterRetry.Floors[1].Unlocked || afterRetry.Floors[0].BestCorrectCount == nil || *afterRetry.Floors[0].BestCorrectCount != 2 {
		t.Fatalf("tower after lower retry = %+v want Floor 2 unlocked & Floor 1 best 2/2", afterRetry)
	}
}
