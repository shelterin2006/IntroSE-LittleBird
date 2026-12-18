// Package questdev implements the lesson-backed FG07 quest catalog and local development contract.
package questdev

import (
	"context"
	"errors"
	"fmt"
	"regexp"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/server/modules/lessons/attempts"
)

const ContractVersion = "fg07-dev/v0"

var (
	referencePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)
	uuidPattern      = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
)

type scope struct {
	questID      string
	checkpointID string
	attemptID    string
}

type Binding = attempts.QuestContext

type queryer interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

type stateWriter interface {
	queryer
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}

func HasBindingsTable(ctx context.Context, pool *pgxpool.Pool) (bool, error) {
	var exists bool
	err := pool.QueryRow(ctx, `SELECT to_regclass('fg07_dev.bindings') IS NOT NULL`).Scan(&exists)
	return exists, err
}

func CheckSchema(ctx context.Context, pool *pgxpool.Pool) error {
	var migrationReady bool
	err := pool.QueryRow(ctx, `SELECT bool_and(to_regclass('fg07_dev.' || relation) IS NOT NULL) AND EXISTS (
		SELECT 1 FROM information_schema.columns WHERE table_schema = 'fg07_dev'
			AND table_name = 'quests' AND column_name = 'status'
		) AND EXISTS (
		SELECT 1 FROM information_schema.columns WHERE table_schema = 'fg07_dev'
			AND table_name = 'bindings' AND column_name = 'abandoned_at'
		)
		FROM unnest($1::text[]) AS relation`, []string{
		"quests", "checkpoints", "learner_revisions", "assignments", "activity_visibility",
		"bindings", "launch_operations", "intents", "evaluations", "outcome_rules", "outcomes", "activation_rules",
	}).Scan(&migrationReady)
	if err != nil {
		return err
	}
	if !migrationReady {
		return errors.New("FG07 schema migrations must be applied before serving Quest")
	}
	return nil
}

func findBinding(ctx context.Context, db queryer, ownerID, attemptID string) (*Binding, error) {
	if !uuidPattern.MatchString(attemptID) {
		return nil, attempts.ErrNotFound
	}
	binding := &Binding{ContractVersion: ContractVersion, AttemptID: attemptID}
	var ownerMatches bool
	err := db.QueryRow(ctx, `SELECT b.quest_id, b.checkpoint_id,
			b.owner_id = $2 AND a.owner_id = $2 AND a.kind = 'lesson' AND a.target_id = b.lesson_id AND b.abandoned_at IS NULL
		FROM fg07_dev.bindings b
		JOIN public.lesson_attempts a ON a.id = b.attempt_id
		WHERE b.attempt_id = $1`, attemptID, ownerID).
		Scan(&binding.QuestID, &binding.CheckpointID, &ownerMatches)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !ownerMatches {
		return nil, attempts.ErrNotFound
	}
	return binding, nil
}

func lockOwner(ctx context.Context, tx queryer, ownerID string) error {
	var revision int64
	err := tx.QueryRow(ctx, `SELECT revision FROM fg07_dev.learner_revisions
		WHERE owner_id = $1 FOR UPDATE`, ownerID).Scan(&revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return attempts.ErrNotFound
	}
	return err
}

func bumpRevision(ctx context.Context, tx stateWriter, ownerID string) error {
	updated, err := tx.Exec(ctx, `UPDATE fg07_dev.learner_revisions SET revision = revision + 1 WHERE owner_id = $1`, ownerID)
	if err == nil && updated.RowsAffected() != 1 {
		return fmt.Errorf("FG07 revision missing for existing state")
	}
	return err
}

func dbNotFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return attempts.ErrNotFound
	}
	return err
}
