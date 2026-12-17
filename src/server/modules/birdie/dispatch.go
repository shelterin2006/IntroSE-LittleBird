package birdie

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresFallback rechecks stored review access before sending.
func PostgresFallback(pool *pgxpool.Pool, review SubmittedReviewReader) FallbackSend {
	return func(ctx context.Context, actor string, request ChatRequest, learning LearningContext,
		send func(context.Context, func(error)) (ModelResult, error),
	) (ModelResult, error) {
		if request.Context.Type != QuestionReview && request.Context.Type != mockQuestionReview {
			return send(ctx, nil)
		}
		tx, err := pool.Begin(ctx)
		if err != nil {
			return ModelResult{}, ErrPolicyUnavailable
		}
		defer tx.Rollback(context.WithoutCancel(ctx))
		// Supplemental teaching is available to Lesson reviews only. Recheck
		// that scope before writing any previously retrieved teaching.
		lessonOnly := slices.ContainsFunc(learning.Knowledge, func(p knowledgePassage) bool {
			return strings.HasPrefix(p.ID, "teaching:")
		})
		if err := review.recheck(ctx, tx, actor, request.Context, true, lessonOnly); err != nil {
			return ModelResult{}, err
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
