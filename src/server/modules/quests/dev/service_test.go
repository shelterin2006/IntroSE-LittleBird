package questdev

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/grading"
	lessonpostgres "littlebird/server/modules/lessons/persistence/postgres"
)

func TestAnswerSaveCannotChangeAnAcceptedSubmission(t *testing.T) {
	service := newQuestFixture(t)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	fg04 := guardedAttemptService(service)
	launched := validLaunch(t, service, seedCheckpoint1, "start", "concurrent-answer")
	opened, err := fg04.Read(ctx, testLearner1, launched.AttemptID)
	if err != nil {
		t.Fatal(err)
	}
	question := opened.Manifest.Groups[0].Questions[0]
	gradingStarted := make(chan struct{})
	unblockGrading := make(chan struct{})
	service.attempts = attempts.NewService(lessonpostgres.NewStore(service.pool), lessonpostgres.UUIDGenerator{},
		lessonpostgres.Clock{}, attempts.WithGrader(func(attemptID string, manifest attempts.Manifest, answers []attempts.Answer) (attempts.Result, error) {
			close(gradingStarted)
			select {
			case <-unblockGrading:
				return grading.Grade(attemptID, manifest, answers)
			case <-ctx.Done():
				return attempts.Result{}, ctx.Err()
			}
		}))
	submissionDone := make(chan struct{})
	var submitted SubmitResult
	var submitErr error
	go func() {
		defer close(submissionDone)
		submitted, submitErr = service.submit(ctx, testLearner1, launched.AttemptID)
	}()
	select {
	case <-gradingStarted:
	case <-submissionDone:
		t.Fatalf("submission finished without reaching the grader: %+v %v", submitted, submitErr)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	saveStarted := make(chan struct{})
	saveDone := make(chan error, 1)
	go func() {
		close(saveStarted)
		_, err := fg04.SaveAnswer(ctx, testLearner1, launched.AttemptID, question.ID, question.CorrectOptionID)
		saveDone <- err
	}()
	<-saveStarted
	close(unblockGrading)
	<-submissionDone
	if submitErr != nil || submitted.Result == nil || submitted.Result.CorrectCount != 0 {
		t.Fatalf("concurrent answer save changed the accepted grade: %+v %v", submitted, submitErr)
	}
	if err := <-saveDone; !errors.Is(err, attempts.ErrConflict) {
		t.Fatalf("concurrent answer save must be denied, got %v", err)
	}
}

func validLaunch(t *testing.T, service *Service, checkpoint, action, operationID string) LaunchResult {
	t.Helper()
	result, err := service.launch(t.Context(), testLearner1, seedQuestID, checkpoint, launchRequest{Action: action, OperationID: operationID})
	if err != nil {
		t.Fatal(err)
	}
	if result.AttemptID == "" || result.Target.Kind != "attempt" || result.Target.ID != result.AttemptID ||
		result.CheckpointID != checkpoint || result.ContractVersion != ContractVersion {
		t.Fatalf("invalid authorized target: %+v", result)
	}
	return result
}

func guardedAttemptService(service *Service) *attempts.Service {
	return attempts.NewService(lessonpostgres.NewStore(service.pool), lessonpostgres.UUIDGenerator{},
		lessonpostgres.Clock{}, attempts.WithGrader(grading.Grade), attempts.WithAccessGuard(service.GuardAttempt))
}

func makeCorrect(t *testing.T, service *Service, attemptID string) {
	t.Helper()
	fg04 := guardedAttemptService(service)
	attempt, err := fg04.Read(t.Context(), testLearner1, attemptID)
	if err != nil {
		t.Fatal(err)
	}
	for _, group := range attempt.Manifest.Groups {
		for _, question := range group.Questions {
			if _, err := fg04.SaveAnswer(t.Context(), testLearner1, attemptID, question.ID, question.CorrectOptionID); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func submitAndReconcile(t *testing.T, service *Service, attemptID string) SubmitResult {
	t.Helper()
	submitted, err := service.submit(t.Context(), testLearner1, attemptID)
	if err != nil || submitted.Status != "submitted" || submitted.Result == nil || submitted.Result.AttemptID != attemptID {
		t.Fatalf("submit: %+v, %v", submitted, err)
	}
	if err := service.reconcile(t.Context()); err != nil {
		t.Fatal(err)
	}
	return submitted
}

func TestLaunchChecksPermissionsAndIsAtomic(t *testing.T) {
	service := newQuestFixture(t)
	ctx := t.Context()
	reject := func(checkpoint, action, key string) {
		t.Helper()
		if _, err := service.launch(ctx, testLearner1, seedQuestID, checkpoint,
			launchRequest{Action: action, OperationID: key}); !errors.Is(err, attempts.ErrConflict) {
			t.Fatalf("expected denial for %s/%s, got %v", checkpoint, action, err)
		}
	}
	before := recordCounts(t, service)
	reject(seedCheckpoint2, "start", "locked-action")
	reject(seedCheckpoint1, "replay", "premature-action")
	if _, err := service.pool.Exec(ctx, `ALTER TABLE fg07_dev.launch_operations
		ADD CONSTRAINT test_reject_operation CHECK (operation_id <> 'force-rollback')`); err != nil {
		t.Fatal(err)
	}
	if _, err := service.launch(ctx, testLearner1, seedQuestID, seedCheckpoint1,
		launchRequest{Action: "start", OperationID: "force-rollback"}); err == nil {
		t.Fatal("expected launch operation insert to fail")
	}
	if after := recordCounts(t, service); before != after {
		t.Fatalf("denied or rolled back launch created writes: %v -> %v", before, after)
	}

	results := make(chan LaunchResult, 2)
	errs := make(chan error, 2)
	var wait sync.WaitGroup
	for range 2 {
		wait.Go(func() {
			result, err := service.launch(ctx, testLearner1, seedQuestID, seedCheckpoint1,
				launchRequest{Action: "start", OperationID: "one-concurrent-launch"})
			results <- result
			errs <- err
		})
	}
	wait.Wait()
	first, second := <-results, <-results
	if firstErr, secondErr := <-errs, <-errs; firstErr != nil || secondErr != nil || first.AttemptID == "" ||
		first.AttemptID != second.AttemptID {
		t.Fatalf("concurrent identical operation created divergent results: %+v %+v, %v / %v", first, second, firstErr, secondErr)
	}
	if continued := validLaunch(t, service, seedCheckpoint1, "continue", ""); continued.AttemptID != first.AttemptID {
		t.Fatalf("continue chose another attempt: %+v", continued)
	}
	after := recordCounts(t, service)
	if after[0] != before[0]+1 || after[2] != before[2]+1 || after[3] != before[3]+1 {
		t.Fatalf("expected one atomic FG04 attempt/binding/operation: %v -> %v", before, after)
	}
	reject(seedCheckpoint1, "replay", "one-concurrent-launch")
	unpublish := func(status string) {
		t.Helper()
		if _, err := service.pool.Exec(ctx, `UPDATE public.lessons SET status = $1 WHERE id = $2`, status, seedLesson1); err != nil {
			t.Fatal(err)
		}
	}
	unpublish("archived")
	reject(seedCheckpoint1, "start", "one-concurrent-launch")
	if current := readSnapshot(t, service, testLearner1, scope{}); current.Revision != after[7] ||
		current.Quests[0].Checkpoints[0].Status != "in_progress" {
		t.Fatalf("live publication leaked into prior Quest revision: %+v", current)
	}
	if err := service.reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	current := readSnapshot(t, service, testLearner1, scope{})
	quest := current.Quests[0]
	checkpoint := quest.Checkpoints[0]
	if current.Revision <= after[7] || quest.Status != "locked" || quest.LockReason != "The linked activity is unavailable." ||
		checkpoint.Status != "locked" || checkpoint.LockReason != quest.LockReason ||
		len(checkpoint.AllowedActions) != 0 {
		t.Fatalf("visibility was not published with a fresh revision: %+v", current)
	}
	unpublish("published")
	if err := service.reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	reopened := readSnapshot(t, service, testLearner1, scope{})
	if reopened.Revision <= current.Revision || !slices.Contains(reopened.Quests[0].Checkpoints[0].AllowedActions, "continue") {
		t.Fatalf("republished activity failed to return at a higher revision: %+v", reopened)
	}
}
