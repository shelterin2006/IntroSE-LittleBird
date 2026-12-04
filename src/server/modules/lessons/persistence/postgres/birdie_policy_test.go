package postgres_test

import (
	"errors"
	"testing"
	"time"

	"littlebird/server/modules/birdie"
	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/grading"
	lessonpostgres "littlebird/server/modules/lessons/persistence/postgres"
)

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
