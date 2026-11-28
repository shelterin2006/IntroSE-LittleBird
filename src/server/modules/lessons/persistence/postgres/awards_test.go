package postgres_test

import (
	"context"
	"testing"
	"time"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/grading"
	lessonpersistence "littlebird/server/modules/lessons/persistence"
	lessonpostgres "littlebird/server/modules/lessons/persistence/postgres"
	"littlebird/server/modules/lessons/progress"
)

func TestCompletionAwardsUseStartSnapshotAndAreUniquePerLearnerLesson(t *testing.T) {
	pool := newSchema(t)
	lesson := storeLessonFixture(t, pool)
	ctx := context.Background()
	store := lessonpostgres.NewStore(pool)
	if _, err := pool.Exec(ctx, `UPDATE lessons SET completion_exp=20 WHERE id=$1`, storeLesson); err != nil {
		t.Fatal(err)
	}
	attemptIDs := []string{"66000000-0000-4000-8000-000000000021", "66000000-0000-4000-8000-000000000022"}
	for _, id := range attemptIDs {
		service := attempts.NewService(store, fixedIDs{id: id}, fixedClock{value: time.Now()}, attempts.WithGrader(grading.Grade))
		if _, err := service.StartLesson(ctx, storeLearnerA, storeLesson); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pool.Exec(ctx, `UPDATE lessons SET completion_exp=30 WHERE id=$1`, storeLesson); err != nil {
		t.Fatal(err)
	}
	service := attempts.NewService(store, fixedIDs{id: storeAttempt}, fixedClock{value: time.Now()}, attempts.WithGrader(grading.Grade))
	errors := make(chan error, 3)
	start := make(chan struct{})
	for _, id := range append(attemptIDs, attemptIDs[0]) {
		go func() {
			<-start
			_, err := service.Submit(ctx, storeLearnerA, id)
			errors <- err
		}()
	}
	close(start)
	for range 3 {
		if err := <-errors; err != nil {
			t.Fatal(err)
		}
	}
	if _, err := service.StartLesson(ctx, storeLearnerB, storeLesson); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `ALTER TABLE lesson_exp_awards ADD CONSTRAINT test_award_failure CHECK (amount <> 30)`); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Submit(ctx, storeLearnerB, storeAttempt); err == nil {
		t.Fatal("submit succeeded despite an award write failure")
	}
	history, err := store.LessonHistory(ctx, storeLearnerB, nil, 20)
	if err != nil || len(history) != 0 {
		t.Fatalf("partial history: %+v, %v", history, err)
	}
	var resultExists bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM attempt_results WHERE attempt_id=$1)`, storeAttempt).Scan(&resultExists); err != nil || resultExists {
		t.Fatalf("partial result: %t, %v", resultExists, err)
	}
	if _, err := pool.Exec(ctx, `ALTER TABLE lesson_exp_awards DROP CONSTRAINT test_award_failure`); err != nil {
		t.Fatal(err)
	}
	staged := make(chan struct{})
	release := make(chan struct{})
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	paused := attempts.NewService(beforeCommit{store, staged, release}, fixedIDs{id: storeAttempt},
		lessonpostgres.Clock{}, attempts.WithGrader(grading.Grade))
	go func() {
		_, err := paused.Submit(ctx, storeLearnerB, storeAttempt)
		errors <- err
	}()
	select {
	case <-staged:
	case err := <-errors:
		t.Fatalf("submit finished before commit pause: %v", err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	before, err := progress.Load(ctx, store, storeLearnerB)
	if err != nil || before.TotalEXP != 0 || len(before.Lessons) != 1 || before.Lessons[0].SubmittedCount != 0 {
		t.Fatalf("partial progress before commit: %+v, %v", before, err)
	}
	if rows, err := store.LessonHistory(ctx, storeLearnerB, nil, 20); err != nil || len(rows) != 0 {
		t.Fatalf("partial history before commit: %+v, %v", rows, err)
	}
	beforeStudy, err := store.RecommendationInputs(ctx, storeLearnerB)
	if err != nil || len(beforeStudy.Practice) != 0 || len(beforeStudy.Lessons) != 1 || beforeStudy.Lessons[0].ActiveAttemptID == nil {
		t.Fatalf("partial recommendation inputs before commit: %+v, %v", beforeStudy, err)
	}
	close(release)
	if err := <-errors; err != nil {
		t.Fatal(err)
	}
	afterStudy, err := store.RecommendationInputs(ctx, storeLearnerB)
	if err != nil || len(afterStudy.Practice) != 1 || afterStudy.Practice[0].TotalCount != 2 ||
		len(afterStudy.Lessons) != 1 || afterStudy.Lessons[0].ActiveAttemptID != nil || afterStudy.Lessons[0].SubmittedCount != 1 {
		t.Fatalf("recommendation inputs after commit: %+v, %v", afterStudy, err)
	}
	history, err = store.LessonHistory(ctx, storeLearnerB, nil, 20)
	if err != nil || len(history) != 1 || history[0].ExpAwarded != 30 || history[0].CorrectCount != 0 {
		t.Fatalf("learner B history: %+v, %v", history, err)
	}
	history, err = store.LessonHistory(ctx, storeLearnerA, nil, 20)
	if err != nil || len(history) != 2 ||
		history[0].ExpAwarded+history[1].ExpAwarded != 20 ||
		(history[0].ExpAwarded != 0 && history[1].ExpAwarded != 0) {
		t.Fatalf("learner A history: %+v, %v", history, err)
	}

	const secondLesson = "61000000-0000-4000-8000-000000000002"
	lesson.ID = secondLesson
	payload, err := lessonpersistence.EncodeLesson(lesson)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO lessons (id,slug,title,toeic_part,skill,status,created_by,completion_exp)
		VALUES ($1,'fg05-second','Second lesson',6,'reading','published',$2,30)`, secondLesson, storeAdmin); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO fg04_lesson_manifests (lesson_id,content_version,payload)
		VALUES ($1,3,$2)`, secondLesson, payload); err != nil {
		t.Fatal(err)
	}
	restarted := lessonpostgres.NewStore(pool)
	second := attempts.NewService(restarted, lessonpostgres.UUIDGenerator{}, lessonpostgres.Clock{}, attempts.WithGrader(grading.Grade))
	started, err := second.StartLesson(ctx, storeLearnerA, secondLesson)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := second.Submit(ctx, storeLearnerA, started.ID); err != nil {
		t.Fatal(err)
	}
	summary, err := progress.Load(ctx, restarted, storeLearnerA)
	if err != nil || summary.TotalEXP != 50 || summary.Level != 1 {
		t.Fatalf("learner A summary: %+v, %v", summary, err)
	}
	summary, err = progress.Load(ctx, restarted, storeLearnerB)
	if err != nil || summary.TotalEXP != 30 || summary.Level != 1 {
		t.Fatalf("learner B summary: %+v, %v", summary, err)
	}
	legacy, err := second.StartLesson(ctx, storeLearnerB, secondLesson)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE lesson_attempts SET manifest=manifest #- '{manifest,completionExp}' WHERE id=$1`, legacy.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := second.Submit(ctx, storeLearnerB, legacy.ID); err != nil {
		t.Fatal(err)
	}
	summary, err = progress.Load(ctx, restarted, storeLearnerB)
	if err != nil || summary.TotalEXP != 40 {
		t.Fatalf("legacy attempt fallback: %+v, %v", summary, err)
	}
}

type beforeCommit struct {
	attempts.Transactor
	staged  chan<- struct{}
	release <-chan struct{}
}

func (b beforeCommit) WithinTransaction(ctx context.Context, fn func(attempts.Transaction) error) error {
	return b.Transactor.WithinTransaction(ctx, func(tx attempts.Transaction) error {
		if err := fn(tx); err != nil {
			return err
		}
		close(b.staged)
		select {
		case <-b.release:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})
}
