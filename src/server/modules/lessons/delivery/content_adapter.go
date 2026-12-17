package delivery

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/server/modules/lessons/attempts"
	lessonpersistence "littlebird/server/modules/lessons/persistence"
	"littlebird/server/modules/world"
)

// SQLContentReader consumes reviewed FG02 lesson rows plus the versioned FG04 manifest extension.
// Keys and protected resource bodies stay inside the privileged descriptor returned to services.
type SQLContentReader struct{ db *pgxpool.Pool }

func NewSQLContentReader(db *pgxpool.Pool) *SQLContentReader { return &SQLContentReader{db: db} }

func (r *SQLContentReader) AuthorizeLesson(ctx context.Context, ownerID, lessonID string) error {
	if err := world.NewStore(r.db).Reconcile(ctx, ownerID); err != nil {
		return err
	}
	rows, err := r.db.Query(ctx, `SELECT m.status,loc.status,p.status,m.required_level,
		EXISTS(SELECT 1 FROM learner_map_unlocks u WHERE u.owner_id=$1 AND u.map_id=m.id),
		coalesce((SELECT sum(amount) FROM lesson_exp_awards WHERE owner_id=$1),0)
		FROM lesson_placements p JOIN map_locations loc ON loc.id=p.location_id
		JOIN game_maps m ON m.id=loc.map_id WHERE p.lesson_id=$2`, ownerID, lessonID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var mapStatus, zoneStatus, placementStatus string
		var level, exp int
		var unlocked bool
		if err := rows.Scan(&mapStatus, &zoneStatus, &placementStatus, &level, &unlocked, &exp); err != nil {
			return err
		}
		if mapStatus != "published" || zoneStatus != "published" || placementStatus != "published" {
			return attempts.ErrNotFound
		}
		if !unlocked && !world.Eligible(exp, level) {
			return attempts.ErrMapLocked
		}
	}
	return rows.Err()
}

func (r *SQLContentReader) ListPublished(ctx context.Context, ownerID string, filter ListFilter) (LessonPage, error) {
	if err := world.NewStore(r.db).Reconcile(ctx, ownerID); err != nil {
		return LessonPage{}, err
	}
	return r.ListPublishedReadOnly(ctx, ownerID, filter)
}

// ListPublishedReadOnly checks persisted unlocks and earned EXP without backfilling unlocks.
func (r *SQLContentReader) ListPublishedReadOnly(ctx context.Context, ownerID string, filter ListFilter) (LessonPage, error) {
	offset := (filter.Page - 1) * filter.PageSize
	catalog := attempts.QuestionLevelCatalog()
	thresholds := make([]int32, len(catalog))
	for i, level := range catalog {
		thresholds[i] = int32(level.MinExperience)
	}
	rows, err := r.db.Query(ctx, `WITH learner AS (
			SELECT count(*) AS level FROM unnest($5::int[]) AS threshold
			WHERE threshold <= (SELECT coalesce(sum(amount),0) FROM lesson_exp_awards WHERE owner_id=$1)
		)
		SELECT m.payload, count(*) OVER ()
		FROM lessons l JOIN fg04_lesson_manifests m ON m.lesson_id=l.id
		CROSS JOIN learner
		WHERE l.status='published' AND ($2=0 OR l.toeic_part=$2)
			AND NOT EXISTS (SELECT 1 FROM practice_set_series s WHERE s.lesson_id=l.id)
			AND NOT EXISTS (SELECT 1 FROM lesson_tutorials lt WHERE lt.tutorial_lesson_id=l.id)
			AND NOT EXISTS (
				SELECT 1 FROM lesson_placements p JOIN map_locations loc ON loc.id=p.location_id
				JOIN game_maps map ON map.id=loc.map_id WHERE p.lesson_id=l.id
					AND (p.status<>'published' OR loc.status<>'published' OR map.status<>'published'
						OR (NOT EXISTS (SELECT 1 FROM learner_map_unlocks u
							WHERE u.owner_id=$1 AND u.map_id=map.id)
							AND map.required_level>learner.level))
			)
		ORDER BY l.created_at,l.id LIMIT $3 OFFSET $4`, ownerID, filter.ToeicPart, filter.PageSize, offset, thresholds)
	if err != nil {
		return LessonPage{}, err
	}
	defer rows.Close()
	page := LessonPage{Lessons: []attempts.Lesson{}}
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw, &page.Total); err != nil {
			return LessonPage{}, err
		}
		lesson, err := decodeLesson(raw)
		if err != nil {
			return LessonPage{}, err
		}
		page.Lessons = append(page.Lessons, lesson)
	}
	return page, rows.Err()
}

func (r *SQLContentReader) PublishedLesson(ctx context.Context, lessonID string) (attempts.Lesson, error) {
	var raw []byte
	err := r.db.QueryRow(ctx, `SELECT m.payload FROM lessons l
		JOIN fg04_lesson_manifests m ON m.lesson_id=l.id
		WHERE l.id=$1 AND l.status='published'
			AND NOT EXISTS (SELECT 1 FROM practice_set_series s WHERE s.lesson_id=l.id)`, lessonID).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return attempts.Lesson{}, attempts.ErrNotFound
	}
	if err != nil {
		return attempts.Lesson{}, err
	}
	return decodeLesson(raw)
}

// LessonTutorial returns the published teaching-only tutorial linked to lessonID.
func (r *SQLContentReader) LessonTutorial(ctx context.Context, lessonID string) (attempts.Lesson, error) {
	var raw []byte
	err := r.db.QueryRow(ctx, `SELECT m.payload FROM lesson_tutorials lt
		JOIN lessons l ON l.id=lt.tutorial_lesson_id
		JOIN fg04_lesson_manifests m ON m.lesson_id=l.id
		WHERE lt.lesson_id=$1 AND l.status='published'`, lessonID).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return attempts.Lesson{}, attempts.ErrNotFound
	}
	if err != nil {
		return attempts.Lesson{}, err
	}
	return decodeLesson(raw)
}

func (r *SQLContentReader) PublishedLessonForOwner(ctx context.Context, ownerID, lessonID string) (attempts.Lesson, error) {
	if err := world.NewStore(r.db).Reconcile(ctx, ownerID); err != nil {
		return attempts.Lesson{}, err
	}
	return r.PublishedLessonReadOnly(ctx, ownerID, lessonID)
}

// PublishedLessonReadOnly applies the direct learner route's access rules without backfilling unlocks.
func (r *SQLContentReader) PublishedLessonReadOnly(ctx context.Context, ownerID, lessonID string) (attempts.Lesson, error) {
	return lessonpersistence.ReadAuthorizedLesson(ctx, r.db, ownerID, lessonID, false)
}

func (r *SQLContentReader) PracticePlacements(ctx context.Context, ownerID, locationID, placementID string) ([]lessonpersistence.PracticePlacement, error) {
	if err := world.NewStore(r.db).Reconcile(ctx, ownerID); err != nil {
		return nil, err
	}
	return lessonpersistence.ReadPracticePlacements(ctx, r.db, ownerID, locationID, placementID)
}

func (r *SQLContentReader) TrainingZone(ctx context.Context, ownerID, mapSlug string, part int) (*string, error) {
	if err := world.NewStore(r.db).Reconcile(ctx, ownerID); err != nil {
		return nil, err
	}
	var required, experience int
	var unlocked bool
	var ids []string
	err := r.db.QueryRow(ctx, `SELECT map.required_level,
		coalesce((SELECT sum(amount) FROM lesson_exp_awards WHERE owner_id=$1),0),
		EXISTS (SELECT 1 FROM learner_map_unlocks u WHERE u.owner_id=$1 AND u.map_id=map.id),
		ARRAY(SELECT loc.id::text FROM map_locations loc
			WHERE loc.map_id=map.id AND loc.status='published'
				AND loc.kind='training' AND loc.toeic_part=$3 ORDER BY loc.id LIMIT 2)
		FROM game_maps map WHERE map.slug=$2 AND map.status='published'`, ownerID, mapSlug, part).
		Scan(&required, &experience, &unlocked, &ids)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, attempts.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if !unlocked && !world.Eligible(experience, required) {
		return nil, attempts.ErrMapLocked
	}
	switch len(ids) {
	case 0:
		return nil, nil
	case 1:
		return &ids[0], nil
	default:
		return nil, attempts.ErrConflict
	}
}

func decodeLesson(raw []byte) (attempts.Lesson, error) {
	return lessonpersistence.DecodeLesson(raw)
}

func (r *SQLContentReader) AuthorizePreparedLesson(ctx context.Context, ownerID, lessonID, placementID string) error {
	if err := world.NewStore(r.db).Reconcile(ctx, ownerID); err != nil {
		return err
	}
	if _, err := lessonpersistence.ReadAuthorizedLesson(ctx, r.db, ownerID, lessonID, false); err != nil {
		return err
	}
	return lessonpersistence.CheckLessonPlacement(ctx, r.db, lessonID, placementID)
}
