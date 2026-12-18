package questdev

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

type questCandidate struct {
	ownerID string
	questID string
}

const eligibleForActivation = `u.role = 'learner' AND u.status = 'active'
	AND EXISTS (
		SELECT 1 FROM public.lesson_attempts a
		JOIN public.attempt_results r ON r.attempt_id = a.id
		WHERE a.owner_id = u.id AND a.target_id = rule.prerequisite_lesson_id
			AND a.kind = 'lesson' AND a.status = 'submitted'
			AND r.correct_count::bigint * 100 >= rule.minimum_correct_percent::bigint * r.total_count
	)`

func (s *Service) reconcileActivations(ctx context.Context) error {
	rows, err := s.pool.Query(ctx, `SELECT DISTINCT a.owner_id::text, rule.quest_id
		FROM fg07_dev.activation_rules rule
        JOIN fg07_dev.quests q ON q.id = rule.quest_id AND q.status = 'published'
		JOIN public.lesson_attempts a ON a.target_id = rule.prerequisite_lesson_id
			AND a.kind = 'lesson' AND a.status = 'submitted'
		JOIN public.attempt_results r ON r.attempt_id = a.id
		JOIN public.users u ON u.id = a.owner_id AND u.role = 'learner' AND u.status = 'active'
		WHERE r.correct_count::bigint * 100 >= rule.minimum_correct_percent::bigint * r.total_count
			AND NOT EXISTS (SELECT 1 FROM fg07_dev.assignments existing
				WHERE existing.owner_id = a.owner_id AND existing.quest_id = rule.quest_id)
		ORDER BY 1, 2 LIMIT $1`, reconcileBatchSize)
	if err != nil {
		return err
	}
	candidates, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (questCandidate, error) {
		var candidate questCandidate
		err := row.Scan(&candidate.ownerID, &candidate.questID)
		return candidate, err
	})
	if err != nil {
		return err
	}
	for _, candidate := range candidates {
		if err := s.activateQuest(ctx, candidate); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) activateQuest(ctx context.Context, candidate questCandidate) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// Lock the catalog row before the activation rule. Archival and admin edits
		// use the same order so a stale worker candidate cannot gain an assignment.
		var questID string
		err := tx.QueryRow(ctx, `SELECT id FROM fg07_dev.quests
			WHERE id = $1 AND status = 'published' FOR SHARE`, candidate.questID).Scan(&questID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		var ownerID string
		err = tx.QueryRow(ctx, `SELECT u.id::text FROM public.users u
			JOIN fg07_dev.activation_rules rule ON rule.quest_id = $2
			WHERE u.id = $1 AND `+eligibleForActivation+` FOR SHARE OF u, rule`,
			candidate.ownerID, questID).Scan(&ownerID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		return assignQuest(ctx, tx, ownerID, candidate.questID)
	})
}

func assignQuest(ctx context.Context, tx stateWriter, ownerID, questID string) error {
	if _, err := tx.Exec(ctx, `INSERT INTO fg07_dev.learner_revisions (owner_id)
		VALUES ($1) ON CONFLICT DO NOTHING`, ownerID); err != nil {
		return err
	}
	if err := lockOwner(ctx, tx, ownerID); err != nil {
		return err
	}
	assigned, err := tx.Exec(ctx, `INSERT INTO fg07_dev.assignments (owner_id, quest_id)
		SELECT $1, q.id FROM fg07_dev.quests q WHERE q.id = $2 AND q.status = 'published'
		ON CONFLICT DO NOTHING`, ownerID, questID)
	if err != nil || assigned.RowsAffected() == 0 {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO fg07_dev.activity_visibility (owner_id, quest_id, checkpoint_id, published)
		SELECT $1, c.quest_id, c.id, EXISTS (
			SELECT 1 FROM public.lessons l
			JOIN public.fg04_lesson_manifests m ON m.lesson_id = l.id AND m.content_version = l.version
			WHERE l.id = c.lesson_id AND l.status = 'published'
		) FROM fg07_dev.checkpoints c WHERE c.quest_id = $2`, ownerID, questID); err != nil {
		return err
	}
	return bumpRevision(ctx, tx, ownerID)
}
