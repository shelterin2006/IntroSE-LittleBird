package persistence

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/world"
)

type PracticePlacement struct {
	ID     string
	Lesson attempts.Lesson
}

// ReadPracticePlacements authorizes and reads the content at one database snapshot.
// An empty placement ID requests the zone list; a nonempty ID requests one placement.
func ReadPracticePlacements(ctx context.Context, db interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, ownerID, locationID, placementID string) ([]PracticePlacement, error) {
	var location, placement pgtype.UUID
	if location.Scan(locationID) != nil || (placementID != "" && placement.Scan(placementID) != nil) {
		return nil, attempts.ErrNotFound
	}
	catalog := attempts.QuestionLevelCatalog()
	thresholds := make([]int32, len(catalog))
	for i, level := range catalog {
		thresholds[i] = int32(level.MinExperience)
	}
	rows, err := db.Query(ctx, `WITH learner AS (
			SELECT coalesce(sum(amount),0)::integer AS experience FROM lesson_exp_awards WHERE owner_id=$1
		), level AS (
			SELECT count(*) AS value FROM learner, unnest($4::int[]) AS threshold
			WHERE threshold <= learner.experience
		)
		SELECT map.required_level,learner.experience,
			EXISTS (SELECT 1 FROM learner_map_unlocks u WHERE u.owner_id=$1 AND u.map_id=map.id),
			item.placement_id, item.lesson_id, item.content_version, item.completion_exp, item.payload, loc.toeic_part
		FROM map_locations loc JOIN game_maps map ON map.id=loc.map_id CROSS JOIN learner CROSS JOIN level
		LEFT JOIN LATERAL (
			SELECT p.id::text AS placement_id, l.id::text AS lesson_id, v.content_version,
				l.completion_exp, v.payload, p.position
			FROM practice_set_series s
			JOIN practice_set_revisions r ON r.series_id=s.id AND r.status='published'
			JOIN lesson_placements p ON p.id=s.placement_id AND p.location_id=s.location_id AND p.lesson_id=s.lesson_id
			JOIN lessons l ON l.id=s.lesson_id AND l.toeic_part=loc.toeic_part AND l.status='published'
			JOIN fg04_lesson_manifests v ON v.lesson_id=l.id AND v.content_version=l.version AND v.content_version=r.revision
			WHERE s.location_id=loc.id AND s.target_level=level.value
				AND p.status='published' AND p.required_level<=level.value AND ($3::uuid IS NULL OR p.id=$3)
		) item ON true
		WHERE loc.id=$2 AND loc.kind='training' AND loc.status='published' AND map.status='published'
		ORDER BY item.position, item.placement_id`, ownerID, location, placement, thresholds)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []PracticePlacement{}
	accessible := false
	for rows.Next() {
		accessible = true
		var required, experience int
		var unlocked bool
		var id, lessonID *string
		var version, exp *int
		var raw []byte
		var part int
		if err := rows.Scan(&required, &experience, &unlocked, &id, &lessonID, &version, &exp, &raw, &part); err != nil {
			return nil, err
		}
		if !unlocked && !world.Eligible(experience, required) {
			return nil, attempts.ErrMapLocked
		}
		if id == nil {
			continue
		}
		lesson, err := DecodeLesson(raw)
		if err != nil {
			return nil, err
		}
		if lesson.ID != *lessonID || lesson.Version != *version || !lesson.Published {
			return nil, fmt.Errorf("%w: practice manifest does not match its placement", attempts.ErrUnavailable)
		}
		for _, group := range lesson.Groups {
			if group.ToeicPart != part {
				return nil, fmt.Errorf("%w: practice manifest Part does not match its zone", attempts.ErrUnavailable)
			}
		}
		lesson.CompletionEXP = *exp
		items = append(items, PracticePlacement{ID: *id, Lesson: lesson})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if !accessible || (placementID != "" && len(items) == 0) {
		return nil, attempts.ErrNotFound
	}
	return items, nil
}
