package postgres

import (
	"context"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/world"
)

// AuthorizeLessonStart checks the trusted placement in the same transaction
// as attempt creation. Generic unplaced lessons retain their existing access.
func (t *transaction) AuthorizeLessonStart(ctx context.Context, ownerID, lessonID string) error {
	rows, err := t.tx.Query(ctx, `SELECT DISTINCT m.id::text,m.status,loc.status,p.status,m.required_level
		FROM lesson_placements p JOIN map_locations loc ON loc.id=p.location_id
		JOIN game_maps m ON m.id=loc.map_id WHERE p.lesson_id=$1`, lessonID)
	if err != nil {
		return err
	}
	type placement struct {
		mapID, mapStatus, zoneStatus, placementStatus string
		level                                         int
	}
	var items []placement
	for rows.Next() {
		var item placement
		if err := rows.Scan(&item.mapID, &item.mapStatus, &item.zoneStatus, &item.placementStatus, &item.level); err != nil {
			rows.Close()
			return err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	for _, item := range items {
		if item.mapStatus != "published" || item.zoneStatus != "published" || item.placementStatus != "published" {
			return attempts.ErrNotFound
		}
		var unlocked bool
		if err := t.tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM learner_map_unlocks
			WHERE owner_id=$1 AND map_id=$2)`, ownerID, item.mapID).Scan(&unlocked); err != nil {
			return err
		}
		if unlocked {
			continue
		}
		var exp int
		if err := t.tx.QueryRow(ctx, `SELECT coalesce(sum(amount),0) FROM lesson_exp_awards
			WHERE owner_id=$1`, ownerID).Scan(&exp); err != nil {
			return err
		}
		if !world.Eligible(exp, item.level) {
			return attempts.ErrMapLocked
		}
		if _, err := t.tx.Exec(ctx, `INSERT INTO learner_map_unlocks(owner_id,map_id)
			VALUES ($1,$2) ON CONFLICT DO NOTHING`, ownerID, item.mapID); err != nil {
			return err
		}
	}
	return nil
}
