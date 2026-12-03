package birdie

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/persistence"
	"littlebird/server/shared/assessment"
)

// PostgresFallback acquires the same learner lock used by attempt persistence.
// It is suitable only when all enabled assessment start paths use that lock.
func PostgresFallback(pool *pgxpool.Pool, review SubmittedReviewReader) FallbackSend {
	return func(ctx context.Context, actor string, request ChatRequest, learning LearningContext,
		send func(context.Context, func(error)) (ModelResult, error),
	) (ModelResult, error) {
		tx, err := pool.Begin(ctx)
		if err != nil {
			return ModelResult{}, ErrPolicyUnavailable
		}
		defer tx.Rollback(context.WithoutCancel(ctx))
		if err := assessment.LockDispatch(ctx, tx, actor); err != nil {
			return ModelResult{}, ErrPolicyUnavailable
		}
		var active bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM lesson_attempts WHERE owner_id=$1 AND status='in_progress')`, actor).Scan(&active); err != nil {
			return ModelResult{}, ErrPolicyUnavailable
		}
		if active {
			return ModelResult{}, ErrAssessmentActive
		}
		if learning.Review != nil {
			if err := review.recheck(ctx, tx, actor, request.Context); err != nil {
				return ModelResult{}, err
			}
		}
		if learning.Practice != nil {
			readLesson := func(ctx context.Context, owner, lessonID string) (attempts.Lesson, error) {
				return persistence.ReadAuthorizedLesson(ctx, tx, owner, lessonID, false)
			}
			if err := recheckCandidates(ctx, actor, learning.Practice.Candidates, readLesson); err != nil {
				return ModelResult{}, err
			}
		}
		type outcome struct {
			result ModelResult
			err    error
		}
		done := make(chan outcome, 1)
		written := make(chan error, 1)
		sendCtx, cancel := context.WithCancel(ctx)
		defer cancel()
		go func() {
			result, err := send(sendCtx, func(err error) {
				select {
				case written <- err:
				default:
				}
			})
			done <- outcome{result, err}
		}()
		timer := time.NewTimer(time.Second)
		defer timer.Stop()
		select {
		case result := <-done:
			return result.result, result.err
		case err := <-written:
			if err != nil {
				cancel()
				<-done
				return ModelResult{}, ProviderUnknownFailure
			}
			if err := tx.Rollback(context.WithoutCancel(ctx)); err != nil {
				cancel()
				<-done
				return ModelResult{}, ErrPolicyUnavailable
			}
			// Waiting for inference does not hold the transaction lock.
			result := <-done
			return result.result, result.err
		case <-timer.C:
			cancel()
			<-done
			return ModelResult{}, ProviderDeadline
		case <-ctx.Done():
			cancel()
			<-done
			return ModelResult{}, ProviderDeadline
		}
	}
}
