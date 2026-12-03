package questdev

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

type Outcome struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type Zone struct {
	Outcome
	Status        string `json:"status"`
	LockReason    string `json:"lockReason,omitempty"`
	UnlockPending bool   `json:"unlockPending,omitempty"`
}

func queueOutcomes(ctx context.Context, tx stateWriter, grade committedGrade, now time.Time) error {
	_, err := tx.Exec(ctx, `INSERT INTO fg07_dev.outcomes (owner_id, kind, id, due_at)
		SELECT $1, kind, id, $4::timestamptz + delay_seconds * interval '1 second'
		FROM fg07_dev.outcome_rules WHERE quest_id = $2 AND checkpoint_id = $3
		ON CONFLICT DO NOTHING`, grade.ownerID, grade.questID, grade.checkpointID, now)
	return err
}

type dueOutcome struct{ ownerID, kind, id string }

func (s *Service) reconcileOutcomes(ctx context.Context) error {
	now := s.now()
	rows, err := s.pool.Query(ctx, `SELECT owner_id::text, kind, id FROM fg07_dev.outcomes
		WHERE NOT confirmed AND due_at <= $1 ORDER BY due_at, owner_id, kind, id LIMIT $2`, now, reconcileBatchSize)
	if err != nil {
		return err
	}
	outcomes, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (dueOutcome, error) {
		var outcome dueOutcome
		err := row.Scan(&outcome.ownerID, &outcome.kind, &outcome.id)
		return outcome, err
	})
	if err != nil {
		return err
	}
	for _, outcome := range outcomes {
		if err := s.confirmOutcome(ctx, outcome, now); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) confirmOutcome(ctx context.Context, outcome dueOutcome, now time.Time) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		return recordOutcomeConfirmation(ctx, tx, outcome, now)
	})
}

func recordOutcomeConfirmation(ctx context.Context, tx stateWriter, outcome dueOutcome, now time.Time) error {
	var revision int64
	err := tx.QueryRow(ctx, `SELECT revision FROM fg07_dev.learner_revisions
		WHERE owner_id = $1 FOR UPDATE`, outcome.ownerID).Scan(&revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	confirmed, err := tx.Exec(ctx, `UPDATE fg07_dev.outcomes SET confirmed = true
		WHERE owner_id = $1 AND kind = $2 AND id = $3 AND NOT confirmed AND due_at <= $4`,
		outcome.ownerID, outcome.kind, outcome.id, now)
	if err != nil || confirmed.RowsAffected() == 0 {
		return err
	}
	return bumpRevision(ctx, tx, outcome.ownerID)
}

func readOutcomes(ctx context.Context, tx pgx.Tx, ownerID string, selected scope, snapshot *Snapshot) error {
	rows, err := tx.Query(ctx, `SELECT r.kind, r.id, r.title, COALESCE(r.lock_reason, ''),
		o.id IS NOT NULL, COALESCE(o.confirmed, false)
		FROM fg07_dev.assignments a JOIN fg07_dev.outcome_rules r USING (quest_id)
		LEFT JOIN fg07_dev.outcomes o ON o.owner_id = a.owner_id AND o.kind = r.kind AND o.id = r.id
		WHERE a.owner_id = $1 AND ($2 = '' OR r.quest_id = $2)
		ORDER BY r.kind, r.id`, ownerID, selected.questID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var outcome Outcome
		var kind, reason string
		var recorded, confirmed bool
		if err := rows.Scan(&kind, &outcome.ID, &outcome.Title, &reason, &recorded, &confirmed); err != nil {
			return err
		}
		projectOutcome(snapshot, outcome, kind, reason, recorded, confirmed)
	}
	return rows.Err()
}

func projectOutcome(snapshot *Snapshot, outcome Outcome, kind, reason string, recorded, confirmed bool) {
	switch {
	case kind == "zone" && confirmed:
		snapshot.Zones = append(snapshot.Zones, Zone{Outcome: outcome, Status: "open"})
	case kind == "zone":
		snapshot.Zones = append(snapshot.Zones, Zone{Outcome: outcome, Status: "locked", LockReason: reason, UnlockPending: recorded})
	case confirmed:
		snapshot.Grants = append(snapshot.Grants, outcome)
	case recorded:
		snapshot.PendingRewards = append(snapshot.PendingRewards, outcome)
	}
}
