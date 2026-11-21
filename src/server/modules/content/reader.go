package content

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// The functions in this file are the server-side content boundary for FG03 (diagnostic) and FG04
// (lesson delivery and grading). They are Go APIs, not HTTP routes: no browser-callable endpoint
// returns answer keys.

// PublishedLessons lists published lessons for learner discovery, ordered like the admin list.
func PublishedLessons(ctx context.Context, q DBTX) ([]PublicLessonSummary, error) {
	rows, err := q.Query(ctx, `SELECT l.id::text, l.slug, l.title, l.description, l.toeic_part, l.skill, l.version,
			(SELECT count(*) FROM questions qq WHERE qq.lesson_id = l.id)
		FROM lessons l WHERE l.status = 'published' ORDER BY l.created_at, l.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PublicLessonSummary{}
	for rows.Next() {
		var s PublicLessonSummary
		if err := rows.Scan(&s.ID, &s.Slug, &s.Title, &s.Description, &s.ToeicPart, &s.Skill, &s.Version,
			&s.QuestionCount); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func publicLesson(ctx context.Context, q DBTX, id string, allowed ...string) (PublicLesson, error) {
	if !validID(id) {
		return PublicLesson{}, ErrNotFound
	}
	l, err := getLesson(ctx, q, id, noLock)
	if err != nil {
		return PublicLesson{}, err
	}
	ok := false
	for _, status := range allowed {
		if l.Status == status {
			ok = true
		}
	}
	if !ok {
		return PublicLesson{}, ErrNotFound
	}
	questions, err := loadQuestions(ctx, q, id)
	if err != nil {
		return PublicLesson{}, err
	}
	return toPublicLesson(l, questions), nil
}

// PublishedLesson returns key-free content of a published lesson. Drafts and archived lessons are
// reported as ErrNotFound.
func PublishedLesson(ctx context.Context, q DBTX, id string) (PublicLesson, error) {
	return publicLesson(ctx, q, id, StatusPublished)
}

// LessonForExistingAttempt returns key-free content of a published or archived lesson, so an attempt
// started before archival can resume and submit against its original content.
func LessonForExistingAttempt(ctx context.Context, q DBTX, id string) (PublicLesson, error) {
	return publicLesson(ctx, q, id, StatusPublished, StatusArchived)
}

// AnswerKeys returns questionID → correct option ID for grading. Server-side use only.
func AnswerKeys(ctx context.Context, q DBTX, questionIDs []string) (map[string]string, error) {
	keys := map[string]string{}
	if len(questionIDs) == 0 {
		return keys, nil
	}
	rows, err := q.Query(ctx, `SELECT question_id::text, correct_option_id::text
		FROM answer_keys WHERE question_id = ANY($1::uuid[])`, questionIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var questionID, optionID string
		if err := rows.Scan(&questionID, &optionID); err != nil {
			return nil, err
		}
		keys[questionID] = optionID
	}
	return keys, rows.Err()
}

// LockLessonForAttempt must be called inside the transaction that creates an attempt. It takes a
// shared lock on the lesson row (conflicting with publish/archive) and returns the lesson version to
// store in attempts.content_version. It returns ErrUnavailable unless the lesson is published.
// Callers locking several lessons must lock them in ascending ID order.
func LockLessonForAttempt(ctx context.Context, tx pgx.Tx, lessonID string) (int, error) {
	if !validID(lessonID) {
		return 0, ErrNotFound
	}
	l, err := getLesson(ctx, tx, lessonID, lockShare)
	if err != nil {
		return 0, err
	}
	if l.Status != StatusPublished {
		return 0, ErrUnavailable
	}
	return l.Version, nil
}
