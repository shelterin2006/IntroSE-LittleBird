package questdev

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/shared/auth"
	"littlebird/server/shared/httpx"
)

func (s *Service) abandonHTTP(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.FromContext(r.Context())
	attemptID := chi.URLParam(r, "attemptID")
	if !uuidPattern.MatchString(attemptID) {
		return mapError(attempts.ErrNotFound)
	}
	err := pgx.BeginFunc(r.Context(), s.pool, func(tx pgx.Tx) error {
		return abandonAttempt(r.Context(), tx, principal.UserID, attemptID)
	})
	if err != nil {
		return mapError(err)
	}
	httpx.WriteData(w, http.StatusOK, struct{}{})
	return nil
}

func abandonAttempt(ctx context.Context, tx stateWriter, ownerID, attemptID string) error {
	// Match submission's lock order. Once an intent exists, grading owns the
	// attempt and an abandon request cannot discard it.
	if err := lockOwner(ctx, tx, ownerID); err != nil {
		return err
	}
	var abandoned, canAbandon bool
	err := tx.QueryRow(ctx, `SELECT b.abandoned_at IS NOT NULL,
		b.active AND a.status = 'in_progress' AND NOT EXISTS (
			SELECT 1 FROM fg07_dev.intents i WHERE i.attempt_id = b.attempt_id
		)
		FROM fg07_dev.bindings b JOIN public.lesson_attempts a ON a.id = b.attempt_id
		WHERE b.attempt_id = $1 AND b.owner_id = $2 AND a.owner_id = $2
			AND a.kind = 'lesson' AND a.target_id = b.lesson_id FOR UPDATE OF a`, attemptID, ownerID).
		Scan(&abandoned, &canAbandon)
	if err != nil {
		return dbNotFound(err)
	}
	if abandoned {
		return nil
	}
	if !canAbandon {
		return attempts.ErrConflict
	}
	if _, err := tx.Exec(ctx, `UPDATE fg07_dev.bindings SET abandoned_at = now(), active = false
		WHERE attempt_id = $1`, attemptID); err != nil {
		return err
	}
	return bumpRevision(ctx, tx, ownerID)
}
