package content

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// DBTX is satisfied by *pgxpool.Pool, *pgxpool.Conn and pgx.Tx.
type DBTX interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Row lock clauses. Publication and archival take FOR UPDATE; attempt start takes FOR SHARE, so the
// two serialize on the lesson row.
const (
	noLock     = ""
	lockUpdate = " FOR UPDATE"
	lockShare  = " FOR SHARE"
)

const lessonColumns = `l.id::text, l.slug, l.title, l.description, l.toeic_part, l.skill, l.status,
	l.version, l.created_by::text, l.published_at, l.archived_at, l.created_at, l.updated_at`

func scanLesson(row pgx.Row, extra ...any) (Lesson, error) {
	var l Lesson
	dest := append([]any{&l.ID, &l.Slug, &l.Title, &l.Description, &l.ToeicPart, &l.Skill, &l.Status,
		&l.Version, &l.CreatedBy, &l.PublishedAt, &l.ArchivedAt, &l.CreatedAt, &l.UpdatedAt}, extra...)
	if err := row.Scan(dest...); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Lesson{}, ErrNotFound
		}
		return Lesson{}, err
	}
	return l, nil
}

func getLesson(ctx context.Context, q DBTX, id, lock string) (Lesson, error) {
	return scanLesson(q.QueryRow(ctx, `SELECT `+lessonColumns+` FROM lessons l WHERE l.id = $1`+lock, id))
}

func listLessons(ctx context.Context, q DBTX, status string, limit, offset int) ([]LessonSummary, int, error) {
	var total int
	if err := q.QueryRow(ctx,
		`SELECT count(*) FROM lessons WHERE $1::text = '' OR status = $1`, status).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := q.Query(ctx, `SELECT `+lessonColumns+`,
			(SELECT count(*) FROM questions qq WHERE qq.lesson_id = l.id)
		FROM lessons l
		WHERE $1::text = '' OR l.status = $1
		ORDER BY l.created_at, l.id
		LIMIT $2 OFFSET $3`, status, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []LessonSummary{}
	for rows.Next() {
		var s LessonSummary
		if s.Lesson, err = scanLesson(rows, &s.QuestionCount); err != nil {
			return nil, 0, err
		}
		items = append(items, s)
	}
	return items, total, rows.Err()
}

func insertLesson(ctx context.Context, q DBTX, in LessonCreate, createdBy string) (Lesson, error) {
	return scanLesson(q.QueryRow(ctx, `INSERT INTO lessons AS l (slug, title, description, toeic_part, skill, created_by)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING `+lessonColumns, in.Slug, in.Title, in.Description, in.ToeicPart, in.Skill, createdBy))
}

func updateLessonFields(ctx context.Context, q DBTX, l Lesson) (Lesson, error) {
	return scanLesson(q.QueryRow(ctx, `UPDATE lessons AS l
		SET slug = $2, title = $3, description = $4, toeic_part = $5, skill = $6, updated_at = now()
		WHERE l.id = $1
		RETURNING `+lessonColumns, l.ID, l.Slug, l.Title, l.Description, l.ToeicPart, l.Skill))
}

func setLessonStatus(ctx context.Context, q DBTX, id, status string) (Lesson, error) {
	return scanLesson(q.QueryRow(ctx, `UPDATE lessons AS l
		SET status = $2::text,
			published_at = CASE WHEN $2::text = 'published' THEN now() ELSE l.published_at END,
			archived_at  = CASE WHEN $2::text = 'archived'  THEN now() ELSE l.archived_at  END,
			updated_at = now()
		WHERE l.id = $1
		RETURNING `+lessonColumns, id, status))
}

func deleteLessonRow(ctx context.Context, q DBTX, id string) error {
	_, err := q.Exec(ctx, `DELETE FROM lessons WHERE id = $1`, id)
	return err
}

// loadQuestions returns the lesson's questions in position order with options (label order) and keys.
func loadQuestions(ctx context.Context, q DBTX, lessonID string) ([]Question, error) {
	rows, err := q.Query(ctx, `SELECT id::text, lesson_id::text, prompt, type, position, passage, audio_url,
			explanation, source_number, difficulty_level, difficulty_status, created_at, updated_at
		FROM questions WHERE lesson_id = $1 ORDER BY position`, lessonID)
	if err != nil {
		return nil, err
	}
	questions := []Question{}
	index := map[string]int{}
	for rows.Next() {
		var qu Question
		if err := rows.Scan(&qu.ID, &qu.LessonID, &qu.Prompt, &qu.Type, &qu.Position, &qu.Passage, &qu.AudioURL,
			&qu.Explanation, &qu.SourceNumber, &qu.DifficultyLevel, &qu.DifficultyStatus, &qu.CreatedAt, &qu.UpdatedAt); err != nil {
			rows.Close()
			return nil, err
		}
		qu.Options = []Option{}
		index[qu.ID] = len(questions)
		questions = append(questions, qu)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(questions) == 0 {
		return questions, nil
	}

	rows, err = q.Query(ctx, `SELECT o.id::text, o.question_id::text, o.label, o.text
		FROM question_options o JOIN questions qq ON qq.id = o.question_id
		WHERE qq.lesson_id = $1 ORDER BY o.label`, lessonID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var o Option
		var questionID string
		if err := rows.Scan(&o.ID, &questionID, &o.Label, &o.Text); err != nil {
			rows.Close()
			return nil, err
		}
		if i, ok := index[questionID]; ok {
			questions[i].Options = append(questions[i].Options, o)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	rows, err = q.Query(ctx, `SELECT k.question_id::text, k.correct_option_id::text
		FROM answer_keys k JOIN questions qq ON qq.id = k.question_id
		WHERE qq.lesson_id = $1`, lessonID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var questionID, optionID string
		if err := rows.Scan(&questionID, &optionID); err != nil {
			return nil, err
		}
		if i, ok := index[questionID]; ok {
			questions[i].CorrectOptionID = optionID
		}
	}
	return questions, rows.Err()
}

func loadTeachings(ctx context.Context, q DBTX, lessonID string) ([]Teaching, error) {
	rows, err := q.Query(ctx, `SELECT id::text,lesson_id::text,kind,title,body_md,display_phase,position
		FROM teachings WHERE lesson_id=$1 ORDER BY position,id`, lessonID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Teaching{}
	for rows.Next() {
		var item Teaching
		if err := rows.Scan(&item.ID, &item.LessonID, &item.Kind, &item.Title, &item.Body, &item.DisplayPhase, &item.Position); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func questionLessonID(ctx context.Context, q DBTX, questionID string) (string, error) {
	var lessonID string
	err := q.QueryRow(ctx, `SELECT lesson_id::text FROM questions WHERE id = $1`, questionID).Scan(&lessonID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return lessonID, err
}

func insertQuestion(ctx context.Context, q DBTX, lessonID string, in QuestionWrite) (string, error) {
	var id string
	if err := q.QueryRow(ctx, `INSERT INTO questions (lesson_id, prompt, type, position, passage, audio_url, explanation, source_number, difficulty_level, difficulty_status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING id::text`,
		lessonID, in.Prompt, in.Type, in.Position, in.Passage, in.AudioURL, in.Explanation, in.SourceNumber, in.DifficultyLevel, in.DifficultyStatus).Scan(&id); err != nil {
		return "", err
	}
	return id, writeOptionsAndKey(ctx, q, id, in)
}

// updateQuestionRow replaces the question fields and its whole option/key set.
func updateQuestionRow(ctx context.Context, q DBTX, questionID string, in QuestionWrite) error {
	if _, err := q.Exec(ctx, `UPDATE questions
		SET prompt = $2, type = $3, position = $4, passage = $5, audio_url = $6, explanation = $7,
			source_number = COALESCE($8, source_number), difficulty_level = COALESCE($9, difficulty_level),
			difficulty_status = COALESCE($10, difficulty_status), updated_at = now()
		WHERE id = $1`, questionID, in.Prompt, in.Type, in.Position, in.Passage, in.AudioURL, in.Explanation,
		in.SourceNumber, in.DifficultyLevel, in.DifficultyStatus); err != nil {
		return err
	}
	// Deleting the options cascades to the answer key.
	if _, err := q.Exec(ctx, `DELETE FROM question_options WHERE question_id = $1`, questionID); err != nil {
		return err
	}
	return writeOptionsAndKey(ctx, q, questionID, in)
}

func writeOptionsAndKey(ctx context.Context, q DBTX, questionID string, in QuestionWrite) error {
	correctID := ""
	for _, o := range in.Options {
		var id string
		if err := q.QueryRow(ctx, `INSERT INTO question_options (question_id, label, text)
			VALUES ($1, $2, $3) RETURNING id::text`, questionID, o.Label, o.Text).Scan(&id); err != nil {
			return err
		}
		if o.Label == in.CorrectOptionLabel {
			correctID = id
		}
	}
	if correctID == "" {
		return fmt.Errorf("correct option %q not among saved options", in.CorrectOptionLabel)
	}
	_, err := q.Exec(ctx, `INSERT INTO answer_keys (question_id, correct_option_id) VALUES ($1, $2)`, questionID, correctID)
	return err
}

func deleteQuestionRow(ctx context.Context, q DBTX, questionID string) error {
	_, err := q.Exec(ctx, `DELETE FROM questions WHERE id = $1`, questionID)
	return err
}

func deleteTeachingRow(ctx context.Context, q DBTX, lessonID, teachingID string) (bool, error) {
	tag, err := q.Exec(ctx, `DELETE FROM teachings WHERE lesson_id = $1 AND id = $2`, lessonID, teachingID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}
