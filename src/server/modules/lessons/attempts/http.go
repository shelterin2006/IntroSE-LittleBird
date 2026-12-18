package attempts

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"littlebird/server/shared/auth"
	"littlebird/server/shared/contentlang"
	"littlebird/server/shared/httpx"
)

type Handler struct {
	service      *Service
	media        PinnedMediaReader
	mockBirdie   MockBirdieExplainer
	translations contentlang.Reader
}

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

func (h *Handler) WithTranslations(translations contentlang.Reader) *Handler {
	h.translations = translations
	return h
}

func (h *Handler) Routes() http.Handler {
	router := chi.NewRouter()
	h.Register(router)
	return router
}

func (h *Handler) Register(router chi.Router) {
	router.With(requireLearner).Post("/lessons/{lessonID}/prepared-attempts", httpx.HandlerFunc(h.startPreparedLesson).ServeHTTP)
	router.With(requireLearner).Post("/lessons/{lessonID}/attempts", httpx.HandlerFunc(h.start).ServeHTTP)
	router.With(requireLearner).Post("/map-locations/{locationID}/practice-sets/{placementID}/prepared-attempts", httpx.HandlerFunc(h.startPreparedPractice).ServeHTTP)
	router.With(requireLearner).Post("/map-locations/{locationID}/practice-sets/{placementID}/attempts", httpx.HandlerFunc(h.startPractice).ServeHTTP)
	router.With(requireLearner).Post("/diagnostics/nexus/attempts", httpx.HandlerFunc(h.startPreparedDiagnostic).ServeHTTP)
	router.With(requireLearner).Post("/diagnostics/sample/attempts", httpx.HandlerFunc(h.startSampleDiagnostic).ServeHTTP)
	router.With(requireLearner).Get("/attempts/{attemptID}", httpx.HandlerFunc(h.read).ServeHTTP)
	router.With(requireLearner).Put("/attempts/{attemptID}/answers/{questionID}", httpx.HandlerFunc(h.save).ServeHTTP)
	router.With(requireLearner).Post("/attempts/{attemptID}/submit", httpx.HandlerFunc(h.submit).ServeHTTP)
	router.With(requireLearner).Get("/attempts/{attemptID}/resources/{resourceID}", httpx.HandlerFunc(h.resource).ServeHTTP)
	router.With(requireLearner).Get("/attempts/{attemptID}/resources/{resourceID}/bytes", httpx.HandlerFunc(h.resourceBytes).ServeHTTP)
}

type startSampleDiagnosticRequest struct {
	ListeningLessonID string `json:"listeningLessonId"`
	ReadingLessonID   string `json:"readingLessonId"`
}

func (h *Handler) startSampleDiagnostic(w http.ResponseWriter, r *http.Request) error {
	var body startSampleDiagnosticRequest
	if err := httpx.DecodeJSON(w, r, &body); err != nil {
		return err
	}
	if strings.TrimSpace(body.ListeningLessonID) == "" || strings.TrimSpace(body.ReadingLessonID) == "" {
		return httpx.NewError(http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Both sample lesson IDs are required.", map[string]string{
			"listeningLessonId": "Required", "readingLessonId": "Required",
		})
	}
	principal, _ := auth.FromContext(r.Context())
	attempt, err := h.service.StartSampleDiagnostic(r.Context(), principal.UserID, body.ListeningLessonID, body.ReadingLessonID)
	if err != nil {
		return mapDomainError(err)
	}
	httpx.WriteData(w, http.StatusCreated, projectAttempt(attempt))
	return nil
}

type saveRequest struct {
	SelectedOptionID string `json:"selectedOptionId"`
}

func (h *Handler) start(w http.ResponseWriter, r *http.Request) error {
	if err := decodeEmptyBody(r); err != nil {
		return err
	}
	principal, _ := auth.FromContext(r.Context())
	attempt, err := h.service.StartLesson(r.Context(), principal.UserID, chi.URLParam(r, "lessonID"))
	if err != nil {
		return mapDomainError(err)
	}
	httpx.WriteData(w, http.StatusCreated, projectAttempt(attempt))
	return nil
}

func (h *Handler) read(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.FromContext(r.Context())
	attempt, err := h.service.Read(r.Context(), principal.UserID, chi.URLParam(r, "attemptID"))
	if err != nil {
		return mapDomainError(err)
	}
	projected := projectAttempt(attempt)
	if projected.Result != nil {
		localized := h.localizeResult(r.Context(), contentlang.FromRequest(r), *projected.Result)
		projected.Result = &localized
	}
	httpx.WriteData(w, http.StatusOK, projected)
	return nil
}

func (h *Handler) startPractice(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Cache-Control", "private, no-store")
	if err := decodeEmptyBody(r); err != nil {
		return err
	}
	principal, _ := auth.FromContext(r.Context())
	attempt, err := h.service.StartPractice(r.Context(), principal.UserID, chi.URLParam(r, "locationID"), chi.URLParam(r, "placementID"))
	if err != nil {
		return mapDomainError(err)
	}
	httpx.WriteData(w, http.StatusCreated, projectAttempt(attempt))
	return nil
}

func (h *Handler) save(w http.ResponseWriter, r *http.Request) error {
	var body saveRequest
	if err := httpx.DecodeJSON(w, r, &body); err != nil {
		return err
	}
	if strings.TrimSpace(body.SelectedOptionID) == "" {
		return httpx.NewError(http.StatusUnprocessableEntity, "VALIDATION_ERROR", "selectedOptionId is required.", map[string]string{"selectedOptionId": "Required"})
	}
	principal, _ := auth.FromContext(r.Context())
	answer, err := h.service.SaveAnswer(r.Context(), principal.UserID, chi.URLParam(r, "attemptID"), chi.URLParam(r, "questionID"), body.SelectedOptionID)
	if err != nil {
		return mapDomainError(err)
	}
	httpx.WriteData(w, http.StatusOK, answer)
	return nil
}

func (h *Handler) submit(w http.ResponseWriter, r *http.Request) error {
	if err := decodeEmptyBody(r); err != nil {
		return err
	}
	principal, _ := auth.FromContext(r.Context())
	result, err := h.service.Submit(r.Context(), principal.UserID, chi.URLParam(r, "attemptID"))
	if err != nil {
		return mapDomainError(err)
	}
	result = h.localizeResult(r.Context(), contentlang.FromRequest(r), result)
	httpx.WriteData(w, http.StatusOK, result)
	return nil
}

func (h *Handler) localizeResult(ctx context.Context, lang string, result Result) Result {
	if h.translations == nil || lang == "" || len(result.Feedback) == 0 {
		return result
	}
	ids := make([]string, len(result.Feedback))
	for i := range result.Feedback {
		ids[i] = result.Feedback[i].QuestionID
	}
	byID, err := h.translations.Lookup(ctx, contentlang.EntityQuestion, lang, ids)
	if err != nil || len(byID) == 0 {
		return result
	}
	feedback := make([]ItemFeedback, len(result.Feedback))
	copy(feedback, result.Feedback)
	for i := range feedback {
		if tr, ok := byID[feedback[i].QuestionID]; ok && tr.Body != "" {
			feedback[i].Explanation = tr.Body
		}
	}
	result.Feedback = feedback
	return result
}

func decodeEmptyBody(r *http.Request) error {
	data, err := io.ReadAll(io.LimitReader(r.Body, 1025))
	if err != nil {
		return err
	}
	if len(data) > 1024 {
		return httpx.NewError(http.StatusBadRequest, "BODY_TOO_LARGE", "The request body is too large.", nil)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var empty struct{}
	if err := decoder.Decode(&empty); err != nil {
		return httpx.NewError(http.StatusBadRequest, "MALFORMED_JSON", "The request body must be empty.", nil)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return httpx.NewError(http.StatusBadRequest, "MALFORMED_JSON", "The request body must contain one empty object.", nil)
	}
	return nil
}

func mapDomainError(err error) error {
	var teachingOnly teachingOnlyStartError
	switch {
	case errors.As(err, &teachingOnly):
		return httpx.NewError(http.StatusUnprocessableEntity, "CONTENT_INVALID", teachingOnly.Error(), nil)
	case errors.Is(err, ErrNotFound):
		return httpx.NewError(http.StatusNotFound, "NOT_FOUND", "The requested resource was not found.", nil)
	case errors.Is(err, ErrForbidden):
		return httpx.NewError(http.StatusForbidden, "FORBIDDEN", "This operation is not allowed.", nil)
	case errors.Is(err, ErrMapLocked):
		return httpx.NewError(http.StatusForbidden, "MAP_LOCKED", "This map requires a higher level.", nil)
	case errors.Is(err, ErrConflict):
		return httpx.NewError(http.StatusConflict, "ATTEMPT_FINALIZED", "The attempt can no longer be changed.", nil)
	case errors.Is(err, ErrUnavailable):
		return httpx.NewError(http.StatusServiceUnavailable, "RESOURCE_UNAVAILABLE", "Required content is temporarily unavailable.", nil)
	case isValidationError(err):
		return httpx.NewError(http.StatusUnprocessableEntity, "CONTENT_INVALID", "The lesson content is structurally invalid.", nil)
	default:
		return err
	}
}

func isValidationError(err error) bool {
	type validator interface{ ValidationIssuesPresent() bool }
	var target validator
	return errors.As(err, &target)
}

func requireLearner(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		principal, ok := auth.FromContext(r.Context())
		if !ok {
			httpx.WriteError(w, r, httpx.NewError(http.StatusUnauthorized, "UNAUTHENTICATED", "Please sign in to continue.", nil))
			return
		}
		if principal.Role != auth.RoleLearner {
			httpx.WriteError(w, r, httpx.NewError(http.StatusForbidden, "FORBIDDEN", "Only learners can use attempts.", nil))
			return
		}
		next.ServeHTTP(w, r)
	})
}

type attemptPublic struct {
	Practice       *PracticePlacement `json:"practicePlacement,omitempty"`
	ID             string             `json:"id"`
	Kind           AttemptKind        `json:"kind"`
	TargetID       string             `json:"targetId"`
	ContentVersion int                `json:"contentVersion"`
	PlaybackPolicy string             `json:"playbackPolicy"`
	Status         AttemptStatus      `json:"status"`
	Groups         []groupPublic      `json:"groups"`
	Answers        []Answer           `json:"answers"`
	StartedAt      string             `json:"startedAt"`
	SubmittedAt    *string            `json:"submittedAt"`
	Result         *Result            `json:"result,omitempty"`
	QuestContext   *QuestContext      `json:"questContext,omitempty"`
}

type groupPublic struct {
	ID           string           `json:"id"`
	Version      int              `json:"version"`
	ToeicPart    int              `json:"toeicPart"`
	Format       Format           `json:"format"`
	Convention   GroupConvention  `json:"convention"`
	Position     int              `json:"position"`
	Instructions string           `json:"instructions,omitempty"`
	Resources    []resourcePublic `json:"resources"`
	Questions    []questionPublic `json:"questions"`
	SourceGroup  *VersionRef      `json:"sourceGroup,omitempty"`
}
type resourcePublic struct {
	ID          string       `json:"id"`
	Version     int          `json:"version"`
	Kind        ResourceKind `json:"kind"`
	Role        string       `json:"role"`
	Order       int          `json:"order"`
	AccessRef   string       `json:"accessRef"`
	Description string       `json:"description,omitempty"`
}
type questionPublic struct {
	ID                 string         `json:"id"`
	Version            int            `json:"version"`
	GroupID            string         `json:"groupId"`
	Position           int            `json:"position"`
	Skill              Skill          `json:"skill"`
	ToeicPart          int            `json:"toeicPart"`
	Format             Format         `json:"format"`
	AnswerType         AnswerType     `json:"answerType"`
	Level              QuestionLevel  `json:"level"`
	LevelName          string         `json:"levelName"`
	Topic              string         `json:"topic"`
	SkillTags          []string       `json:"skillTags"`
	Options            []optionPublic `json:"options"`
	ResourceRefs       []VersionRef   `json:"resourceRefs"`
	Prompt             *string        `json:"prompt,omitempty"`
	Instructions       string         `json:"instructions,omitempty"`
	BlankRef           string         `json:"blankRef,omitempty"`
	InsertionPositions []string       `json:"insertionPositions,omitempty"`
}
type optionPublic struct {
	ID    string  `json:"id"`
	Label string  `json:"label"`
	Text  *string `json:"text,omitempty"`
}

func projectAttempt(attempt Attempt) attemptPublic {
	out := attemptPublic{ID: attempt.ID, Kind: attempt.Manifest.Kind, TargetID: attempt.Manifest.Target.ID, ContentVersion: attempt.Manifest.Target.Version, PlaybackPolicy: attempt.Manifest.PlaybackPolicy, Status: attempt.Status, Answers: append([]Answer{}, attempt.Answers...), StartedAt: attempt.StartedAt.UTC().Format(time.RFC3339Nano), Groups: []groupPublic{}}
	out.Result = attempt.Result
	out.QuestContext = attempt.QuestContext
	out.Practice = attempt.Manifest.Practice
	if attempt.SubmittedAt != nil {
		value := attempt.SubmittedAt.UTC().Format(time.RFC3339Nano)
		out.SubmittedAt = &value
	}
	for _, group := range attempt.Manifest.Groups {
		gp := groupPublic{
			ID: group.ID, Version: group.Version, ToeicPart: group.ToeicPart, Format: group.Format,
			Convention: group.Convention, Position: group.Position, Instructions: group.Instructions,
			Resources: []resourcePublic{}, Questions: []questionPublic{},
		}
		if group.SourceGroup != nil {
			value := *group.SourceGroup
			gp.SourceGroup = &value
		}
		visibleResources := map[VersionRef]bool{}
		for _, resource := range group.Resources {
			if resource.Protected && attempt.Status != StatusSubmitted {
				continue
			}
			visibleResources[resource.VersionRef] = true
			gp.Resources = append(gp.Resources, resourcePublic{ID: resource.ID, Version: resource.Version, Kind: resource.Kind, Role: resource.Role, Order: resource.Position, AccessRef: resource.AccessRef, Description: resource.Description})
		}
		for _, question := range group.Questions {
			qp := questionPublic{
				ID: question.ID, Version: question.Version, GroupID: question.GroupID, Position: question.Position,
				Skill: question.Skill, ToeicPart: question.ToeicPart, Format: question.Format, AnswerType: question.AnswerType,
				Level: question.Level, Topic: question.Topic, SkillTags: append([]string{}, question.SkillTags...),
				Options: []optionPublic{}, ResourceRefs: []VersionRef{},
				Instructions: question.Instructions, BlankRef: question.BlankRef,
				InsertionPositions: append([]string(nil), question.InsertionPositions...),
			}
			for _, ref := range question.ResourceRefs {
				if visibleResources[ref] {
					qp.ResourceRefs = append(qp.ResourceRefs, ref)
				}
			}
			if definition, ok := DefinitionForLevel(question.Level); ok {
				qp.LevelName = definition.Name
			}
			if question.ToeicPart >= 3 {
				value := question.Prompt
				qp.Prompt = &value
			}
			for _, option := range question.Options {
				op := optionPublic{ID: option.ID, Label: option.Label}
				if question.ToeicPart >= 3 {
					value := option.Text
					op.Text = &value
				}
				qp.Options = append(qp.Options, op)
			}
			gp.Questions = append(gp.Questions, qp)
		}
		out.Groups = append(out.Groups, gp)
	}
	return out
}
