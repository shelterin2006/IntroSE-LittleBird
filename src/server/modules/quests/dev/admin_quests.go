package questdev

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"littlebird/server/shared/httpx"
)

const AdminQuestPath = "/admin/quests"

const (
	draftQuest     = "draft"
	publishedQuest = "published"
	archivedQuest  = "archived"
)

type questCheckpointInput struct {
	Title string `json:"title"`
	activationRuleInput
	ReplayAllowed bool `json:"replayAllowed"`
}

type questDefinition struct {
	Title       string                 `json:"title"`
	Rule        activationRuleInput    `json:"rule"`
	Checkpoints []questCheckpointInput `json:"checkpoints"`
	RewardTitle string                 `json:"rewardTitle"`
}

func (d *questDefinition) normalize() ([]string, error) {
	d.Title = strings.TrimSpace(d.Title)
	d.RewardTitle = strings.TrimSpace(d.RewardTitle)
	if !validQuestTitle(d.Title) || utf8.RuneCountInString(d.RewardTitle) > 200 ||
		strings.ContainsRune(d.RewardTitle, 0) || !d.Rule.valid() || len(d.Checkpoints) < 1 || len(d.Checkpoints) > 10 {
		return nil, invalidQuest()
	}
	lessons := []string{d.Rule.LessonID}
	for i := range d.Checkpoints {
		checkpoint := &d.Checkpoints[i]
		checkpoint.Title = strings.TrimSpace(checkpoint.Title)
		if !validQuestTitle(checkpoint.Title) || !checkpoint.valid() || *checkpoint.MinimumCorrectPercent == 0 ||
			slices.Contains(lessons, checkpoint.LessonID) {
			return nil, invalidQuest()
		}
		lessons = append(lessons, checkpoint.LessonID)
	}
	slices.Sort(lessons)
	return lessons, nil
}

func validQuestTitle(title string) bool {
	return title != "" && utf8.RuneCountInString(title) <= 200 && !strings.ContainsRune(title, 0)
}

func invalidQuest() error {
	return httpx.NewError(http.StatusBadRequest, "INVALID_QUEST", "Enter a title and 1–10 checkpoints with distinct graded lessons and valid scores.", nil)
}

func unavailableQuestLesson() error {
	return httpx.NewError(http.StatusBadRequest, "INVALID_QUEST_LESSON", "Choose available, published lessons with graded questions.", nil)
}

func questChanged() error {
	return httpx.NewError(http.StatusConflict, "QUEST_CHANGED", "The quest changed. Reload it before saving.", nil)
}

func (s *Service) registerQuestManagement(router chi.Router, recheck func(*http.Request, pgx.Tx) error) {
	path := "/api/v1" + AdminQuestPath
	router.Post(path, httpx.HandlerFunc(func(w http.ResponseWriter, r *http.Request) error {
		var body struct {
			QuestID string `json:"questId"`
			questDefinition
		}
		if err := httpx.DecodeJSON(w, r, &body); err != nil {
			return err
		}
		if !uuidPattern.MatchString(body.QuestID) {
			return invalidQuest()
		}
		lessonIDs, err := body.normalize()
		if err != nil {
			return err
		}
		result := http.StatusCreated
		err = pgx.BeginFunc(r.Context(), s.pool, func(tx pgx.Tx) error {
			if err := recheck(r, tx); err != nil {
				return err
			}
			tag, err := tx.Exec(r.Context(), `INSERT INTO fg07_dev.quests (id, title, position, status)
				VALUES ($1, $2, nextval('fg07_dev.quest_position'), 'draft') ON CONFLICT (id) DO NOTHING`,
				body.QuestID, body.Title)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				existing, err := lockQuest(r.Context(), tx, body.QuestID)
				if err != nil {
					return err
				}
				if existing.Status != draftQuest || existing.Version != 1 || !existing.matches(body.questDefinition) {
					return questChanged()
				}
				result = http.StatusOK
				return nil
			}
			return writeQuestDefinition(r.Context(), tx, body.QuestID, body.questDefinition, lessonIDs)
		})
		if err != nil {
			return err
		}
		httpx.WriteData(w, result, questMutation{QuestID: body.QuestID, Status: draftQuest, Version: 1})
		return nil
	}).ServeHTTP)

	router.Put(path+"/{questID}", s.questMutationHandler(recheck, draftQuest, draftQuest))
	router.Post(path+"/{questID}/publish", s.questMutationHandler(recheck, draftQuest, publishedQuest))
	router.Post(path+"/{questID}/archive", s.questMutationHandler(recheck, publishedQuest, archivedQuest))
}

type questMutation struct {
	QuestID string `json:"questId"`
	Status  string `json:"status"`
	Version int    `json:"version"`
}

func (s *Service) questMutationHandler(recheck func(*http.Request, pgx.Tx) error, from, to string) http.HandlerFunc {
	return httpx.HandlerFunc(func(w http.ResponseWriter, r *http.Request) error {
		questID := chi.URLParam(r, "questID")
		if !referencePattern.MatchString(questID) {
			return questNotFound()
		}
		var version int
		var definition questDefinition
		var lessonIDs []string
		if to == draftQuest {
			var body struct {
				Version int `json:"version"`
				questDefinition
			}
			if err := httpx.DecodeJSON(w, r, &body); err != nil {
				return err
			}
			var err error
			lessonIDs, err = body.normalize()
			if err != nil {
				return err
			}
			version, definition = body.Version, body.questDefinition
		} else {
			var body struct {
				Version int `json:"version"`
			}
			if err := httpx.DecodeJSON(w, r, &body); err != nil {
				return err
			}
			version = body.Version
		}
		if version < 1 {
			return invalidQuest()
		}
		ctx := r.Context()
		err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
			if err := recheck(r, tx); err != nil {
				return err
			}
			current, err := lockQuest(ctx, tx, questID)
			if err != nil {
				return err
			}
			if current.Status != from || current.Version != version {
				return questChanged()
			}
			switch to {
			case draftQuest:
				if err := writeQuestDefinition(ctx, tx, questID, definition, lessonIDs); err != nil {
					return err
				}
			case publishedQuest:
				if current.Rule == nil {
					return invalidQuest()
				}
				ids := append([]string{current.Rule.LessonID}, current.CheckpointLessonIDs...)
				slices.Sort(ids)
				if err := lockQuestLessons(ctx, tx, ids); err != nil {
					return err
				}
			}
			_, err = tx.Exec(ctx, `UPDATE fg07_dev.quests SET status = $2, version = version + 1 WHERE id = $1`, questID, to)
			return err
		})
		if err != nil {
			return err
		}
		httpx.WriteData(w, http.StatusOK, questMutation{QuestID: questID, Status: to, Version: version + 1})
		return nil
	}).ServeHTTP
}

func questNotFound() error {
	return httpx.NewError(http.StatusNotFound, "QUEST_NOT_FOUND", "Quest not found.", nil)
}

func lockQuest(ctx context.Context, tx pgx.Tx, questID string) (questActivationRule, error) {
	var id string
	err := tx.QueryRow(ctx, `SELECT id FROM fg07_dev.quests WHERE id = $1 FOR UPDATE`, questID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return questActivationRule{}, questNotFound()
	}
	if err != nil {
		return questActivationRule{}, err
	}
	quest, err := scanQuestEditor(tx.QueryRow(ctx, questEditorSQL+` WHERE q.id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return questActivationRule{}, questNotFound()
	}
	return quest, err
}

func lockQuestLessons(ctx context.Context, tx pgx.Tx, lessonIDs []string) error {
	rows, err := tx.Query(ctx, `SELECT l.id::text `+gradedLessons+
		` AND l.id = ANY($1::uuid[]) ORDER BY l.id FOR SHARE OF l, m`, lessonIDs)
	if err != nil {
		return err
	}
	locked, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err == nil && len(locked) != len(lessonIDs) {
		return unavailableQuestLesson()
	}
	return err
}

func writeQuestDefinition(ctx context.Context, tx pgx.Tx, questID string, d questDefinition, lessonIDs []string) error {
	if err := lockQuestLessons(ctx, tx, lessonIDs); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE fg07_dev.quests SET title = $2 WHERE id = $1`, questID, d.Title); err != nil {
		return err
	}
	if err := writeActivationRule(ctx, tx, questID, d.Rule); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM fg07_dev.outcome_rules WHERE quest_id = $1`, questID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM fg07_dev.checkpoints WHERE quest_id = $1`, questID); err != nil {
		return err
	}
	var previousID *string
	var previousPosition *int
	for i, checkpoint := range d.Checkpoints {
		position := i + 1
		id := fmt.Sprintf("checkpoint-%d", position)
		if _, err := tx.Exec(ctx, `INSERT INTO fg07_dev.checkpoints
			(quest_id, id, title, position, prerequisite_id, prerequisite_position, lesson_id,
			rule_version, minimum_correct_percent, replay_allowed)
			VALUES ($1, $2, $3, $4, $5, $6, $7, 1, $8, $9)`, questID, id, checkpoint.Title, position,
			previousID, previousPosition, checkpoint.LessonID, *checkpoint.MinimumCorrectPercent, checkpoint.ReplayAllowed); err != nil {
			return err
		}
		previousID, previousPosition = &id, &position
	}
	if d.RewardTitle != "" {
		_, err := tx.Exec(ctx, `INSERT INTO fg07_dev.outcome_rules (quest_id, checkpoint_id, kind, id, title, delay_seconds)
			VALUES ($1, $2, 'reward', $1, $3, 0)`, questID, *previousID, d.RewardTitle)
		return err
	}
	return nil
}

func writeActivationRule(ctx context.Context, tx pgx.Tx, questID string, rule activationRuleInput) error {
	_, err := tx.Exec(ctx, `INSERT INTO fg07_dev.activation_rules (quest_id, prerequisite_lesson_id, minimum_correct_percent)
		VALUES ($1, $2, $3) ON CONFLICT (quest_id) DO UPDATE SET
		prerequisite_lesson_id = excluded.prerequisite_lesson_id, minimum_correct_percent = excluded.minimum_correct_percent`,
		questID, rule.LessonID, *rule.MinimumCorrectPercent)
	return err
}
