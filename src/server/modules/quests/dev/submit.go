package questdev

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"

	"littlebird/server/modules/lessons/attempts"
)

type SubmitResult struct {
	Binding
	Status string           `json:"status"`
	Result *attempts.Result `json:"result,omitempty"`
}

func (s *Service) submit(ctx context.Context, ownerID, attemptID string) (SubmitResult, error) {
	var response SubmitResult
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var recordErr error
		response, recordErr = recordSubmitIntent(ctx, tx, ownerID, attemptID)
		return recordErr
	})
	if err != nil {
		return response, err
	}
	result, err := s.attempts.Submit(ctx, ownerID, attemptID)
	return resolveSubmitResult(ctx, response, result, err), nil
}

func recordSubmitIntent(ctx context.Context, tx stateWriter, ownerID, attemptID string) (SubmitResult, error) {
	var response SubmitResult
	binding, err := findBinding(ctx, tx, ownerID, attemptID)
	if err != nil {
		return response, err
	}
	if binding == nil {
		return response, attempts.ErrNotFound
	}
	response = SubmitResult{Binding: *binding, Status: "pending"}
	if err := lockOwner(ctx, tx, ownerID); err != nil {
		return response, err
	}
	// Answer saves use this same lock before consulting the intent, so accepted
	// submissions refer to a stable answer set even if grading is delayed.
	var status string
	err = tx.QueryRow(ctx, `SELECT status FROM public.lesson_attempts
		WHERE id = $1 AND owner_id = $2 FOR UPDATE`, attemptID, ownerID).Scan(&status)
	if err != nil {
		return response, dbNotFound(err)
	}
	if status != string(attempts.StatusInProgress) && status != string(attempts.StatusSubmitted) {
		return response, attempts.ErrConflict
	}
	recorded, err := tx.Exec(ctx, `INSERT INTO fg07_dev.intents (attempt_id) VALUES ($1) ON CONFLICT DO NOTHING`, attemptID)
	if err != nil {
		return response, err
	}
	if recorded.RowsAffected() == 1 {
		return response, bumpRevision(ctx, tx, ownerID)
	}
	return response, nil
}

func resolveSubmitResult(ctx context.Context, response SubmitResult, result attempts.Result, err error) SubmitResult {
	if err != nil {
		if ctx.Err() == nil {
			slog.Warn("FG07 development intent accepted; FG04 grading result unavailable", "error", err)
		}
		return response
	}
	if result.AttemptID != response.AttemptID {
		return response
	}
	response.Status = "submitted"
	response.Result = &result
	return response
}
