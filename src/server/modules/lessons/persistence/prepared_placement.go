package persistence

import (
	"context"

	"github.com/jackc/pgx/v5"
	"littlebird/server/modules/lessons/attempts"
)

// CheckLessonPlacement ensures a requested preparation belongs to this lesson.
// Map access is checked separately through ReadAuthorizedLesson.
func CheckLessonPlacement(ctx context.Context, db interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, lessonID, placementID string) error {
	if placementID == "" {
		return nil
	}
	var exists bool
	err := db.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM lesson_placements p
		JOIN map_locations loc ON loc.id=p.location_id
		JOIN game_maps m ON m.id=loc.map_id
		WHERE p.id=$1 AND p.lesson_id=$2 AND p.status='published'
			AND loc.status='published' AND m.status='published'
	)`, placementID, lessonID).Scan(&exists)
	if err != nil {
		return err
	}
	if !exists {
		return attempts.ErrNotFound
	}
	return nil
}
