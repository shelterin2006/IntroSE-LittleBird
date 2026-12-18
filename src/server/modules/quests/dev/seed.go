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

type SampleQuest string

const (
	DispatchTraining SampleQuest = "dispatch-training"
	SignalCheck      SampleQuest = "signal-check"
	RoutePatrol      SampleQuest = "route-patrol"
)

type sampleCheckpoint struct{ ID, Title string }

type sampleOutcome struct {
	Kind, ID, Title string
	LockReason      *string
	DelaySeconds    int
}

type sampleQuest struct {
	ID, Title   string
	Position    int
	Checkpoints [2]sampleCheckpoint
	Outcomes    []sampleOutcome
}

var sampleQuests = map[SampleQuest]sampleQuest{
	DispatchTraining: {
		ID: seedQuestID, Title: "Dispatch training", Position: 1,
		Checkpoints: [2]sampleCheckpoint{{seedCheckpoint1, "First briefing"}, {seedCheckpoint2, "Field practice"}},
		Outcomes: []sampleOutcome{
			{Kind: "reward", ID: seedRewardID, Title: "Dispatch badge", DelaySeconds: 2},
			zoneOutcome(seedZoneID, "Practice grounds", "Complete Field practice first."),
		},
	},
	SignalCheck: {
		ID: "signal-check", Title: "Signal Check", Position: 2,
		Checkpoints: [2]sampleCheckpoint{{"read-signal", "Read the signal"}, {"confirm-message", "Confirm the message"}},
		Outcomes:    []sampleOutcome{{Kind: "reward", ID: "signal-badge", Title: "Signal badge", DelaySeconds: 2}},
	},
	RoutePatrol: {
		ID: "route-patrol", Title: "Route Patrol", Position: 3,
		Checkpoints: [2]sampleCheckpoint{{"read-route", "Read the route"}, {"patrol-report", "File the patrol report"}},
		Outcomes:    []sampleOutcome{zoneOutcome("patrol-grounds", "Patrol grounds", "Complete the patrol report first.")},
	},
}

func zoneOutcome(id, title, reason string) sampleOutcome {
	return sampleOutcome{Kind: "zone", ID: id, Title: title, LockReason: &reason, DelaySeconds: 4}
}

type ActivationRule struct {
	PrerequisiteLessonID  string
	MinimumCorrectPercent int
}

type AutomaticQuest struct {
	Sample              SampleQuest
	CheckpointLessonIDs [2]string
	Activation          ActivationRule
}

// Seed installs a deterministic local catalog and assigns it to existing learners.
func Seed(ctx context.Context, pool *pgxpool.Pool, learnerEmails []string) error {
	return SeedForLessons(ctx, pool, learnerEmails, [2]string{seedLesson1, seedLesson2})
}

func SeedForLessons(ctx context.Context, pool *pgxpool.Pool, learnerEmails []string, lessonIDs [2]string) error {
	emails := make([]string, len(learnerEmails))
	for index, email := range learnerEmails {
		emails[index] = strings.TrimSpace(strings.ToLower(email))
	}
	slices.Sort(emails)
	emails = slices.Compact(emails)
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := seedSample(ctx, tx, sampleQuests[DispatchTraining], lessonIDs, false); err != nil {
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
			if err := assignQuest(ctx, tx, ownerID, seedQuestID); err != nil {
				return err
			}
		}
		return nil
	})
}

func SeedAutomaticQuest(ctx context.Context, pool *pgxpool.Pool, lessonIDs [2]string, rule ActivationRule) error {
	return SeedAutomaticQuests(ctx, pool, []AutomaticQuest{{DispatchTraining, lessonIDs, rule}})
}

// SeedAutomaticQuests provisions the selected samples and activation rules atomically.
func SeedAutomaticQuests(ctx context.Context, pool *pgxpool.Pool, catalog []AutomaticQuest) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		for _, entry := range catalog {
			quest, ok := sampleQuests[entry.Sample]
			if !ok {
				return fmt.Errorf("unknown FG07 sample %q", entry.Sample)
			}
			rule := entry.Activation
			lessonIDs := entry.CheckpointLessonIDs
			if !uuidPattern.MatchString(rule.PrerequisiteLessonID) ||
				strings.EqualFold(rule.PrerequisiteLessonID, lessonIDs[0]) || strings.EqualFold(rule.PrerequisiteLessonID, lessonIDs[1]) {
				return errors.New("FG07 requires a separate prerequisite lesson UUID")
			}
			if rule.MinimumCorrectPercent < 0 || rule.MinimumCorrectPercent > 100 {
				return errors.New("FG07 prerequisite score must be between 0 and 100")
			}
			if err := seedSample(ctx, tx, quest, lessonIDs, true); err != nil {
				return err
			}
			var prerequisite string
			err := tx.QueryRow(ctx, `SELECT l.id::text `+prerequisiteLessons+
				` AND l.id = $2 FOR SHARE OF l, m`, quest.ID, rule.PrerequisiteLessonID).Scan(&prerequisite)
			if errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("FG07 prerequisite %s must be a published graded lesson", rule.PrerequisiteLessonID)
			}
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO fg07_dev.activation_rules
				(quest_id, prerequisite_lesson_id, minimum_correct_percent)
				VALUES ($1, $2, $3)
				ON CONFLICT (quest_id) DO UPDATE SET
					prerequisite_lesson_id = EXCLUDED.prerequisite_lesson_id,
					minimum_correct_percent = EXCLUDED.minimum_correct_percent`,
				quest.ID, prerequisite, rule.MinimumCorrectPercent); err != nil {
				return err
			}
		}
		return nil
	})
}

func seedSample(ctx context.Context, tx pgx.Tx, quest sampleQuest, lessonIDs [2]string, requireGraded bool) error {
	if !uuidPattern.MatchString(lessonIDs[0]) || !uuidPattern.MatchString(lessonIDs[1]) || strings.EqualFold(lessonIDs[0], lessonIDs[1]) {
		return errors.New("FG07 requires two distinct lesson UUIDs")
	}
	for _, lessonID := range lessonIDs {
		var publishedID string
		err := tx.QueryRow(ctx, `SELECT l.id::text FROM public.lessons l
			JOIN public.fg04_lesson_manifests m ON m.lesson_id = l.id AND m.content_version = l.version
			WHERE l.id = $1 AND l.status = 'published' AND (NOT $2::boolean OR (
				jsonb_path_exists(m.payload, '$.lesson.groups[*].questions[0]')
				AND NOT EXISTS (SELECT 1 FROM public.practice_set_series s WHERE s.lesson_id = l.id)
			)) FOR SHARE OF l, m`, lessonID, requireGraded).Scan(&publishedID)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("FG07 checkpoint lesson %s is unavailable or has no suitable current manifest", lessonID)
		}
		if err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `INSERT INTO fg07_dev.quests (id, title, position)
		VALUES ($1, $2, $3) ON CONFLICT (id) DO NOTHING`, quest.ID, quest.Title, quest.Position); err != nil {
		return err
	}
	first, second := quest.Checkpoints[0], quest.Checkpoints[1]
	if _, err := tx.Exec(ctx, `INSERT INTO fg07_dev.checkpoints
		(quest_id, id, title, position, prerequisite_id, prerequisite_position,
		 lesson_id, rule_version, minimum_correct_percent, replay_allowed)
		VALUES ($1, $2, $3, 1, NULL, NULL, $4, 1, 100, true),
		       ($1, $5, $6, 2, $2, 1, $7, 1, 100, false)
		ON CONFLICT (quest_id, id) DO NOTHING`, quest.ID, first.ID, first.Title, lessonIDs[0], second.ID, second.Title, lessonIDs[1]); err != nil {
		return err
	}
	var sameCatalog bool
	if err := tx.QueryRow(ctx, `SELECT count(*) = 2 FROM fg07_dev.checkpoints
		WHERE quest_id = $1 AND ((id = $2 AND lesson_id = $3) OR (id = $4 AND lesson_id = $5))`,
		quest.ID, first.ID, lessonIDs[0], second.ID, lessonIDs[1]).Scan(&sameCatalog); err != nil {
		return err
	}
	if !sameCatalog {
		return fmt.Errorf("the FG07 catalog for %s already uses different lesson IDs", quest.Title)
	}
	for _, outcome := range quest.Outcomes {
		if _, err := tx.Exec(ctx, `INSERT INTO fg07_dev.outcome_rules
			(quest_id, checkpoint_id, kind, id, title, lock_reason, delay_seconds)
			VALUES ($1, $2, $3, $4, $5, $6, $7) ON CONFLICT (kind, id) DO NOTHING`, quest.ID,
			second.ID, outcome.Kind, outcome.ID, outcome.Title, outcome.LockReason, outcome.DelaySeconds); err != nil {
			return err
		}
	}
	return nil
}
