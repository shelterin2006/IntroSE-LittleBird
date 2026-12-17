package content

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"littlebird/server/shared/auth"
	"littlebird/server/shared/httpx"
)

const (
	defaultPageSize = 20
	maxPageSize     = 100
)

// Register mounts the admin content routes under /api/v1/admin. Every route in the group runs
// behind requireAdmin (guest 401, learner 403).
func Register(r chi.Router, svc *Service, requireAdmin func(http.Handler) http.Handler) {
	h := &handler{svc: svc}
	r.Route("/api/v1/admin", func(r chi.Router) {
		r.Use(requireAdmin)
		r.Method(http.MethodGet, "/lessons", httpx.HandlerFunc(h.listLessons))
		r.Method(http.MethodPost, "/lessons", httpx.HandlerFunc(h.createLesson))
		r.Method(http.MethodGet, "/lessons/{id}/draft-definition", httpx.HandlerFunc(h.draftDefinition))
		r.Method(http.MethodPut, "/lessons/{id}/draft-definition", httpx.HandlerFunc(h.patchDraftDefinition))
		r.Method(http.MethodGet, "/lessons/{id}/media-candidates", httpx.HandlerFunc(h.mediaCandidates))
		r.Method(http.MethodPost, "/lessons/{id}/media-assets", httpx.HandlerFunc(h.registerMediaAsset))
		r.Method(http.MethodGet, "/lessons/{id}", httpx.HandlerFunc(h.getLesson))
		r.Method(http.MethodPatch, "/lessons/{id}", httpx.HandlerFunc(h.updateLesson))
		r.Method(http.MethodDelete, "/lessons/{id}", httpx.HandlerFunc(h.deleteLesson))
		r.Method(http.MethodGet, "/lessons/{id}/teachings", httpx.HandlerFunc(h.listTeachings))
		r.Method(http.MethodPost, "/lessons/{id}/teachings", httpx.HandlerFunc(h.saveTeaching))
		r.Method(http.MethodPut, "/lessons/{id}/teachings/{teachingID}", httpx.HandlerFunc(h.saveTeaching))
		r.Method(http.MethodDelete, "/lessons/{id}/teachings/{teachingID}", httpx.HandlerFunc(h.deleteTeaching))
		r.Method(http.MethodPost, "/lessons/{id}/questions", httpx.HandlerFunc(h.createQuestion))
		r.Method(http.MethodPost, "/lessons/{id}/publish", httpx.HandlerFunc(h.publish))
		r.Method(http.MethodPost, "/lessons/{id}/archive", httpx.HandlerFunc(h.archive))
		r.Method(http.MethodPost, "/map-locations/{locationId}/practice-sets", httpx.HandlerFunc(h.generatePracticeSet))
		r.Method(http.MethodPost, "/practice-sets/{revisionId}/review", httpx.HandlerFunc(h.reviewPracticeSet))
		r.Method(http.MethodPost, "/practice-sets/{revisionId}/publish", httpx.HandlerFunc(h.publishPracticeSet))
		r.Method(http.MethodPost, "/lessons/{id}/practice-listening-approval", httpx.HandlerFunc(h.approvePracticeListeningGroup))
		r.Method(http.MethodPatch, "/questions/{id}", httpx.HandlerFunc(h.updateQuestion))
		r.Method(http.MethodDelete, "/questions/{id}", httpx.HandlerFunc(h.deleteQuestion))
	})
}

func pathID(r *http.Request) string { return chi.URLParam(r, "id") }

type handler struct {
	svc *Service
}

// toHTTP maps domain errors to API errors; anything else becomes a logged 500.
func toHTTP(err error) error {
	if errors.Is(err, ErrStaleDraft) {
		return httpx.NewError(409, "STALE_VERSION", "Refresh the draft before retrying.", nil)
	}
	var verr *ValidationError
	var cerr *ConflictError
	var lerr *LifecycleError
	switch {
	case errors.As(err, &verr):
		return httpx.NewError(http.StatusUnprocessableEntity, verr.Code, verr.Message, verr.Fields)
	case errors.As(err, &cerr):
		return httpx.NewError(http.StatusConflict, "DUPLICATE", "This value is already in use.", cerr.Fields)
	case errors.As(err, &lerr):
		return httpx.NewError(http.StatusConflict, "INVALID_LIFECYCLE", lerr.Message, nil)
	case errors.Is(err, ErrNotFound):
		return httpx.NewError(http.StatusNotFound, "NOT_FOUND", "This content does not exist.", nil)
	case errors.Is(err, ErrImmutable):
		return httpx.NewError(http.StatusConflict, "CONTENT_IMMUTABLE",
			"Published or archived content cannot be changed. Create a new draft instead.", nil)
	case errors.Is(err, ErrMediaUnavailable):
		return httpx.NewError(http.StatusServiceUnavailable, "MEDIA_UNAVAILABLE",
			"New private media registration is unavailable. You can select existing media.", nil)
	case errors.Is(err, ErrReferenced):
		return httpx.NewError(http.StatusConflict, "CONTENT_REFERENCED",
			"This content is used by learner attempts or diagnostics and cannot be deleted. Archive it instead.", nil)
	}
	return err
}

func parsePositiveInt(raw string, def, max int) (int, bool) {
	if raw == "" {
		return def, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || (max > 0 && n > max) {
		return 0, false
	}
	return n, true
}

func (h *handler) listLessons(w http.ResponseWriter, r *http.Request) error {
	query := r.URL.Query()
	fe := map[string]string{}
	page, ok := parsePositiveInt(query.Get("page"), 1, 0)
	if !ok {
		fe["page"] = "Page must be a whole number of 1 or more"
	}
	pageSize, ok := parsePositiveInt(query.Get("pageSize"), defaultPageSize, maxPageSize)
	if !ok {
		fe["pageSize"] = "Page size must be between 1 and 100"
	}
	status := query.Get("status")
	if status != "" && status != StatusDraft && status != StatusPublished && status != StatusArchived {
		fe["status"] = "Status must be draft, published or archived"
	}
	if len(fe) > 0 {
		return httpx.NewError(http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Some query parameters are invalid.", fe)
	}

	items, total, err := h.svc.ListLessons(r.Context(), status, page, pageSize)
	if err != nil {
		return toHTTP(err)
	}
	data := make([]LessonSummaryDTO, 0, len(items))
	for _, s := range items {
		data = append(data, LessonSummaryDTO{LessonDTO: toLessonDTO(s.Lesson), QuestionCount: s.QuestionCount})
	}
	httpx.WriteList(w, data, httpx.Meta{Page: page, PageSize: pageSize, Total: total})
	return nil
}

func (h *handler) getLesson(w http.ResponseWriter, r *http.Request) error {
	detail, err := h.svc.authoringLessonDetail(r.Context(), pathID(r))
	if err != nil {
		return toHTTP(err)
	}
	httpx.WriteData(w, http.StatusOK, detail)
	return nil
}

func (h *handler) createLesson(w http.ResponseWriter, r *http.Request) error {
	var in LessonCreate
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		return err
	}
	p, _ := auth.FromContext(r.Context())
	l, err := h.svc.CreateLesson(r.Context(), p.UserID, in)
	if err != nil {
		return toHTTP(err)
	}
	httpx.WriteData(w, http.StatusCreated, toLessonDTO(l))
	return nil
}

func (h *handler) updateLesson(w http.ResponseWriter, r *http.Request) error {
	var in LessonPatch
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		return err
	}
	l, err := h.svc.UpdateLesson(r.Context(), pathID(r), in)
	if err != nil {
		return toHTTP(err)
	}
	httpx.WriteData(w, http.StatusOK, toLessonDTO(l))
	return nil
}

func (h *handler) deleteLesson(w http.ResponseWriter, r *http.Request) error {
	if err := h.svc.DeleteLesson(r.Context(), pathID(r)); err != nil {
		return toHTTP(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *handler) createQuestion(w http.ResponseWriter, r *http.Request) error {
	var in QuestionWrite
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		return err
	}
	q, err := h.svc.CreateQuestion(r.Context(), pathID(r), in)
	if err != nil {
		return toHTTP(err)
	}
	httpx.WriteData(w, http.StatusCreated, toAuthoringQuestionDTO(q))
	return nil
}

func (h *handler) updateQuestion(w http.ResponseWriter, r *http.Request) error {
	var in QuestionWrite
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		return err
	}
	q, err := h.svc.UpdateQuestion(r.Context(), pathID(r), in)
	if err != nil {
		return toHTTP(err)
	}
	httpx.WriteData(w, http.StatusOK, toAuthoringQuestionDTO(q))
	return nil
}

func parseOptionalBaseRevision(r *http.Request) (*int64, error) {
	if !r.URL.Query().Has("baseRevision") {
		return nil, nil
	}
	value, err := strconv.ParseInt(r.URL.Query().Get("baseRevision"), 10, 64)
	if err != nil || value < 1 {
		return nil, invalid(FieldErrors{"baseRevision": "Required positive integer"})
	}
	return &value, nil
}

func (h *handler) deleteQuestion(w http.ResponseWriter, r *http.Request) error {
	base, err := parseOptionalBaseRevision(r)
	if err != nil {
		return toHTTP(err)
	}
	if err := h.svc.deleteQuestion(r.Context(), pathID(r), base); err != nil {
		return toHTTP(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *handler) publish(w http.ResponseWriter, r *http.Request) error {
	l, err := h.svc.Publish(r.Context(), pathID(r))
	if err != nil {
		return toHTTP(err)
	}
	httpx.WriteData(w, http.StatusOK, toLessonDTO(l))
	return nil
}

func (h *handler) archive(w http.ResponseWriter, r *http.Request) error {
	l, err := h.svc.Archive(r.Context(), pathID(r))
	if err != nil {
		return toHTTP(err)
	}
	httpx.WriteData(w, http.StatusOK, toLessonDTO(l))
	return nil
}

func (h *handler) listTeachings(w http.ResponseWriter, r *http.Request) error {
	items, err := h.svc.ListTeachings(r.Context(), pathID(r))
	if err != nil {
		return toHTTP(err)
	}
	httpx.WriteData(w, http.StatusOK, items)
	return nil
}

func (h *handler) saveTeaching(w http.ResponseWriter, r *http.Request) error {
	var in TeachingWrite
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		return err
	}
	id := chi.URLParam(r, "teachingID")
	item, err := h.svc.SaveTeaching(r.Context(), pathID(r), id, in)
	if err != nil {
		return toHTTP(err)
	}
	status := http.StatusOK
	if id == "" {
		status = http.StatusCreated
	}
	httpx.WriteData(w, status, item)
	return nil
}

func (h *handler) deleteTeaching(w http.ResponseWriter, r *http.Request) error {
	base, err := parseOptionalBaseRevision(r)
	if err != nil {
		return toHTTP(err)
	}
	if err := h.svc.DeleteTeaching(r.Context(), pathID(r), chi.URLParam(r, "teachingID"), base); err != nil {
		return toHTTP(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
