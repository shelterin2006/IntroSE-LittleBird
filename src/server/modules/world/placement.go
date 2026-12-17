package world

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"littlebird/server/modules/lessons/attempts"
)

var ErrStalePlacement = errors.New("selected training location is no longer eligible")

type Queryer interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

type TrainingLocation struct {
	ID        string `json:"id"`
	Slug      string `json:"slug"`
	Title     string `json:"title"`
	ToeicPart int    `json:"toeicPart"`
	Position  int    `json:"position"`
}
type TrainingMap struct {
	ID        string             `json:"id"`
	Slug      string             `json:"slug"`
	Title     string             `json:"title"`
	Locations []TrainingLocation `json:"locations"`
}

func Maps(ctx context.Context, db Queryer, part int) ([]TrainingMap, error) {
	rows, err := db.Query(ctx, `SELECT gm.id,gm.slug,gm.title,ml.id,ml.slug,ml.title,ml.toeic_part,ml.position
 FROM game_maps gm JOIN map_locations ml ON ml.map_id=gm.id
 WHERE gm.status='published' AND ml.status='published' AND ml.kind='training' AND ml.toeic_part=$1
 ORDER BY gm.required_level, gm.slug, ml.position, ml.id`, part)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	maps := []TrainingMap{}
	for rows.Next() {
		var m TrainingMap
		var l TrainingLocation
		if err := rows.Scan(&m.ID, &m.Slug, &m.Title, &l.ID, &l.Slug, &l.Title, &l.ToeicPart, &l.Position); err != nil {
			return nil, err
		}
		if len(maps) == 0 || maps[len(maps)-1].ID != m.ID {
			maps = append(maps, m)
		}
		maps[len(maps)-1].Locations = append(maps[len(maps)-1].Locations, l)
	}
	return maps, rows.Err()
}

func PlacePublishedLesson(ctx context.Context, tx pgx.Tx, lessonID, mapID, locationID string, part int) error {
	var selected string
	// Serialize placement ordering and lock the status rows against changes.
	err := tx.QueryRow(ctx, `SELECT ml.id FROM map_locations ml JOIN game_maps gm ON gm.id=ml.map_id
 WHERE gm.id=$1 AND ml.id=$2 AND gm.status='published' AND ml.status='published'
 AND ml.kind='training' AND ml.toeic_part=$3
 FOR UPDATE OF ml FOR SHARE OF gm`, mapID, locationID, part).Scan(&selected)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrStalePlacement
	}
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO lesson_placements (location_id,lesson_id,position,status)
 SELECT $1,$2,COALESCE(max(position),0)+1,'published' FROM lesson_placements WHERE location_id=$1
 ON CONFLICT (location_id,lesson_id) DO UPDATE SET status='published',updated_at=now()`, selected, lessonID)
	return err
}

const eligibleUnlockedPlacement = `
 lp.status='published' AND l.status='published' AND ml.status='published' AND gm.status='published'
 AND ml.kind='training' AND ml.toeic_part=l.toeic_part AND
 ((l.toeic_part<=4 AND l.skill='listening') OR (l.toeic_part>=5 AND l.skill='reading'))
 AND ml.required_level=1 AND lp.required_level=1`

const eligiblePlacement = eligibleUnlockedPlacement + ` AND gm.required_level=1`

const placementJoin = `lesson_placements lp JOIN lessons l ON l.id=lp.lesson_id
 JOIN map_locations ml ON ml.id=lp.location_id JOIN game_maps gm ON gm.id=ml.map_id`

func uuid(value string) (pgtype.UUID, bool) {
	var id pgtype.UUID
	err := id.Scan(value)
	return id, err == nil && id.Valid
}

// AuthorizeLesson permits unplaced legacy content and baseline placements.
// Higher level placements are ineligible until the owning progression contract provides a level.
func AuthorizeLesson(ctx context.Context, db Queryer, lessonID, placementID string, lock bool) error {
	lesson, ok := uuid(lessonID)
	if !ok {
		return attempts.ErrNotFound
	}
	var selected pgtype.UUID
	if placementID != "" {
		selected, ok = uuid(placementID)
		if !ok {
			return attempts.ErrNotFound
		}
	}
	query := `SELECT lp.id FROM ` + placementJoin + ` WHERE l.id=$1 AND ($2::uuid IS NULL OR lp.id=$2) AND ` + eligiblePlacement +
		` ORDER BY gm.slug,ml.position,lp.position,lp.id LIMIT 1`
	if lock {
		query += " FOR SHARE OF lp,ml,gm"
	}
	var placement pgtype.UUID
	err := db.QueryRow(ctx, query, lesson, selected).Scan(&placement)
	if err == nil {
		return nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if placementID != "" {
		return attempts.ErrNotFound
	}
	var exists bool
	if err := db.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM lesson_placements WHERE lesson_id=$1)", lesson).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return attempts.ErrNotFound
	}
	return nil
}

type Activity struct {
	LessonID    string `json:"lessonId"`
	PlacementID string `json:"placementId,omitempty"`
	Title       string `json:"title"`
	Kind        string `json:"kind"`
	Composition string `json:"composition"`
}

const selectActivitiesFromEligible = `
 SELECT l.id::text,coalesce(e.placement_id::text,''),l.title,
   EXISTS(SELECT 1 FROM questions q WHERE q.lesson_id=l.id),
   EXISTS(SELECT 1 FROM teachings t WHERE t.lesson_id=l.id)
 FROM eligible e JOIN lessons l ON l.id=e.lesson_id
 JOIN fg04_lesson_manifests f ON f.lesson_id=l.id
 WHERE NOT EXISTS (SELECT 1 FROM practice_set_series s WHERE s.lesson_id=l.id)
 ORDER BY e.map_required_level,e.map_slug,e.zone_position,e.position,e.placement_id,l.title,l.id`

// notGigTutorial keeps tutorials out of sector libraries: they are shown on their gig's briefing.
const notGigTutorial = `
 AND NOT EXISTS (SELECT 1 FROM lesson_tutorials lt WHERE lt.tutorial_lesson_id=l.id)`

func SectorActivities(ctx context.Context, db Queryer, part int, locationID string) ([]Activity, error) {
	rows, err := db.Query(ctx, `WITH eligible AS (
  SELECT l.id AS lesson_id,lp.id AS placement_id,gm.required_level AS map_required_level,gm.slug AS map_slug,ml.position AS zone_position,lp.position
  FROM `+placementJoin+`
  WHERE l.toeic_part=$1 AND `+eligiblePlacement+`
    AND (nullif($2,'')::uuid IS NULL OR ml.id=nullif($2,'')::uuid)
  UNION ALL
  SELECT l.id,NULL,NULL,NULL,NULL,NULL FROM lessons l
  WHERE l.status='published' AND l.toeic_part=$1
    AND NOT EXISTS (SELECT 1 FROM lesson_placements p WHERE p.lesson_id=l.id)`+notGigTutorial+`
    AND EXISTS (
      SELECT 1 FROM map_locations loc JOIN game_maps m ON m.id=loc.map_id
      WHERE loc.id=nullif($2,'')::uuid AND loc.toeic_part=$1 AND loc.kind='training'
        AND loc.status='published' AND m.status='published'
        AND (
          m.required_level=1
          OR (EXISTS (SELECT 1 FROM teachings t WHERE t.lesson_id=l.id)
            AND NOT EXISTS (SELECT 1 FROM questions q WHERE q.lesson_id=l.id))
        )
    )
 )`+selectActivitiesFromEligible, part, locationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanActivities(rows)
}

// SectorActivitiesForLearner returns regular training activities visible to ownerID.
// When locationID is provided, it enforces map publication and unlock state in a
// single snapshot and limits legacy unplaced lessons to Lv 1 maps.
func SectorActivitiesForLearner(ctx context.Context, pool *pgxpool.Pool, ownerID string, part int, locationID string) ([]Activity, error) {
	var locUUID pgtype.UUID
	if locationID != "" {
		var ok bool
		locUUID, ok = uuid(locationID)
		if !ok {
			return nil, ErrNotFound
		}
	}
	if err := NewStore(pool).Reconcile(ctx, ownerID); err != nil {
		return nil, err
	}
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()

	var rows pgx.Rows
	if locationID != "" {
		var unlocked bool
		err = tx.QueryRow(ctx, `SELECT (u.map_id IS NOT NULL)
			FROM map_locations loc
			JOIN game_maps m ON m.id=loc.map_id
			LEFT JOIN learner_map_unlocks u ON u.map_id=m.id AND u.owner_id=$1
			WHERE loc.id=$2 AND loc.kind='training' AND loc.status='published' AND m.status='published'`,
			ownerID, locUUID).Scan(&unlocked)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		if err != nil {
			return nil, err
		}
		if !unlocked {
			return nil, ErrMapLocked
		}
		rows, err = tx.Query(ctx, `WITH eligible AS (
			SELECT l.id AS lesson_id,lp.id AS placement_id,gm.required_level AS map_required_level,gm.slug AS map_slug,ml.position AS zone_position,lp.position
			FROM `+placementJoin+`
			WHERE l.toeic_part=$1 AND `+eligibleUnlockedPlacement+`
				AND ml.id=$2
			UNION ALL
			SELECT l.id,NULL,NULL,NULL,NULL,NULL FROM lessons l
			WHERE l.status='published' AND l.toeic_part=$1
				AND NOT EXISTS (SELECT 1 FROM lesson_placements p WHERE p.lesson_id=l.id)`+notGigTutorial+`
				AND EXISTS (
					SELECT 1 FROM map_locations loc JOIN game_maps m ON m.id=loc.map_id
					WHERE loc.id=$2 AND loc.toeic_part=$1 AND loc.kind='training'
						AND loc.status='published' AND m.status='published'
						AND (
							m.required_level=1
							OR (EXISTS (SELECT 1 FROM teachings t WHERE t.lesson_id=l.id)
								AND NOT EXISTS (SELECT 1 FROM questions q WHERE q.lesson_id=l.id))
						)
				)
		)`+selectActivitiesFromEligible, part, locUUID)
	} else {
		rows, err = tx.Query(ctx, `WITH eligible AS (
			SELECT l.id AS lesson_id,lp.id AS placement_id,gm.required_level AS map_required_level,gm.slug AS map_slug,ml.position AS zone_position,lp.position
			FROM `+placementJoin+`
			JOIN learner_map_unlocks u ON u.map_id=gm.id AND u.owner_id=$2
			WHERE l.toeic_part=$1 AND `+eligibleUnlockedPlacement+`
			UNION ALL
			SELECT l.id,NULL,NULL,NULL,NULL,NULL FROM lessons l
			WHERE l.status='published' AND l.toeic_part=$1
				AND NOT EXISTS (SELECT 1 FROM lesson_placements p WHERE p.lesson_id=l.id)`+notGigTutorial+`
				AND EXISTS (
					SELECT 1 FROM game_maps m
					JOIN learner_map_unlocks u ON u.map_id=m.id AND u.owner_id=$2
					WHERE m.status='published' AND m.required_level=1
				)
		)`+selectActivitiesFromEligible, part, ownerID)
	}
	if err != nil {
		return nil, err
	}
	results, err := scanActivities(rows)
	rows.Close()
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return results, nil
}

func scanActivities(rows pgx.Rows) ([]Activity, error) {
	results := []Activity{}
	seen := map[string]bool{}
	for rows.Next() {
		var a Activity
		var graded, teaching bool
		if err := rows.Scan(&a.LessonID, &a.PlacementID, &a.Title, &graded, &teaching); err != nil {
			return nil, err
		}
		if seen[a.LessonID] || (!graded && !teaching) {
			continue
		}
		seen[a.LessonID] = true
		a.Kind, a.Composition = "question", "question"
		if !graded {
			a.Kind, a.Composition = "teaching", "teaching"
		} else if teaching {
			a.Composition = "mixed"
		}
		results = append(results, a)
	}
	return results, rows.Err()
}

// LearnerLessonVisibility applies the same placement decision to a discovery
// query whose lesson relation has alias l.
const LearnerLessonVisibility = `(NOT EXISTS (SELECT 1 FROM lesson_placements p WHERE p.lesson_id=l.id)
 OR EXISTS (SELECT 1 FROM lesson_placements lp JOIN map_locations ml ON ml.id=lp.location_id
 JOIN game_maps gm ON gm.id=ml.map_id WHERE lp.lesson_id=l.id AND ` + eligiblePlacement + `))`
