package questdev

import (
	"context"
	"errors"
	"net/http"
	"slices"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"littlebird/server/modules/lessons/attempts"
	lessonpersistence "littlebird/server/modules/lessons/persistence"
	"littlebird/server/shared/auth"
	"littlebird/server/shared/httpx"
)

const AdminActivationPath = "/admin/quests/activation"

const gradedLessons = `FROM public.lessons l
	JOIN public.fg04_lesson_manifests m ON m.lesson_id = l.id AND m.content_version = l.version
	WHERE l.status = 'published' AND jsonb_path_exists(m.payload, '$.lesson.groups[*].questions[0]')
		AND NOT EXISTS (SELECT 1 FROM public.practice_set_series s WHERE s.lesson_id = l.id)`

const prerequisiteLessons = gradedLessons + ` AND NOT EXISTS (SELECT 1 FROM fg07_dev.checkpoints c WHERE c.quest_id = $1 AND c.lesson_id = l.id)`

type activationLesson struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type prerequisiteOption struct {
	activationLesson
	Slug string `json:"slug"`
	Part int    `json:"part"`
}

type activationRuleView struct {
	LessonID              string `json:"lessonId"`
	MinimumCorrectPercent int    `json:"minimumCorrectPercent"`
}

func (r *activationRuleView) matches(expected *activationRuleInput) bool {
	if r == nil || expected == nil {
		return r == nil && expected == nil
	}
	return r.LessonID == expected.LessonID && r.MinimumCorrectPercent == *expected.MinimumCorrectPercent
}

type questCheckpointLesson struct {
	Title   string `json:"title"`
	Slug    string `json:"slug"`
	Part    int    `json:"part"`
	Version int    `json:"version"`
	Status  string `json:"status"`
}
type questCheckpointView struct {
	Lesson                *questCheckpointLesson `json:"lesson,omitempty"`
	Title                 string                 `json:"title"`
	LessonID              string                 `json:"lessonId"`
	MinimumCorrectPercent int                    `json:"minimumCorrectPercent"`
	ReplayAllowed         bool                   `json:"replayAllowed"`
}

type questActivationRule struct {
	Status              string                `json:"status"`
	Version             int                   `json:"version"`
	Checkpoints         []questCheckpointView `json:"checkpoints"`
	RewardTitle         string                `json:"rewardTitle"`
	QuestID             string                `json:"questId"`
	QuestTitle          string                `json:"questTitle"`
	Rule                *activationRuleView   `json:"rule"`
	CheckpointLessonIDs []string              `json:"checkpointLessonIds"`
}

func (q questActivationRule) matches(d questDefinition) bool {
	return q.QuestTitle == d.Title && q.RewardTitle == d.RewardTitle &&
		q.Rule != nil && q.Rule.LessonID == d.Rule.LessonID && q.Rule.MinimumCorrectPercent == *d.Rule.MinimumCorrectPercent &&
		slices.EqualFunc(q.Checkpoints, d.Checkpoints, func(saved questCheckpointView, input questCheckpointInput) bool {
			return saved.Title == input.Title && saved.LessonID == input.LessonID &&
				saved.MinimumCorrectPercent == *input.MinimumCorrectPercent && saved.ReplayAllowed == input.ReplayAllowed
		})
}

type activationEditor struct {
	Quests  []questActivationRule `json:"quests"`
	Lessons []prerequisiteOption  `json:"lessons"`
}

type activationRuleInput struct {
	LessonID              string `json:"lessonId"`
	MinimumCorrectPercent *int   `json:"minimumCorrectPercent"`
}

func (rule activationRuleInput) valid() bool {
	return uuidPattern.MatchString(rule.LessonID) && rule.MinimumCorrectPercent != nil &&
		*rule.MinimumCorrectPercent >= 0 && *rule.MinimumCorrectPercent <= 100
}

func (s *Service) RegisterActivationAdmin(router chi.Router, recheck func(*http.Request, pgx.Tx) error) {
	s.registerQuestManagement(router, recheck)
	router.Get("/api/v1"+AdminActivationPath, httpx.HandlerFunc(s.readActivationEditorHTTP).ServeHTTP)
	router.Put("/api/v1"+AdminActivationPath, httpx.HandlerFunc(func(w http.ResponseWriter, r *http.Request) error {
		var body struct {
			QuestID         string               `json:"questId"`
			Rule            activationRuleInput  `json:"rule"`
			Expected        *activationRuleInput `json:"expected"`
			ExpectedVersion *int                 `json:"expectedVersion"`
		}
		if err := httpx.DecodeJSON(w, r, &body); err != nil {
			return err
		}
		if !referencePattern.MatchString(body.QuestID) || !body.Rule.valid() || (body.Expected != nil && !body.Expected.valid()) {
			return httpx.NewError(http.StatusBadRequest, "INVALID_QUEST_ACTIVATION",
				"Choose a prerequisite lesson and a whole-number score from 0 to 100.", nil)
		}
		ctx := r.Context()
		err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
			if err := recheck(r, tx); err != nil {
				return err
			}
			quest, err := lockQuest(ctx, tx, body.QuestID)
			if err != nil {
				return err
			}
			if quest.Status != publishedQuest || (body.ExpectedVersion != nil && quest.Version != *body.ExpectedVersion) {
				return questChanged()
			}
			var candidate string
			err = tx.QueryRow(ctx, `SELECT l.id::text `+prerequisiteLessons+
				` AND l.id = $2 FOR SHARE OF l, m`, body.QuestID, body.Rule.LessonID).Scan(&candidate)
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.NewError(http.StatusBadRequest, "INVALID_QUEST_LESSON",
					"Choose an available, published lesson with graded questions.", nil)
			}
			if err != nil {
				return err
			}
			// The locked quest row serializes authoring with activation and archival.
			// Retain the previous-rule comparison for clients using the original contract.
			if !quest.Rule.matches(body.Expected) {
				return httpx.NewError(http.StatusConflict, "QUEST_ACTIVATION_CHANGED",
					"The activation rule changed. Reload it before saving.", nil)
			}
			if err := writeActivationRule(ctx, tx, body.QuestID, body.Rule); err != nil {
				return err
			}
			body.Rule.LessonID = candidate
			_, err = tx.Exec(ctx, `UPDATE fg07_dev.quests SET version = version + 1 WHERE id = $1`, body.QuestID)
			return err
		})
		if err != nil {
			return err
		}
		httpx.WriteData(w, http.StatusOK, activationRuleView{LessonID: body.Rule.LessonID, MinimumCorrectPercent: *body.Rule.MinimumCorrectPercent})
		return nil
	}).ServeHTTP)
}

func (s *Service) readActivationEditorHTTP(w http.ResponseWriter, r *http.Request) error {
	editor, err := s.readActivationEditor(r.Context())
	if err != nil {
		return err
	}
	httpx.WriteData(w, http.StatusOK, editor)
	return nil
}

var activationReadOptions = pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}

const questEditorSQL = `SELECT q.id, q.title, q.status, q.version,
	rule.prerequisite_lesson_id::text, rule.minimum_correct_percent,
	ARRAY(SELECT c.lesson_id::text FROM fg07_dev.checkpoints c WHERE c.quest_id = q.id ORDER BY c.position),
	coalesce((SELECT jsonb_agg(jsonb_build_object('title', c.title, 'lessonId', c.lesson_id,
		'minimumCorrectPercent', c.minimum_correct_percent, 'replayAllowed', c.replay_allowed,
		'lesson', jsonb_build_object('title', l.title, 'slug', l.slug, 'part', l.toeic_part,
			'version', l.version, 'status', l.status)) ORDER BY c.position)
		FROM fg07_dev.checkpoints c JOIN public.lessons l ON l.id = c.lesson_id WHERE c.quest_id = q.id), '[]'::jsonb),
	coalesce((SELECT o.title FROM fg07_dev.outcome_rules o WHERE o.quest_id = q.id AND o.kind = 'reward'
		ORDER BY o.id LIMIT 1), '')
	FROM fg07_dev.quests q LEFT JOIN fg07_dev.activation_rules rule ON rule.quest_id = q.id`

func scanQuestEditor(row pgx.Row) (questActivationRule, error) {
	var quest questActivationRule
	var lessonID *string
	var score *int
	err := row.Scan(&quest.QuestID, &quest.QuestTitle, &quest.Status, &quest.Version, &lessonID,
		&score, &quest.CheckpointLessonIDs, &quest.Checkpoints, &quest.RewardTitle)
	if err == nil && lessonID != nil && score != nil {
		quest.Rule = &activationRuleView{LessonID: *lessonID, MinimumCorrectPercent: *score}
	}
	return quest, err
}

func (s *Service) readActivationEditor(ctx context.Context) (activationEditor, error) {
	editor := activationEditor{Quests: []questActivationRule{}, Lessons: []prerequisiteOption{}}
	err := pgx.BeginTxFunc(ctx, s.pool, activationReadOptions, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, questEditorSQL+` ORDER BY q.position`)
		if err != nil {
			return err
		}
		editor.Quests, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (questActivationRule, error) {
			return scanQuestEditor(row)
		})
		if err != nil {
			return err
		}
		rows, err = tx.Query(ctx, `SELECT l.id::text, l.title, l.slug, l.toeic_part `+gradedLessons+
			` ORDER BY l.toeic_part, l.title, l.slug`)
		if err != nil {
			return err
		}
		editor.Lessons, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (prerequisiteOption, error) {
			var lesson prerequisiteOption
			err := row.Scan(&lesson.ID, &lesson.Title, &lesson.Slug, &lesson.Part)
			return lesson, err
		})
		return err
	})
	return editor, err
}

type activationScore struct {
	CorrectCount int `json:"correctCount"`
	TotalCount   int `json:"totalCount"`
}

type activationRequirement struct {
	QuestID               string            `json:"questId"`
	QuestTitle            string            `json:"questTitle"`
	MinimumCorrectPercent int               `json:"minimumCorrectPercent"`
	Lesson                *activationLesson `json:"lesson,omitempty"`
	BestScore             *activationScore  `json:"bestScore,omitempty"`
	Qualified             bool              `json:"qualified"`
}

func (s *Service) readActivationRequirementHTTP(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.FromContext(r.Context())
	requirement, err := s.readActivationRequirement(r.Context(), principal.UserID)
	if err != nil {
		return err
	}
	httpx.WriteData(w, http.StatusOK, requirement)
	return nil
}

type questRequirementList struct {
	AssignedQuestIDs []string                `json:"assignedQuestIds"`
	Requirements     []activationRequirement `json:"requirements"`
}

func (s *Service) readActivationRequirement(ctx context.Context, ownerID string) (questRequirementList, error) {
	list := questRequirementList{Requirements: []activationRequirement{}}
	err := pgx.BeginTxFunc(ctx, s.pool, activationReadOptions, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT ARRAY(SELECT quest_id FROM fg07_dev.assignments WHERE owner_id = $1)`,
			ownerID).Scan(&list.AssignedQuestIDs); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT q.id, q.title, rule.minimum_correct_percent, rule.prerequisite_lesson_id::text,
			coalesce(best.correct_count, 0), coalesce(best.total_count, 0)
			FROM fg07_dev.activation_rules rule JOIN fg07_dev.quests q ON q.id = rule.quest_id
			LEFT JOIN LATERAL (
				SELECT r.correct_count, r.total_count FROM public.lesson_attempts a
				JOIN public.attempt_results r ON r.attempt_id = a.id
				WHERE a.owner_id = $1 AND a.target_id = rule.prerequisite_lesson_id
					AND a.kind = 'lesson' AND a.status = 'submitted'
				ORDER BY r.correct_count::numeric / r.total_count DESC, r.created_at DESC, a.id
				LIMIT 1
			) best ON true
			WHERE q.status = 'published'
				AND NOT EXISTS (SELECT 1 FROM fg07_dev.assignments WHERE owner_id = $1 AND quest_id = q.id)
			ORDER BY q.position`, ownerID)
		if err != nil {
			return err
		}
		type pendingRule struct {
			view     activationRequirement
			lessonID string
		}
		pending, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (pendingRule, error) {
			var rule pendingRule
			var score activationScore
			err := row.Scan(&rule.view.QuestID, &rule.view.QuestTitle, &rule.view.MinimumCorrectPercent,
				&rule.lessonID, &score.CorrectCount, &score.TotalCount)
			if score.TotalCount > 0 {
				rule.view.BestScore = &score
				rule.view.Qualified = int64(score.CorrectCount)*100 >= int64(rule.view.MinimumCorrectPercent)*int64(score.TotalCount)
			}
			return rule, err
		})
		if err != nil {
			return err
		}
		for _, rule := range pending {
			lesson, err := lessonpersistence.ReadAuthorizedLesson(ctx, tx, ownerID, rule.lessonID, false)
			switch {
			case err == nil:
				if len(lesson.Groups) > 0 {
					rule.view.Lesson = &activationLesson{ID: lesson.ID, Title: lesson.Title}
				}
			case !errors.Is(err, attempts.ErrNotFound) && !errors.Is(err, attempts.ErrMapLocked):
				return err
			}
			list.Requirements = append(list.Requirements, rule.view)
		}
		return nil
	})
	return list, err
}

func (s *Service) readCheckpointLessonHTTP(w http.ResponseWriter, r *http.Request) error {
	lessonID := chi.URLParam(r, "lessonID")
	if !uuidPattern.MatchString(lessonID) {
		return mapError(attempts.ErrNotFound)
	}
	principal, _ := auth.FromContext(r.Context())
	var checkpoint bool
	err := s.pool.QueryRow(r.Context(), `SELECT EXISTS (
		SELECT 1 FROM fg07_dev.assignments a JOIN fg07_dev.checkpoints c USING (quest_id)
		WHERE a.owner_id = $1 AND c.lesson_id = $2 AND NOT EXISTS (
			SELECT 1 FROM fg07_dev.bindings b JOIN fg07_dev.evaluations e USING (attempt_id)
			WHERE b.owner_id = a.owner_id AND b.quest_id = c.quest_id AND b.checkpoint_id = c.id AND e.qualified
		)
	)`, principal.UserID, lessonID).Scan(&checkpoint)
	if err != nil {
		return err
	}
	httpx.WriteData(w, http.StatusOK, struct {
		Checkpoint bool `json:"checkpoint"`
	}{checkpoint})
	return nil
}
