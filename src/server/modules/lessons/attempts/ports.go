package attempts

import (
	"context"
	"errors"
	"time"
)

var (
	ErrNotFound    = errors.New("attempt or target not found")
	ErrForbidden   = errors.New("attempt is not owned by the caller")
	ErrConflict    = errors.New("attempt state conflict")
	ErrUnavailable = errors.New("required content or resource is unavailable")
	ErrMapLocked   = errors.New("map is locked for this learner")
)

// Transaction exposes every repository required by one start/save/submit operation.
// Implementations must commit the callback completely or roll it back completely.
type Transaction interface {
	AuthorizedLessonForStart(ctx context.Context, ownerID, lessonID string) (Lesson, error)
	PracticeLessonForStart(ctx context.Context, ownerID, locationID, placementID string) (Lesson, error)
	Attempt(ctx context.Context, attemptID string) (Attempt, error)
	PutAttempt(ctx context.Context, attempt Attempt) error
	Result(ctx context.Context, attemptID string) (Result, error)
	PutResult(ctx context.Context, result Result) error
	AwardLessonCompletion(ctx context.Context, attemptID string, amount int) error
	PutDiagnosticResult(ctx context.Context, result DiagnosticResult) error
}

type Transactor interface {
	WithinTransaction(ctx context.Context, fn func(Transaction) error) error
}

type AttemptAccessAction string

const (
	AttemptAccessRead     AttemptAccessAction = "read"
	AttemptAccessResource AttemptAccessAction = "resource"
	AttemptAccessSave     AttemptAccessAction = "save"
	AttemptAccessSubmit   AttemptAccessAction = "submit"
)

// AttemptAccessGuard runs in the attempt transaction after ownership is verified.
// Read may additionally return the attempt's authoritative Quest binding.
type AttemptAccessGuard func(context.Context, Transaction, string, string, AttemptAccessAction) (*QuestContext, error)

type GradeFunc func(attemptID string, manifest Manifest, answers []Answer) (Result, error)
type EstimateFunc func(result Result, manifest Manifest) PracticeScoreEstimate

// IDGenerator and Clock keep tests deterministic and production policy injectable.
type IDGenerator interface{ NewID() string }
type Clock interface{ Now() time.Time }

type CategoryResult struct {
	Skill                  Skill    `json:"skill,omitempty"`
	ToeicPart              int      `json:"toeicPart,omitempty"`
	AssessmentStatus       string   `json:"assessmentStatus"`
	TotalCount             int      `json:"totalCount"`
	CorrectCount           int      `json:"correctCount"`
	IncorrectAnsweredCount int      `json:"incorrectAnsweredCount"`
	UnansweredCount        int      `json:"unansweredCount"`
	Accuracy               *float64 `json:"accuracy"`
}

type ItemFeedback struct {
	QuestionID         string       `json:"questionId"`
	QuestionVersion    int          `json:"questionVersion"`
	GroupID            string       `json:"groupId"`
	GroupVersion       int          `json:"groupVersion"`
	Skill              Skill        `json:"skill"`
	ToeicPart          int          `json:"toeicPart"`
	SelectedOptionID   *string      `json:"selectedOptionId"`
	CorrectOptionID    string       `json:"correctOptionId"`
	IsCorrect          bool         `json:"isCorrect"`
	Outcome            string       `json:"outcome"`
	Explanation        string       `json:"explanation"`
	ReviewResourceRefs []VersionRef `json:"reviewResourceRefs"`
	Evidence           string       `json:"evidence,omitempty"`
}

type Result struct {
	SchemaVersion          int                    `json:"schemaVersion"`
	AttemptID              string                 `json:"attemptId"`
	TotalCount             int                    `json:"totalCount"`
	CorrectCount           int                    `json:"correctCount"`
	IncorrectAnsweredCount int                    `json:"incorrectAnsweredCount"`
	UnansweredCount        int                    `json:"unansweredCount"`
	Accuracy               float64                `json:"accuracy"`
	SkillResults           []CategoryResult       `json:"skillResults"`
	PartResults            []CategoryResult       `json:"partResults"`
	Feedback               []ItemFeedback         `json:"feedback"`
	PracticeScoreEstimate  *PracticeScoreEstimate `json:"practiceScoreEstimate,omitempty"`
	StartingStage          string                 `json:"startingStage,omitempty"`
	WeakSkills             *[]Skill               `json:"weakSkills,omitempty"`
	ScoringVersion         string                 `json:"scoringVersion,omitempty"`
}

type PracticeScoreEstimate struct {
	Status                 string          `json:"status"`
	MethodVersion          string          `json:"methodVersion"`
	TestFormID             string          `json:"testFormId,omitempty"`
	ConversionTableVersion string          `json:"conversionTableVersion,omitempty"`
	PolicyVersion          string          `json:"policyVersion,omitempty"`
	Skills                 []SkillEstimate `json:"skills"`
	EstimatedTotalScore    *int            `json:"estimatedTotalScore,omitempty"`
	UnavailableReason      string          `json:"unavailableReason,omitempty"`
}

type SkillEstimate struct {
	Skill             Skill  `json:"skill"`
	Status            string `json:"status"`
	SampleCount       int    `json:"sampleCount"`
	CorrectCount      int    `json:"correctCount"`
	Raw100            *int   `json:"raw100,omitempty"`
	EstimatedScore    *int   `json:"estimatedScore,omitempty"`
	Extrapolated      bool   `json:"extrapolated"`
	UnavailableReason string `json:"unavailableReason,omitempty"`
}

type DiagnosticResult struct {
	AttemptID      string  `json:"attemptId"`
	StartingStage  string  `json:"startingStage"`
	WeakSkills     []Skill `json:"weakSkills"`
	ScoringVersion string  `json:"scoringVersion"`
}
