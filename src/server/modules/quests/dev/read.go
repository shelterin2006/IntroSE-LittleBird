package questdev

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"littlebird/server/modules/lessons/attempts"
)

type Snapshot struct {
	ContractVersion string      `json:"contractVersion"`
	Revision        int64       `json:"revision"`
	Quests          []Quest     `json:"quests"`
	Submission      *Submission `json:"submission,omitempty"`
	Grants          []Outcome   `json:"grants"`
	PendingRewards  []Outcome   `json:"pendingRewards"`
	Zones           []Zone      `json:"zones"`
}

type Quest struct {
	ID             string       `json:"id"`
	Title          string       `json:"title"`
	Status         string       `json:"status"`
	LockReason     string       `json:"lockReason,omitempty"`
	AllowedActions []string     `json:"allowedActions"`
	Checkpoints    []Checkpoint `json:"checkpoints"`
}

type Checkpoint struct {
	ID                    string   `json:"id"`
	Title                 string   `json:"title"`
	LessonID              string   `json:"lessonId"`
	Status                string   `json:"status"`
	LockReason            string   `json:"lockReason,omitempty"`
	AllowedActions        []string `json:"allowedActions"`
	MinimumCorrectPercent int      `json:"minimumCorrectPercent,omitempty"`
	AbandonAttemptID      string   `json:"abandonAttemptId,omitempty"`
}

type Submission struct {
	QuestID      string `json:"questId"`
	CheckpointID string `json:"checkpointId"`
	AttemptID    string `json:"attemptId"`
	Status       string `json:"status"`
}

type checkpointRecord struct {
	Checkpoint
	questID, questTitle, prerequisiteTitle          string
	ruleVersion, minimumCorrectPercent              int
	replayAllowed, published, prerequisiteSatisfied bool
	completed                                       bool
	activeAttempt, reviewAttempt                    string
}

const checkpointsSQL = `SELECT q.id, q.title, c.id, c.title, c.lesson_id::text,
	c.rule_version, c.minimum_correct_percent, c.replay_allowed,
	CASE WHEN $4::boolean THEN EXISTS (SELECT 1 FROM public.lessons l JOIN public.fg04_lesson_manifests m
		ON m.lesson_id = l.id AND m.content_version = l.version
		WHERE l.id = c.lesson_id AND l.status = 'published') ELSE COALESCE(v.published, false) END,
	COALESCE(prerequisite.title, ''),
	c.prerequisite_id IS NULL OR EXISTS (
		SELECT 1 FROM fg07_dev.bindings b JOIN fg07_dev.evaluations e USING (attempt_id)
		WHERE b.owner_id = t.owner_id AND b.quest_id = c.quest_id
			AND b.checkpoint_id = c.prerequisite_id AND e.qualified),
	COALESCE(history.completed, false), COALESCE(history.active_attempt, ''),
	COALESCE(history.review_attempt, ''), COALESCE(history.abandon_attempt, '')
	FROM fg07_dev.assignments t JOIN fg07_dev.quests q ON q.id = t.quest_id
	JOIN fg07_dev.checkpoints c ON c.quest_id = q.id
	LEFT JOIN fg07_dev.activity_visibility v
		ON v.owner_id = t.owner_id AND v.quest_id = c.quest_id AND v.checkpoint_id = c.id
	LEFT JOIN fg07_dev.checkpoints prerequisite
		ON prerequisite.quest_id = c.quest_id AND prerequisite.id = c.prerequisite_id
	LEFT JOIN LATERAL (
		SELECT bool_or(e.qualified) AS completed,
			max(b.attempt_id::text) FILTER (WHERE b.active) AS active_attempt,
			max(b.attempt_id::text) FILTER (WHERE b.active AND i.attempt_id IS NULL) AS abandon_attempt,
			(array_agg(b.attempt_id::text ORDER BY i.recorded_order DESC, b.attempt_id DESC)
				FILTER (WHERE e.attempt_id IS NOT NULL))[1] AS review_attempt
		FROM fg07_dev.bindings b LEFT JOIN fg07_dev.intents i USING (attempt_id)
		LEFT JOIN fg07_dev.evaluations e USING (attempt_id)
		WHERE b.owner_id = t.owner_id AND b.quest_id = c.quest_id AND b.checkpoint_id = c.id
	) history ON true
	WHERE t.owner_id = $1 AND ($2 = '' OR q.id = $2) AND ($3 = '' OR c.id = $3)
	ORDER BY q.position, c.position`

func scanCheckpoint(row pgx.Row) (checkpointRecord, error) {
	var checkpoint checkpointRecord
	err := row.Scan(&checkpoint.questID, &checkpoint.questTitle, &checkpoint.ID, &checkpoint.Title,
		&checkpoint.LessonID, &checkpoint.ruleVersion, &checkpoint.minimumCorrectPercent,
		&checkpoint.replayAllowed, &checkpoint.published, &checkpoint.prerequisiteTitle,
		&checkpoint.prerequisiteSatisfied, &checkpoint.completed, &checkpoint.activeAttempt, &checkpoint.reviewAttempt, &checkpoint.AbandonAttemptID)
	return checkpoint, err
}

func (record checkpointRecord) project() Checkpoint {
	checkpoint := record.Checkpoint
	checkpoint.MinimumCorrectPercent = record.minimumCorrectPercent
	checkpoint.AllowedActions = []string{}
	switch {
	case !record.prerequisiteSatisfied:
		checkpoint.Status = "locked"
		checkpoint.LockReason = "Complete " + record.prerequisiteTitle + " first."
	case !record.published:
		checkpoint.Status = "locked"
		checkpoint.LockReason = "The linked activity is unavailable."
	case record.completed:
		checkpoint.Status = "completed"
	case record.activeAttempt != "":
		checkpoint.Status = "in_progress"
	default:
		checkpoint.Status = "available"
	}
	if checkpoint.Status == "locked" {
		return checkpoint
	}
	if record.activeAttempt != "" {
		checkpoint.AllowedActions = append(checkpoint.AllowedActions, "continue")
	}
	if record.reviewAttempt != "" {
		checkpoint.AllowedActions = append(checkpoint.AllowedActions, "review")
	}
	if record.activeAttempt == "" {
		switch {
		case !record.completed:
			checkpoint.AllowedActions = append(checkpoint.AllowedActions, "start")
		case record.replayAllowed:
			checkpoint.AllowedActions = append(checkpoint.AllowedActions, "replay")
		}
	}
	return checkpoint
}

func (s *Service) read(ctx context.Context, ownerID string, readScope scope) (Snapshot, error) {
	snapshot := Snapshot{ContractVersion: ContractVersion, Quests: []Quest{},
		Grants: []Outcome{}, PendingRewards: []Outcome{}, Zones: []Zone{}}
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{
		IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly,
	}, func(tx pgx.Tx) error {
		resolved, err := resolveScope(ctx, tx, ownerID, readScope)
		if err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT COALESCE((
			SELECT revision FROM fg07_dev.learner_revisions WHERE owner_id = $1
		), 0)`, ownerID).Scan(&snapshot.Revision); err != nil {
			return err
		}
		if err := readQuests(ctx, tx, ownerID, resolved, &snapshot); err != nil {
			return err
		}
		if snapshot.Submission, err = readSubmission(ctx, tx, ownerID, resolved); err != nil {
			return err
		}
		return readOutcomes(ctx, tx, ownerID, resolved, &snapshot)
	})
	return snapshot, err
}

func resolveScope(ctx context.Context, tx queryer, ownerID string, selected scope) (scope, error) {
	if selected.attemptID != "" {
		binding, err := findBinding(ctx, tx, ownerID, selected.attemptID)
		if err != nil {
			return scope{}, err
		}
		if binding == nil || (selected.questID != "" && selected.questID != binding.QuestID) ||
			(selected.checkpointID != "" && selected.checkpointID != binding.CheckpointID) {
			return scope{}, attempts.ErrNotFound
		}
		return scope{questID: binding.QuestID, checkpointID: binding.CheckpointID, attemptID: binding.AttemptID}, nil
	}
	if selected.checkpointID != "" {
		if selected.questID == "" {
			return scope{}, attempts.ErrNotFound
		}
		_, err := scanCheckpoint(tx.QueryRow(ctx, checkpointsSQL, ownerID, selected.questID, selected.checkpointID, false))
		if err != nil {
			return scope{}, dbNotFound(err)
		}
	}
	return selected, nil
}

func readQuests(ctx context.Context, tx pgx.Tx, ownerID string, selected scope, snapshot *Snapshot) error {
	rows, err := tx.Query(ctx, checkpointsSQL, ownerID, selected.questID, "", false)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		record, err := scanCheckpoint(rows)
		if err != nil {
			return err
		}
		if len(snapshot.Quests) == 0 || snapshot.Quests[len(snapshot.Quests)-1].ID != record.questID {
			snapshot.Quests = append(snapshot.Quests, Quest{ID: record.questID, Title: record.questTitle, AllowedActions: []string{}})
		}
		last := &snapshot.Quests[len(snapshot.Quests)-1]
		last.Checkpoints = append(last.Checkpoints, record.project())
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if selected.questID != "" && len(snapshot.Quests) == 0 {
		return attempts.ErrNotFound
	}
	for index := range snapshot.Quests {
		projectQuest(&snapshot.Quests[index])
	}
	return nil
}

func projectQuest(quest *Quest) {
	total, completed, locked := len(quest.Checkpoints), 0, 0
	inProgress := false
	var firstReason string
	for _, checkpoint := range quest.Checkpoints {
		switch checkpoint.Status {
		case "completed":
			completed++
		case "locked":
			locked++
			if firstReason == "" {
				firstReason = checkpoint.LockReason
			}
		case "in_progress":
			inProgress = true
		}
	}
	switch {
	case completed == total:
		quest.Status = "completed"
	case inProgress || completed > 0:
		quest.Status = "in_progress"
	case locked == total:
		quest.Status, quest.LockReason = "locked", firstReason
	default:
		quest.Status = "available"
	}
}

func readSubmission(ctx context.Context, tx queryer, ownerID string, selected scope) (*Submission, error) {
	submission := &Submission{}
	var qualified *bool
	err := tx.QueryRow(ctx, `SELECT b.quest_id, b.checkpoint_id, b.attempt_id::text, e.qualified
		FROM fg07_dev.bindings b LEFT JOIN fg07_dev.intents i USING (attempt_id)
		LEFT JOIN fg07_dev.evaluations e USING (attempt_id)
		WHERE b.owner_id = $1 AND ($2 = '' OR b.quest_id = $2) AND ($3 = '' OR b.checkpoint_id = $3)
			AND ($4 = '' OR b.attempt_id::text = $4) AND ($4 <> '' OR i.attempt_id IS NOT NULL)
		ORDER BY i.recorded_order DESC NULLS LAST, b.attempt_id DESC LIMIT 1`,
		ownerID, selected.questID, selected.checkpointID, selected.attemptID).
		Scan(&submission.QuestID, &submission.CheckpointID, &submission.AttemptID, &qualified)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	switch {
	case qualified == nil:
		submission.Status = "pending"
	case *qualified:
		submission.Status = "confirmed_complete"
	default:
		submission.Status = "confirmed_incomplete"
	}
	return submission, nil
}
