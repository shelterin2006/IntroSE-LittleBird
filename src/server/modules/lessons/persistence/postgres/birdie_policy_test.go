package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"littlebird/server/modules/birdie"
	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/grading"
	lessonpostgres "littlebird/server/modules/lessons/persistence/postgres"
	"littlebird/server/shared/assessment"
)

func TestBirdieAttemptPolicyTracksAllOwnedAttempts(t *testing.T) {
	pool := newSchema(t)
	storeLessonFixture(t, pool)
	store := lessonpostgres.NewStore(pool)
	now := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
	lesson := attempts.NewService(store, fixedIDs{id: storeAttempt}, fixedClock{value: now}, attempts.WithGrader(grading.Grade))

	check := func(owner string, want bool) {
		t.Helper()
		got, err := store.HasActiveAttempt(t.Context(), owner)
		if err != nil || got != want {
			t.Fatalf("owner %s active=%v want=%v error=%v", owner, got, want, err)
		}
	}
	check(storeLearnerA, false)
	first, err := lesson.StartLesson(t.Context(), storeLearnerA, storeLesson)
	if err != nil {
		t.Fatal(err)
	}
	check(storeLearnerA, true)
	check(storeLearnerB, false)
	if _, err := lesson.Read(t.Context(), storeLearnerA, first.ID); err != nil {
		t.Fatal(err)
	}
	check(storeLearnerA, true)

	second := first
	second.ID = "66000000-0000-4000-8000-000000000002"
	second.Manifest.Kind = attempts.AttemptDiagnostic
	err = store.WithinTransaction(t.Context(), func(tx attempts.Transaction) error {
		return tx.PutAttempt(t.Context(), second)
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lesson.Submit(t.Context(), storeLearnerA, first.ID); err != nil {
		t.Fatal(err)
	}
	check(storeLearnerA, true)
	if _, err := pool.Exec(t.Context(), `UPDATE lesson_attempts SET status='submitted', submitted_at=$1 WHERE id=$2`, now, second.ID); err != nil {
		t.Fatal(err)
	}
	check(storeLearnerA, false)
}

func TestBirdieDispatchLockOrdersAttemptStart(t *testing.T) {
	pool := newSchema(t)
	storeLessonFixture(t, pool)
	store := lessonpostgres.NewStore(pool)
	service := attempts.NewService(store, fixedIDs{id: storeAttempt}, fixedClock{value: time.Now()})
	gate, err := pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer gate.Rollback(t.Context())
	if err = assessment.LockDispatch(t.Context(), gate, storeLearnerA); err != nil {
		t.Fatal(err)
	}

	blocked, cancel := context.WithTimeout(t.Context(), 150*time.Millisecond)
	defer cancel()
	if _, err = service.StartLesson(blocked, storeLearnerA, storeLesson); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected start to wait for dispatch lock, got %v", err)
	}
	if active, err := store.HasActiveAttempt(t.Context(), storeLearnerA); active || err != nil {
		t.Fatalf("blocked start should not commit, got active=%v err=%v", active, err)
	}
	if err := gate.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := service.StartLesson(t.Context(), storeLearnerA, storeLesson); err != nil {
		t.Fatal(err)
	}
}

func TestBirdieFallbackOrdersWriteAndAttemptCommit(t *testing.T) {
	pool := newSchema(t)
	storeLessonFixture(t, pool)
	store := lessonpostgres.NewStore(pool)
	dispatch := birdie.PostgresFallback(pool, birdie.SubmittedReviewReader{})
	lesson := attempts.NewService(store, fixedIDs{id: storeAttempt}, fixedClock{value: time.Now()})
	if _, err := lesson.StartLesson(t.Context(), storeLearnerA, storeLesson); err != nil {
		t.Fatal(err)
	}
	var sends int
	_, err := dispatch(t.Context(), storeLearnerA, birdie.ChatRequest{}, birdie.LearningContext{},
		func(context.Context, func(error)) (birdie.ModelResult, error) {
			sends++
			return birdie.ModelResult{}, nil
		})
	if !errors.Is(err, birdie.ErrAssessmentActive) || sends != 0 {
		t.Fatalf("assessment won, sends=%d error=%v", sends, err)
	}

	started := make(chan struct{})
	finish := make(chan struct{})
	dispatched := make(chan error, 1)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	go func() {
		_, err := dispatch(ctx, storeLearnerB, birdie.ChatRequest{}, birdie.LearningContext{},
			func(sendCtx context.Context, wrote func(error)) (birdie.ModelResult, error) {
				wrote(nil)
				close(started)
				select {
				case <-finish:
					return birdie.ModelResult{}, nil
				case <-sendCtx.Done():
					return birdie.ModelResult{}, sendCtx.Err()
				}
			})
		dispatched <- err
	}()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("fallback write did not start")
	}
	other := attempts.NewService(store, fixedIDs{id: "66000000-0000-4000-8000-000000000003"}, fixedClock{value: time.Now()})
	if _, err := other.StartLesson(ctx, storeLearnerB, storeLesson); err != nil {
		t.Fatal("fallback lock persisted into inference:", err)
	}
	close(finish)
	if err := <-dispatched; err != nil {
		t.Fatal(err)
	}
}

type birdieFixtureApproval struct{}

func (birdieFixtureApproval) AllowQuestion(ref attempts.VersionRef) bool {
	return ref.ID == storeQ1 && ref.Version == 2
}
func (birdieFixtureApproval) AllowResource(ref attempts.VersionRef) bool {
	return ref.ID == storeResource && ref.Version == 4
}

func TestBirdieReadAccessOnPersistedReview(t *testing.T) {
	pool := newSchema(t)
	storeLessonFixture(t, pool)
	store := lessonpostgres.NewStore(pool)
	tutor := attempts.NewService(store, fixedIDs{id: storeAttempt}, fixedClock{value: time.Now()},
		attempts.WithGrader(grading.Grade))
	active, err := tutor.StartLesson(t.Context(), storeLearnerA, storeLesson)
	if err != nil {
		t.Fatal(err)
	}
	ref := birdie.Context{Type: birdie.QuestionReview, ID: storeQ1, AttemptID: active.ID}
	review := birdie.SubmittedReviewReader{Pool: pool, Approval: birdieFixtureApproval{}}
	if _, err := review.ResolveReview(t.Context(), storeLearnerA, ref); !errors.Is(err, birdie.ErrContextNotFound) {
		t.Fatalf("unsubmitted attempt should be hidden: %v", err)
	}
	if _, err := tutor.Submit(t.Context(), storeLearnerA, active.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := review.ResolveReview(t.Context(), storeLearnerB, ref); !errors.Is(err, birdie.ErrContextNotFound) {
		t.Fatalf("foreign attempt should be hidden: %v", err)
	}
	wrong := ref
	wrong.ID = "00000000-0000-4000-8000-000000000001"
	if _, err := review.ResolveReview(t.Context(), storeLearnerA, wrong); !errors.Is(err, birdie.ErrContextNotFound) {
		t.Fatalf("question must belong to attempt: %v", err)
	}
	out, err := review.ResolveReview(t.Context(), storeLearnerA, ref)
	if err != nil || out.Selected != "unanswered" || out.Correct != "A. is" || out.Passage == "" {
		t.Fatalf("unexpected stored review: %+v %v", out, err)
	}

	practice := birdie.StoredPracticeReader{Progress: store}
	observed, err := practice.ResolvePractice(t.Context(), storeLearnerA, &out)
	if err != nil || len(observed.Observations) != 1 || observed.DailyStudyMinutes != nil {
		t.Fatalf("stored progress without profile should be usable: %+v %v", observed, err)
	}
	empty, err := practice.ResolvePractice(t.Context(), storeLearnerB, nil)
	if err != nil || len(empty.Observations) != 0 {
		t.Fatalf("practice must not read another learner's progress: %+v %v", empty, err)
	}
}
