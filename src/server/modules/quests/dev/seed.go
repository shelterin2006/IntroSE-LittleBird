package questdev

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	seedQuestID     = "dev-starter"
	seedCheckpoint1 = "dev-first-briefing"
	seedCheckpoint2 = "dev-field-practice"
	seedLesson1     = "50000000-0000-4000-8000-000000000001"
	seedLesson2     = "50000000-0000-4000-8000-000000000002"
	seedRewardID    = "dev-dispatch-badge"
	seedZoneID      = "dev-field-zone"
)

// Seed installs a deterministic catalog and assigns it to existing learner accounts.
func Seed(ctx context.Context, pool *pgxpool.Pool, learnerEmails []string) error {
	return SeedForLessons(ctx, pool, learnerEmails, [2]string{seedLesson1, seedLesson2})
}

// SeedForLessons links the preview catalog to two published lessons in the QA database.
func SeedForLessons(ctx context.Context, pool *pgxpool.Pool, learnerEmails []string, lessonIDs [2]string) error {
	if !uuidPattern.MatchString(lessonIDs[0]) || !uuidPattern.MatchString(lessonIDs[1]) || lessonIDs[0] == lessonIDs[1] {
		return errors.New("FG07 requires two distinct lesson UUIDs")
	}
	emails := make([]string, len(learnerEmails))
	for index, email := range learnerEmails {
		emails[index] = strings.TrimSpace(strings.ToLower(email))
	}
	slices.Sort(emails)
	emails = slices.Compact(emails)
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		for _, lessonID := range lessonIDs {
			var published bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (
				SELECT 1 FROM public.lessons l JOIN public.fg04_lesson_manifests m ON m.lesson_id = l.id
				WHERE l.id = $1 AND l.status = 'published' AND m.content_version = l.version
			)`, lessonID).Scan(&published); err != nil {
				return err
			}
			if !published {
				return fmt.Errorf("published FG04 lesson %s is missing or has no current manifest", lessonID)
			}
		}
		if _, err := tx.Exec(ctx, `INSERT INTO fg07_dev.quests (id, title, position)
			VALUES ($1, 'Dispatch training', 1) ON CONFLICT (id) DO NOTHING`, seedQuestID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO fg07_dev.checkpoints
			(quest_id, id, title, position, prerequisite_id, prerequisite_position,
			 lesson_id, rule_version, minimum_correct_percent, replay_allowed)
			VALUES ($1, $2, 'First briefing', 1, NULL, NULL, $3, 1, 100, true),
			       ($1, $4, 'Field practice', 2, $2, 1, $5, 1, 100, false)
			ON CONFLICT (quest_id, id) DO NOTHING`, seedQuestID, seedCheckpoint1, lessonIDs[0], seedCheckpoint2, lessonIDs[1]); err != nil {
			return err
		}
		var sameCatalog bool
		if err := tx.QueryRow(ctx, `SELECT count(*) = 2 FROM fg07_dev.checkpoints
			WHERE quest_id = $1 AND ((id = $2 AND lesson_id = $3) OR (id = $4 AND lesson_id = $5))`,
			seedQuestID, seedCheckpoint1, lessonIDs[0], seedCheckpoint2, lessonIDs[1]).Scan(&sameCatalog); err != nil {
			return err
		}
		if !sameCatalog {
			return errors.New("the FG07 catalog already uses different lesson IDs")
		}
		if _, err := tx.Exec(ctx, `INSERT INTO fg07_dev.outcome_rules
			(quest_id, checkpoint_id, kind, id, title, lock_reason, delay_seconds)
			VALUES ($1, $2, 'reward', $3, 'Dispatch badge', NULL, 2),
			       ($1, $2, 'zone', $4, 'Practice grounds', 'Complete Field practice first.', 4)
			ON CONFLICT (kind, id) DO NOTHING`, seedQuestID, seedCheckpoint2, seedRewardID, seedZoneID); err != nil {
			return err
		}

		for _, email := range emails {
			var ownerID string
			err := tx.QueryRow(ctx, `SELECT id::text FROM public.users WHERE email = $1 AND role = 'learner' AND status = 'active'`,
				email).Scan(&ownerID)
			if errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("existing active learner required for %q", email)
			}
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO fg07_dev.learner_revisions (owner_id)
				VALUES ($1) ON CONFLICT DO NOTHING`, ownerID); err != nil {
				return err
			}
			// Use the same owner lock order as live writes, including during a repeated seed.
			if err := lockOwner(ctx, tx, ownerID); err != nil {
				return err
			}
			assigned, err := tx.Exec(ctx, `INSERT INTO fg07_dev.assignments (owner_id, quest_id)
				VALUES ($1, $2) ON CONFLICT DO NOTHING`, ownerID, seedQuestID)
			if err != nil {
				return err
			}
			if assigned.RowsAffected() == 1 {
				if _, err := tx.Exec(ctx, `INSERT INTO fg07_dev.activity_visibility (owner_id, quest_id, checkpoint_id, published)
					SELECT $1, quest_id, id, true FROM fg07_dev.checkpoints WHERE quest_id = $2`,
					ownerID, seedQuestID); err != nil {
					return err
				}
				if err := bumpRevision(ctx, tx, ownerID); err != nil {
					return err
				}
			}
		}
		return nil
	})
}
