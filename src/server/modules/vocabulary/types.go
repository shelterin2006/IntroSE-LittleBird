package vocabulary

import (
	"errors"
	"time"
)

var (
	ErrNotFound            = errors.New("vocabulary entry not found")
	ErrInvalidInput        = errors.New("invalid vocabulary input")
	ErrRestrictedContext   = errors.New("saving vocabulary is not allowed in restricted assessment contexts")
	ErrReviewEventConflict = errors.New("review event id already used for another card or learner")
)

// ValidationError carries field-level validation failures for 422 responses.
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string { return "vocabulary validation failed" }

// AlreadySavedError is returned when the learner already saved the same normalized word sense.
type AlreadySavedError struct {
	Existing VocabularyItem
}

func (e *AlreadySavedError) Error() string { return "vocabulary entry already saved" }

// VocabularyContextInput describes the optional lesson/question/teaching source context for a word.
type VocabularyContextInput struct {
	AttemptID   string `json:"attemptId,omitempty"`
	LessonID    string `json:"lessonId,omitempty"`
	QuestionID  string `json:"questionId,omitempty"`
	TeachingID  string `json:"teachingId,omitempty"`
	SourceType  string `json:"sourceType,omitempty"`
	ContextText string `json:"contextText"`
	LessonTitle string `json:"lessonTitle"`
	ToeicPart   int    `json:"toeicPart"`
}

// SaveVocabularyInput is the learner-submitted payload for POST /api/v1/vocabulary.
// Learner identity is never accepted here; it is derived strictly from auth.FromContext.
type SaveVocabularyInput struct {
	Word         string                  `json:"word"`
	PartOfSpeech string                  `json:"partOfSpeech"`
	SenseKey     string                  `json:"senseKey,omitempty"`
	MeaningVi    string                  `json:"meaningVi"`
	DefinitionEn string                  `json:"definitionEn,omitempty"`
	IPA          string                  `json:"ipa,omitempty"`
	ExampleEn    string                  `json:"exampleEn,omitempty"`
	ExampleVi    string                  `json:"exampleVi,omitempty"`
	Note         string                  `json:"note,omitempty"`
	Context      *VocabularyContextInput `json:"context,omitempty"`
}

// VocabularyContext is the persisted context snapshot returned with a saved vocabulary entry.
type VocabularyContext struct {
	ID          string    `json:"id"`
	LessonID    *string   `json:"lessonId,omitempty"`
	QuestionID  *string   `json:"questionId,omitempty"`
	TeachingID  *string   `json:"teachingId,omitempty"`
	SourceType  string    `json:"sourceType"`
	ContextText string    `json:"contextText"`
	LessonTitle string    `json:"lessonTitle"`
	ToeicPart   int       `json:"toeicPart"`
	CreatedAt   time.Time `json:"createdAt"`
}

// VocabularyItem represents a learner's saved vocabulary entry joined with canonical details
// and its latest lesson context snapshot.
type VocabularyItem struct {
	VocabularyID   string             `json:"vocabularyId"`
	Word           string             `json:"word"`
	NormalizedWord string             `json:"normalizedWord"`
	PartOfSpeech   string             `json:"partOfSpeech"`
	SenseKey       string             `json:"senseKey"`
	MeaningVi      string             `json:"meaningVi"`
	DefinitionEn   string             `json:"definitionEn"`
	IPA            string             `json:"ipa"`
	ExampleEn      string             `json:"exampleEn"`
	ExampleVi      string             `json:"exampleVi"`
	Note           string             `json:"note"`
	State          string             `json:"state"`
	SavedAt        time.Time          `json:"savedAt"`
	Context        *VocabularyContext `json:"context,omitempty"`
}

// VocabularyListResponse wraps the list of saved entries returned by GET /api/v1/vocabulary.
type VocabularyListResponse struct {
	Items []VocabularyItem `json:"items"`
}

// ListFilter carries optional query filters for listing a learner's vocabulary notebook.
type ListFilter struct {
	LessonID string
	Query    string
}

// ReviewCard represents a due learner vocabulary card returned by GET /api/v1/vocabulary/review-queue.
type ReviewCard struct {
	VocabularyID   string             `json:"vocabularyId"`
	Word           string             `json:"word"`
	NormalizedWord string             `json:"normalizedWord"`
	PartOfSpeech   string             `json:"partOfSpeech"`
	SenseKey       string             `json:"senseKey"`
	MeaningVi      string             `json:"meaningVi"`
	DefinitionEn   string             `json:"definitionEn"`
	IPA            string             `json:"ipa"`
	ExampleEn      string             `json:"exampleEn"`
	ExampleVi      string             `json:"exampleVi"`
	Note           string             `json:"note"`
	Context        *VocabularyContext `json:"context,omitempty"`
	State          string             `json:"state"`
	EaseFactor     float64            `json:"easeFactor"`
	IntervalDays   int                `json:"intervalDays"`
	Repetitions    int                `json:"repetitions"`
	Lapses         int                `json:"lapses"`
	DueAt          time.Time          `json:"dueAt"`
	LastReviewedAt *time.Time         `json:"lastReviewedAt,omitempty"`
}

// ReviewQueueResponse wraps due cards and aggregate counts for empty-state differentiation.
type ReviewQueueResponse struct {
	DueCount        int          `json:"dueCount"`
	TotalSavedCount int          `json:"totalSavedCount"`
	Items           []ReviewCard `json:"items"`
}

// SubmitReviewInput is the client payload for POST /api/v1/vocabulary/{vocabularyId}/review.
type SubmitReviewInput struct {
	ReviewEventID string `json:"reviewEventId"`
	Rating        string `json:"rating"`
}

// ReviewResult is returned by POST /api/v1/vocabulary/{vocabularyId}/review.
type ReviewResult struct {
	ReviewEventID    string    `json:"reviewEventId"`
	VocabularyID     string    `json:"vocabularyId"`
	Rating           string    `json:"rating"`
	State            string    `json:"state"`
	IntervalDays     int       `json:"intervalDays"`
	EaseFactor       float64   `json:"easeFactor"`
	Repetitions      int       `json:"repetitions"`
	Lapses           int       `json:"lapses"`
	DueAt            time.Time `json:"dueAt"`
	SchedulerVersion string    `json:"schedulerVersion"`
	ReviewedAt       time.Time `json:"reviewedAt"`
	IdempotentReplay bool      `json:"idempotentReplay"`
}

// ReviewEvent represents an immutable row in vocabulary_review_events.
type ReviewEvent struct {
	ID                   string    `json:"id"`
	VocabularyID         string    `json:"vocabularyId"`
	Rating               string    `json:"rating"`
	PreviousDueAt        time.Time `json:"previousDueAt"`
	NextDueAt            time.Time `json:"nextDueAt"`
	PreviousIntervalDays int       `json:"previousIntervalDays"`
	NextIntervalDays     int       `json:"nextIntervalDays"`
	SchedulerVersion     string    `json:"schedulerVersion"`
	ReviewedAt           time.Time `json:"reviewedAt"`
}

// ReviewHistoryResponse wraps review history events for a single vocabulary card.
type ReviewHistoryResponse struct {
	Items []ReviewEvent `json:"items"`
}
