package questdev

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/grading"
	lessonpostgres "littlebird/server/modules/lessons/persistence/postgres"
)

type Service struct {
	pool     *pgxpool.Pool
	attempts *attempts.Service
	now      func() time.Time
}

func New(pool *pgxpool.Pool) *Service {
	return &Service{
		pool: pool,
		attempts: attempts.NewService(lessonpostgres.NewStore(pool), lessonpostgres.UUIDGenerator{},
			lessonpostgres.Clock{}, attempts.WithGrader(grading.Grade)),
		now: time.Now,
	}
}

type launchRequest struct {
	Action      string `json:"action"`
	OperationID string `json:"operationId"`
}

type Target struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}

type LaunchResult struct {
	Binding
	Target Target `json:"target"`
}

func (s *Service) launch(ctx context.Context, ownerID, questID, checkpointID string, request launchRequest) (LaunchResult, error) {
	result := LaunchResult{Binding: Binding{ContractVersion: ContractVersion, QuestID: questID, CheckpointID: checkpointID}}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := lockOwner(ctx, tx, ownerID); err != nil {
			return err
		}
		checkpoint, err := scanCheckpoint(tx.QueryRow(ctx, checkpointsSQL, ownerID, questID, checkpointID, true))
		if err != nil {
			return dbNotFound(err)
		}
		if !checkpoint.prerequisiteSatisfied || !checkpoint.published {
			return attempts.ErrConflict
		}
		if request.OperationID != "" {
			boundID, err := priorLaunch(ctx, tx, ownerID, questID, checkpointID, request)
			if err != nil {
				return err
			}
			if boundID != "" {
				result.AttemptID = boundID
				return nil
			}
		}
		if !slices.Contains(checkpoint.project().AllowedActions, request.Action) {
			return attempts.ErrConflict
		}
		switch request.Action {
		case "continue":
			result.AttemptID = checkpoint.activeAttempt
		case "review":
			result.AttemptID = checkpoint.reviewAttempt
		case "start", "replay":
			result.AttemptID, err = startAndBind(ctx, tx, ownerID, checkpoint, request)
		default:
			return attempts.ErrConflict
		}
		return err
	})
	result.Target = Target{Kind: "attempt", ID: result.AttemptID}
	return result, err
}

func priorLaunch(ctx context.Context, tx queryer, ownerID, questID, checkpointID string, request launchRequest) (string, error) {
	var attemptID string
	var sameRequest bool
	err := tx.QueryRow(ctx, `SELECT b.attempt_id::text,
		b.quest_id = $3 AND b.checkpoint_id = $4 AND b.action = $5 AND b.abandoned_at IS NULL
		FROM fg07_dev.launch_operations op JOIN fg07_dev.bindings b USING (owner_id, attempt_id)
		WHERE op.owner_id = $1 AND op.operation_id = $2`,
		ownerID, request.OperationID, questID, checkpointID, request.Action).Scan(&attemptID, &sameRequest)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err == nil && !sameRequest {
		return "", attempts.ErrConflict
	}
	return attemptID, err
}

func startAndBind(ctx context.Context, tx pgx.Tx, ownerID string, checkpoint checkpointRecord, request launchRequest) (string, error) {
	// Hold publication and manifest version stable until the new FG04 attempt
	// and its Quest binding commit together.
	var publishedID string
	err := tx.QueryRow(ctx, `SELECT l.id::text FROM public.lessons l
		JOIN public.fg04_lesson_manifests m ON m.lesson_id = l.id AND m.content_version = l.version
		WHERE l.id = $1 AND l.status = 'published' FOR SHARE OF l, m`, checkpoint.LessonID).Scan(&publishedID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", attempts.ErrConflict
	}
	if err != nil {
		return "", err
	}
	fg04 := attempts.NewService(lessonpostgres.UseTransaction(tx), lessonpostgres.UUIDGenerator{}, lessonpostgres.Clock{})
	attempt, err := fg04.StartLesson(ctx, ownerID, publishedID)
	if errors.Is(err, attempts.ErrNotFound) {
		return "", attempts.ErrConflict
	}
	if err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO fg07_dev.bindings
		(attempt_id, owner_id, quest_id, checkpoint_id, lesson_id, action, rule_version, minimum_correct_percent)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`, attempt.ID, ownerID,
		checkpoint.questID, checkpoint.ID, checkpoint.LessonID, request.Action,
		checkpoint.ruleVersion, checkpoint.minimumCorrectPercent); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO fg07_dev.launch_operations (owner_id, operation_id, attempt_id)
		VALUES ($1, $2, $3)`, ownerID, request.OperationID, attempt.ID); err != nil {
		return "", err
	}
	return attempt.ID, bumpRevision(ctx, tx, ownerID)
}

// GuardAttempt runs while FG04 holds the attempt row lock. Standalone attempts keep FG04 behavior.
func (s *Service) GuardAttempt(ctx context.Context, tx attempts.Transaction, ownerID, attemptID string,
	action attempts.AttemptAccessAction) (*attempts.QuestContext, error) {
	db, ok := lessonpostgres.TransactionDB(tx)
	if !ok {
		return nil, fmt.Errorf("FG07 attempt guard requires the FG04 PostgreSQL transaction")
	}
	return guardAttempt(ctx, db, ownerID, attemptID, action)
}

// GuardPausedAttempt keeps existing Quest attempts private while the staging routes are disabled.
func (s *Service) GuardPausedAttempt(ctx context.Context, tx attempts.Transaction, ownerID, attemptID string,
	_ attempts.AttemptAccessAction) (*attempts.QuestContext, error) {
	db, ok := lessonpostgres.TransactionDB(tx)
	if !ok {
		return nil, fmt.Errorf("FG07 attempt guard requires the FG04 PostgreSQL transaction")
	}
	return guardPausedAttempt(ctx, db, ownerID, attemptID)
}

func guardPausedAttempt(ctx context.Context, db queryer, ownerID, attemptID string) (*attempts.QuestContext, error) {
	binding, err := findBinding(ctx, db, ownerID, attemptID)
	if err != nil {
		return nil, err
	}
	if binding != nil {
		return nil, attempts.ErrNotFound
	}
	return nil, nil
}

func guardAttempt(ctx context.Context, db queryer, ownerID, attemptID string,
	action attempts.AttemptAccessAction) (*attempts.QuestContext, error) {
	binding, err := findBinding(ctx, db, ownerID, attemptID)
	if err != nil || binding == nil {
		return nil, err
	}
	switch action {
	case attempts.AttemptAccessRead:
		err := db.QueryRow(ctx, `SELECT EXISTS (
			SELECT 1 FROM fg07_dev.intents i JOIN public.lesson_attempts a ON a.id = i.attempt_id
			WHERE i.attempt_id = $1 AND a.status = 'in_progress'
		)`, attemptID).Scan(&binding.SubmitPending)
		return binding, err
	case attempts.AttemptAccessResource:
		return nil, nil
	case attempts.AttemptAccessSave:
		var accepted bool
		err := db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM fg07_dev.intents WHERE attempt_id = $1)`,
			attemptID).Scan(&accepted)
		if err == nil && accepted {
			err = attempts.ErrConflict
		}
		return nil, err
	default:
		return nil, attempts.ErrNotFound
	}
}
