package postgres

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/server/modules/lessons/attempts"
	lessoncontent "littlebird/server/modules/lessons/content"
	lessonpersistence "littlebird/server/modules/lessons/persistence"
	"littlebird/server/modules/profile/nexus"
	"littlebird/server/modules/world"
	"littlebird/server/shared/assessment"
)

type Store struct{ pool *pgxpool.Pool }

func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

func (s *Store) WithinTransaction(ctx context.Context, fn func(attempts.Transaction) error) error {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	if err := fn(&transaction{tx: tx}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

type transaction struct{ tx pgx.Tx }

// UseTransaction lets another feature compose FG04 writes with its own database
// transaction. The caller remains responsible for commit and rollback.
func UseTransaction(tx pgx.Tx) attempts.Transactor {
	return &transaction{tx: tx}
}

func (t *transaction) WithinTransaction(ctx context.Context, fn func(attempts.Transaction) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return fn(t)
}

// TransactionDB exposes the existing transaction to access guards so that a
// binding check and the authorized FG04 operation share the same transaction.
func TransactionDB(tx attempts.Transaction) (pgx.Tx, bool) {
	transaction, ok := tx.(*transaction)
	if !ok {
		return nil, false
	}
	return transaction.tx, true
}

func (t *transaction) AuthorizedLessonForStart(ctx context.Context, ownerID, lessonID string) (attempts.Lesson, error) {
	if _, err := world.SyncUnlocks(ctx, t.tx, ownerID); err != nil {
		return attempts.Lesson{}, err
	}
	return lessonpersistence.ReadAuthorizedLesson(ctx, t.tx, ownerID, lessonID, true)
}

func (t *transaction) PracticeLessonForStart(ctx context.Context, ownerID, locationID, placementID string) (attempts.Lesson, error) {
	if placementID == "" {
		return attempts.Lesson{}, attempts.ErrNotFound
	}
	if _, err := world.SyncUnlocks(ctx, t.tx, ownerID); err != nil {
		return attempts.Lesson{}, err
	}
	items, err := lessonpersistence.ReadPracticePlacements(ctx, t.tx, ownerID, locationID, placementID)
	if err != nil {
		return attempts.Lesson{}, err
	}
	lesson := items[0].Lesson
	if err := lessoncontent.ValidateLesson(lesson); err != nil {
		return attempts.Lesson{}, err
	}
	return lesson, nil
}

func (t *transaction) AuthorizePreparedLesson(ctx context.Context, ownerID, lessonID, placementID string) error {
	if _, err := lessonpersistence.ReadAuthorizedLesson(ctx, t.tx, ownerID, lessonID, true); err != nil {
		return err
	}
	return lessonpersistence.CheckLessonPlacement(ctx, t.tx, lessonID, placementID)
}

func (t *transaction) CurrentDiagnostic(ctx context.Context) (attempts.Manifest, error) {
	return nexus.CurrentManifest(ctx, t.tx, true)
}

func (t *transaction) Attempt(ctx context.Context, attemptID string) (attempts.Attempt, error) {
	var out attempts.Attempt
	var manifest []byte
	err := t.tx.QueryRow(ctx, `SELECT id::text,owner_id::text,status,manifest,started_at,submitted_at
		FROM lesson_attempts WHERE id=$1 FOR UPDATE`, attemptID).
		Scan(&out.ID, &out.OwnerID, &out.Status, &manifest, &out.StartedAt, &out.SubmittedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return attempts.Attempt{}, attempts.ErrNotFound
	}
	if err != nil {
		return attempts.Attempt{}, err
	}
	decoded, err := lessonpersistence.DecodeManifest(manifest)
	if err != nil {
		return attempts.Attempt{}, err
	}
	out.Manifest = decoded
	rows, err := t.tx.Query(ctx, `SELECT question_id::text,selected_option_id::text
		FROM attempt_answers WHERE attempt_id=$1 ORDER BY question_id`, attemptID)
	if err != nil {
		return attempts.Attempt{}, err
	}
	defer rows.Close()
	out.Answers = []attempts.Answer{}
	for rows.Next() {
		var answer attempts.Answer
		if err := rows.Scan(&answer.QuestionID, &answer.SelectedOptionID); err != nil {
			return attempts.Attempt{}, err
		}
		out.Answers = append(out.Answers, answer)
	}
	return out, rows.Err()
}

func (s *Store) HasActiveAttempt(ctx context.Context, actorID string) (bool, error) {
	var active bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM lesson_attempts WHERE owner_id = $1 AND status = 'in_progress'
	)`, actorID).Scan(&active)
	return active, err
}

func (t *transaction) PutAttempt(ctx context.Context, attempt attempts.Attempt) error {
	if attempt.Status == attempts.StatusInProgress {
		if err := assessment.LockDispatch(ctx, t.tx, attempt.OwnerID); err != nil {
			return err
		}
	}
	manifest, err := lessonpersistence.EncodeManifest(attempt.Manifest)
	if err != nil {
		return err
	}
	_, err = t.tx.Exec(ctx, `INSERT INTO lesson_attempts
		(id,owner_id,kind,target_id,content_version,status,manifest,started_at,submitted_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		ON CONFLICT (id) DO UPDATE SET status=EXCLUDED.status,submitted_at=EXCLUDED.submitted_at`,
		attempt.ID, attempt.OwnerID, attempt.Manifest.Kind, attempt.Manifest.Target.ID,
		attempt.Manifest.Target.Version, attempt.Status, manifest, attempt.StartedAt, attempt.SubmittedAt)
	if err != nil {
		return mapConstraint(err)
	}
	for _, group := range attempt.Manifest.Groups {
		payload, marshalErr := json.Marshal(group)
		if marshalErr != nil {
			return marshalErr
		}
		if _, err := t.tx.Exec(ctx, `INSERT INTO attempt_groups
			(attempt_id,group_id,group_version,position,payload) VALUES ($1,$2,$3,$4,$5)
			ON CONFLICT (attempt_id,group_id,group_version) DO NOTHING`, attempt.ID, group.ID, group.Version, group.Position, payload); err != nil {
			return mapConstraint(err)
		}
		for _, question := range group.Questions {
			payload, marshalErr := json.Marshal(question)
			if marshalErr != nil {
				return marshalErr
			}
			if _, err := t.tx.Exec(ctx, `INSERT INTO attempt_items
				(attempt_id,question_id,question_version,group_id,group_version,position,payload)
				VALUES ($1,$2,$3,$4,$5,$6,$7)
				ON CONFLICT (attempt_id,question_id,question_version) DO NOTHING`,
				attempt.ID, question.ID, question.Version, group.ID, group.Version, question.Position, payload); err != nil {
				return mapConstraint(err)
			}
		}
		for _, resource := range group.Resources {
			payload, marshalErr := json.Marshal(resource)
			if marshalErr != nil {
				return marshalErr
			}
			if _, err := t.tx.Exec(ctx, `INSERT INTO attempt_resources
				(attempt_id,resource_id,resource_version,group_id,group_version,position,payload)
				VALUES ($1,$2,$3,$4,$5,$6,$7)
				ON CONFLICT (attempt_id,resource_id,resource_version) DO NOTHING`,
				attempt.ID, resource.ID, resource.Version, group.ID, group.Version, resource.Position, payload); err != nil {
				return mapConstraint(err)
			}
		}
	}
	for _, answer := range attempt.Answers {
		if _, err := t.tx.Exec(ctx, `INSERT INTO attempt_answers (attempt_id,question_id,selected_option_id)
			VALUES ($1,$2,$3) ON CONFLICT (attempt_id,question_id) DO UPDATE
			SET selected_option_id=EXCLUDED.selected_option_id,updated_at=now()`,
			attempt.ID, answer.QuestionID, answer.SelectedOptionID); err != nil {
			return mapConstraint(err)
		}
	}
	return nil
}

func (t *transaction) Result(ctx context.Context, attemptID string) (attempts.Result, error) {
	var raw []byte
	err := t.tx.QueryRow(ctx, `SELECT payload FROM attempt_results WHERE attempt_id=$1`, attemptID).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return attempts.Result{}, attempts.ErrNotFound
	}
	if err != nil {
		return attempts.Result{}, err
	}
	var result attempts.Result
	if err := json.Unmarshal(raw, &result); err != nil {
		return attempts.Result{}, err
	}
	return result, nil
}

func (t *transaction) PutResult(ctx context.Context, result attempts.Result) error {
	payload, err := json.Marshal(result)
	if err != nil {
		return err
	}
	_, err = t.tx.Exec(ctx, `INSERT INTO attempt_results
		(attempt_id,schema_version,total_count,correct_count,incorrect_answered_count,unanswered_count,payload)
		VALUES ($1,$2,$3,$4,$5,$6,$7)`, result.AttemptID, result.SchemaVersion, result.TotalCount,
		result.CorrectCount, result.IncorrectAnsweredCount, result.UnansweredCount, payload)
	return mapConstraint(err)
}

func (t *transaction) PutDiagnosticResult(ctx context.Context, result attempts.DiagnosticResult) error {
	weakSkills, err := json.Marshal(result.WeakSkills)
	if err != nil {
		return err
	}
	_, err = t.tx.Exec(ctx, `INSERT INTO diagnostic_results
		(attempt_id,starting_stage,weak_skills,scoring_version) VALUES ($1,$2,$3,$4)`,
		result.AttemptID, result.StartingStage, weakSkills, result.ScoringVersion)
	return mapConstraint(err)
}

func (t *transaction) AwardLessonCompletion(ctx context.Context, attemptID string, amount int) error {
	_, err := t.tx.Exec(ctx, `
		INSERT INTO lesson_exp_awards (owner_id, lesson_id, attempt_id, amount, policy_version)
		SELECT a.owner_id, a.target_id, a.id, $2, 'fg05-v1'
		FROM lesson_attempts a
		JOIN attempt_results r ON r.attempt_id = a.id
		WHERE a.id = $1 AND a.kind = 'lesson' AND a.status = 'submitted'
		ON CONFLICT (owner_id, lesson_id) DO NOTHING`, attemptID, amount)
	if err != nil {
		return err
	}
	var ownerID string
	if err := t.tx.QueryRow(ctx, `SELECT owner_id::text FROM lesson_attempts
		WHERE id=$1 AND kind='lesson'`, attemptID).Scan(&ownerID); err != nil {
		return err
	}
	_, err = world.SyncUnlocks(ctx, t.tx, ownerID)
	return err
}

func mapConstraint(err error) error {
	if err == nil {
		return nil
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && (pgErr.Code == "23505" || pgErr.Code == "23514") {
		return fmt.Errorf("%w: %s", attempts.ErrConflict, pgErr.ConstraintName)
	}
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return attempts.ErrNotFound
	}
	return err
}

type UUIDGenerator struct{}

func (UUIDGenerator) NewID() string {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		panic(fmt.Sprintf("generate UUID: %v", err))
	}
	value[6] = (value[6] & 0x0f) | 0x40
	value[8] = (value[8] & 0x3f) | 0x80
	raw := hex.EncodeToString(value[:])
	return raw[0:8] + "-" + raw[8:12] + "-" + raw[12:16] + "-" + raw[16:20] + "-" + raw[20:32]
}

type Clock struct{}

func (Clock) Now() time.Time { return time.Now().UTC() }
