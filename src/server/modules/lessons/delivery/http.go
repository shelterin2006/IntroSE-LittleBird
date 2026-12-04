package delivery

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"littlebird/server/modules/lessons/attempts"
	lessoncontent "littlebird/server/modules/lessons/content"
	"littlebird/server/shared/auth"
	"littlebird/server/shared/httpx"
)

type Handler struct{ service *Service }

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

func (h *Handler) Routes() http.Handler {
	router := chi.NewRouter()
	h.Register(router)
	return router
}

func (h *Handler) Register(router chi.Router) {
	router.With(requireLearner).Get("/lessons", httpx.HandlerFunc(h.list).ServeHTTP)
	router.With(requireLearner).Get("/lessons/{lessonID}/preflight", httpx.HandlerFunc(h.preflight).ServeHTTP)
	router.With(requireLearner).Get("/lessons/{lessonID}/preflight/media/{resourceID}", httpx.HandlerFunc(h.preflight).ServeHTTP)
	router.With(requireLearner).Get("/lessons/{lessonID}", httpx.HandlerFunc(h.detail).ServeHTTP)
	router.With(requireLearner).Get("/maps/{mapSlug}/training-zones/{part}", httpx.HandlerFunc(h.trainingZone).ServeHTTP)
	router.With(requireLearner).Get("/map-locations/{locationID}/practice-sets", httpx.HandlerFunc(h.practiceList).ServeHTTP)
	router.With(requireLearner).Get("/map-locations/{locationID}/practice-sets/{placementID}/preflight", httpx.HandlerFunc(h.practicePreflight).ServeHTTP)
	router.With(requireLearner).Get("/map-locations/{locationID}/practice-sets/{placementID}/preflight/media/{resourceID}", httpx.HandlerFunc(h.practicePreflight).ServeHTTP)
	router.With(requireLearner).Get("/map-locations/{locationID}/practice-sets/{placementID}", httpx.HandlerFunc(h.practiceDetail).ServeHTTP)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.FromContext(r.Context())
	filter := ListFilter{Page: parseInt(r.URL.Query().Get("page")), PageSize: parseInt(r.URL.Query().Get("pageSize")), ToeicPart: parseInt(r.URL.Query().Get("toeicPart"))}
	items, total, err := h.service.List(r.Context(), principal.UserID, filter)
	if err != nil {
		return mapError(err)
	}
	page, size := filter.Page, filter.PageSize
	if page == 0 {
		page = 1
	}
	if size == 0 {
		size = 20
	}
	httpx.WriteList(w, items, httpx.Meta{Page: page, PageSize: size, Total: total})
	return nil
}

func (h *Handler) detail(w http.ResponseWriter, r *http.Request) error {
	lessonID := chi.URLParam(r, "lessonID")
	p, _ := auth.FromContext(r.Context())
	placementID := r.URL.Query().Get("placementId")
	if access, ok := h.service.content.(PreflightAccess); ok {
		if err := access.AuthorizePreparedLesson(r.Context(), p.UserID, lessonID, placementID); err != nil {
			return mapError(err)
		}
	} else if placementID != "" {
		return mapError(attempts.ErrNotFound)
	}
	lesson, err := h.service.Detail(r.Context(), p.UserID, lessonID)
	if err != nil {
		return mapError(err)
	}
	httpx.WriteData(w, http.StatusOK, lesson)
	return nil
}

func parseInt(value string) int {
	if value == "" {
		return 0
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return -1
	}
	return parsed
}

func mapError(err error) error {
	if errors.Is(err, attempts.ErrNotFound) {
		return httpx.NewError(http.StatusNotFound, "NOT_FOUND", "The requested lesson is unavailable.", nil)
	}
	if errors.Is(err, attempts.ErrMapLocked) {
		return httpx.NewError(http.StatusForbidden, "MAP_LOCKED", "This map requires a higher level.", nil)
	}
	var validation *lessoncontent.ValidationError
	if errors.Is(err, ErrInvalidFilter) || errors.As(err, &validation) {
		return httpx.NewError(http.StatusUnprocessableEntity, "VALIDATION_ERROR", "The lesson content or request is invalid.", nil)
	}
	return err
}

func requireLearner(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		principal, ok := auth.FromContext(r.Context())
		if !ok {
			httpx.WriteError(w, r, httpx.NewError(http.StatusUnauthorized, "UNAUTHENTICATED", "Please sign in to continue.", nil))
			return
		}
		if principal.Role != auth.RoleLearner {
			httpx.WriteError(w, r, httpx.NewError(http.StatusForbidden, "FORBIDDEN", "Only learners can study lessons.", nil))
			return
		}
		next.ServeHTTP(w, r)
	})
}
