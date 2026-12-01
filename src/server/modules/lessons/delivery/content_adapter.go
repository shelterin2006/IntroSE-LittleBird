package delivery

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"littlebird/server/modules/lessons/attempts"
	lessonpersistence "littlebird/server/modules/lessons/persistence"
	"littlebird/server/modules/world"
)

type SQLQuery interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

// SQLContentReader consumes reviewed FG02 lesson rows plus the versioned FG04 manifest extension.
// Keys and protected resource bodies stay inside the privileged descriptor returned to services.
type SQLContentReader struct{ db SQLQuery }

func NewSQLContentReader(db SQLQuery) *SQLContentReader { return &SQLContentReader{db: db} }

func (r *SQLContentReader) ListPublished(ctx context.Context, filter ListFilter) (LessonPage, error) {
	offset := (filter.Page - 1) * filter.PageSize
	rows, err := r.db.Query(ctx, `SELECT m.payload, count(*) OVER ()
		FROM lessons l JOIN fg04_lesson_manifests m ON m.lesson_id=l.id
		WHERE l.status='published' AND ($1=0 OR l.toeic_part=$1) AND `+world.LearnerLessonVisibility+`
		ORDER BY l.created_at,l.id LIMIT $2 OFFSET $3`, filter.ToeicPart, filter.PageSize, offset)
	if err != nil {
		return LessonPage{}, err
	}
	defer rows.Close()
	page := LessonPage{Lessons: []attempts.Lesson{}}
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw, &page.Total); err != nil {
			return LessonPage{}, err
		}
		lesson, err := decodeLesson(raw)
		if err != nil {
			return LessonPage{}, err
		}
		page.Lessons = append(page.Lessons, lesson)
	}
	return page, rows.Err()
}

func (r *SQLContentReader) PublishedLesson(ctx context.Context, lessonID string) (attempts.Lesson, error) {
	var raw []byte
	err := r.db.QueryRow(ctx, `SELECT m.payload FROM lessons l
		JOIN fg04_lesson_manifests m ON m.lesson_id=l.id
		WHERE l.id=$1 AND l.status='published'`, lessonID).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return attempts.Lesson{}, attempts.ErrNotFound
	}
	if err != nil {
		return attempts.Lesson{}, err
	}
	return decodeLesson(raw)
}

func decodeLesson(raw []byte) (attempts.Lesson, error) {
	return lessonpersistence.DecodeLesson(raw)
}

func (r *SQLContentReader) AuthorizePreparedLesson(ctx context.Context, _ string, lessonID, placementID string) error {
	return world.AuthorizeLesson(ctx, r.db, lessonID, placementID, false)
}
