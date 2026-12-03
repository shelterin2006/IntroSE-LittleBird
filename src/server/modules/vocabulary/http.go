package vocabulary

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/server/shared/auth"
	"littlebird/server/shared/httpx"
)

type Handler struct{ service *Service }

func NewHandler(pool *pgxpool.Pool) *Handler {
	return &Handler{service: NewService(pool)}
}

func NewHandlerWithStore(store Store) *Handler {
	return &Handler{service: NewServiceWithStore(store)}
}

func (h *Handler) Register(router chi.Router) {
	router.With(requireLearner).Post("/vocabulary", httpx.HandlerFunc(h.save).ServeHTTP)
	router.With(requireLearner).Get("/vocabulary", httpx.HandlerFunc(h.list).ServeHTTP)
	router.With(requireLearner).Get("/vocabulary/review-queue", httpx.HandlerFunc(h.reviewQueue).ServeHTTP)
	router.With(requireLearner).Get("/vocabulary/{vocabularyId}", httpx.HandlerFunc(h.detail).ServeHTTP)
	router.With(requireLearner).Delete("/vocabulary/{vocabularyId}", httpx.HandlerFunc(h.delete).ServeHTTP)
	router.With(requireLearner).Post("/vocabulary/{vocabularyId}/review", httpx.HandlerFunc(h.submitReview).ServeHTTP)
	router.With(requireLearner).Get("/vocabulary/{vocabularyId}/reviews", httpx.HandlerFunc(h.listReviews).ServeHTTP)
}

func (h *Handler) save(w http.ResponseWriter, r *http.Request) error {
	var input SaveVocabularyInput
	if err := httpx.DecodeJSON(w, r, &input); err != nil {
		return err
	}
	principal, _ := auth.FromContext(r.Context())
	item, err := h.service.Save(r.Context(), principal.UserID, input)
	if err != nil {
		return mapError(err)
	}
	httpx.WriteData(w, http.StatusCreated, item)
	return nil
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.FromContext(r.Context())
	result, err := h.service.List(r.Context(), principal.UserID, ListFilter{
		LessonID: r.URL.Query().Get("lesson_id"),
		Query:    r.URL.Query().Get("q"),
	})
	if err != nil {
		return mapError(err)
	}
	httpx.WriteData(w, http.StatusOK, result)
	return nil
}

func (h *Handler) detail(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.FromContext(r.Context())
	item, err := h.service.GetByID(r.Context(), principal.UserID, chi.URLParam(r, "vocabularyId"))
	if err != nil {
		return mapError(err)
	}
	httpx.WriteData(w, http.StatusOK, item)
	return nil
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.FromContext(r.Context())
	if err := h.service.Delete(r.Context(), principal.UserID, chi.URLParam(r, "vocabularyId")); err != nil {
		return mapError(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *Handler) reviewQueue(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.FromContext(r.Context())
	queue, err := h.service.GetReviewQueue(r.Context(), principal.UserID)
	if err != nil {
		return mapError(err)
	}
	httpx.WriteData(w, http.StatusOK, queue)
	return nil
}

func (h *Handler) submitReview(w http.ResponseWriter, r *http.Request) error {
	var input SubmitReviewInput
	if err := httpx.DecodeJSON(w, r, &input); err != nil {
		return err
	}
	principal, _ := auth.FromContext(r.Context())
	result, err := h.service.SubmitReview(r.Context(), principal.UserID, chi.URLParam(r, "vocabularyId"), input)
	if err != nil {
		return mapError(err)
	}
	httpx.WriteData(w, http.StatusOK, result)
	return nil
}

func (h *Handler) listReviews(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.FromContext(r.Context())
	history, err := h.service.ListReviews(r.Context(), principal.UserID, chi.URLParam(r, "vocabularyId"))
	if err != nil {
		return mapError(err)
	}
	httpx.WriteData(w, http.StatusOK, history)
	return nil
}

func requireLearner(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		principal, ok := auth.FromContext(r.Context())
		if !ok {
			httpx.WriteError(w, r, httpx.NewError(http.StatusUnauthorized, "UNAUTHENTICATED", "Please sign in to continue.", nil))
			return
		}
		if principal.Role != auth.RoleLearner {
			httpx.WriteError(w, r, httpx.NewError(http.StatusForbidden, "FORBIDDEN", "Only learners can manage a personal vocabulary notebook.", nil))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func mapError(err error) error {
	var validation *ValidationError
	if errors.As(err, &validation) {
		return httpx.NewError(http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Some vocabulary fields are invalid.", validation.Fields)
	}
	var duplicate *AlreadySavedError
	if errors.As(err, &duplicate) {
		return httpx.NewError(
			http.StatusConflict,
			"VOCABULARY_ALREADY_SAVED",
			"This word is already saved in your Vocabulary Notebook.",
			map[string]string{
				"vocabularyId": duplicate.Existing.VocabularyID,
				"word":         duplicate.Existing.Word,
				"meaningVi":    duplicate.Existing.MeaningVi,
			},
		)
	}
	if errors.Is(err, ErrRestrictedContext) {
		return httpx.NewError(
			http.StatusForbidden,
			"VOCABULARY_CONTEXT_RESTRICTED",
			"Saving vocabulary is not allowed during Placement, Zone Trial, or Mock assessments.",
			nil,
		)
	}
	if errors.Is(err, ErrReviewEventConflict) {
		return httpx.NewError(http.StatusConflict, "REVIEW_EVENT_CONFLICT", "This review event identifier has already been used for another card.", nil)
	}
	if errors.Is(err, ErrNotFound) {
		return httpx.NewError(http.StatusNotFound, "NOT_FOUND", "The vocabulary entry was not found.", nil)
	}
	return err
}
