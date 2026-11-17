package content

import (
	"errors"
	"net/http"
	"strconv"

	"littlebird/server/shared/auth"
	"littlebird/server/shared/httpx"
)

const (
	defaultPageSize = 20
	maxPageSize     = 100
)

// Register mounts the admin content routes under /api/v1/admin. Every route is wrapped in
// requireAdmin (guest 401, learner 403).
func Register(mux *http.ServeMux, svc *Service, requireAdmin func(http.Handler) http.Handler) {
	h := &handler{svc: svc}
	routes := map[string]httpx.HandlerFunc{
		"GET /api/v1/admin/lessons":                 h.listLessons,
		"GET /api/v1/admin/lessons/{id}":            h.getLesson,
		"POST /api/v1/admin/lessons":                h.createLesson,
		"PATCH /api/v1/admin/lessons/{id}":          h.updateLesson,
		"DELETE /api/v1/admin/lessons/{id}":         h.deleteLesson,
		"POST /api/v1/admin/lessons/{id}/questions": h.createQuestion,
		"PATCH /api/v1/admin/questions/{id}":        h.updateQuestion,
		"DELETE /api/v1/admin/questions/{id}":       h.deleteQuestion,
		"POST /api/v1/admin/lessons/{id}/publish":   h.publish,
		"POST /api/v1/admin/lessons/{id}/archive":   h.archive,
	}
	for pattern, fn := range routes {
		mux.Handle(pattern, requireAdmin(fn))
	}
}

type handler struct {
	svc *Service
}

// toHTTP maps domain errors to API errors; anything else becomes a logged 500.
func toHTTP(err error) error {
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
	l, questions, err := h.svc.GetLesson(r.Context(), r.PathValue("id"))
	if err != nil {
		return toHTTP(err)
	}
	httpx.WriteData(w, http.StatusOK, toLessonDetailDTO(l, questions))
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
	l, err := h.svc.UpdateLesson(r.Context(), r.PathValue("id"), in)
	if err != nil {
		return toHTTP(err)
	}
	httpx.WriteData(w, http.StatusOK, toLessonDTO(l))
	return nil
}

func (h *handler) deleteLesson(w http.ResponseWriter, r *http.Request) error {
	if err := h.svc.DeleteLesson(r.Context(), r.PathValue("id")); err != nil {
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
	q, err := h.svc.CreateQuestion(r.Context(), r.PathValue("id"), in)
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
	q, err := h.svc.UpdateQuestion(r.Context(), r.PathValue("id"), in)
	if err != nil {
		return toHTTP(err)
	}
	httpx.WriteData(w, http.StatusOK, toAuthoringQuestionDTO(q))
	return nil
}

func (h *handler) deleteQuestion(w http.ResponseWriter, r *http.Request) error {
	if err := h.svc.DeleteQuestion(r.Context(), r.PathValue("id")); err != nil {
		return toHTTP(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *handler) publish(w http.ResponseWriter, r *http.Request) error {
	l, err := h.svc.Publish(r.Context(), r.PathValue("id"))
	if err != nil {
		return toHTTP(err)
	}
	httpx.WriteData(w, http.StatusOK, toLessonDTO(l))
	return nil
}

func (h *handler) archive(w http.ResponseWriter, r *http.Request) error {
	l, err := h.svc.Archive(r.Context(), r.PathValue("id"))
	if err != nil {
		return toHTTP(err)
	}
	httpx.WriteData(w, http.StatusOK, toLessonDTO(l))
	return nil
}
