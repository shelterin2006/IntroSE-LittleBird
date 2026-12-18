// Package content implements FG02 content management: draft authoring, transactional publication
// and archival of lessons and single-choice questions, plus key-free readers for FG03/FG04.
package content

import (
	"errors"
	"time"
)

// Lesson lifecycle, skills and question types.
const (
	StatusDraft     = "draft"
	StatusPublished = "published"
	StatusArchived  = "archived"

	SkillListening = "listening"
	SkillReading   = "reading"

	TypeSingleChoice = "single_choice"
)

// Lesson is a stored lesson row.
type Lesson struct {
	ID          string
	Slug        string
	Title       string
	Description string
	ToeicPart   int
	Skill       string
	Status      string
	Version     int
	CreatedBy   string
	PublishedAt *time.Time
	ArchivedAt  *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// LessonSummary is a lesson with its question count, used by lists.
type LessonSummary struct {
	Lesson
	QuestionCount int
}

// Option is one answer choice.
type Option struct {
	ID    string
	Label string
	Text  string
}

// Question is a stored question with its ordered options and correct option.
type Question struct {
	ID               string
	LessonID         string
	Prompt           string
	Type             string
	Position         int
	Passage          *string
	AudioURL         *string
	Explanation      string
	SourceNumber     *int
	DifficultyLevel  *int
	DifficultyStatus *string
	Options          []Option
	CorrectOptionID  string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// Teaching mirrors the existing lesson-owned teachings row.
type Teaching struct {
	ID           string `json:"id"`
	LessonID     string `json:"lessonId"`
	Kind         string `json:"kind"`
	Title        string `json:"title"`
	Body         string `json:"body"`
	DisplayPhase string `json:"displayPhase"`
	Position     int    `json:"position"`
}

// LessonCreate is the request body of POST /admin/lessons.
type LessonCreate struct {
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	Description string `json:"description"`
	ToeicPart   int    `json:"toeicPart"`
	Skill       string `json:"skill"`
}

// LessonPatch is the request body of PATCH /admin/lessons/{id}; omitted fields keep their value.
type LessonPatch struct {
	Slug        *string `json:"slug"`
	Title       *string `json:"title"`
	Description *string `json:"description"`
	ToeicPart   *int    `json:"toeicPart"`
	Skill       *string `json:"skill"`
}

// OptionWrite is one option in a QuestionWrite.
type OptionWrite struct {
	Label string `json:"label"`
	Text  string `json:"text"`
}

// QuestionWrite is the complete question payload for create and update.
type QuestionWrite struct {
	BaseRevision       *int64        `json:"baseRevision,omitempty"`
	Prompt             string        `json:"prompt"`
	Position           int           `json:"position"`
	Type               string        `json:"type"`
	Options            []OptionWrite `json:"options"`
	CorrectOptionLabel string        `json:"correctOptionLabel"`
	Explanation        string        `json:"explanation"`
	AudioURL           *string       `json:"audioUrl"`
	Passage            *string       `json:"passage"`
	SourceNumber       *int          `json:"sourceNumber,omitempty"`
	DifficultyLevel    *int          `json:"difficultyLevel,omitempty"`
	DifficultyStatus   *string       `json:"difficultyStatus,omitempty"`
}

// FieldErrors maps a request field path (for example "questions[0].audioUrl") to a message.
type FieldErrors map[string]string

// Domain errors mapped to HTTP responses by the handler.
var (
	ErrNotFound    = errors.New("content not found")
	ErrImmutable   = errors.New("content is not a draft")
	ErrReferenced  = errors.New("content is referenced by other records")
	ErrUnavailable = errors.New("lesson is not available for new attempts")
)

// ValidationError reports invalid input (Code VALIDATION_ERROR) or an unpublishable lesson
// (Code PUBLICATION_INVALID).
type ValidationError struct {
	Code    string
	Message string
	Fields  FieldErrors
}

func (e *ValidationError) Error() string { return e.Code + ": " + e.Message }

// ConflictError reports a uniqueness conflict such as a duplicate slug or question position.
type ConflictError struct {
	Fields FieldErrors
}

func (e *ConflictError) Error() string { return "content conflict" }

// LifecycleError reports an action that the lesson's current status does not allow.
type LifecycleError struct {
	Message string
}

func (e *LifecycleError) Error() string { return e.Message }

// OptionDTO is an option as returned to clients.
type OptionDTO struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Text  string `json:"text"`
}

// LessonDTO is the authoring view of a lesson.
type LessonDTO struct {
	ID          string     `json:"id"`
	Slug        string     `json:"slug"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	ToeicPart   int        `json:"toeicPart"`
	Skill       string     `json:"skill"`
	Status      string     `json:"status"`
	Version     int        `json:"version"`
	CreatedBy   string     `json:"createdBy"`
	PublishedAt *time.Time `json:"publishedAt,omitempty"`
	ArchivedAt  *time.Time `json:"archivedAt,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

// LessonSummaryDTO is a list item.
type LessonSummaryDTO struct {
	LessonDTO
	QuestionCount int `json:"questionCount"`
}

// LessonDetailDTO is the authoring lesson with every question, key and explanation (admin only).
type LessonDetailDTO struct {
	LessonDTO
	Questions     []AuthoringQuestionDTO `json:"questions"`
	DraftRevision int64                  `json:"draftRevision,omitempty"`
}

// AuthoringQuestionDTO exposes the answer key and explanation; it is only served behind RequireAdmin.
type AuthoringQuestionDTO struct {
	ID                 string      `json:"id"`
	LessonID           string      `json:"lessonId"`
	Prompt             string      `json:"prompt"`
	Type               string      `json:"type"`
	Position           int         `json:"position"`
	Passage            *string     `json:"passage,omitempty"`
	AudioURL           *string     `json:"audioUrl,omitempty"`
	Explanation        string      `json:"explanation"`
	Options            []OptionDTO `json:"options"`
	CorrectOptionID    string      `json:"correctOptionId"`
	CorrectOptionLabel string      `json:"correctOptionLabel"`
	CreatedAt          time.Time   `json:"createdAt"`
	UpdatedAt          time.Time   `json:"updatedAt"`
}

// PublicLessonSummary is a learner-facing list item.
type PublicLessonSummary struct {
	ID            string `json:"id"`
	Slug          string `json:"slug"`
	Title         string `json:"title"`
	Description   string `json:"description"`
	ToeicPart     int    `json:"toeicPart"`
	Skill         string `json:"skill"`
	Version       int    `json:"version"`
	QuestionCount int    `json:"questionCount"`
}

// PublicLesson is learner-facing content. It never contains answer keys, correctness or explanations.
type PublicLesson struct {
	ID          string           `json:"id"`
	Slug        string           `json:"slug"`
	Title       string           `json:"title"`
	Description string           `json:"description"`
	ToeicPart   int              `json:"toeicPart"`
	Skill       string           `json:"skill"`
	Version     int              `json:"version"`
	Questions   []PublicQuestion `json:"questions"`
}

// PublicQuestion is a learner-facing question.
type PublicQuestion struct {
	ID       string      `json:"id"`
	Prompt   string      `json:"prompt"`
	Type     string      `json:"type"`
	Position int         `json:"position"`
	Options  []OptionDTO `json:"options"`
	AudioURL *string     `json:"audioUrl,omitempty"`
	Passage  *string     `json:"passage,omitempty"`
}

func utcPtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	u := t.UTC()
	return &u
}

func toLessonDTO(l Lesson) LessonDTO {
	return LessonDTO{
		ID: l.ID, Slug: l.Slug, Title: l.Title, Description: l.Description,
		ToeicPart: l.ToeicPart, Skill: l.Skill, Status: l.Status, Version: l.Version, CreatedBy: l.CreatedBy,
		PublishedAt: utcPtr(l.PublishedAt), ArchivedAt: utcPtr(l.ArchivedAt),
		CreatedAt: l.CreatedAt.UTC(), UpdatedAt: l.UpdatedAt.UTC(),
	}
}

func toOptionDTOs(options []Option) []OptionDTO {
	out := make([]OptionDTO, 0, len(options))
	for _, o := range options {
		out = append(out, OptionDTO{ID: o.ID, Label: o.Label, Text: o.Text})
	}
	return out
}

func toAuthoringQuestionDTO(q Question) AuthoringQuestionDTO {
	label := ""
	for _, o := range q.Options {
		if o.ID == q.CorrectOptionID {
			label = o.Label
		}
	}
	return AuthoringQuestionDTO{
		ID: q.ID, LessonID: q.LessonID, Prompt: q.Prompt, Type: q.Type, Position: q.Position,
		Passage: q.Passage, AudioURL: q.AudioURL, Explanation: q.Explanation,
		Options: toOptionDTOs(q.Options), CorrectOptionID: q.CorrectOptionID, CorrectOptionLabel: label,
		CreatedAt: q.CreatedAt.UTC(), UpdatedAt: q.UpdatedAt.UTC(),
	}
}

func toLessonDetailDTO(l Lesson, questions []Question) LessonDetailDTO {
	out := LessonDetailDTO{LessonDTO: toLessonDTO(l), Questions: make([]AuthoringQuestionDTO, 0, len(questions))}
	for _, q := range questions {
		out.Questions = append(out.Questions, toAuthoringQuestionDTO(q))
	}
	return out
}

func toPublicLesson(l Lesson, questions []Question) PublicLesson {
	out := PublicLesson{
		ID: l.ID, Slug: l.Slug, Title: l.Title, Description: l.Description,
		ToeicPart: l.ToeicPart, Skill: l.Skill, Version: l.Version,
		Questions: make([]PublicQuestion, 0, len(questions)),
	}
	for _, q := range questions {
		out.Questions = append(out.Questions, PublicQuestion{
			ID: q.ID, Prompt: q.Prompt, Type: q.Type, Position: q.Position,
			Options: toOptionDTOs(q.Options), AudioURL: q.AudioURL, Passage: q.Passage,
		})
	}
	return out
}
