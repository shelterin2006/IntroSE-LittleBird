package delivery

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"littlebird/server/modules/lessons/attempts"
	lessoncontent "littlebird/server/modules/lessons/content"
	"littlebird/server/shared/auth"
	"littlebird/server/shared/contentlang"
	"littlebird/server/shared/httpx"
)

type Handler struct {
	service      *Service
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
	h.localizeSummaries(r.Context(), contentlang.FromRequest(r), items)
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
	h.localizeLesson(r.Context(), contentlang.FromRequest(r), &lesson)
	httpx.WriteData(w, http.StatusOK, lesson)
	return nil
}

func (h *Handler) localizeSummaries(ctx context.Context, lang string, items []LessonSummary) {
	if h.translations == nil || lang == "" || len(items) == 0 {
		return
	}
	ids := make([]string, len(items))
	for i := range items {
		ids[i] = items[i].ID
	}
	byID, err := h.translations.Lookup(ctx, contentlang.EntityLesson, lang, ids)
	if err != nil || len(byID) == 0 {
		return
	}
	for i := range items {
		if tr, ok := byID[items[i].ID]; ok {
			if tr.Title != "" {
				items[i].Title = tr.Title
			}
			if tr.Body != "" {
				items[i].Description = tr.Body
			}
		}
	}
}

func (h *Handler) localizeLesson(ctx context.Context, lang string, lesson *LessonPublic) {
	if h.translations == nil || lang == "" || lesson == nil {
		return
	}
	lessonIDs := []string{lesson.ID}
	if lesson.Tutorial != nil {
		lessonIDs = append(lessonIDs, lesson.Tutorial.ID)
	}
	if byLesson, err := h.translations.Lookup(ctx, contentlang.EntityLesson, lang, lessonIDs); err == nil {
		applyHeader := func(id string, title, description *string) {
			if tr, ok := byLesson[id]; ok {
				if tr.Title != "" {
					*title = tr.Title
				}
				if tr.Body != "" {
					*description = tr.Body
				}
			}
		}
		applyHeader(lesson.ID, &lesson.Title, &lesson.Description)
		if lesson.Tutorial != nil {
			applyHeader(lesson.Tutorial.ID, &lesson.Tutorial.Title, &lesson.Tutorial.Description)
		}
	}
	tIDs := make([]string, 0, len(lesson.Teachings)+func() int {
		if lesson.Tutorial != nil {
			return len(lesson.Tutorial.Teachings)
		}
		return 0
	}())
	for i := range lesson.Teachings {
		tIDs = append(tIDs, lesson.Teachings[i].ID)
	}
	if lesson.Tutorial != nil {
		for i := range lesson.Tutorial.Teachings {
			tIDs = append(tIDs, lesson.Tutorial.Teachings[i].ID)
		}
	}
	if len(tIDs) == 0 {
		return
	}
	byTeaching, err := h.translations.Lookup(ctx, contentlang.EntityTeaching, lang, tIDs)
	if err != nil {
		return
	}
	applyTeachings := func(teachings []attempts.Teaching) {
		for i := range teachings {
			if tr, ok := byTeaching[teachings[i].ID]; ok {
				if tr.Title != "" {
					teachings[i].Title = tr.Title
				}
				if tr.Body != "" {
					teachings[i].Body = tr.Body
				}
			}
		}
	}
	applyTeachings(lesson.Teachings)
	if lesson.Tutorial != nil {
		applyTeachings(lesson.Tutorial.Teachings)
	}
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
