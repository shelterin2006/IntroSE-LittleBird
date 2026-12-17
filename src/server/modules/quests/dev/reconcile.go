package questdev

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
)

const reconcileBatchSize = 64

type committedGrade struct {
	ownerID, questID, checkpointID, attemptID string
	ruleVersion, minimumPercent               int
	correct, total                            int
}

// Run recovers accepted submissions and projects committed FG04 results and outcomes.
// It shares the API shutdown context. Quest reads do not participate in reconciliation.
func (s *Service) Run(ctx context.Context) {
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	backgroundTicker := time.NewTicker(2 * time.Second)
	defer backgroundTicker.Stop()
	var recoveryCursor int64
	for {
		select {
		case <-ctx.Done():
			return
		case <-backgroundTicker.C:
			nextCursor, err := s.recoverAcceptedSubmissions(ctx, recoveryCursor)
			recoveryCursor = nextCursor
			if err != nil && ctx.Err() == nil {
				slog.Warn("FG07 submission recovery failed", "error", err)
			}
			if err := s.reconcileActivations(ctx); err != nil && ctx.Err() == nil {
				slog.Warn("FG07 quest activation failed", "error", err)
			}
		case <-ticker.C:
			if err := s.reconcile(ctx); err != nil && ctx.Err() == nil {
				slog.Warn("FG07 development reconciliation failed", "error", err)
			}
		}
	}
}

func (s *Service) reconcile(ctx context.Context) error {
	rows, err := s.pool.Query(ctx, `SELECT b.owner_id::text, b.quest_id, b.checkpoint_id,
			b.attempt_id::text, b.rule_version, b.minimum_correct_percent, r.correct_count, r.total_count
		FROM fg07_dev.intents i
		JOIN fg07_dev.bindings b USING (attempt_id)
		JOIN public.lesson_attempts a ON a.id = b.attempt_id AND a.owner_id = b.owner_id
			AND a.kind = 'lesson' AND a.target_id = b.lesson_id AND a.status = 'submitted'
		JOIN public.attempt_results r USING (attempt_id)
		LEFT JOIN fg07_dev.evaluations e USING (attempt_id)
		WHERE e.attempt_id IS NULL ORDER BY i.recorded_order, b.attempt_id LIMIT $1`, reconcileBatchSize)
	if err != nil {
		return err
	}
	grades, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (committedGrade, error) {
		var grade committedGrade
		err := row.Scan(&grade.ownerID, &grade.questID, &grade.checkpointID, &grade.attemptID,
			&grade.ruleVersion, &grade.minimumPercent, &grade.correct, &grade.total)
		return grade, err
	})
	if err != nil {
		return err
	}
	for _, grade := range grades {
		if err := s.reconcileGrade(ctx, grade); err != nil {
			return err
		}
	}
	if err := s.reconcileOutcomes(ctx); err != nil {
		return err
	}
	return s.reconcileVisibility(ctx)
}

func (s *Service) reconcileGrade(ctx context.Context, grade committedGrade) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		return recordEvaluation(ctx, tx, grade, s.now)
	})
}

func recordEvaluation(ctx context.Context, tx stateWriter, grade committedGrade, now func() time.Time) error {
	var revision int64
	err := tx.QueryRow(ctx, `SELECT revision FROM fg07_dev.learner_revisions
		WHERE owner_id = $1 FOR UPDATE`, grade.ownerID).Scan(&revision)
	if errors.Is(err, pgx.ErrNoRows) {
		// Owner removal between the committed read and projection leaves no work.
		return nil
	}
	if err != nil {
		return err
	}
	qualified := grade.total > 0 && int64(grade.correct)*100 >= int64(grade.total)*int64(grade.minimumPercent)
	recorded, err := tx.Exec(ctx, `INSERT INTO fg07_dev.evaluations (attempt_id, result_id, qualified)
			SELECT b.attempt_id, r.attempt_id, $6
			FROM fg07_dev.bindings b JOIN fg07_dev.intents i USING (attempt_id)
			JOIN public.attempt_results r USING (attempt_id)
			WHERE b.owner_id = $1 AND b.quest_id = $2 AND b.checkpoint_id = $3
				AND b.attempt_id = $4 AND b.rule_version = $5 AND b.minimum_correct_percent = $7
			ON CONFLICT DO NOTHING`, grade.ownerID, grade.questID, grade.checkpointID,
		grade.attemptID, grade.ruleVersion, qualified, grade.minimumPercent)
	if err != nil || recorded.RowsAffected() == 0 {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE fg07_dev.bindings SET active = false WHERE attempt_id = $1`, grade.attemptID); err != nil {
		return err
	}
	if qualified {
		if err := queueOutcomes(ctx, tx, grade, now()); err != nil {
			return err
		}
	}
	return bumpRevision(ctx, tx, grade.ownerID)
}
