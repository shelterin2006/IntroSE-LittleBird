package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	lessoncontent "littlebird/server/modules/lessons/content"
	"littlebird/server/modules/lessons/persistence"
	"littlebird/server/modules/lessons/progress"
)

func (s *Store) RecommendationInputs(ctx context.Context, ownerID string) (progress.StudyInputs, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return progress.StudyInputs{}, err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()

	var input progress.StudyInputs
	err = tx.QueryRow(ctx, `SELECT
		COALESCE((SELECT daily_minutes FROM onboarding WHERE user_id=$1), 0),
		COALESCE((SELECT d.weak_skills FROM lesson_attempts a
			JOIN diagnostic_results d ON d.attempt_id=a.id
			WHERE a.owner_id=$1 AND a.kind='diagnostic' AND a.status='submitted'
			ORDER BY a.submitted_at DESC,a.id DESC LIMIT 1), '[]'::jsonb)`, ownerID).
		Scan(&input.DailyMinutes, &input.WeakSkills)
	if err != nil {
		return progress.StudyInputs{}, err
	}
	input.Lessons, err = lessonProgress(ctx, tx, ownerID)
	if err != nil {
		return progress.StudyInputs{}, err
	}
	input.Practice, err = recentPractice(ctx, tx, ownerID)
	if err != nil {
		return progress.StudyInputs{}, err
	}
	input.Candidates, err = studyCandidates(ctx, tx)
	if err != nil {
		return progress.StudyInputs{}, err
	}
	return input, tx.Commit(ctx)
}

func recentPractice(ctx context.Context, tx pgx.Tx, ownerID string) ([]progress.PartTotals, error) {
	rows, err := tx.Query(ctx, `WITH latest AS (
		SELECT r.payload FROM lesson_attempts a
		JOIN attempt_results r ON r.attempt_id=a.id
		WHERE a.owner_id=$1 AND a.kind='lesson' AND a.status='submitted'
		ORDER BY a.submitted_at DESC,a.id DESC LIMIT 10
	)
	SELECT (p->>'toeicPart')::int, sum((p->>'correctCount')::int), sum((p->>'totalCount')::int)
	FROM latest CROSS JOIN LATERAL jsonb_array_elements(payload->'partResults') p
	WHERE p->>'assessmentStatus'='assessed' GROUP BY 1 ORDER BY 1`, ownerID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (progress.PartTotals, error) {
		var part progress.PartTotals
		err := row.Scan(&part.ToeicPart, &part.CorrectCount, &part.TotalCount)
		return part, err
	})
}

func studyCandidates(ctx context.Context, tx pgx.Tx) ([]progress.StudyLesson, error) {
	rows, err := tx.Query(ctx, `SELECT l.id::text, m.payload FROM lessons l
		JOIN fg04_lesson_manifests m ON m.lesson_id=l.id
		WHERE l.status='published' AND NOT EXISTS (SELECT 1 FROM practice_set_series s WHERE s.lesson_id=l.id)`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var candidates []progress.StudyLesson
	for rows.Next() {
		var id string
		var payload []byte
		if err := rows.Scan(&id, &payload); err != nil {
			return nil, err
		}
		lesson, err := persistence.DecodeLesson(payload)
		if err != nil || lesson.ID != id || lessoncontent.ValidateLesson(lesson) != nil {
			continue
		}
		candidates = append(candidates, progress.StudyLesson{ID: id, Title: lesson.Title, Part: lesson.Groups[0].ToeicPart})
	}
	return candidates, rows.Err()
}
