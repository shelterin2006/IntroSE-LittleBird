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

func readZones(ctx context.Context, tx pgx.Tx, mapID string) ([]Zone, error) {
	rows, err := tx.Query(ctx, `SELECT loc.slug,loc.id::text,loc.title,coalesce(loc.toeic_part,0),
		EXISTS (SELECT 1 FROM lesson_placements p JOIN lessons l ON l.id=p.lesson_id
			WHERE p.location_id=loc.id AND p.status='published' AND l.status='published')
		FROM map_locations loc JOIN game_maps m ON m.id=loc.map_id
		WHERE m.slug=$1 AND m.status='published' AND loc.status='published' ORDER BY loc.position,loc.id`, mapID)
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
	catalog := attempts.QuestionLevelCatalog()
	thresholds := make([]int32, len(catalog))
	for i, level := range catalog {
		thresholds[i] = int32(level.MinExperience)
	}
	_, err := tx.Exec(ctx, `INSERT INTO learner_map_unlocks(owner_id,map_id)
		SELECT $1,m.id FROM game_maps m
		WHERE m.status='published' AND m.required_level <= (
			SELECT count(*) FROM unnest($2::int[]) threshold WHERE threshold<= $3
		) ORDER BY m.id ON CONFLICT (owner_id,map_id) DO NOTHING`, ownerID, thresholds, exp)
	return exp, err
}
