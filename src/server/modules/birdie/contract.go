package birdie

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"unicode/utf8"
)

const (
	MaxRequestBytes = 192 * 1024
	MaxMessageRunes = 2000
	MaxHistory      = 6
	maxIDRunes      = 128
)

type Action string
type ContextType string

const (
	ExplainContent     Action = "EXPLAIN_CONTENT"
	ExplainWithSources Action = "EXPLAIN_WITH_SOURCES"
	ExplainMistake     Action = "EXPLAIN_MISTAKE"
	SuggestPractice    Action = "SUGGEST_PRACTICE"

	FreeChat           ContextType = "FREE_CHAT"
	WorldMap           ContextType = "WORLD_MAP"
	LessonTeaching     ContextType = "LESSON_TEACHING"
	QuestionReview     ContextType = "QUESTION_REVIEW"
	NotebookWord       ContextType = "NOTEBOOK_WORD"
	SpacedReviewResult ContextType = "SPACED_REVIEW_RESULT"
)

var (
	ErrInvalidRequest  = errors.New("INVALID_REQUEST")
	ErrInvalidContext  = errors.New("INVALID_CONTEXT")
	ErrContextDisabled = errors.New("CONTEXT_NOT_ENABLED")
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Context struct {
	Type      ContextType
	ID        string
	AttemptID string
}

type ChatRequest struct {
	Action  Action
	Context Context
	Message string
	History []Message
}

type Example struct {
	English    string `json:"english"`
	Vietnamese string `json:"vietnamese"`
}

type ChatResponse struct {
	Answer          string    `json:"answer"`
	Examples        []Example `json:"examples"`
	KeyTakeaway     string    `json:"keyTakeaway"`
	RelatedConcepts []string  `json:"relatedConcepts"`
	// Kept empty for older clients that still read this field.
	RecommendedLessonIDs []string          `json:"recommendedLessonIds"`
	EvidenceRefs         []string          `json:"evidenceRefs"`
	FollowUpQuestions    []string          `json:"followUpQuestions"`
	Sources              []KnowledgeSource `json:"sources,omitempty"`
	Mode                 string            `json:"mode,omitempty"`
}

func DecodeChatRequest(body io.Reader) (ChatRequest, error) {
	raw, err := io.ReadAll(io.LimitReader(body, MaxRequestBytes+1))
	if err != nil || len(raw) > MaxRequestBytes || !utf8.Valid(raw) {
		return ChatRequest{}, ErrInvalidRequest
	}

	var wire struct {
		Action  Action    `json:"action"`
		Message string    `json:"message"`
		History []Message `json:"history"`
		Context struct {
			Type      ContextType     `json:"type"`
			ID        json.RawMessage `json:"id"`
			AttemptID json.RawMessage `json:"attemptId"`
		} `json:"context"`
	}
	if err := decodeStrict(raw, &wire); err != nil || !validText(wire.Message, MaxMessageRunes) || len(wire.History) > MaxHistory {
		return ChatRequest{}, ErrInvalidRequest
	}
	for _, message := range wire.History {
		if (message.Role != "user" && message.Role != "assistant") || !validText(message.Content, MaxMessageRunes) {
			return ChatRequest{}, ErrInvalidRequest
		}
	}
	req := ChatRequest{Action: wire.Action, Message: wire.Message, History: wire.History}
	req.Context.Type = wire.Context.Type
	switch req.Context.Type {
	case FreeChat, WorldMap:
		if wire.Context.ID != nil || wire.Context.AttemptID != nil {
			return ChatRequest{}, ErrInvalidContext
		}
	case QuestionReview:
		if !parseID(wire.Context.ID, &req.Context.ID) || !parseID(wire.Context.AttemptID, &req.Context.AttemptID) {
			return ChatRequest{}, ErrInvalidContext
		}
	case LessonTeaching, NotebookWord, SpacedReviewResult:
		if wire.Context.AttemptID != nil || !parseID(wire.Context.ID, &req.Context.ID) {
			return ChatRequest{}, ErrInvalidContext
		}
	default:
		return ChatRequest{}, ErrInvalidContext
	}
	return req, nil
}

// ValidateActionContext runs after authentication and assessment policy.
func (r ChatRequest) ValidateActionContext() error {
	switch r.Action {
	case ExplainContent, ExplainWithSources, ExplainMistake, SuggestPractice:
	default:
		return ErrInvalidContext
	}
	switch r.Context.Type {
	case NotebookWord, SpacedReviewResult:
		return ErrContextDisabled
	case FreeChat:
		if r.Action == ExplainContent {
			return nil
		}
	case LessonTeaching:
		if r.Action == ExplainWithSources {
			return nil
		}
	case WorldMap:
		if r.Action == ExplainWithSources || r.Action == SuggestPractice {
			return nil
		}
	case QuestionReview:
		if r.Action == ExplainMistake || r.Action == ExplainWithSources {
			return nil
		}
	}
	return ErrInvalidContext
}

func validText(s string, limit int) bool {
	return strings.TrimSpace(s) != "" && utf8.RuneCountInString(s) <= limit
}

func parseID(raw json.RawMessage, id *string) bool {
	return json.Unmarshal(raw, id) == nil && validText(*id, maxIDRunes)
}

func decodeStrict(raw []byte, target any) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(target); err != nil {
		return err
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return ErrInvalidRequest
	}
	return nil
}
