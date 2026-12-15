package world

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/server/modules/lessons/attempts"
)

type Store struct{ pool *pgxpool.Pool }

func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

// Reconcile persists every map already earned by this learner before a direct
// content read. A later EXP correction must not undo an earned unlock.
func (s *Store) Reconcile(ctx context.Context, ownerID string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	if _, err := SyncUnlocks(ctx, tx, ownerID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// Maps reconciles committed awards, then reads catalogue and unlocks from one
// repeatable-read snapshot. A catalogue edit between map and zone queries
// cannot combine map metadata with a newer set of zones.
func (s *Store) Maps(ctx context.Context, ownerID string) (State, error) {
	if err := s.Reconcile(ctx, ownerID); err != nil {
		return State{}, err
	}
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return State{}, err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	var exp int
	if err := tx.QueryRow(ctx, `SELECT coalesce(sum(amount),0) FROM lesson_exp_awards WHERE owner_id=$1`, ownerID).Scan(&exp); err != nil {
		return State{}, err
	}
	level, ok := levelForEXP(exp)
	if !ok {
		return State{}, errors.New("invalid learner experience")
	}
	state := State{Level: level, Maps: []Map{}}
	rows, err := tx.Query(ctx, `SELECT m.slug,m.title,m.required_level,(u.map_id IS NOT NULL)
		FROM game_maps m LEFT JOIN learner_map_unlocks u ON u.map_id=m.id AND u.owner_id=$1
		WHERE m.status='published' ORDER BY m.required_level,m.slug,m.id`, ownerID)
	if err != nil {
		return State{}, err
	}
	for rows.Next() {
		var item Map
		if err := rows.Scan(&item.ID, &item.Name, &item.RequiredLevel, &item.Unlocked); err != nil {
			rows.Close()
			return State{}, err
		}
		if item.Unlocked {
			item.Zones = []Zone{}
		}
		state.Maps = append(state.Maps, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return State{}, err
	}
	rows.Close()
	for i := range state.Maps {
		if !state.Maps[i].Unlocked {
			continue
		}
		zones, err := readZones(ctx, tx, state.Maps[i].ID)
		if err != nil {
			return State{}, err
		}
		state.Maps[i].Zones = zones
	}
	if err := tx.Commit(ctx); err != nil {
		return State{}, err
	}
	return state, nil
}

func (s *Store) Zone(ctx context.Context, ownerID, mapID, zoneID string) (Zone, error) {
	// Reconcile once for legacy learners, then use the same owner-scoped view.
	state, err := s.Maps(ctx, ownerID)
	if err != nil {
		return Zone{}, err
	}
	for _, m := range state.Maps {
		if m.ID != mapID {
			continue
		}
		if !m.Unlocked {
			return Zone{}, ErrMapLocked
		}
		for _, zone := range m.Zones {
			if zone.ID == zoneID {
				zone.MapID = mapID
				return zone, nil
			}
		}
		break
	}
	return Zone{}, ErrNotFound
}

func levelForEXP(exp int) (int, bool) {
	level, ok := attempts.LevelForExperience(exp)
	return int(level.Level), ok
}

func levelThresholds() []int32 {
	catalog := attempts.QuestionLevelCatalog()
	thresholds := make([]int32, len(catalog))
	for i, level := range catalog {
		thresholds[i] = int32(level.MinExperience)
	}
	return thresholds
}

// MapGigs returns all published training gigs (regular placed lessons and
// level-matched published practice sets) inside one unlocked map, deduplicated
// per (locationId, lessonId) with practice sets taking precedence.
func (s *Store) MapGigs(ctx context.Context, ownerID, mapID string) ([]MapGig, error) {
	if err := s.Reconcile(ctx, ownerID); err != nil {
		return nil, err
	}
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()

	var resolvedMapID string
	var unlocked bool
	err = tx.QueryRow(ctx, `SELECT m.id::text,(u.map_id IS NOT NULL)
		FROM game_maps m LEFT JOIN learner_map_unlocks u ON u.map_id=m.id AND u.owner_id=$1
		WHERE m.slug=$2 AND m.status='published'`, ownerID, mapID).Scan(&resolvedMapID, &unlocked)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if !unlocked {
		return nil, ErrMapLocked
	}

	rows, err := tx.Query(ctx, `WITH learner AS (
			SELECT coalesce(sum(amount),0)::integer AS experience FROM lesson_exp_awards WHERE owner_id=$1
		), level AS (
			SELECT count(*) AS value FROM learner, unnest($3::int[]) AS threshold
			WHERE threshold <= learner.experience
		), regular AS (
			SELECT ml.id::text AS location_id, l.id::text AS lesson_id, lp.id::text AS placement_id,
				l.title, ml.toeic_part,
				EXISTS(SELECT 1 FROM questions q WHERE q.lesson_id=l.id) AS graded,
				EXISTS(SELECT 1 FROM teachings t WHERE t.lesson_id=l.id) AS teaching,
				false AS is_practice,
				ml.position AS zone_position, ml.id AS zone_id, lp.position AS placement_position, lp.id AS sort_placement_id
			FROM lesson_placements lp
			JOIN lessons l ON l.id=lp.lesson_id
			JOIN map_locations ml ON ml.id=lp.location_id
			JOIN fg04_lesson_manifests f ON f.lesson_id=l.id
			WHERE ml.map_id=$2 AND ml.kind='training' AND ml.status='published'
				AND lp.status='published' AND l.status='published'
				AND ml.toeic_part=l.toeic_part
				AND ((l.toeic_part<=4 AND l.skill='listening') OR (l.toeic_part>=5 AND l.skill='reading'))
				AND ml.required_level=1 AND lp.required_level=1
				AND NOT EXISTS (SELECT 1 FROM practice_set_series s WHERE s.lesson_id=l.id)
		), practice AS (
			SELECT ml.id::text AS location_id, l.id::text AS lesson_id, lp.id::text AS placement_id,
				l.title, ml.toeic_part,
				true AS graded,
				false AS teaching,
				true AS is_practice,
				ml.position AS zone_position, ml.id AS zone_id, lp.position AS placement_position, lp.id AS sort_placement_id
			FROM practice_set_series s
			JOIN practice_set_revisions r ON r.series_id=s.id AND r.status='published'
			JOIN lesson_placements lp ON lp.id=s.placement_id AND lp.location_id=s.location_id AND lp.lesson_id=s.lesson_id
			JOIN map_locations ml ON ml.id=lp.location_id
			JOIN lessons l ON l.id=s.lesson_id AND l.toeic_part=ml.toeic_part AND l.status='published'
			JOIN fg04_lesson_manifests v ON v.lesson_id=l.id AND v.content_version=l.version AND v.content_version=r.revision
			CROSS JOIN level
			WHERE ml.map_id=$2 AND ml.kind='training' AND ml.status='published'
				AND s.target_level=level.value
				AND lp.status='published' AND lp.required_level<=level.value
		)
		SELECT location_id, lesson_id, placement_id, title, toeic_part, graded, teaching, is_practice
		FROM (
			SELECT * FROM regular
			UNION ALL
			SELECT * FROM practice
		) gigs
		ORDER BY zone_position, zone_id, placement_position, sort_placement_id, title, lesson_id`,
		ownerID, resolvedMapID, levelThresholds())
	if err != nil {
		return nil, err
	}

	type gigKey struct{ locationID, lessonID string }
	gigs := []MapGig{}
	indexByKey := map[gigKey]int{}
	for rows.Next() {
		var g MapGig
		var graded, teaching, isPractice bool
		if err := rows.Scan(&g.LocationID, &g.LessonID, &g.PlacementID, &g.Title, &g.ToeicPart, &graded, &teaching, &isPractice); err != nil {
			rows.Close()
			return nil, err
		}
		switch {
		case isPractice:
			g.Kind = "practice"
		case graded:
			g.Kind = "question"
		case teaching:
			g.Kind = "teaching"
		default:
			continue
		}
		key := gigKey{locationID: g.LocationID, lessonID: g.LessonID}
		if idx, exists := indexByKey[key]; exists {
			if g.Kind == "practice" && gigs[idx].Kind != "practice" {
				gigs[idx] = g
			}
			continue
		}
		indexByKey[key] = len(gigs)
		gigs = append(gigs, g)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return gigs, nil
}

func readZones(ctx context.Context, tx pgx.Tx, mapID string) ([]Zone, error) {
	rows, err := tx.Query(ctx, `SELECT loc.slug,loc.id::text,loc.title,coalesce(loc.toeic_part,0),
		EXISTS (SELECT 1 FROM lesson_placements p JOIN lessons l ON l.id=p.lesson_id
			WHERE p.location_id=loc.id AND p.status='published' AND l.status='published')
		FROM map_locations loc JOIN game_maps m ON m.id=loc.map_id
		WHERE m.slug=$1 AND m.status='published' AND loc.status='published' AND loc.kind='training'
		ORDER BY loc.position,loc.id`, mapID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	zones := []Zone{}
	for rows.Next() {
		var z Zone
		if err := rows.Scan(&z.ID, &z.LocationID, &z.Name, &z.ToeicPart, &z.Available); err != nil {
			return nil, err
		}
		zones = append(zones, z)
	}
	return zones, rows.Err()
}

// SyncUnlocks runs on the award transaction and on first world access for
// learners whose awards predate this feature.
func SyncUnlocks(ctx context.Context, tx pgx.Tx, ownerID string) (int, error) {
	// Serialize awards for this learner before reading their committed ledger.
	// Different attempt rows can be submitted concurrently; without an owner
	// lock both transactions can miss each other's award at a level boundary.
	var lockedOwner string
	if err := tx.QueryRow(ctx, `SELECT id::text FROM users WHERE id=$1 FOR UPDATE`, ownerID).Scan(&lockedOwner); err != nil {
		return 0, err
	}
	var exp int
	if err := tx.QueryRow(ctx, `SELECT coalesce(sum(amount),0) FROM lesson_exp_awards WHERE owner_id=$1`, ownerID).Scan(&exp); err != nil {
		return 0, err
	}
	_, err := tx.Exec(ctx, `INSERT INTO learner_map_unlocks(owner_id,map_id)
		SELECT $1,m.id FROM game_maps m
		WHERE m.status='published' AND m.required_level <= (
			SELECT count(*) FROM unnest($2::int[]) threshold WHERE threshold<= $3
		) ORDER BY m.id ON CONFLICT (owner_id,map_id) DO NOTHING`, ownerID, levelThresholds(), exp)
	return exp, err
}
