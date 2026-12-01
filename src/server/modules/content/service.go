package content

import (
	"context"
	"errors"
	"regexp"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	lessonpersistence "littlebird/server/modules/lessons/persistence"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// validID rejects malformed IDs before they reach PostgreSQL; callers report them as not found.
func validID(id string) bool { return uuidPattern.MatchString(id) }

// Service implements content authoring rules. Every mutation locks the lesson row first, so edits,
// publication, archival and FG04 attempt starts on the same lesson are serialized.
type Service struct {
	pool  *pgxpool.Pool
	audio AudioPolicy
}

// NewService creates a content service.
func NewService(pool *pgxpool.Pool, audio AudioPolicy) *Service {
	return &Service{pool: pool, audio: audio}
}

func invalid(fe FieldErrors) error {
	return &ValidationError{Code: "VALIDATION_ERROR", Message: "Some fields need attention.", Fields: fe}
}

// mapWriteError converts constraint violations into domain errors with field details.
func mapWriteError(err error) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return err
	}
	switch pgErr.Code {
	case "23505": // unique_violation
		switch pgErr.ConstraintName {
		case "lessons_slug_key":
			return &ConflictError{Fields: FieldErrors{"slug": "This slug is already used by another lesson"}}
		case "questions_lesson_id_position_key":
			return &ConflictError{Fields: FieldErrors{"position": "Another question in this lesson already uses this position"}}
		case "questions_lesson_source_number_key":
			return &ConflictError{Fields: FieldErrors{"sourceNumber": "Another question in this lesson already uses this source number"}}
		}
		return &ConflictError{Fields: FieldErrors{}}
	case "23514", "22001": // check_violation, string_data_right_truncation
		return invalid(FieldErrors{})
	}
	return err
}

// mapDeleteError reports rows still referenced by attempts or diagnostics as ErrReferenced:
// 23001 is raised by ON DELETE RESTRICT, 23503 by the default NO ACTION foreign keys.
func mapDeleteError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && (pgErr.Code == "23001" || pgErr.Code == "23503") {
		return ErrReferenced
	}
	return err
}

func (s *Service) inTx(ctx context.Context, fn func(pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, s.pool, fn)
}

// lockDraft locks the lesson row and requires it to be a draft.
func lockDraft(ctx context.Context, tx pgx.Tx, lessonID string) (Lesson, error) {
	l, err := getLesson(ctx, tx, lessonID, lockUpdate)
	if err != nil {
		return Lesson{}, err
	}
	if l.Status != StatusDraft {
		return Lesson{}, ErrImmutable
	}
	return l, nil
}

// ListLessons returns one page of lessons ordered by creation time, optionally filtered by status.
func (s *Service) ListLessons(ctx context.Context, status string, page, pageSize int) ([]LessonSummary, int, error) {
	return listLessons(ctx, s.pool, status, pageSize, (page-1)*pageSize)
}

// GetLesson returns the authoring lesson with all questions.
func (s *Service) GetLesson(ctx context.Context, id string) (Lesson, []Question, error) {
	if !validID(id) {
		return Lesson{}, nil, ErrNotFound
	}
	l, err := getLesson(ctx, s.pool, id, noLock)
	if err != nil {
		return Lesson{}, nil, err
	}
	questions, err := loadQuestions(ctx, s.pool, id)
	return l, questions, err
}

// CreateLesson creates a draft lesson at version 1 owned by actorID.
func (s *Service) CreateLesson(ctx context.Context, actorID string, in LessonCreate) (Lesson, error) {
	normalizeLessonCreate(&in)
	if fe := ValidateLessonCreate(in); len(fe) > 0 {
		return Lesson{}, invalid(fe)
	}
	l, err := insertLesson(ctx, s.pool, in, actorID)
	if err != nil {
		return Lesson{}, mapWriteError(err)
	}
	return l, nil
}

// UpdateLesson changes editable fields of a draft lesson.
func (s *Service) UpdateLesson(ctx context.Context, id string, in LessonPatch) (Lesson, error) {
	if !validID(id) {
		return Lesson{}, ErrNotFound
	}
	var out Lesson
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		l, err := lockDraft(ctx, tx, id)
		if err != nil {
			return err
		}
		if fe := applyLessonPatch(&l, in); len(fe) > 0 {
			return invalid(fe)
		}
		out, err = updateLessonFields(ctx, tx, l)
		return mapWriteError(err)
	})
	return out, err
}

// DeleteLesson removes an unreferenced draft lesson and its questions.
func (s *Service) DeleteLesson(ctx context.Context, id string) error {
	if !validID(id) {
		return ErrNotFound
	}
	return s.inTx(ctx, func(tx pgx.Tx) error {
		if _, err := lockDraft(ctx, tx, id); err != nil {
			return err
		}
		return mapDeleteError(deleteLessonRow(ctx, tx, id))
	})
}

func findQuestion(questions []Question, id string) (Question, error) {
	for _, q := range questions {
		if q.ID == id {
			return q, nil
		}
	}
	return Question{}, ErrNotFound
}

// CreateQuestion adds a question with its options and key to a draft lesson.
func (s *Service) CreateQuestion(ctx context.Context, lessonID string, in QuestionWrite) (Question, error) {
	if !validID(lessonID) {
		return Question{}, ErrNotFound
	}
	normalizeQuestionWrite(&in)
	if fe := ValidateQuestionWrite(in, s.audio); len(fe) > 0 {
		return Question{}, invalid(fe)
	}
	var out Question
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		if _, err := lockDraft(ctx, tx, lessonID); err != nil {
			return err
		}
		id, err := insertQuestion(ctx, tx, lessonID, in)
		if err != nil {
			return mapWriteError(err)
		}
		questions, err := loadQuestions(ctx, tx, lessonID)
		if err != nil {
			return err
		}
		out, err = findQuestion(questions, id)
		return err
	})
	return out, err
}

// UpdateQuestion replaces a draft question, including all options and the key, atomically.
func (s *Service) UpdateQuestion(ctx context.Context, questionID string, in QuestionWrite) (Question, error) {
	if !validID(questionID) {
		return Question{}, ErrNotFound
	}
	normalizeQuestionWrite(&in)
	if fe := ValidateQuestionWrite(in, s.audio); len(fe) > 0 {
		return Question{}, invalid(fe)
	}
	var out Question
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		lessonID, err := questionLessonID(ctx, tx, questionID)
		if err != nil {
			return err
		}
		if _, err := lockDraft(ctx, tx, lessonID); err != nil {
			return err
		}
		if err := updateQuestionRow(ctx, tx, questionID, in); err != nil {
			return mapDeleteError(mapWriteError(err))
		}
		questions, err := loadQuestions(ctx, tx, lessonID)
		if err != nil {
			return err
		}
		out, err = findQuestion(questions, questionID)
		return err
	})
	return out, err
}

// DeleteQuestion removes an unreferenced question from a draft lesson.
func (s *Service) DeleteQuestion(ctx context.Context, questionID string) error {
	if !validID(questionID) {
		return ErrNotFound
	}
	return s.inTx(ctx, func(tx pgx.Tx) error {
		lessonID, err := questionLessonID(ctx, tx, questionID)
		if err != nil {
			return err
		}
		if _, err := lockDraft(ctx, tx, lessonID); err != nil {
			return err
		}
		return mapDeleteError(deleteQuestionRow(ctx, tx, questionID))
	})
}

// Publish validates the whole draft lesson and publishes it in one transaction. On any violation
// nothing changes and the error lists every field to fix.
func (s *Service) Publish(ctx context.Context, id string) (Lesson, error) {
	if !validID(id) {
		return Lesson{}, ErrNotFound
	}
	var out Lesson
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		l, err := getLesson(ctx, tx, id, lockUpdate)
		if err != nil {
			return err
		}
		if l.Status != StatusDraft {
			return &LifecycleError{Message: "Only draft lessons can be published."}
		}
		questions, err := loadQuestions(ctx, tx, id)
		if err != nil {
			return err
		}
		teachings, err := loadTeachings(ctx, tx, id)
		if err != nil {
			return err
		}
		if len(teachings) > 0 && len(questions) == 0 {
			compiled, compileErr := CompileStoredPublicationCandidate(ctx, tx, l, nil)
			if compileErr != nil {
				return &ValidationError{Code: "PUBLICATION_INVALID", Message: "This teaching lesson cannot be published yet.", Fields: FieldErrors{"teachings": compileErr.Error()}}
			}
			if _, err := tx.Exec(ctx, `INSERT INTO fg04_lesson_manifests (lesson_id,content_version,payload) VALUES ($1,$2,$3)
				ON CONFLICT (lesson_id) DO UPDATE SET content_version=EXCLUDED.content_version,payload=EXCLUDED.payload,updated_at=now()`, id, l.Version, compiled); err != nil {
				return err
			}
			out, err = setLessonStatus(ctx, tx, id, StatusPublished)
			return err
		}
		var draftPayload []byte
		err = tx.QueryRow(ctx, `SELECT payload FROM fg04_lesson_manifests WHERE lesson_id=$1 FOR UPDATE`, id).Scan(&draftPayload)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		legacyPath := errors.Is(err, pgx.ErrNoRows)
		if err == nil {
			legacy, legacyErr := lessonpersistence.DecodeLesson(draftPayload)
			legacyPath = legacyErr == nil && legacy.ID == l.ID && legacy.Version == l.Version && len(legacy.Groups) > 0
			if legacyPath {
				compiled, compileErr := CompileStoredPublicationCandidate(ctx, tx, l, legacy.Groups)
				if compileErr != nil {
					return &ValidationError{Code: "PUBLICATION_INVALID", Message: "This legacy draft cannot be published yet.", Fields: FieldErrors{"draftDefinition": compileErr.Error()}}
				}
				if _, err = tx.Exec(ctx, `UPDATE fg04_lesson_manifests SET content_version=$2,payload=$3,updated_at=now() WHERE lesson_id=$1`, id, l.Version, compiled); err != nil {
					return err
				}
				legacyPath = false
			} else {
				definition, decodeErr := lessonpersistence.DecodeDraft(draftPayload)
				if decodeErr != nil || definition.LessonID != l.ID || definition.Revision != l.Version {
					return &ValidationError{Code: "PUBLICATION_INVALID", Message: "This lesson cannot be published yet. Fix the draft definition and try again.", Fields: FieldErrors{"draftDefinition": "Invalid or stale draft definition"}}
				}
				compiled, compileErr := CompileStoredPublicationCandidate(ctx, tx, l, definition.Groups)
				if compileErr != nil {
					return &ValidationError{Code: "PUBLICATION_INVALID", Message: "This lesson cannot be published yet. Fix the draft definition and try again.", Fields: FieldErrors{"draftDefinition": compileErr.Error()}}
				}
				if _, err = tx.Exec(ctx, `UPDATE fg04_lesson_manifests SET content_version=$2,payload=$3,updated_at=now() WHERE lesson_id=$1`, id, l.Version, compiled); err != nil {
					return err
				}
			}
		}
		if legacyPath {
			if len(teachings) > 0 {
				if l.ToeicPart != 5 {
					return &ValidationError{Code: "PUBLICATION_INVALID", Message: "Mixed lesson requires explicit draft grouping.", Fields: FieldErrors{"draftDefinition": "Provide complete versioned group and resource metadata"}}
				}
				compiled, compileErr := CompileStoredPublicationCandidate(ctx, tx, l, nil)
				if compileErr != nil {
					return &ValidationError{Code: "PUBLICATION_INVALID", Message: "This mixed lesson cannot be published yet.", Fields: FieldErrors{"draftDefinition": compileErr.Error()}}
				}
				if _, err = tx.Exec(ctx, `INSERT INTO fg04_lesson_manifests (lesson_id,content_version,payload) VALUES ($1,$2,$3)
					ON CONFLICT (lesson_id) DO UPDATE SET content_version=EXCLUDED.content_version,payload=EXCLUDED.payload,updated_at=now()`, id, l.Version, compiled); err != nil {
					return err
				}
			} else {
				if fe := ValidatePublish(l, questions, s.audio); len(fe) > 0 {
					return &ValidationError{Code: "PUBLICATION_INVALID", Message: "This lesson cannot be published yet. Fix the listed fields and try again.", Fields: fe}
				}
			}
		}
		out, err = setLessonStatus(ctx, tx, id, StatusPublished)
		return err
	})
	return out, err
}

// Archive hides a published lesson from discovery and new attempts. Existing attempts keep working.
func (s *Service) Archive(ctx context.Context, id string) (Lesson, error) {
	if !validID(id) {
		return Lesson{}, ErrNotFound
	}
	var out Lesson
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		l, err := getLesson(ctx, tx, id, lockUpdate)
		if err != nil {
			return err
		}
		if l.Status != StatusPublished {
			return &LifecycleError{Message: "Only published lessons can be archived."}
		}
		out, err = setLessonStatus(ctx, tx, id, StatusArchived)
		return err
	})
	return out, err
}
