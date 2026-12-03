package persistence

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/world"
)

// ReadAuthorizedLesson binds the manifest and every placement to a single
// PostgreSQL statement snapshot. Callers reconcile legacy unlocks first.
func ReadAuthorizedLesson(ctx context.Context, q interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, ownerID, lessonID string, lockLesson bool) (attempts.Lesson, error) {
	query := `SELECT manifest.payload,l.completion_exp,
		(p.id IS NOT NULL),coalesce(p.status,''),coalesce(loc.status,''),coalesce(map.status,''),
		coalesce(map.required_level,0),
		coalesce((SELECT EXISTS(SELECT 1 FROM learner_map_unlocks u
			WHERE u.owner_id=$2 AND u.map_id=map.id)),false),
		coalesce((SELECT sum(amount) FROM lesson_exp_awards WHERE owner_id=$2),0)
		FROM lessons l JOIN fg04_lesson_manifests manifest ON manifest.lesson_id=l.id
		LEFT JOIN lesson_placements p ON p.lesson_id=l.id
		LEFT JOIN map_locations loc ON loc.id=p.location_id
		LEFT JOIN game_maps map ON map.id=loc.map_id
		WHERE l.id=$1 AND l.status='published'
			AND NOT EXISTS(SELECT 1 FROM practice_set_series s WHERE s.lesson_id=l.id)`
	if lockLesson {
		query += " FOR KEY SHARE OF l"
	}
	rows, err := q.Query(ctx, query, lessonID, ownerID)
	if err != nil {
		return attempts.Lesson{}, err
	}
	defer rows.Close()
	var raw []byte
	var completionEXP int
	found := false
	for rows.Next() {
		var payload []byte
		var reward, level, exp int
		var placed, unlocked bool
		var placementStatus, zoneStatus, mapStatus string
		if err := rows.Scan(&payload, &reward, &placed, &placementStatus, &zoneStatus, &mapStatus,
			&level, &unlocked, &exp); err != nil {
			return attempts.Lesson{}, err
		}
		found = true
		if placed && (placementStatus != "published" || zoneStatus != "published" || mapStatus != "published") {
			return attempts.Lesson{}, attempts.ErrNotFound
		}
		if placed && !unlocked && !world.Eligible(exp, level) {
			return attempts.Lesson{}, attempts.ErrMapLocked
		}
		raw, completionEXP = payload, reward
	}
	if err := rows.Err(); err != nil {
		return attempts.Lesson{}, err
	}
	if !found {
		return attempts.Lesson{}, attempts.ErrNotFound
	}
	lesson, err := DecodeLesson(raw)
	if err != nil {
		return attempts.Lesson{}, err
	}
	if lesson.ID != lessonID {
		return attempts.Lesson{}, errors.New("lesson manifest does not match requested lesson")
	}
	lesson.CompletionEXP = completionEXP
	return lesson, nil
}
