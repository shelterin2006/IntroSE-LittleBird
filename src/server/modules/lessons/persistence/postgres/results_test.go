package postgres_test

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/grading"
	lessonpostgres "littlebird/server/modules/lessons/persistence/postgres"
	"littlebird/server/modules/lessons/progress"
)

func storedEstimate(result attempts.Result, _ attempts.Manifest) attempts.PracticeScoreEstimate {
	score := 410
	return attempts.PracticeScoreEstimate{
		Status: "partially_available", MethodVersion: "fixture-v1", TestFormID: "form-a",
		ConversionTableVersion: "table-v1", PolicyVersion: "policy-v1",
		Skills:            []attempts.SkillEstimate{{Skill: attempts.SkillReading, Status: "available", SampleCount: result.TotalCount, CorrectCount: result.CorrectCount, EstimatedScore: &score}},
		UnavailableReason: "listening not assessed",
	}
}

func TestSQLStoreConcurrentSubmitSaveRaceAndRestartSnapshot(t *testing.T) {
	pool := newSchema(t)
	storeLessonFixture(t, pool)
	now := time.Date(2026, 11, 19, 5, 0, 0, 0, time.UTC)
	store := lessonpostgres.NewStore(pool)
	startedService := attempts.NewService(store, fixedIDs{id: storeAttempt}, fixedClock{value: now})
	if _, err := startedService.StartLesson(context.Background(), storeLearnerA, storeLesson); err != nil {
		t.Fatal(err)
	}
	if _, err := startedService.SaveAnswer(context.Background(), storeLearnerA, storeAttempt, storeQ1, storeQ1A); err != nil {
		t.Fatal(err)
	}

	gradeEntered := make(chan struct{})
	releaseGrade := make(chan struct{})
	var once sync.Once
	blockingGrade := func(id string, manifest attempts.Manifest, answers []attempts.Answer) (attempts.Result, error) {
		once.Do(func() { close(gradeEntered) })
		<-releaseGrade
		return grading.Grade(id, manifest, answers)
	}
	service := attempts.NewService(store, fixedIDs{id: "unused"}, fixedClock{value: now.Add(time.Minute)},
		attempts.WithGrader(blockingGrade), attempts.WithEstimator(storedEstimate))

	var first, second attempts.Result
	var firstErr, secondErr, saveErr error
	firstDone := make(chan struct{})
	go func() {
		defer close(firstDone)
		first, firstErr = service.Submit(context.Background(), storeLearnerA, storeAttempt)
	}()
	<-gradeEntered
	secondDone := make(chan struct{})
	go func() {
		defer close(secondDone)
		second, secondErr = service.Submit(context.Background(), storeLearnerA, storeAttempt)
	}()
	saveDone := make(chan struct{})
	go func() {
		defer close(saveDone)
		_, saveErr = service.SaveAnswer(context.Background(), storeLearnerA, storeAttempt, storeQ2, storeQ2A)
	}()
	close(releaseGrade)
	<-firstDone
	<-secondDone
	<-saveDone
	if firstErr != nil || secondErr != nil {
		t.Fatalf("submit errors: first=%v second=%v", firstErr, secondErr)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("concurrent results differ:\n%+v\n%+v", first, second)
	}
	if !errors.Is(saveErr, attempts.ErrConflict) {
		t.Fatalf("save race err=%v want conflict", saveErr)
	}
	if first.CorrectCount != 1 || first.UnansweredCount != 1 || first.PracticeScoreEstimate == nil || first.PracticeScoreEstimate.PolicyVersion != "policy-v1" {
		t.Fatalf("stored result=%+v", first)
	}
	var resultCount int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM attempt_results WHERE attempt_id=$1`, storeAttempt).Scan(&resultCount); err != nil {
		t.Fatal(err)
	}
	if resultCount != 1 {
		t.Fatalf("result rows=%d", resultCount)
	}

	restarted := attempts.NewService(lessonpostgres.NewStore(pool), fixedIDs{id: "unused"}, fixedClock{value: now.Add(2 * time.Hour)},
		attempts.WithGrader(func(string, attempts.Manifest, []attempts.Answer) (attempts.Result, error) {
			panic("grader must not run during submitted replay")
		}), attempts.WithEstimator(func(attempts.Result, attempts.Manifest) attempts.PracticeScoreEstimate {
			panic("estimator must not run during submitted replay")
		}))
	replayed, err := restarted.Submit(context.Background(), storeLearnerA, storeAttempt)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first, replayed) {
		t.Fatalf("restart replay changed snapshot:\n%+v\n%+v", first, replayed)
	}
	read, err := restarted.Read(context.Background(), storeLearnerA, storeAttempt)
	if err != nil || read.Result == nil || !reflect.DeepEqual(*read.Result, first) {
		t.Fatalf("read result=%+v err=%v", read.Result, err)
	}
}

func TestSQLStoreResultAndPlacementFailuresRollbackThenRetry(t *testing.T) {
	pool := newSchema(t)
	storeLessonFixture(t, pool)
	store := lessonpostgres.NewStore(pool)
	now := time.Date(2026, 11, 19, 6, 0, 0, 0, time.UTC)
	attemptID := "66000000-0000-4000-8000-000000000077"
	service := attempts.NewService(store, fixedIDs{id: attemptID}, fixedClock{value: now}, attempts.WithGrader(grading.Grade))
	if _, err := service.StartLesson(context.Background(), storeLearnerA, storeLesson); err != nil {
		t.Fatal(err)
	}

	injected := errors.New("injected result failure")
	err := store.WithinTransaction(context.Background(), func(tx attempts.Transaction) error {
		attempt, err := tx.Attempt(context.Background(), attemptID)
		if err != nil {
			return err
		}
		result, err := grading.Grade(attempt.ID, attempt.Manifest, attempt.Answers)
		if err != nil {
			return err
		}
		if err := tx.PutResult(context.Background(), result); err != nil {
			return err
		}
		return injected
	})
	if !errors.Is(err, injected) {
		t.Fatalf("result injection err=%v", err)
	}
	assertAttemptHasNoResult(t, pool, attemptID)

	err = store.WithinTransaction(context.Background(), func(tx attempts.Transaction) error {
		attempt, err := tx.Attempt(context.Background(), attemptID)
		if err != nil {
			return err
		}
		result, err := grading.Grade(attempt.ID, attempt.Manifest, attempt.Answers)
		if err != nil {
			return err
		}
		if err := tx.PutResult(context.Background(), result); err != nil {
			return err
		}
		return tx.PutDiagnosticResult(context.Background(), attempts.DiagnosticResult{AttemptID: attemptID})
	})
	if err == nil {
		t.Fatal("invalid placement unexpectedly committed")
	}
	assertAttemptHasNoResult(t, pool, attemptID)

	result, err := service.Submit(context.Background(), storeLearnerA, attemptID)
	if err != nil {
		t.Fatal(err)
	}
	if result.TotalCount != 2 || result.UnansweredCount != 2 {
		t.Fatalf("retry result=%+v", result)
	}
}

func TestSQLStorePersistsFG03PlacementWithBaseResultAtomically(t *testing.T) {
	pool := newSchema(t)
	lesson := storeLessonFixture(t, pool)
	store := lessonpostgres.NewStore(pool)
	now := time.Date(2026, 11, 19, 7, 0, 0, 0, time.UTC)
	attemptID := "66000000-0000-4000-8000-000000000078"
	listeningGroup := lesson.Groups[0]
	listeningGroup.ID = "62000000-0000-4000-8000-000000000011"
	listeningGroup.ToeicPart = 2
	listeningGroup.Format = attempts.FormatQuestionResponse
	listeningGroup.Position = 1
	listeningGroup.Questions = []attempts.Question{lesson.Groups[0].Questions[0]}
	listeningGroup.Questions[0].GroupID = listeningGroup.ID
	listeningGroup.Questions[0].Skill = attempts.SkillListening
	listeningGroup.Questions[0].ToeicPart = 2
	listeningGroup.Questions[0].Format = attempts.FormatQuestionResponse
	readingGroup := lesson.Groups[0]
	readingGroup.ID = "62000000-0000-4000-8000-000000000012"
	readingGroup.ToeicPart = 5
	readingGroup.Format = attempts.FormatSentenceCompletion
	readingGroup.Position = 2
	readingGroup.Resources = nil
	readingGroup.Questions = []attempts.Question{lesson.Groups[0].Questions[1]}
	readingGroup.Questions[0].GroupID = readingGroup.ID
	readingGroup.Questions[0].Skill = attempts.SkillReading
	readingGroup.Questions[0].ToeicPart = 5
	readingGroup.Questions[0].Format = attempts.FormatSentenceCompletion

	diagnostic := attempts.Attempt{
		ID: attemptID, OwnerID: storeLearnerA, Status: attempts.StatusInProgress, StartedAt: now,
		Manifest: attempts.Manifest{
			Kind: attempts.AttemptDiagnostic, Target: attempts.VersionRef{ID: storeLesson, Version: 3},
			PlaybackPolicy: attempts.PlaybackRestricted, Groups: []attempts.Group{listeningGroup, readingGroup},
		},
	}
	if err := store.WithinTransaction(context.Background(), func(tx attempts.Transaction) error {
		return tx.PutAttempt(context.Background(), diagnostic)
	}); err != nil {
		t.Fatal(err)
	}
	service := attempts.NewService(store, fixedIDs{id: "unused"}, fixedClock{value: now.Add(time.Minute)},
		attempts.WithGrader(grading.Grade), attempts.WithDiagnosticExtension(attempts.NewFoundationDiagnosticAdapter()))
	if _, err := service.SaveAnswer(context.Background(), storeLearnerA, attemptID, storeQ1, storeQ1A); err != nil {
		t.Fatal(err)
	}
	if _, err := service.SaveAnswer(context.Background(), storeLearnerA, attemptID, storeQ2, storeQ2B); err != nil {
		t.Fatal(err)
	}
	result, err := service.Submit(context.Background(), storeLearnerA, attemptID)
	if err != nil {
		t.Fatal(err)
	}
	if result.StartingStage != "developing" || result.ScoringVersion != attempts.FoundationDiagnosticScoringVersion ||
		result.WeakSkills == nil || len(*result.WeakSkills) != 1 || (*result.WeakSkills)[0] != attempts.SkillReading {
		t.Fatalf("result placement=%+v", result)
	}
	var stage, version string
	var resultRows, placementRows int
	if err := pool.QueryRow(context.Background(), `SELECT d.starting_stage,d.scoring_version,
		(SELECT count(*) FROM attempt_results WHERE attempt_id=$1),
		(SELECT count(*) FROM diagnostic_results WHERE attempt_id=$1)
		FROM diagnostic_results d WHERE d.attempt_id=$1`, attemptID).Scan(&stage, &version, &resultRows, &placementRows); err != nil {
		t.Fatal(err)
	}
	if stage != "developing" || version != attempts.FoundationDiagnosticScoringVersion || resultRows != 1 || placementRows != 1 {
		t.Fatalf("stage=%s version=%s resultRows=%d placementRows=%d", stage, version, resultRows, placementRows)
	}

	restarted := attempts.NewService(lessonpostgres.NewStore(pool), fixedIDs{id: "unused"}, fixedClock{value: now.Add(time.Hour)})
	replayed, err := restarted.Submit(context.Background(), storeLearnerA, attemptID)
	if err != nil || !reflect.DeepEqual(result, replayed) {
		t.Fatalf("replayed=%+v err=%v", replayed, err)
	}
	ctx := context.Background()
	summary, err := progress.Load(ctx, store, storeLearnerA)
	if err != nil || summary.TotalEXP != 0 || summary.Level != 1 || len(summary.Lessons) != 0 ||
		summary.Parts[1].TotalCount != 1 || summary.Parts[4].TotalCount != 1 {
		t.Fatalf("diagnostic progress: %+v, %v", summary, err)
	}
	if history, err := store.LessonHistory(ctx, storeLearnerA, nil, 20); err != nil || len(history) != 0 {
		t.Fatalf("diagnostic history: %+v, %v", history, err)
	}
}

func assertAttemptHasNoResult(t *testing.T, pool *pgxpool.Pool, attemptID string) {
	t.Helper()
	var status string
	var resultCount int
	if err := pool.QueryRow(context.Background(), `SELECT status,
		(SELECT count(*) FROM attempt_results WHERE attempt_id=$1)
		FROM lesson_attempts WHERE id=$1`, attemptID).Scan(&status, &resultCount); err != nil {
		t.Fatal(err)
	}
	if status != string(attempts.StatusInProgress) || resultCount != 0 {
		t.Fatalf("status=%s results=%d", status, resultCount)
	}
}
