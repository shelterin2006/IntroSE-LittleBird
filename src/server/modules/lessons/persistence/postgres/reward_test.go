package postgres_test

import (
	"context"
	"errors"
	"testing"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/grading"
	"littlebird/server/modules/lessons/persistence/postgres"
)

func TestLessonRewardBelongsToCommittedAttempt(t *testing.T) {
	pool := newSchema(t)
	storeLessonFixture(t, pool)
	ctx := context.Background()
	store := postgres.NewStore(pool)
	const retry = "66000000-0000-4000-8000-000000000055"
	for i, id := range []string{storeAttempt, retry} {
		service := attempts.NewService(store, fixedIDs{id: id}, postgres.Clock{}, attempts.WithGrader(grading.Grade))
		if _, err := service.StartLesson(ctx, storeLearnerA, storeLesson); err != nil {
			t.Fatal(err)
		}
		if _, err := store.LessonReward(ctx, storeLearnerA, id); !errors.Is(err, attempts.ErrConflict) {
			t.Fatalf("active receipt error: %v", err)
		}
		for range 2 {
			if _, err := service.Submit(ctx, storeLearnerA, id); err != nil {
				t.Fatal(err)
			}
		}
		amount, err := store.LessonReward(ctx, storeLearnerA, id)
		if want := []int{10, 0}[i]; err != nil || amount != want {
			t.Fatalf("receipt = %d, %v; want %d", amount, err, want)
		}
	}
	if _, err := pool.Exec(ctx, `UPDATE lessons SET status='archived' WHERE id=$1`, storeLesson); err != nil {
		t.Fatal(err)
	}
	if amount, err := store.LessonReward(ctx, storeLearnerA, storeAttempt); err != nil || amount != 10 {
		t.Fatalf("archived receipt: %d %v", amount, err)
	}
	if _, err := store.LessonReward(ctx, storeLearnerB, storeAttempt); !errors.Is(err, attempts.ErrNotFound) {
		t.Fatalf("foreign receipt error: %v", err)
	}
	const diagnostic = "66000000-0000-4000-8000-000000000056"
	if _, err := pool.Exec(ctx, `INSERT INTO lesson_attempts (id,owner_id,kind,target_id,content_version,status,manifest,started_at)
		VALUES ($1,$2,'diagnostic',$3,1,'in_progress','{}',now())`, diagnostic, storeLearnerA, storeLesson); err != nil {
		t.Fatal(err)
	}
	if _, err := store.LessonReward(ctx, storeLearnerA, diagnostic); !errors.Is(err, attempts.ErrNotFound) {
		t.Fatalf("diagnostic receipt error: %v", err)
	}
}
