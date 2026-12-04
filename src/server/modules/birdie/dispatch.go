package birdie

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/persistence"
)

// PostgresFallback rechecks stored review and practice access before sending.
func PostgresFallback(pool *pgxpool.Pool, review SubmittedReviewReader) FallbackSend {
	return func(ctx context.Context, actor string, request ChatRequest, learning LearningContext,
		send func(context.Context, func(error)) (ModelResult, error),
	) (ModelResult, error) {
		tx, err := pool.Begin(ctx)
		if err != nil {
			return ModelResult{}, ErrPolicyUnavailable
		}
		defer tx.Rollback(context.WithoutCancel(ctx))
		if learning.Review != nil {
			if err := review.recheck(ctx, tx, actor, request.Context, true); err != nil {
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
			// Release the access-check transaction before waiting for inference.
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
