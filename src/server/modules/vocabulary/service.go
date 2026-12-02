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
}

type normalizedContextInput struct {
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

		lessonID := optionalUUID(input.Context.LessonID, "context.lessonId", fields)
		questionID := optionalUUID(input.Context.QuestionID, "context.questionId", fields)
		teachingID := optionalUUID(input.Context.TeachingID, "context.teachingId", fields)

		normCtx = &normalizedContextInput{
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

	// Find or insert the canonical published vocabulary entry by (normalized_lemma, part_of_speech, sense_key).
	var vocabID string
	err = tx.QueryRow(ctx, `
		INSERT INTO vocabulary_entries (
			lemma, normalized_lemma, part_of_speech, sense_key,
			meaning_vi, definition_en, ipa, example_en, example_vi, status
		)
		VALUES ($1, lower(btrim($2::text)), $3, $4, $5, $6, $7, $8, $9, 'published')
		ON CONFLICT (normalized_lemma, part_of_speech, sense_key) DO NOTHING
		RETURNING id::text`,
		input.Word, input.Word, input.PartOfSpeech, input.SenseKey,
		input.MeaningVi, input.DefinitionEn, input.IPA, input.ExampleEn, input.ExampleVi,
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

	// Enforce per-learner deduplication via PRIMARY KEY (user_id, vocabulary_id).
	// Existing SRS columns (state, ease_factor, interval_days, repetitions, lapses, due_at) use their table defaults.
	var savedAt time.Time
	err = tx.QueryRow(ctx, `
		INSERT INTO learner_vocabulary (user_id, vocabulary_id, note)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id, vocabulary_id) DO NOTHING
		RETURNING created_at`,
		userID, vocabID, input.Note,
	).Scan(&savedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		existing, fetchErr := queryItemByID(ctx, tx, userID, vocabID)
		if fetchErr != nil {
			return VocabularyItem{}, fetchErr
		}
		return VocabularyItem{}, &AlreadySavedError{Existing: existing}
	}
	if err != nil {
		return VocabularyItem{}, err
	}

	if input.Context != nil {
		_, err = tx.Exec(ctx, `
			INSERT INTO vocabulary_contexts (
				vocabulary_id, lesson_id, question_id, teaching_id,
				source_type, context_text, source_title_snapshot, source_part_snapshot
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			vocabID,
			input.Context.LessonID,
			input.Context.QuestionID,
			input.Context.TeachingID,
			input.Context.SourceType,
			input.Context.ContextText,
			input.Context.LessonTitle,
			input.Context.ToeicPart,
		)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23503" {
				return VocabularyItem{}, &ValidationError{
					Fields: map[string]string{"context": "Referenced lesson, question, or teaching does not exist."},
				}
			}
			return VocabularyItem{}, err
		}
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
			ve.meaning_vi,
			ve.definition_en,
			ve.ipa,
			ve.example_en,
			ve.example_vi,
			lv.note,
			lv.state,
			lv.created_at,
			ctx.id::text,
			ctx.lesson_id::text,
			ctx.question_id::text,
			ctx.teaching_id::text,
			ctx.source_type,
			ctx.context_text,
			ctx.source_title_snapshot,
			ctx.source_part_snapshot,
			ctx.created_at
		FROM learner_vocabulary lv
		JOIN vocabulary_entries ve ON ve.id = lv.vocabulary_id
		LEFT JOIN LATERAL (
			SELECT
				vc.id,
				vc.lesson_id,
				vc.question_id,
				vc.teaching_id,
				vc.source_type,
				vc.context_text,
				vc.source_title_snapshot,
				vc.source_part_snapshot,
				vc.created_at
			FROM vocabulary_contexts vc
			WHERE vc.vocabulary_id = lv.vocabulary_id
			ORDER BY vc.created_at DESC, vc.id DESC
			LIMIT 1
		) ctx ON true
		WHERE lv.user_id = $1
		  AND ($2::uuid IS NULL OR EXISTS (
				SELECT 1
				FROM vocabulary_contexts vcf
				WHERE vcf.vocabulary_id = lv.vocabulary_id
				  AND vcf.lesson_id = $2::uuid
		  ))
		  AND ($3::text IS NULL OR (
				ve.lemma ILIKE $3 ESCAPE '\'
				OR ve.normalized_lemma ILIKE $3 ESCAPE '\'
				OR ve.meaning_vi ILIKE $3 ESCAPE '\'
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
		DELETE FROM learner_vocabulary
		WHERE user_id = $1 AND vocabulary_id = $2`,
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
			ve.meaning_vi,
			ve.definition_en,
			ve.ipa,
			ve.example_en,
			ve.example_vi,
			lv.note,
			lv.state,
			lv.created_at,
			ctx.id::text,
			ctx.lesson_id::text,
			ctx.question_id::text,
			ctx.teaching_id::text,
			ctx.source_type,
			ctx.context_text,
			ctx.source_title_snapshot,
			ctx.source_part_snapshot,
			ctx.created_at
		FROM learner_vocabulary lv
		JOIN vocabulary_entries ve ON ve.id = lv.vocabulary_id
		LEFT JOIN LATERAL (
			SELECT
				vc.id,
				vc.lesson_id,
				vc.question_id,
				vc.teaching_id,
				vc.source_type,
				vc.context_text,
				vc.source_title_snapshot,
				vc.source_part_snapshot,
				vc.created_at
			FROM vocabulary_contexts vc
			WHERE vc.vocabulary_id = lv.vocabulary_id
			ORDER BY vc.created_at DESC, vc.id DESC
			LIMIT 1
		) ctx ON true
		WHERE lv.user_id = $1 AND lv.vocabulary_id = $2`,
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
