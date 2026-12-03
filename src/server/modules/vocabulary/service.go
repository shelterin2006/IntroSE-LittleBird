package vocabulary

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// Store defines persistence operations for the FG09 Vocabulary Notebook.
// All read and delete methods accept userID from the verified server session principal.
type Store interface {
	Save(ctx context.Context, userID string, normalized normalizedSaveInput) (VocabularyItem, error)
	List(ctx context.Context, userID string, filter ListFilter) ([]VocabularyItem, error)
	GetByID(ctx context.Context, userID, vocabularyID string) (VocabularyItem, error)
	Delete(ctx context.Context, userID, vocabularyID string) error
	GetReviewQueue(ctx context.Context, userID string, now time.Time) (ReviewQueueResponse, error)
	SubmitReview(ctx context.Context, userID, vocabularyID, reviewEventID, rating string, now time.Time) (ReviewResult, error)
	ListReviews(ctx context.Context, userID, vocabularyID string) ([]ReviewEvent, error)
}

type normalizedContextInput struct {
	AttemptID   *string
	LessonID    *string
	QuestionID  *string
	TeachingID  *string
	SourceType  string
	ContextText string
	LessonTitle string
	ToeicPart   int
}

type normalizedSaveInput struct {
	Word           string
	NormalizedWord string
	PartOfSpeech   string
	SenseKey       string
	MeaningVi      string
	DefinitionEn   string
	IPA            string
	ExampleEn      string
	ExampleVi      string
	Note           string
	Context        *normalizedContextInput
}

// NormalizeWord trims leading/trailing whitespace and lowercases the word, matching
// PostgreSQL's lower(btrim(word)) constraint in vocabulary_entries.
func NormalizeWord(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

func isValidUUID(value string) bool {
	return uuidPattern.MatchString(value)
}

func validateAndNormalizeSaveInput(input SaveVocabularyInput) (normalizedSaveInput, map[string]string) {
	fields := map[string]string{}

	word := strings.TrimSpace(input.Word)
	normalizedWord := NormalizeWord(input.Word)
	if normalizedWord == "" {
		fields["word"] = "Word is required."
	} else if utf8.RuneCountInString(word) > 200 {
		fields["word"] = "Word must be at most 200 characters."
	}

	pos := strings.ToLower(strings.TrimSpace(input.PartOfSpeech))
	if pos == "" {
		fields["partOfSpeech"] = "Part of speech is required."
	} else if utf8.RuneCountInString(pos) > 50 {
		fields["partOfSpeech"] = "Part of speech must be at most 50 characters."
	}

	senseKey := strings.TrimSpace(input.SenseKey)
	if utf8.RuneCountInString(senseKey) > 100 {
		fields["senseKey"] = "Sense key must be at most 100 characters."
	}

	meaningVi := strings.TrimSpace(input.MeaningVi)
	if meaningVi == "" {
		fields["meaningVi"] = "Vietnamese meaning is required."
	} else if utf8.RuneCountInString(meaningVi) > 2000 {
		fields["meaningVi"] = "Vietnamese meaning must be at most 2000 characters."
	}

	definitionEn := strings.TrimSpace(input.DefinitionEn)
	if utf8.RuneCountInString(definitionEn) > 2000 {
		fields["definitionEn"] = "English definition must be at most 2000 characters."
	}

	ipa := strings.TrimSpace(input.IPA)
	if utf8.RuneCountInString(ipa) > 200 {
		fields["ipa"] = "IPA must be at most 200 characters."
	}

	exampleEn := strings.TrimSpace(input.ExampleEn)
	if utf8.RuneCountInString(exampleEn) > 2000 {
		fields["exampleEn"] = "English example must be at most 2000 characters."
	}

	exampleVi := strings.TrimSpace(input.ExampleVi)
	if utf8.RuneCountInString(exampleVi) > 2000 {
		fields["exampleVi"] = "Vietnamese example must be at most 2000 characters."
	}

	note := strings.TrimSpace(input.Note)
	if utf8.RuneCountInString(note) > 2000 {
		fields["note"] = "Personal note must be at most 2000 characters."
	}

	var normCtx *normalizedContextInput
	if input.Context != nil {
		sourceType := strings.ToLower(strings.TrimSpace(input.Context.SourceType))
		if sourceType == "" {
			sourceType = "lesson"
		}
		if sourceType != "lesson" && sourceType != "question" && sourceType != "teaching" {
			fields["context.sourceType"] = "Source type must be lesson, question, or teaching."
		}

		contextText := strings.TrimSpace(input.Context.ContextText)
		if contextText == "" {
			fields["context.contextText"] = "Source sentence/context is required."
		} else if utf8.RuneCountInString(contextText) > 4000 {
			fields["context.contextText"] = "Source context must be at most 4000 characters."
		}

		lessonTitle := strings.TrimSpace(input.Context.LessonTitle)
		if lessonTitle == "" {
			fields["context.lessonTitle"] = "Lesson title is required."
		} else if utf8.RuneCountInString(lessonTitle) > 200 {
			fields["context.lessonTitle"] = "Lesson title must be at most 200 characters."
		}

		if input.Context.ToeicPart < 1 || input.Context.ToeicPart > 7 {
			fields["context.toeicPart"] = "TOEIC part must be between 1 and 7."
		}

		attemptID := optionalUUID(input.Context.AttemptID, "context.attemptId", fields)
		lessonID := optionalUUID(input.Context.LessonID, "context.lessonId", fields)
		questionID := optionalUUID(input.Context.QuestionID, "context.questionId", fields)
		teachingID := optionalUUID(input.Context.TeachingID, "context.teachingId", fields)

		normCtx = &normalizedContextInput{
			AttemptID:   attemptID,
			LessonID:    lessonID,
			QuestionID:  questionID,
			TeachingID:  teachingID,
			SourceType:  sourceType,
			ContextText: contextText,
			LessonTitle: lessonTitle,
			ToeicPart:   input.Context.ToeicPart,
		}
	}

	if len(fields) > 0 {
		return normalizedSaveInput{}, fields
	}

	return normalizedSaveInput{
		Word:           word,
		NormalizedWord: normalizedWord,
		PartOfSpeech:   pos,
		SenseKey:       senseKey,
		MeaningVi:      meaningVi,
		DefinitionEn:   definitionEn,
		IPA:            ipa,
		ExampleEn:      exampleEn,
		ExampleVi:      exampleVi,
		Note:           note,
		Context:        normCtx,
	}, nil
}

func optionalUUID(raw, field string, fields map[string]string) *string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	if !isValidUUID(trimmed) {
		fields[field] = "Must be a valid UUID."
		return nil
	}
	return &trimmed
}

// ValidateSaveInput validates a SaveVocabularyInput and returns field errors or nil if valid.
func ValidateSaveInput(input SaveVocabularyInput) map[string]string {
	_, fields := validateAndNormalizeSaveInput(input)
	return fields
}

// Service orchestrates validation, ownership scoping, and store calls for FG09 Vocabulary Notebook.
type Service struct {
	store Store
}

func NewService(pool *pgxpool.Pool) *Service {
	return NewServiceWithStore(NewPostgresStore(pool))
}

func NewServiceWithStore(store Store) *Service {
	return &Service{store: store}
}

func (s *Service) Save(ctx context.Context, userID string, input SaveVocabularyInput) (VocabularyItem, error) {
	normalized, fields := validateAndNormalizeSaveInput(input)
	if fields != nil {
		return VocabularyItem{}, &ValidationError{Fields: fields}
	}
	return s.store.Save(ctx, userID, normalized)
}

func (s *Service) List(ctx context.Context, userID string, filter ListFilter) (VocabularyListResponse, error) {
	clean := ListFilter{
		LessonID: strings.TrimSpace(filter.LessonID),
		Query:    strings.TrimSpace(filter.Query),
	}
	if clean.LessonID != "" && !isValidUUID(clean.LessonID) {
		return VocabularyListResponse{}, &ValidationError{
			Fields: map[string]string{"lesson_id": "Must be a valid UUID."},
		}
	}
	items, err := s.store.List(ctx, userID, clean)
	if err != nil {
		return VocabularyListResponse{}, err
	}
	if items == nil {
		items = []VocabularyItem{}
	}
	return VocabularyListResponse{Items: items}, nil
}

func (s *Service) GetByID(ctx context.Context, userID, vocabularyID string) (VocabularyItem, error) {
	id := strings.TrimSpace(vocabularyID)
	if !isValidUUID(id) {
		return VocabularyItem{}, ErrNotFound
	}
	return s.store.GetByID(ctx, userID, id)
}

func (s *Service) Delete(ctx context.Context, userID, vocabularyID string) error {
	id := strings.TrimSpace(vocabularyID)
	if !isValidUUID(id) {
		return ErrNotFound
	}
	return s.store.Delete(ctx, userID, id)
}

func (s *Service) GetReviewQueue(ctx context.Context, userID string) (ReviewQueueResponse, error) {
	queue, err := s.store.GetReviewQueue(ctx, userID, time.Now().UTC())
	if err != nil {
		return ReviewQueueResponse{}, err
	}
	if queue.Items == nil {
		queue.Items = []ReviewCard{}
	}
	return queue, nil
}

func (s *Service) SubmitReview(ctx context.Context, userID, vocabularyID string, input SubmitReviewInput) (ReviewResult, error) {
	vocabID := strings.TrimSpace(vocabularyID)
	if !isValidUUID(vocabID) {
		return ReviewResult{}, ErrNotFound
	}

	fields := map[string]string{}
	reviewEventID := strings.TrimSpace(input.ReviewEventID)
	if !isValidUUID(reviewEventID) {
		fields["reviewEventId"] = "Must be a valid UUID."
	}
	rating := NormalizeRating(input.Rating)
	if !IsValidRating(rating) {
		fields["rating"] = "Rating must be one of: again, hard, good, easy."
	}
	if len(fields) > 0 {
		return ReviewResult{}, &ValidationError{Fields: fields}
	}

	return s.store.SubmitReview(ctx, userID, vocabID, reviewEventID, rating, time.Now().UTC())
}

func (s *Service) ListReviews(ctx context.Context, userID, vocabularyID string) (ReviewHistoryResponse, error) {
	vocabID := strings.TrimSpace(vocabularyID)
	if !isValidUUID(vocabID) {
		return ReviewHistoryResponse{}, ErrNotFound
	}
	items, err := s.store.ListReviews(ctx, userID, vocabID)
	if err != nil {
		return ReviewHistoryResponse{}, err
	}
	if items == nil {
		items = []ReviewEvent{}
	}
	return ReviewHistoryResponse{Items: items}, nil
}

// PostgresStore implements Store against PostgreSQL 18 via pgxpool.
type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

func (p *PostgresStore) Save(ctx context.Context, userID string, input normalizedSaveInput) (VocabularyItem, error) {
	tx, err := p.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return VocabularyItem{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := validateContextNotRestricted(ctx, tx, userID, input.Context); err != nil {
		return VocabularyItem{}, err
	}

	// Find or insert a draft vocabulary sense key by (normalized_lemma, part_of_speech, sense_key).
	// status='published' is reserved strictly for approved learning content (FG08); learner-entered
	// meaning/example/IPA live on the learner's own learner_vocabulary snapshot.
	var vocabID string
	err = tx.QueryRow(ctx, `
		INSERT INTO vocabulary_entries (
			lemma, normalized_lemma, part_of_speech, sense_key, status
		)
		VALUES ($1, lower(btrim($2::text)), $3, $4, 'draft')
		ON CONFLICT (normalized_lemma, part_of_speech, sense_key) DO NOTHING
		RETURNING id::text`,
		input.Word, input.Word, input.PartOfSpeech, input.SenseKey,
	).Scan(&vocabID)
	if errors.Is(err, pgx.ErrNoRows) {
		err = tx.QueryRow(ctx, `
			SELECT id::text
			FROM vocabulary_entries
			WHERE normalized_lemma = lower(btrim($1::text))
			  AND part_of_speech = $2
			  AND sense_key = $3`,
			input.Word, input.PartOfSpeech, input.SenseKey,
		).Scan(&vocabID)
	}
	if err != nil {
		return VocabularyItem{}, err
	}

	var (
		ctxLessonID    *string
		ctxQuestionID  *string
		ctxTeachingID  *string
		ctxSourceType  *string
		ctxText        *string
		ctxLessonTitle *string
		ctxToeicPart   *int16
		ctxSavedAt     *time.Time
	)
	if input.Context != nil {
		now := time.Now().UTC()
		part := int16(input.Context.ToeicPart)
		ctxLessonID = input.Context.LessonID
		ctxQuestionID = input.Context.QuestionID
		ctxTeachingID = input.Context.TeachingID
		ctxSourceType = &input.Context.SourceType
		ctxText = &input.Context.ContextText
		ctxLessonTitle = &input.Context.LessonTitle
		ctxToeicPart = &part
		ctxSavedAt = &now
	}

	// Enforce per-learner deduplication via PRIMARY KEY (user_id, vocabulary_id).
	// Soft-deleted cards (deleted_at IS NOT NULL) are restored cleanly on re-save while preserving
	// T07 vocabulary_review_events. Existing SRS columns use their table defaults.
	var savedAt time.Time
	err = tx.QueryRow(ctx, `
		INSERT INTO learner_vocabulary (
			user_id, vocabulary_id, note,
			meaning_vi, definition_en, ipa, example_en, example_vi,
			context_lesson_id, context_question_id, context_teaching_id,
			context_source_type, context_text, context_lesson_title, context_toeic_part, context_saved_at,
			deleted_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, NULL)
		ON CONFLICT (user_id, vocabulary_id) DO UPDATE
		SET note = EXCLUDED.note,
			meaning_vi = EXCLUDED.meaning_vi,
			definition_en = EXCLUDED.definition_en,
			ipa = EXCLUDED.ipa,
			example_en = EXCLUDED.example_en,
			example_vi = EXCLUDED.example_vi,
			context_lesson_id = EXCLUDED.context_lesson_id,
			context_question_id = EXCLUDED.context_question_id,
			context_teaching_id = EXCLUDED.context_teaching_id,
			context_source_type = EXCLUDED.context_source_type,
			context_text = EXCLUDED.context_text,
			context_lesson_title = EXCLUDED.context_lesson_title,
			context_toeic_part = EXCLUDED.context_toeic_part,
			context_saved_at = EXCLUDED.context_saved_at,
			deleted_at = NULL,
			created_at = now(),
			updated_at = now()
		WHERE learner_vocabulary.deleted_at IS NOT NULL
		RETURNING created_at`,
		userID, vocabID, input.Note,
		input.MeaningVi, input.DefinitionEn, input.IPA, input.ExampleEn, input.ExampleVi,
		ctxLessonID, ctxQuestionID, ctxTeachingID,
		ctxSourceType, ctxText, ctxLessonTitle, ctxToeicPart, ctxSavedAt,
	).Scan(&savedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		existing, fetchErr := queryItemByID(ctx, tx, userID, vocabID)
		if fetchErr != nil {
			return VocabularyItem{}, fetchErr
		}
		return VocabularyItem{}, &AlreadySavedError{Existing: existing}
	}
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return VocabularyItem{}, &ValidationError{
				Fields: map[string]string{"context": "Referenced lesson, question, or teaching does not exist."},
			}
		}
		return VocabularyItem{}, err
	}

	item, err := queryItemByID(ctx, tx, userID, vocabID)
	if err != nil {
		return VocabularyItem{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return VocabularyItem{}, err
	}
	return item, nil
}

// validateContextNotRestricted enforces FG09 BR-004 on the server by rejecting saves originating
// from Placement (diagnostic), Zone Trial, or Mock assessment contexts.
func validateContextNotRestricted(ctx context.Context, q rowQuerier, userID string, input *normalizedContextInput) error {
	if input == nil {
		return nil
	}
	if input.AttemptID != nil {
		var kind string
		err := q.QueryRow(ctx, `
			SELECT kind
			FROM lesson_attempts
			WHERE id = $1 AND owner_id = $2`,
			*input.AttemptID, userID,
		).Scan(&kind)
		if errors.Is(err, pgx.ErrNoRows) {
			return &ValidationError{
				Fields: map[string]string{"context.attemptId": "Referenced attempt does not exist."},
			}
		}
		if err != nil {
			return err
		}
		if kind != "lesson" {
			return ErrRestrictedContext
		}
	}
	if input.LessonID != nil {
		var isRestricted bool
		err := q.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM assessment_forms WHERE id = $1)
				OR EXISTS (SELECT 1 FROM lesson_attempts WHERE target_id = $1 AND kind IN ('diagnostic', 'test'))`,
			*input.LessonID,
		).Scan(&isRestricted)
		if err != nil {
			return err
		}
		if isRestricted {
			return ErrRestrictedContext
		}
	}
	if input.QuestionID != nil {
		var inRestrictedForm bool
		err := q.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1
				FROM assessment_question_refs aqr
				JOIN assessment_forms af ON af.id = aqr.form_id
				WHERE aqr.question_id = $1
				  AND af.kind IN ('nexus_checkpoint', 'nexus_advanced', 'mock_partial', 'mock_full', 'zone_trial')
			)`,
			*input.QuestionID,
		).Scan(&inRestrictedForm)
		if err != nil {
			return err
		}
		if inRestrictedForm {
			if input.LessonID == nil {
				return ErrRestrictedContext
			}
			var inLesson bool
			err := q.QueryRow(ctx, `
				SELECT EXISTS (SELECT 1 FROM lessons WHERE id = $1)`,
				*input.LessonID,
			).Scan(&inLesson)
			if err != nil {
				return err
			}
			if !inLesson {
				return ErrRestrictedContext
			}
		}
	}
	return nil
}

func (p *PostgresStore) List(ctx context.Context, userID string, filter ListFilter) ([]VocabularyItem, error) {
	var lessonID *string
	if filter.LessonID != "" {
		lessonID = &filter.LessonID
	}
	var searchPattern *string
	if filter.Query != "" {
		escaped := escapeLike(filter.Query)
		pattern := "%" + escaped + "%"
		searchPattern = &pattern
	}

	rows, err := p.pool.Query(ctx, `
		SELECT
			ve.id::text,
			ve.lemma,
			ve.normalized_lemma,
			ve.part_of_speech,
			ve.sense_key,
			CASE WHEN lv.meaning_vi <> '' THEN lv.meaning_vi ELSE ve.meaning_vi END,
			CASE WHEN lv.meaning_vi <> '' THEN lv.definition_en ELSE ve.definition_en END,
			CASE WHEN lv.meaning_vi <> '' THEN lv.ipa ELSE ve.ipa END,
			CASE WHEN lv.meaning_vi <> '' THEN lv.example_en ELSE ve.example_en END,
			CASE WHEN lv.meaning_vi <> '' THEN lv.example_vi ELSE ve.example_vi END,
			lv.note,
			lv.state,
			lv.created_at,
			CASE WHEN lv.context_text IS NOT NULL THEN lv.vocabulary_id::text ELSE NULL END,
			lv.context_lesson_id::text,
			lv.context_question_id::text,
			lv.context_teaching_id::text,
			lv.context_source_type,
			lv.context_text,
			lv.context_lesson_title,
			lv.context_toeic_part,
			COALESCE(lv.context_saved_at, lv.created_at)
		FROM learner_vocabulary lv
		JOIN vocabulary_entries ve ON ve.id = lv.vocabulary_id
		WHERE lv.user_id = $1
		  AND lv.deleted_at IS NULL
		  AND ($2::uuid IS NULL OR lv.context_lesson_id = $2::uuid)
		  AND ($3::text IS NULL OR (
				ve.lemma ILIKE $3 ESCAPE '\'
				OR ve.normalized_lemma ILIKE $3 ESCAPE '\'
				OR (CASE WHEN lv.meaning_vi <> '' THEN lv.meaning_vi ELSE ve.meaning_vi END) ILIKE $3 ESCAPE '\'
				OR lv.note ILIKE $3 ESCAPE '\'
		  ))
		ORDER BY lv.created_at DESC, ve.normalized_lemma ASC`,
		userID, lessonID, searchPattern,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]VocabularyItem, 0)
	for rows.Next() {
		item, err := scanVocabularyItem(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (p *PostgresStore) GetByID(ctx context.Context, userID, vocabularyID string) (VocabularyItem, error) {
	return queryItemByID(ctx, p.pool, userID, vocabularyID)
}

func (p *PostgresStore) Delete(ctx context.Context, userID, vocabularyID string) error {
	tag, err := p.pool.Exec(ctx, `
		UPDATE learner_vocabulary
		SET deleted_at = now(), updated_at = now()
		WHERE user_id = $1 AND vocabulary_id = $2 AND deleted_at IS NULL`,
		userID, vocabularyID,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *PostgresStore) GetReviewQueue(ctx context.Context, userID string, now time.Time) (ReviewQueueResponse, error) {
	var totalSavedCount int
	err := p.pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM learner_vocabulary
		WHERE user_id = $1 AND deleted_at IS NULL`,
		userID,
	).Scan(&totalSavedCount)
	if err != nil {
		return ReviewQueueResponse{}, err
	}

	rows, err := p.pool.Query(ctx, `
		SELECT
			ve.id::text,
			ve.lemma,
			ve.normalized_lemma,
			ve.part_of_speech,
			ve.sense_key,
			CASE WHEN lv.meaning_vi <> '' THEN lv.meaning_vi ELSE ve.meaning_vi END,
			CASE WHEN lv.meaning_vi <> '' THEN lv.definition_en ELSE ve.definition_en END,
			CASE WHEN lv.meaning_vi <> '' THEN lv.ipa ELSE ve.ipa END,
			CASE WHEN lv.meaning_vi <> '' THEN lv.example_en ELSE ve.example_en END,
			CASE WHEN lv.meaning_vi <> '' THEN lv.example_vi ELSE ve.example_vi END,
			lv.note,
			lv.state,
			lv.ease_factor::double precision,
			lv.interval_days,
			lv.repetitions,
			lv.lapses,
			lv.due_at,
			lv.last_reviewed_at,
			CASE WHEN lv.context_text IS NOT NULL THEN lv.vocabulary_id::text ELSE NULL END,
			lv.context_lesson_id::text,
			lv.context_question_id::text,
			lv.context_teaching_id::text,
			lv.context_source_type,
			lv.context_text,
			lv.context_lesson_title,
			lv.context_toeic_part,
			COALESCE(lv.context_saved_at, lv.created_at)
		FROM learner_vocabulary lv
		JOIN vocabulary_entries ve ON ve.id = lv.vocabulary_id
		WHERE lv.user_id = $1
		  AND lv.deleted_at IS NULL
		  AND lv.due_at <= $2
		ORDER BY lv.due_at ASC, ve.normalized_lemma ASC`,
		userID, now.UTC(),
	)
	if err != nil {
		return ReviewQueueResponse{}, err
	}
	defer rows.Close()

	items := make([]ReviewCard, 0)
	for rows.Next() {
		card, err := scanReviewCard(rows)
		if err != nil {
			return ReviewQueueResponse{}, err
		}
		items = append(items, card)
	}
	if err := rows.Err(); err != nil {
		return ReviewQueueResponse{}, err
	}

	return ReviewQueueResponse{
		DueCount:        len(items),
		TotalSavedCount: totalSavedCount,
		Items:           items,
	}, nil
}

func (p *PostgresStore) SubmitReview(ctx context.Context, userID, vocabularyID, reviewEventID, rating string, now time.Time) (ReviewResult, error) {
	tx, err := p.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return ReviewResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// 1. Lock the learner's active vocabulary card row.
	var prev SRSState
	err = tx.QueryRow(ctx, `
		SELECT state, ease_factor::double precision, interval_days, repetitions, lapses, due_at
		FROM learner_vocabulary
		WHERE user_id = $1 AND vocabulary_id = $2 AND deleted_at IS NULL
		FOR UPDATE`,
		userID, vocabularyID,
	).Scan(&prev.State, &prev.EaseFactor, &prev.IntervalDays, &prev.Repetitions, &prev.Lapses, &prev.DueAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ReviewResult{}, ErrNotFound
	}
	if err != nil {
		return ReviewResult{}, err
	}

	// 2. Check idempotency on vocabulary_review_events.id = reviewEventID.
	var (
		evUserID         string
		evVocabID        string
		evRating         string
		evNextDueAt      time.Time
		evNextInterval   int
		evSchedulerVer   string
		evReviewedAt     time.Time
	)
	err = tx.QueryRow(ctx, `
		SELECT user_id::text, vocabulary_id::text, rating, next_due_at, next_interval_days, scheduler_version, reviewed_at
		FROM vocabulary_review_events
		WHERE id = $1`,
		reviewEventID,
	).Scan(&evUserID, &evVocabID, &evRating, &evNextDueAt, &evNextInterval, &evSchedulerVer, &evReviewedAt)
	if err == nil {
		if evUserID != userID || evVocabID != vocabularyID {
			return ReviewResult{}, ErrReviewEventConflict
		}
		if commitErr := tx.Commit(ctx); commitErr != nil {
			return ReviewResult{}, commitErr
		}
		return ReviewResult{
			ReviewEventID:    reviewEventID,
			VocabularyID:     vocabularyID,
			Rating:           evRating,
			State:            prev.State,
			IntervalDays:     evNextInterval,
			EaseFactor:       prev.EaseFactor,
			Repetitions:      prev.Repetitions,
			Lapses:           prev.Lapses,
			DueAt:            evNextDueAt,
			SchedulerVersion: evSchedulerVer,
			ReviewedAt:       evReviewedAt,
			IdempotentReplay: true,
		}, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return ReviewResult{}, err
	}

	// 3. Compute deterministic next SRS schedule.
	reviewTime := now.UTC()
	next, err := ScheduleReview(prev, rating, reviewTime)
	if err != nil {
		return ReviewResult{}, err
	}

	// 4. Insert immutable review history event.
	_, err = tx.Exec(ctx, `
		INSERT INTO vocabulary_review_events (
			id, user_id, vocabulary_id, rating,
			previous_due_at, next_due_at,
			previous_interval_days, next_interval_days,
			scheduler_version, reviewed_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		reviewEventID, userID, vocabularyID, rating,
		prev.DueAt, next.DueAt,
		prev.IntervalDays, next.IntervalDays,
		SchedulerVersion, reviewTime,
	)
	if err != nil {
		return ReviewResult{}, err
	}

	// 5. Update learner_vocabulary SRS schedule.
	_, err = tx.Exec(ctx, `
		UPDATE learner_vocabulary
		SET state = $3,
			ease_factor = $4,
			interval_days = $5,
			repetitions = $6,
			lapses = $7,
			due_at = $8,
			last_reviewed_at = $9,
			updated_at = $9
		WHERE user_id = $1 AND vocabulary_id = $2`,
		userID, vocabularyID,
		next.State, next.EaseFactor, next.IntervalDays, next.Repetitions, next.Lapses, next.DueAt, reviewTime,
	)
	if err != nil {
		return ReviewResult{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return ReviewResult{}, err
	}

	return ReviewResult{
		ReviewEventID:    reviewEventID,
		VocabularyID:     vocabularyID,
		Rating:           rating,
		State:            next.State,
		IntervalDays:     next.IntervalDays,
		EaseFactor:       next.EaseFactor,
		Repetitions:      next.Repetitions,
		Lapses:           next.Lapses,
		DueAt:            next.DueAt,
		SchedulerVersion: SchedulerVersion,
		ReviewedAt:       reviewTime,
		IdempotentReplay: false,
	}, nil
}

func (p *PostgresStore) ListReviews(ctx context.Context, userID, vocabularyID string) ([]ReviewEvent, error) {
	var exists bool
	err := p.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM learner_vocabulary WHERE user_id = $1 AND vocabulary_id = $2
		)`,
		userID, vocabularyID,
	).Scan(&exists)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrNotFound
	}

	rows, err := p.pool.Query(ctx, `
		SELECT
			id::text,
			vocabulary_id::text,
			rating,
			previous_due_at,
			next_due_at,
			previous_interval_days,
			next_interval_days,
			scheduler_version,
			reviewed_at
		FROM vocabulary_review_events
		WHERE user_id = $1 AND vocabulary_id = $2
		ORDER BY reviewed_at DESC`,
		userID, vocabularyID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	events := make([]ReviewEvent, 0)
	for rows.Next() {
		var ev ReviewEvent
		if err := rows.Scan(
			&ev.ID,
			&ev.VocabularyID,
			&ev.Rating,
			&ev.PreviousDueAt,
			&ev.NextDueAt,
			&ev.PreviousIntervalDays,
			&ev.NextIntervalDays,
			&ev.SchedulerVersion,
			&ev.ReviewedAt,
		); err != nil {
			return nil, err
		}
		events = append(events, ev)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return events, nil
}

func scanReviewCard(row pgx.Row) (ReviewCard, error) {
	var card ReviewCard
	var (
		ctxID        *string
		lessonID     *string
		questionID   *string
		teachingID   *string
		sourceType   *string
		contextText  *string
		lessonTitle  *string
		toeicPart    *int16
		ctxCreatedAt *time.Time
	)
	err := row.Scan(
		&card.VocabularyID,
		&card.Word,
		&card.NormalizedWord,
		&card.PartOfSpeech,
		&card.SenseKey,
		&card.MeaningVi,
		&card.DefinitionEn,
		&card.IPA,
		&card.ExampleEn,
		&card.ExampleVi,
		&card.Note,
		&card.State,
		&card.EaseFactor,
		&card.IntervalDays,
		&card.Repetitions,
		&card.Lapses,
		&card.DueAt,
		&card.LastReviewedAt,
		&ctxID,
		&lessonID,
		&questionID,
		&teachingID,
		&sourceType,
		&contextText,
		&lessonTitle,
		&toeicPart,
		&ctxCreatedAt,
	)
	if err != nil {
		return ReviewCard{}, err
	}
	if ctxID != nil && sourceType != nil && contextText != nil && lessonTitle != nil && toeicPart != nil && ctxCreatedAt != nil {
		card.Context = &VocabularyContext{
			ID:          *ctxID,
			LessonID:    lessonID,
			QuestionID:  questionID,
			TeachingID:  teachingID,
			SourceType:  *sourceType,
			ContextText: *contextText,
			LessonTitle: *lessonTitle,
			ToeicPart:   int(*toeicPart),
			CreatedAt:   *ctxCreatedAt,
		}
	}
	return card, nil
}

type rowQuerier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func queryItemByID(ctx context.Context, q rowQuerier, userID, vocabularyID string) (VocabularyItem, error) {
	row := q.QueryRow(ctx, `
		SELECT
			ve.id::text,
			ve.lemma,
			ve.normalized_lemma,
			ve.part_of_speech,
			ve.sense_key,
			CASE WHEN lv.meaning_vi <> '' THEN lv.meaning_vi ELSE ve.meaning_vi END,
			CASE WHEN lv.meaning_vi <> '' THEN lv.definition_en ELSE ve.definition_en END,
			CASE WHEN lv.meaning_vi <> '' THEN lv.ipa ELSE ve.ipa END,
			CASE WHEN lv.meaning_vi <> '' THEN lv.example_en ELSE ve.example_en END,
			CASE WHEN lv.meaning_vi <> '' THEN lv.example_vi ELSE ve.example_vi END,
			lv.note,
			lv.state,
			lv.created_at,
			CASE WHEN lv.context_text IS NOT NULL THEN lv.vocabulary_id::text ELSE NULL END,
			lv.context_lesson_id::text,
			lv.context_question_id::text,
			lv.context_teaching_id::text,
			lv.context_source_type,
			lv.context_text,
			lv.context_lesson_title,
			lv.context_toeic_part,
			COALESCE(lv.context_saved_at, lv.created_at)
		FROM learner_vocabulary lv
		JOIN vocabulary_entries ve ON ve.id = lv.vocabulary_id
		WHERE lv.user_id = $1 AND lv.vocabulary_id = $2 AND lv.deleted_at IS NULL`,
		userID, vocabularyID,
	)
	item, err := scanVocabularyItem(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return VocabularyItem{}, ErrNotFound
	}
	return item, err
}

func scanVocabularyItem(row pgx.Row) (VocabularyItem, error) {
	var item VocabularyItem
	var (
		ctxID        *string
		lessonID     *string
		questionID   *string
		teachingID   *string
		sourceType   *string
		contextText  *string
		lessonTitle  *string
		toeicPart    *int16
		ctxCreatedAt *time.Time
	)
	err := row.Scan(
		&item.VocabularyID,
		&item.Word,
		&item.NormalizedWord,
		&item.PartOfSpeech,
		&item.SenseKey,
		&item.MeaningVi,
		&item.DefinitionEn,
		&item.IPA,
		&item.ExampleEn,
		&item.ExampleVi,
		&item.Note,
		&item.State,
		&item.SavedAt,
		&ctxID,
		&lessonID,
		&questionID,
		&teachingID,
		&sourceType,
		&contextText,
		&lessonTitle,
		&toeicPart,
		&ctxCreatedAt,
	)
	if err != nil {
		return VocabularyItem{}, err
	}
	if ctxID != nil && sourceType != nil && contextText != nil && lessonTitle != nil && toeicPart != nil && ctxCreatedAt != nil {
		item.Context = &VocabularyContext{
			ID:          *ctxID,
			LessonID:    lessonID,
			QuestionID:  questionID,
			TeachingID:  teachingID,
			SourceType:  *sourceType,
			ContextText: *contextText,
			LessonTitle: *lessonTitle,
			ToeicPart:   int(*toeicPart),
			CreatedAt:   *ctxCreatedAt,
		}
	}
	return item, nil
}

func escapeLike(value string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return replacer.Replace(value)
}
