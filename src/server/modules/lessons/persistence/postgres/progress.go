package postgres

import (
	"context"

	"littlebird/server/modules/lessons/progress"
)

// LessonProgress reads the caller's lesson attempts only. Best results are ordered by accuracy, then
// by the earliest submission so a later equal score does not replace the first one.
func (s *Store) LessonProgress(ctx context.Context, ownerID string) ([]progress.LessonProgress, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT a.target_id::text,
			count(*) FILTER (WHERE a.status = 'submitted'),
			(array_agg(r.correct_count ORDER BY r.correct_count::numeric / r.total_count DESC, a.submitted_at)
				FILTER (WHERE r.attempt_id IS NOT NULL))[1],
			(array_agg(r.total_count ORDER BY r.correct_count::numeric / r.total_count DESC, a.submitted_at)
				FILTER (WHERE r.attempt_id IS NOT NULL))[1],
			(array_agg(a.id::text ORDER BY a.submitted_at DESC) FILTER (WHERE a.status = 'submitted'))[1],
			(array_agg(a.id::text ORDER BY a.started_at DESC) FILTER (WHERE a.status = 'in_progress'))[1]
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

// PartTotals sums the stored per-part results of every submitted attempt the caller owns.
func (s *Store) PartTotals(ctx context.Context, ownerID string) ([]progress.PartTotals, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT (part->>'toeicPart')::int,
			count(DISTINCT a.id),
			sum((part->>'totalCount')::int),
			sum((part->>'correctCount')::int)
		FROM lesson_attempts a
		JOIN attempt_results r ON r.attempt_id = a.id
		CROSS JOIN LATERAL jsonb_array_elements(r.payload->'partResults') AS part
		WHERE a.owner_id = $1 AND part->>'assessmentStatus' = 'assessed'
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
