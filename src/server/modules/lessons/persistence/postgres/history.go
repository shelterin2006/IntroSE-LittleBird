package postgres

import (
	"context"

	"littlebird/server/modules/lessons/progress"
)

func (s *Store) LessonHistory(ctx context.Context, ownerID string, cursor *progress.HistoryCursor, limit int) ([]progress.HistoryEntry, error) {
	query := `
		SELECT a.id::text, a.target_id::text, a.content_version, a.submitted_at,
			r.correct_count, r.total_count, coalesce(w.amount, 0)
		FROM lesson_attempts a
		JOIN attempt_results r ON r.attempt_id = a.id
		LEFT JOIN lesson_exp_awards w ON w.attempt_id = a.id
		WHERE a.owner_id = $1 AND a.kind = 'lesson' AND a.status = 'submitted'`
	args := []any{ownerID, limit}
	if cursor != nil {
		query += ` AND (a.submitted_at, a.id) < ($3, $4)`
		args = append(args, cursor.SubmittedAt, cursor.AttemptID)
	}
	query += ` ORDER BY a.submitted_at DESC, a.id DESC LIMIT $2`
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []progress.HistoryEntry
	for rows.Next() {
		var entry progress.HistoryEntry
		if err := rows.Scan(&entry.AttemptID, &entry.LessonID, &entry.ContentVersion, &entry.SubmittedAt,
			&entry.CorrectCount, &entry.TotalCount, &entry.ExpAwarded); err != nil {
			return nil, err
		}
		entry.SubmittedAt = entry.SubmittedAt.UTC()
		out = append(out, entry)
	}
	return out, rows.Err()
}
