package questdev

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

const changedVisibilitySQL = `SELECT a.owner_id, c.quest_id, c.id AS checkpoint_id,
	EXISTS (SELECT 1 FROM public.lessons l JOIN public.fg04_lesson_manifests m
		ON m.lesson_id = l.id AND m.content_version = l.version
		WHERE l.id = c.lesson_id AND l.status = 'published') AS published, v.published AS last_published
	FROM fg07_dev.assignments a JOIN fg07_dev.checkpoints c USING (quest_id)
	LEFT JOIN fg07_dev.activity_visibility v
		ON v.owner_id = a.owner_id AND v.quest_id = c.quest_id AND v.checkpoint_id = c.id`

// Persist FG04 publication changes with a new Quest revision. Reads can then
// compare revisions without polling public tables or advancing state themselves.
func (s *Service) reconcileVisibility(ctx context.Context) error {
	rows, err := s.pool.Query(ctx, `SELECT DISTINCT owner_id::text FROM (`+changedVisibilitySQL+`) v
		WHERE published IS DISTINCT FROM last_published ORDER BY 1 LIMIT $1`, reconcileBatchSize)
	if err != nil {
		return err
	}
	owners, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	for _, ownerID := range owners {
		if err := s.reconcileOwnerVisibility(ctx, ownerID); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) reconcileOwnerVisibility(ctx context.Context, ownerID string) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var revision int64
		err := tx.QueryRow(ctx, `SELECT revision FROM fg07_dev.learner_revisions
			WHERE owner_id = $1 FOR UPDATE`, ownerID).Scan(&revision)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		updated, err := tx.Exec(ctx, `INSERT INTO fg07_dev.activity_visibility (owner_id, quest_id, checkpoint_id, published)
			SELECT owner_id, quest_id, checkpoint_id, published FROM (`+changedVisibilitySQL+`) v
			WHERE owner_id = $1 AND published IS DISTINCT FROM last_published
			ON CONFLICT (owner_id, quest_id, checkpoint_id) DO UPDATE SET published = EXCLUDED.published`, ownerID)
		if err != nil || updated.RowsAffected() == 0 {
			return err
		}
		return bumpRevision(ctx, tx, ownerID)
	})
}
