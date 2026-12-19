package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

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
	dispatch := birdie.PostgresFallback(pool, review)
	checkFallback := func(actor string, want error) {
		t.Helper()
		sent := false
		_, err := dispatch(t.Context(), actor, birdie.ChatRequest{Context: ref}, birdie.LearningContext{Review: &birdie.ReviewEvidence{}},
			func(context.Context, func(error)) (birdie.ModelResult, error) {
				sent = true
				return birdie.ModelResult{}, nil
			})
		if !errors.Is(err, want) || sent != (want == nil) {
			t.Fatalf("fallback transport sent=%v, err=%v, want err=%v", sent, err, want)
		}
	}
	if _, err := review.ResolveReview(t.Context(), storeLearnerA, ref); !errors.Is(err, birdie.ErrContextNotFound) {
		t.Fatalf("unsubmitted attempt should be hidden: %v", err)
	}
	checkFallback(storeLearnerA, birdie.ErrContextNotFound)
	if _, err := tutor.Submit(t.Context(), storeLearnerA, active.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := review.ResolveReview(t.Context(), storeLearnerB, ref); !errors.Is(err, birdie.ErrContextNotFound) {
		t.Fatalf("foreign attempt should be hidden: %v", err)
	}
	checkFallback(storeLearnerB, birdie.ErrContextNotFound)
	checkFallback(storeLearnerA, nil)
	wrong := ref
	wrong.ID = "00000000-0000-4000-8000-000000000001"
	if _, err := review.ResolveReview(t.Context(), storeLearnerA, wrong); !errors.Is(err, birdie.ErrContextNotFound) {
		t.Fatalf("question must belong to attempt: %v", err)
	}
	out, err := review.ResolveReview(t.Context(), storeLearnerA, ref)
	if err != nil || out.Selected != "unanswered" || out.Correct != "A. is" || out.Passage == "" {
		t.Fatalf("unexpected stored review: %+v %v", out, err)
	}
}

func TestBirdieFallbackOrdersReviewRevocationWithTransportWrite(t *testing.T) {
	for _, action := range []birdie.Action{birdie.ExplainMistake, birdie.ExplainWithSources} {
		t.Run(string(action), func(t *testing.T) {
			testBirdieFallbackOrdersReviewRevocationWithTransportWrite(t, action)
		})
	}
}

func testBirdieFallbackOrdersReviewRevocationWithTransportWrite(t *testing.T, action birdie.Action) {
	t.Helper()
	pool := newSchema(t)
	storeLessonFixture(t, pool)
	store := lessonpostgres.NewStore(pool)
	review := birdie.SubmittedReviewReader{Pool: pool, Approval: birdieFixtureApproval{}}
	dispatch := birdie.PostgresFallback(pool, review)
	prepare := func(t *testing.T, id string) (birdie.ChatRequest, birdie.LearningContext) {
		t.Helper()
		service := attempts.NewService(store, fixedIDs{id: id}, fixedClock{value: time.Now()}, attempts.WithGrader(grading.Grade))
		attempt, err := service.StartLesson(t.Context(), storeLearnerA, storeLesson)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := service.Submit(t.Context(), storeLearnerA, attempt.ID); err != nil {
			t.Fatal(err)
		}
		ref := birdie.Context{Type: birdie.QuestionReview, ID: storeQ1, AttemptID: attempt.ID}
		request := birdie.ChatRequest{Action: action, Context: ref}
		if action == birdie.ExplainWithSources {
			// Grounded review carries Knowledge and leaves Review unset.
			return request, birdie.LearningContext{}
		}
		evidence, err := review.ResolveReview(t.Context(), storeLearnerA, ref)
		if err != nil {
			t.Fatal(err)
		}
		return request, birdie.LearningContext{Review: &evidence}
	}

	if action == birdie.ExplainWithSources {
		t.Run("Placement at write time", func(t *testing.T) {
			request, learning := prepare(t, "66000000-0000-4000-8000-000000000003")
			if _, err := pool.Exec(t.Context(), "UPDATE lesson_attempts SET kind='diagnostic' WHERE id=$1", request.Context.AttemptID); err != nil {
				t.Fatal(err)
			}
			// Submitted Placement review is allowed under FG08-BUG-09 (FG08-19).
			sent := false
			_, err := dispatch(t.Context(), storeLearnerA, request, learning, func(context.Context, func(error)) (birdie.ModelResult, error) {
				sent = true
				return birdie.ModelResult{}, nil
			})
			if err != nil || !sent {
				t.Fatalf("submitted Placement failed grounded fallback: sent=%v, err=%v", sent, err)
			}
			// In-progress Placement attempts must still be blocked at write time.
			if _, err := pool.Exec(t.Context(), "UPDATE lesson_attempts SET status='in_progress', submitted_at=NULL WHERE id=$1", request.Context.AttemptID); err != nil {
				t.Fatal(err)
			}
			sent = false
			_, err = dispatch(t.Context(), storeLearnerA, request, learning, func(context.Context, func(error)) (birdie.ModelResult, error) {
				sent = true
				return birdie.ModelResult{}, nil
			})
			if !errors.Is(err, birdie.ErrContextNotFound) || sent {
				t.Fatalf("in-progress Placement reached grounded fallback: sent=%v, err=%v", sent, err)
			}
		})
	}

	t.Run("revocation before the write", func(t *testing.T) {
		request, learning := prepare(t, storeAttempt)
		ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
		defer cancel()
		revoke, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer revoke.Rollback(context.WithoutCancel(ctx))
		if _, err := revoke.Exec(ctx, "DELETE FROM attempt_items WHERE attempt_id=$1 AND question_id=$2",
			request.Context.AttemptID, request.Context.ID); err != nil {
			t.Fatal(err)
		}
		sent := make(chan struct{}, 1)
		done := make(chan error, 1)
		go func() {
			_, err := dispatch(ctx, storeLearnerA, request, learning, func(context.Context, func(error)) (birdie.ModelResult, error) {
				sent <- struct{}{}
				return birdie.ModelResult{}, nil
			})
			done <- err
		}()
		pid := int32(revoke.Conn().PgConn().PID())
		ticker := time.NewTicker(10 * time.Millisecond)
		defer ticker.Stop()
		for {
			var waiting bool
			if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_stat_activity
				WHERE state='active' AND $1::integer = ANY(pg_blocking_pids(pid)))`, pid).Scan(&waiting); err != nil {
				t.Fatal(err)
			}
			if waiting {
				break
			}
			select {
			case <-ticker.C:
			case err := <-done:
				t.Fatalf("dispatch returned before the pending revocation committed: %v", err)
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
		}
		if err := revoke.Commit(ctx); err != nil {
			t.Fatal(err)
		}
		if err := <-done; !errors.Is(err, birdie.ErrContextNotFound) || len(sent) != 0 {
			t.Fatalf("revoked review reached transport: sent=%v, err=%v", len(sent) != 0, err)
		}
	})

	t.Run("bounded write before revocation", func(t *testing.T) {
		request, learning := prepare(t, "66000000-0000-4000-8000-000000000002")
		ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
		defer cancel()
		started := make(chan struct{})
		allowWrite := make(chan struct{})
		finishResponse := make(chan struct{})
		done := make(chan error, 1)
		go func() {
			_, err := dispatch(ctx, storeLearnerA, request, learning,
				func(sendCtx context.Context, wrote func(error)) (birdie.ModelResult, error) {
					close(started)
					select {
					case <-allowWrite:
						wrote(nil)
					case <-sendCtx.Done():
						return birdie.ModelResult{}, sendCtx.Err()
					}
					select {
					case <-finishResponse:
						return birdie.ModelResult{}, nil
					case <-sendCtx.Done():
						return birdie.ModelResult{}, sendCtx.Err()
					}
				})
			done <- err
		}()
		select {
		case <-started:
		case err := <-done:
			t.Fatalf("fallback did not reach transport: %v", err)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
		var row int
		err := pool.QueryRow(ctx, "SELECT 1 FROM attempt_results WHERE attempt_id=$1 FOR UPDATE NOWAIT", request.Context.AttemptID).Scan(&row)
		var lockErr *pgconn.PgError
		if !errors.As(err, &lockErr) || lockErr.Code != "55P03" {
			t.Fatalf("revocation can lock the result during the paused transport write: %v", err)
		}
		close(allowWrite)
		// The withdrawal can commit while the provider response is still pending.
		if _, err := pool.Exec(ctx, "DELETE FROM attempt_results WHERE attempt_id=$1", request.Context.AttemptID); err != nil {
			t.Fatal(err)
		}
		if err := review.RecheckReview(ctx, storeLearnerA, request.Context); !errors.Is(err, birdie.ErrContextNotFound) {
			t.Fatalf("delivery recheck accepted the revoked result: %v", err)
		}
		close(finishResponse)
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	})
}
