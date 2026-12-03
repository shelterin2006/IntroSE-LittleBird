package attempts_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/grading"
	"littlebird/server/modules/lessons/testsupport"
)

func TestSubmitIsRepeatSafeAndRejectsLaterSaves(t *testing.T) {
	service, _, lesson := submitService()
	started, err := service.StartLesson(context.Background(), "learner", lesson.ID)
	if err != nil {
		t.Fatal(err)
	}
	q := started.Manifest.Groups[0].Questions[0]
	if _, err := service.SaveAnswer(context.Background(), "learner", started.ID, q.ID, q.CorrectOptionID); err != nil {
		t.Fatal(err)
	}
	first, err := service.Submit(context.Background(), "learner", started.ID)
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.Submit(context.Background(), "learner", started.ID)
	if err != nil {
		t.Fatal(err)
	}
	if first.CorrectCount != second.CorrectCount || first.TotalCount != second.TotalCount || first.PracticeScoreEstimate.Status != second.PracticeScoreEstimate.Status {
		t.Fatalf("first=%#v second=%#v", first, second)
	}
	if _, err := service.SaveAnswer(context.Background(), "learner", started.ID, q.ID, q.Options[1].ID); !errors.Is(err, attempts.ErrConflict) {
		t.Fatalf("post-submit save=%v", err)
	}
	read, err := service.Read(context.Background(), "learner", started.ID)
	if err != nil {
		t.Fatal(err)
	}
	if read.Status != attempts.StatusSubmitted || read.Result == nil || read.Result.CorrectCount != first.CorrectCount {
		t.Fatalf("read=%#v", read)
	}
}

func TestConcurrentSubmitsReturnOneStableSnapshot(t *testing.T) {
	service, _, lesson := submitService()
	started, err := service.StartLesson(context.Background(), "learner", lesson.ID)
	if err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	results := make(chan attempts.Result, 2)
	errs := make(chan error, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			result, err := service.Submit(context.Background(), "learner", started.ID)
			results <- result
			errs <- err
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	var first *attempts.Result
	for result := range results {
		if first == nil {
			value := result
			first = &value
		} else if result.TotalCount != first.TotalCount || result.CorrectCount != first.CorrectCount {
			t.Fatalf("snapshots differ %#v %#v", *first, result)
		}
	}
}

func TestAwardWriteFailureLeavesAttemptOpenForRetry(t *testing.T) {
	service, store, lesson := submitService()
	ctx := context.Background()
	started, err := service.StartLesson(ctx, "learner", lesson.ID)
	if err != nil {
		t.Fatal(err)
	}
	unavailable := attempts.NewService(failAwardTransactor{store}, store, store, attempts.WithGrader(grading.Grade))
	if _, err := unavailable.Submit(ctx, "learner", started.ID); !errors.Is(err, errAwardWrite) {
		t.Fatalf("submit error=%v", err)
	}
	before, err := service.Read(ctx, "learner", started.ID)
	if err != nil || before.Status != attempts.StatusInProgress || before.Result != nil {
		t.Fatalf("partial submission: %+v, %v", before, err)
	}
	if result, err := service.Submit(ctx, "learner", started.ID); err != nil || result.CorrectCount != 0 {
		t.Fatalf("retry: %+v, %v", result, err)
	}
	if _, err := unavailable.Submit(ctx, "learner", started.ID); err != nil {
		t.Fatalf("replay called the award writer: %v", err)
	}
}

func TestFailedResultWriteRollsBackSubmittedState(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	ids := &testsupport.SequenceIDs{Prefix: "attempt"}
	clock := testsupport.FixedClock{Value: time.Now()}
	base := testsupport.NewMemory([]attempts.Lesson{lesson}, ids, clock)
	failing := failPutResultTransactor{Transactor: base}
	service := attempts.NewService(failing, ids, clock, attempts.WithGrader(grading.Grade))
	started, err := service.StartLesson(context.Background(), "learner", lesson.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Submit(context.Background(), "learner", started.ID); err == nil {
		t.Fatal("injected result failure accepted")
	}
	read, err := service.Read(context.Background(), "learner", started.ID)
	if err != nil {
		t.Fatal(err)
	}
	if read.Status != attempts.StatusInProgress || read.SubmittedAt != nil {
		t.Fatalf("partial finalization=%#v", read)
	}
	working := attempts.NewService(base, ids, clock, attempts.WithGrader(grading.Grade))
	if _, err := working.Submit(context.Background(), "learner", started.ID); err != nil {
		t.Fatalf("retry failed: %v", err)
	}
}

func TestReplayDoesNotUseChangedScoringRule(t *testing.T) {
	service, store, lesson := submitService()
	started, err := service.StartLesson(context.Background(), "learner", lesson.ID)
	if err != nil {
		t.Fatal(err)
	}
	stored, err := service.Submit(context.Background(), "learner", started.ID)
	if err != nil {
		t.Fatal(err)
	}
	changed := attempts.GradeFunc(func(string, attempts.Manifest, []attempts.Answer) (attempts.Result, error) {
		return attempts.Result{CorrectCount: 999}, nil
	})
	replayService := attempts.NewService(store, &testsupport.SequenceIDs{Prefix: "other"}, testsupport.FixedClock{Value: time.Now().Add(time.Hour)}, attempts.WithGrader(changed))
	replayed, err := replayService.Submit(context.Background(), "learner", started.ID)
	if err != nil {
		t.Fatal(err)
	}
	if replayed.CorrectCount != stored.CorrectCount || replayed.CorrectCount == 999 {
		t.Fatalf("stored=%#v replayed=%#v", stored, replayed)
	}
}

func TestReplayRetainsOriginalEstimateAfterConfigurationChanges(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	ids := &testsupport.SequenceIDs{Prefix: "attempt"}
	clock := testsupport.FixedClock{Value: time.Now()}
	store := testsupport.NewMemory([]attempts.Lesson{lesson}, ids, clock)
	estimatorA := attempts.EstimateFunc(func(attempts.Result, attempts.Manifest) attempts.PracticeScoreEstimate {
		score := 300
		return attempts.PracticeScoreEstimate{Status: "partially_available", MethodVersion: "form-lookup-v1", TestFormID: "form-a", ConversionTableVersion: "table-a", PolicyVersion: "policy-a", Skills: []attempts.SkillEstimate{{Skill: attempts.SkillListening, Status: "available", EstimatedScore: &score}, {Skill: attempts.SkillReading, Status: "not_available"}}}
	})
	service := attempts.NewService(store, ids, clock, attempts.WithGrader(grading.Grade), attempts.WithEstimator(estimatorA))
	started, err := service.StartLesson(context.Background(), "learner", lesson.ID)
	if err != nil {
		t.Fatal(err)
	}
	stored, err := service.Submit(context.Background(), "learner", started.ID)
	if err != nil {
		t.Fatal(err)
	}
	estimatorB := attempts.EstimateFunc(func(attempts.Result, attempts.Manifest) attempts.PracticeScoreEstimate {
		return attempts.PracticeScoreEstimate{Status: "available", MethodVersion: "changed", TestFormID: "form-b"}
	})
	replayService := attempts.NewService(store, ids, clock, attempts.WithGrader(grading.Grade), attempts.WithEstimator(estimatorB))
	replayed, err := replayService.Submit(context.Background(), "learner", started.ID)
	if err != nil {
		t.Fatal(err)
	}
	if replayed.PracticeScoreEstimate == nil || stored.PracticeScoreEstimate == nil || replayed.PracticeScoreEstimate.TestFormID != "form-a" || replayed.PracticeScoreEstimate.ConversionTableVersion != "table-a" {
		t.Fatalf("stored=%#v replayed=%#v", stored.PracticeScoreEstimate, replayed.PracticeScoreEstimate)
	}
}

func TestDiagnosticExtensionFailureRollsBackFinalization(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	ids := &testsupport.SequenceIDs{Prefix: "attempt"}
	clock := testsupport.FixedClock{Value: time.Now()}
	store := testsupport.NewMemory([]attempts.Lesson{lesson}, ids, clock)
	diagnostic := attempts.Attempt{ID: "diagnostic-attempt", OwnerID: "learner", Status: attempts.StatusInProgress, StartedAt: clock.Now(), Manifest: attempts.Manifest{Kind: attempts.AttemptDiagnostic, Target: attempts.VersionRef{ID: "diagnostic", Version: 1}, PlaybackPolicy: attempts.PlaybackRestricted, Groups: lesson.Groups}}
	if err := store.WithinTransaction(context.Background(), func(tx attempts.Transaction) error { return tx.PutAttempt(context.Background(), diagnostic) }); err != nil {
		t.Fatal(err)
	}
	service := attempts.NewService(store, ids, clock, attempts.WithGrader(grading.Grade), attempts.WithDiagnosticExtension(failingDiagnostic{}))
	if _, err := service.Submit(context.Background(), "learner", diagnostic.ID); err == nil {
		t.Fatal("diagnostic extension failure accepted")
	}
	read, err := service.Read(context.Background(), "learner", diagnostic.ID)
	if err != nil {
		t.Fatal(err)
	}
	if read.Status != attempts.StatusInProgress || read.SubmittedAt != nil {
		t.Fatalf("partial diagnostic finalization=%#v", read)
	}
}

func TestSaveSubmitRaceHasConsistentOutcome(t *testing.T) {
	service, _, lesson := submitService()
	started, err := service.StartLesson(context.Background(), "learner", lesson.ID)
	if err != nil {
		t.Fatal(err)
	}
	q := started.Manifest.Groups[0].Questions[0]
	start := make(chan struct{})
	saveErr := make(chan error, 1)
	submitResult := make(chan attempts.Result, 1)
	submitErr := make(chan error, 1)
	go func() {
		<-start
		_, err := service.SaveAnswer(context.Background(), "learner", started.ID, q.ID, q.CorrectOptionID)
		saveErr <- err
	}()
	go func() {
		<-start
		result, err := service.Submit(context.Background(), "learner", started.ID)
		submitResult <- result
		submitErr <- err
	}()
	close(start)
	sErr, subErr, result := <-saveErr, <-submitErr, <-submitResult
	if subErr != nil {
		t.Fatal(subErr)
	}
	if sErr == nil && result.CorrectCount != 1 {
		t.Fatalf("committed save not graded: %#v", result)
	}
	if errors.Is(sErr, attempts.ErrConflict) && result.CorrectCount != 0 {
		t.Fatalf("rejected save changed grade: %#v", result)
	}
	if sErr != nil && !errors.Is(sErr, attempts.ErrConflict) {
		t.Fatalf("save error=%v", sErr)
	}
}

func TestArchiveStartRaceNeverCreatesPartialManifest(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	ids := &testsupport.SequenceIDs{Prefix: "attempt"}
	clock := testsupport.FixedClock{Value: time.Now()}
	store := testsupport.NewMemory([]attempts.Lesson{lesson}, ids, clock)
	service := attempts.NewService(store, ids, clock)
	archived := lesson
	archived.Published = false
	start := make(chan struct{})
	var wg sync.WaitGroup
	var started attempts.Attempt
	var startErr error
	wg.Add(2)
	go func() { defer wg.Done(); <-start; store.ReplaceLesson(archived) }()
	go func() {
		defer wg.Done()
		<-start
		started, startErr = service.StartLesson(context.Background(), "learner", lesson.ID)
	}()
	close(start)
	wg.Wait()
	if startErr == nil {
		if len(started.Manifest.Groups) != 10 {
			t.Fatalf("partial groups=%d", len(started.Manifest.Groups))
		}
		questions := 0
		for _, group := range started.Manifest.Groups {
			questions += len(group.Questions)
		}
		if questions != 22 {
			t.Fatalf("partial questions=%d", questions)
		}
	} else if !errors.Is(startErr, attempts.ErrNotFound) {
		t.Fatalf("start error=%v", startErr)
	}
}

func submitService() (*attempts.Service, *testsupport.Memory, attempts.Lesson) {
	lesson := testsupport.ExpandedLesson()
	ids := &testsupport.SequenceIDs{Prefix: "attempt"}
	clock := testsupport.FixedClock{Value: time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC)}
	store := testsupport.NewMemory([]attempts.Lesson{lesson}, ids, clock)
	estimator := attempts.EstimateFunc(func(attempts.Result, attempts.Manifest) attempts.PracticeScoreEstimate {
		return attempts.PracticeScoreEstimate{Status: "not_available", MethodVersion: grading.EstimateMethodVersion, UnavailableReason: "test fixture has no approved table"}
	})
	return attempts.NewService(store, ids, clock, attempts.WithGrader(grading.Grade), attempts.WithEstimator(estimator)), store, lesson
}

type failPutResultTransactor struct{ attempts.Transactor }

func (f failPutResultTransactor) WithinTransaction(ctx context.Context, fn func(attempts.Transaction) error) error {
	return f.Transactor.WithinTransaction(ctx, func(tx attempts.Transaction) error { return fn(failPutResultTx{Transaction: tx}) })
}

type failPutResultTx struct{ attempts.Transaction }

func (failPutResultTx) PutResult(context.Context, attempts.Result) error {
	return errors.New("injected result failure")
}

type failingDiagnostic struct{}

var errAwardWrite = errors.New("injected award failure")

type failAwardTransactor struct{ attempts.Transactor }

func (f failAwardTransactor) WithinTransaction(ctx context.Context, fn func(attempts.Transaction) error) error {
	return f.Transactor.WithinTransaction(ctx, func(tx attempts.Transaction) error {
		return fn(failAwardTx{Transaction: tx})
	})
}

type failAwardTx struct{ attempts.Transaction }

func (failAwardTx) AwardLessonCompletion(context.Context, string, int) error {
	return errAwardWrite
}

func (failingDiagnostic) Derive(attempts.Manifest, attempts.Result) (attempts.DiagnosticResult, error) {
	return attempts.DiagnosticResult{}, errors.New("injected placement failure")
}
