package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/persistence"
)

func (t *transaction) MockForms(ctx context.Context, id string) ([]attempts.MockForm, error) {
	query := `SELECT f.id::text,f.title,f.kind,f.version,m.payload FROM assessment_forms f JOIN assessment_manifests m ON m.form_id=f.id WHERE f.status='published' AND f.kind IN ('mock_full','mock_partial') AND m.schema_version=1`
	var args []any
	if id != "" {
		query += " AND f.id=$1 FOR SHARE OF f"
		args = append(args, id)
	} else {
		query += " ORDER BY f.title,f.id"
	}
	rows, err := t.tx.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []attempts.MockForm{}
	for rows.Next() {
		var f attempts.MockForm
		var raw []byte
		var version int
		if err = rows.Scan(&f.ID, &f.Title, &f.Scope, &version, &raw); err != nil {
			return nil, err
		}
		var extra struct {
			TimePolicy attempts.MockPolicy `json:"timePolicy"`
		}
		if json.Unmarshal(raw, &extra) != nil {
			continue
		}
		f.Policy = extra.TimePolicy
		f.Policy.AnswerGraceSeconds = 0
		f.Manifest, err = persistence.DecodeManifest(raw)
		if err != nil || f.Manifest.Target.ID != f.ID || f.Manifest.Target.Version != version || !attempts.ValidateMockForm(&f) {
			continue
		}
		out = append(out, f)
	}
	return out, rows.Err()
}
func (t *transaction) MockFormInfo(ctx context.Context, id string) (f attempts.MockForm, err error) {
	f.ID = id
	err = t.tx.QueryRow(ctx, `SELECT title,kind FROM assessment_forms WHERE id=$1`, id).Scan(&f.Title, &f.Scope)
	return
}
func (t *transaction) LockMockOwner(ctx context.Context, owner string) error {
	_, err := t.tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('fg10:' || $1,0))`, owner)
	return err
}

const activeMockQuery = `SELECT a.id::text,d.form_id::text FROM lesson_attempts a JOIN assessment_attempt_details d ON d.attempt_id=a.id JOIN assessment_forms f ON f.id=d.form_id WHERE a.owner_id=$1 AND a.kind='test' AND a.status='in_progress' AND f.kind IN ('mock_full','mock_partial') ORDER BY a.started_at,a.id LIMIT 1`

func (s *Store) HasActiveMock(ctx context.Context, owner string) (bool, error) {
	var active bool
	err := s.pool.QueryRow(ctx, "SELECT EXISTS ("+activeMockQuery+")", owner).Scan(&active)
	return active, err
}

func (t *transaction) ActiveMock(ctx context.Context, owner string) (*attempts.MockRef, error) {
	var v attempts.MockRef
	err := t.tx.QueryRow(ctx, activeMockQuery, owner).Scan(&v.ID, &v.FormID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &v, err
}
func (t *transaction) DueMocks(ctx context.Context, n int) ([]string, error) {
	rows, err := t.tx.Query(ctx, `SELECT a.id::text FROM assessment_attempt_details d JOIN lesson_attempts a ON a.id=d.attempt_id JOIN assessment_forms f ON f.id=d.form_id WHERE a.status='in_progress' AND f.kind IN ('mock_full','mock_partial') AND d.deadline_at<=clock_timestamp() ORDER BY d.deadline_at,a.id LIMIT $1`, n)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return pgx.CollectRows(rows, pgx.RowTo[string])
}
func (t *transaction) MockTime(ctx context.Context) (v time.Time, err error) {
	err = t.tx.QueryRow(ctx, "SELECT clock_timestamp()").Scan(&v)
	return v.UTC(), err
}
func (t *transaction) MockTiming(ctx context.Context, id string) (v attempts.MockTiming, err error) {
	err = t.tx.QueryRow(ctx, `SELECT d.deadline_at,d.time_policy_snapshot,COALESCE((a.manifest->>'mockPosition')::int,0) FROM assessment_attempt_details d JOIN lesson_attempts a ON a.id=d.attempt_id WHERE d.attempt_id=$1`, id).Scan(&v.Deadline, &v.Policy, &v.Position)
	if errors.Is(err, pgx.ErrNoRows) {
		err = attempts.ErrNotFound
	}
	return
}
func (t *transaction) InsertMockTiming(ctx context.Context, id, form string, v attempts.MockTiming) error {
	_, err := t.tx.Exec(ctx, `INSERT INTO assessment_attempt_details(attempt_id,form_id,deadline_at,time_policy_snapshot) VALUES ($1,$2,$3,$4)`, id, form, v.Deadline, v.Policy)
	return err
}
func (t *transaction) SaveMockPosition(ctx context.Context, id string, pos int) error {
	_, err := t.tx.Exec(ctx, `UPDATE lesson_attempts SET manifest=jsonb_set(manifest,'{mockPosition}',to_jsonb($2::int)) WHERE id=$1`, id, pos)
	return err
}
func (t *transaction) SaveMockAnswer(ctx context.Context, id string, a attempts.Answer) error {
	_, err := t.tx.Exec(ctx, `INSERT INTO attempt_answers(attempt_id,question_id,selected_option_id) VALUES ($1,$2,$3) ON CONFLICT(attempt_id,question_id) DO UPDATE SET selected_option_id=excluded.selected_option_id,updated_at=clock_timestamp()`, id, a.QuestionID, a.SelectedOptionID)
	return err
}
func (t *transaction) FinishMock(ctx context.Context, id string, now time.Time, v attempts.MockScores) error {
	_, err := t.tx.Exec(ctx, `INSERT INTO assessment_score_summaries(attempt_id,estimate_status,listening_score,reading_score,estimated_score,scoring_policy_version,qualifies_full_mock) VALUES ($1,$2,$3,$4,$5,$6,$7)`, id, v.Status, v.Listening, v.Reading, v.Total, v.Version, v.Full)
	if err != nil {
		return err
	}
	_, err = t.tx.Exec(ctx, `UPDATE lesson_attempts SET status='submitted',submitted_at=$2 WHERE id=$1`, id, now)
	return err
}
func (t *transaction) MockScores(ctx context.Context, id string) (v attempts.MockScores, err error) {
	err = t.tx.QueryRow(ctx, `SELECT estimate_status,listening_score,reading_score,estimated_score,scoring_policy_version,qualifies_full_mock FROM assessment_score_summaries WHERE attempt_id=$1`, id).Scan(&v.Status, &v.Listening, &v.Reading, &v.Total, &v.Version, &v.Full)
	return
}
