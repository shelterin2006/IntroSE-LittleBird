package questdev

import (
	"errors"
	"reflect"
	"testing"

	"littlebird/server/modules/lessons/attempts"
	lessonpostgres "littlebird/server/modules/lessons/persistence/postgres"
)

func TestAcceptedIntentSurvivesInterruptedGradeAndSettlesTheSameAttempt(t *testing.T) {
	service := newQuestFixture(t)
	ctx := t.Context()
	fg04 := guardedAttemptService(service)
	first := validLaunch(t, service, seedCheckpoint1, "start", "first-incomplete")
	firstScope := scope{questID: seedQuestID, checkpointID: seedCheckpoint1, attemptID: first.AttemptID}
	attempt, err := fg04.Read(ctx, testLearner1, first.AttemptID)
	if err != nil {
		t.Fatal(err)
	}
	question := attempt.Manifest.Groups[0].Questions[0]
	if _, err := fg04.SaveAnswer(ctx, testLearner1, first.AttemptID, question.ID, question.CorrectOptionID); err != nil {
		t.Fatal(err)
	}
	if _, err := service.pool.Exec(ctx, `UPDATE fg07_dev.checkpoints SET rule_version = 2, minimum_correct_percent = 1
		WHERE quest_id = $1 AND id = $2`, seedQuestID, seedCheckpoint1); err != nil {
		t.Fatal(err)
	}
	before := recordCounts(t, service)
	if absent := readSnapshot(t, service, testLearner1, scope{}); absent.Submission != nil {
		t.Fatalf("unsubmitted launch had accepted intent: %+v", absent)
	}
	if hinted := readSnapshot(t, service, testLearner1, firstScope); hinted.Submission == nil || hinted.Submission.Status != "pending" {
		t.Fatalf("missing intent cannot indicate confirmed incomplete: %+v", hinted)
	}
	if after := recordCounts(t, service); after != before {
		t.Fatalf("check status wrote to the database: %v -> %v", before, after)
	}
	service.attempts = attempts.NewService(lessonpostgres.NewStore(service.pool), lessonpostgres.UUIDGenerator{}, lessonpostgres.Clock{})
	pending, err := service.submit(ctx, testLearner1, first.AttemptID)
	if err != nil || pending.Status != "pending" || pending.Result != nil || pending.AttemptID != first.AttemptID {
		t.Fatalf("interrupted grade did not return accepted intent: %+v, %v", pending, err)
	}
	afterIntent := recordCounts(t, service)
	if afterIntent[1] != before[1] || afterIntent[4] != before[4]+1 || afterIntent[5] != before[5] || afterIntent[7] <= before[7] {
		t.Fatalf("intent and grade did not commit in the intended order: %v -> %v", before, afterIntent)
	}
	restored, err := fg04.Read(ctx, testLearner1, first.AttemptID)
	if err != nil || restored.QuestContext == nil || !restored.QuestContext.SubmitPending ||
		restored.QuestContext.AttemptID != first.AttemptID {
		t.Fatalf("pending read after reload: %+v, %v", restored, err)
	}
	q := restored.Manifest.Groups[0].Questions[0]
	if _, err := fg04.SaveAnswer(ctx, testLearner1, first.AttemptID, q.ID, q.CorrectOptionID); !errors.Is(err, attempts.ErrConflict) {
		t.Fatalf("answer accepted after committed intent: %v", err)
	}
	if _, err := fg04.Submit(ctx, testLearner1, first.AttemptID); !errors.Is(err, attempts.ErrNotFound) {
		t.Fatalf("generic FG04 submit bypassed Quest: %v", err)
	}
	if restored := validLaunch(t, service, seedCheckpoint1, "continue", ""); restored.AttemptID != first.AttemptID {
		t.Fatalf("continue pending returned wrong attempt: %+v", restored)
	}
	restarted := New(service.pool)
	if err := restarted.reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	pendingSnapshot := readSnapshot(t, restarted, testLearner1, firstScope)
	if pendingSnapshot.Submission == nil || pendingSnapshot.Submission.Status != "pending" ||
		recordCounts(t, restarted) != afterIntent {
		t.Fatalf("reconciled without a committed matching grade: %+v", pendingSnapshot)
	}
	fg04Grade, err := restarted.submit(ctx, testLearner1, first.AttemptID)
	if err != nil || fg04Grade.Result == nil || fg04Grade.Result.CorrectCount != 1 || fg04Grade.Result.TotalCount <= 1 {
		t.Fatalf("explicit re-submit: %+v, %v", fg04Grade, err)
	}
	if beforeReconcile := readSnapshot(t, restarted, testLearner1, firstScope); !reflect.DeepEqual(beforeReconcile, pendingSnapshot) {
		t.Fatalf("GET changed Quest state before result reconciliation: %+v", beforeReconcile)
	}
	if err := restarted.reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	incomplete := readSnapshot(t, restarted, testLearner1, firstScope)
	if incomplete.Submission == nil || incomplete.Submission.Status != "confirmed_incomplete" ||
		incomplete.Submission.AttemptID != first.AttemptID || incomplete.Revision <= pendingSnapshot.Revision {
		t.Fatalf("committed result failed to confirm incomplete: %+v", incomplete)
	}
	if review := validLaunch(t, restarted, seedCheckpoint1, "review", ""); review.AttemptID != first.AttemptID {
		t.Fatalf("review did not return stored attempt: %+v", review)
	}
	afterIncomplete := recordCounts(t, restarted)
	if repeated, err := restarted.submit(ctx, testLearner1, first.AttemptID); err != nil || !reflect.DeepEqual(repeated, fg04Grade) {
		t.Fatalf("idempotent submit failed: %+v, %v", repeated, err)
	}
	if err := restarted.reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	if after := recordCounts(t, restarted); after != afterIncomplete {
		t.Fatalf("repeated result changed records: %v -> %v", afterIncomplete, after)
	}
	second := validLaunch(t, restarted, seedCheckpoint1, "start", "second-correct")
	makeCorrect(t, restarted, second.AttemptID)
	submitAndReconcile(t, restarted, second.AttemptID)
	invalidScope := scope{checkpointID: seedCheckpoint2, attemptID: second.AttemptID}
	if _, err := restarted.read(ctx, testLearner1, invalidScope); !errors.Is(err, attempts.ErrNotFound) {
		t.Fatalf("mismatched private reference accepted: %v", err)
	}
	latest := readSnapshot(t, restarted, testLearner1, scope{})
	if latest.Submission == nil || latest.Submission.Status != "confirmed_complete" || latest.Submission.AttemptID != second.AttemptID {
		t.Fatalf("latest correlation selected the wrong intent: %+v", latest)
	}
	if wantedOld := readSnapshot(t, restarted, testLearner1, firstScope); wantedOld.Submission.Status != "confirmed_incomplete" ||
		wantedOld.Submission.AttemptID != first.AttemptID {
		t.Fatalf("a newer attempt replaced the requested incomplete attempt: %+v", wantedOld)
	}
	replay := validLaunch(t, restarted, seedCheckpoint1, "replay", "explicit-replay")
	if replay.AttemptID == first.AttemptID || replay.AttemptID == second.AttemptID {
		t.Fatalf("replay reused another attempt: %+v", replay)
	}
	replayScope := scope{attemptID: replay.AttemptID}
	if snapshot := readSnapshot(t, restarted, testLearner1, replayScope); snapshot.Submission.Status != "pending" ||
		snapshot.Quests[0].Checkpoints[0].Status != "completed" {
		t.Fatalf("replay pending regressed prior completion: %+v", snapshot)
	}
}
