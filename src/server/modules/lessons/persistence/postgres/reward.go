package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"littlebird/server/modules/lessons/attempts"
)

func (s *Store) LessonReward(ctx context.Context, ownerID, attemptID string) (int, error) {
	var id pgtype.UUID
	if err := id.Scan(attemptID); err != nil {
		return 0, attempts.ErrNotFound
	}
	var status attempts.AttemptStatus
	var committed bool
	var amount int
	err := s.pool.QueryRow(ctx, `SELECT a.status, r.attempt_id IS NOT NULL, COALESCE(w.amount, 0)
		FROM lesson_attempts a
		LEFT JOIN attempt_results r ON r.attempt_id=a.id
		LEFT JOIN lesson_exp_awards w ON w.attempt_id=r.attempt_id AND w.owner_id=a.owner_id
		WHERE a.id=$1 AND a.owner_id=$2 AND a.kind='lesson'`, id, ownerID).
		Scan(&status, &committed, &amount)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, attempts.ErrNotFound
	}
	if err != nil {
		return 0, err
	}
	if status != attempts.StatusSubmitted {
		return 0, attempts.ErrConflict
	}
	if !committed {
		return 0, attempts.ErrUnavailable
	}
	return amount, nil
}
