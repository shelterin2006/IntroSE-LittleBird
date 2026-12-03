package testsupport

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/delivery"
)

func TestMemoryTransactionRollsBackEveryWrite(t *testing.T) {
	store := newTestMemory()
	rollback := errors.New("injected failure")
	err := store.WithinTransaction(context.Background(), func(tx attempts.Transaction) error {
		if err := tx.PutAttempt(context.Background(), fixtureAttempt("attempt-rollback")); err != nil {
			return err
		}
		if err := tx.PutResult(context.Background(), attempts.Result{AttemptID: "attempt-rollback"}); err != nil {
			return err
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatalf("transaction error = %v", err)
	}
	assertAttemptMissing(t, store, "attempt-rollback")
}

func TestMemoryUsesDefensiveImmutableSnapshots(t *testing.T) {
	store := newTestMemory()
	original := fixtureAttempt("attempt-1")
	if err := store.WithinTransaction(context.Background(), func(tx attempts.Transaction) error { return tx.PutAttempt(context.Background(), original) }); err != nil {
		t.Fatal(err)
	}

	var read attempts.Attempt
	if err := store.WithinTransaction(context.Background(), func(tx attempts.Transaction) error {
		var err error
		read, err = tx.Attempt(context.Background(), original.ID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	read.Manifest.Groups[0].Questions[0].Options[0].Text = "mutated outside store"

	if err := store.WithinTransaction(context.Background(), func(tx attempts.Transaction) error {
		stored, err := tx.Attempt(context.Background(), original.ID)
		if err != nil {
			return err
		}
		if stored.Manifest.Groups[0].Questions[0].Options[0].Text == "mutated outside store" {
			return errors.New("snapshot alias leaked")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestMemorySerializesConcurrentMutations(t *testing.T) {
	store := newTestMemory()
	const count = 20
	start := make(chan struct{})
	var wg sync.WaitGroup
	errs := make(chan error, count)
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			errs <- store.WithinTransaction(context.Background(), func(tx attempts.Transaction) error {
				return tx.PutAttempt(context.Background(), fixtureAttempt(fmt.Sprintf("attempt-%d", i)))
			})
		}(i)
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < count; i++ {
		id := fmt.Sprintf("attempt-%d", i)
		if err := store.WithinTransaction(context.Background(), func(tx attempts.Transaction) error { _, err := tx.Attempt(context.Background(), id); return err }); err != nil {
			t.Fatalf("%s: %v", id, err)
		}
	}
}

func TestMemoryPublishedListingIsStableAndPaged(t *testing.T) {
	first := ExpandedLesson()
	first.ID = "b"
	first.CreatedAt = fixtureTime
	second := ExpandedLesson()
	second.ID = "a"
	second.CreatedAt = fixtureTime
	archived := ExpandedLesson()
	archived.ID = "hidden"
	archived.Published = false
	store := NewMemory([]attempts.Lesson{first, second, archived}, &SequenceIDs{Prefix: "id"}, FixedClock{Value: fixtureTime})
	page, err := store.ListPublished(context.Background(), "learner", delivery.ListFilter{Page: 1, PageSize: 1, ToeicPart: 1})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 2 || len(page.Lessons) != 1 || page.Lessons[0].ID != "a" {
		t.Fatalf("page = %#v", page)
	}
}

func newTestMemory() *Memory {
	return NewMemory([]attempts.Lesson{ExpandedLesson()}, &SequenceIDs{Prefix: "id"}, FixedClock{Value: fixtureTime})
}

func fixtureAttempt(id string) attempts.Attempt {
	lesson := ExpandedLesson()
	return attempts.Attempt{
		ID: id, OwnerID: "learner-a", Status: attempts.StatusInProgress, StartedAt: time.Now().UTC(),
		Manifest: attempts.Manifest{Kind: attempts.AttemptLesson, Target: lesson.VersionRef, PlaybackPolicy: attempts.PlaybackUnlimited, Groups: lesson.Groups},
	}
}

func assertAttemptMissing(t *testing.T, store *Memory, id string) {
	t.Helper()
	err := store.WithinTransaction(context.Background(), func(tx attempts.Transaction) error { _, err := tx.Attempt(context.Background(), id); return err })
	if !errors.Is(err, attempts.ErrNotFound) {
		t.Fatalf("attempt error = %v, want ErrNotFound", err)
	}
}
