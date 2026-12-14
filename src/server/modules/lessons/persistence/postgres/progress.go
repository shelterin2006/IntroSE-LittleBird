package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"littlebird/server/modules/lessons/progress"
)

// ProgressTotals reads all summary inputs from a single committed database snapshot.
func (s *Store) ProgressTotals(ctx context.Context, ownerID string) ([]progress.LessonProgress, []progress.PartTotals, int, bool, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, nil, 0, false, err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	lessons, err := lessonProgress(ctx, tx, ownerID)
	if err != nil {
		return nil, nil, 0, false, err
	}
	parts, err := partTotals(ctx, tx, ownerID)
	if err != nil {
		return nil, nil, 0, false, err
	}
	var exp int
	if err := tx.QueryRow(ctx, `SELECT coalesce(sum(amount), 0) FROM lesson_exp_awards WHERE owner_id=$1`, ownerID).Scan(&exp); err != nil {
		return nil, nil, 0, false, err
	}
	var nexusCompleted bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (
  SELECT 1 FROM lesson_attempts a
  JOIN attempt_results r ON r.attempt_id=a.id
  JOIN diagnostic_results d ON d.attempt_id=a.id
  JOIN assessment_forms f ON f.id=a.target_id AND f.version=a.content_version
  JOIN assessment_manifests m ON m.form_id=f.id
  WHERE a.owner_id=$1 AND a.kind='diagnostic' AND a.status='submitted'
   AND f.slug='nexus-checkpoint' AND f.kind='nexus_checkpoint' AND f.status IN ('published','archived')
 )`, ownerID).Scan(&nexusCompleted); err != nil {
		return nil, nil, 0, false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, nil, 0, false, err
	}
	return lessons, parts, exp, nexusCompleted, nil
}

// lessonProgress reads the caller's lesson attempts only. Best results are ordered by accuracy, then
// by the earliest submission so a later equal score does not replace the first one.
func lessonProgress(ctx context.Context, tx pgx.Tx, ownerID string) ([]progress.LessonProgress, error) {
	rows, err := tx.Query(ctx, `
		SELECT a.target_id::text,
			count(*) FILTER (WHERE a.status = 'submitted' AND r.attempt_id IS NOT NULL),
			(array_agg(r.correct_count ORDER BY r.correct_count::numeric / r.total_count DESC, a.submitted_at)
				FILTER (WHERE r.attempt_id IS NOT NULL))[1],
			(array_agg(r.total_count ORDER BY r.correct_count::numeric / r.total_count DESC, a.submitted_at)
				FILTER (WHERE r.attempt_id IS NOT NULL))[1],
			(array_agg(a.id::text ORDER BY a.submitted_at DESC, a.id DESC)
				FILTER (WHERE a.status = 'submitted' AND r.attempt_id IS NOT NULL))[1],
			(array_agg(a.id::text ORDER BY a.started_at DESC, a.id DESC) FILTER (WHERE a.status = 'in_progress'))[1]
		FROM lesson_attempts a
		LEFT JOIN attempt_results r ON r.attempt_id = a.id
		WHERE a.owner_id = $1 AND a.kind = 'lesson'
		GROUP BY a.target_id
		ORDER BY a.target_id`, ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []progress.LessonProgress
	for rows.Next() {
		var item progress.LessonProgress
		if err := rows.Scan(&item.LessonID, &item.SubmittedCount, &item.BestCorrectCount, &item.BestTotalCount,
			&item.LastSubmittedAttemptID, &item.ActiveAttemptID); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

// PartTotals reads only the caller's graded part aggregates.
func (s *Store) PartTotals(ctx context.Context, ownerID string) ([]progress.PartTotals, error) {
	return partTotals(ctx, s.pool, ownerID)
}

// partTotals sums the stored per-part results of every submitted attempt the caller owns.
func partTotals(ctx context.Context, db interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, ownerID string) ([]progress.PartTotals, error) {
	rows, err := db.Query(ctx, `
		SELECT (part->>'toeicPart')::int,
			count(DISTINCT a.id),
			sum((part->>'totalCount')::int),
			sum((part->>'correctCount')::int)
		FROM lesson_attempts a
		JOIN attempt_results r ON r.attempt_id = a.id
		CROSS JOIN LATERAL jsonb_array_elements(r.payload->'partResults') AS part
		WHERE a.owner_id = $1 AND a.status = 'submitted' AND part->>'assessmentStatus' = 'assessed'
		GROUP BY 1
		ORDER BY 1`, ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []progress.PartTotals
	for rows.Next() {
		var item progress.PartTotals
		if err := rows.Scan(&item.ToeicPart, &item.AttemptCount, &item.TotalCount, &item.CorrectCount); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}
