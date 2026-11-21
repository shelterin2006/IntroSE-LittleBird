package characters

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/server/shared/auth"
	"littlebird/server/shared/httpx"
)

type Handler struct{ service *Service }

func NewHandler(pool *pgxpool.Pool) *Handler { return &Handler{service: NewService(pool)} }

func (h *Handler) Register(router chi.Router) {
	router.With(requireLearner).Get("/character-assets", httpx.HandlerFunc(h.list).ServeHTTP)
	router.With(requireLearner).Get("/character-assets/{assetID}/image", httpx.HandlerFunc(h.image).ServeHTTP)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) error {
	items, err := h.service.ListActive(r.Context())
	if err != nil {
		return err
	}
	httpx.WriteData(w, http.StatusOK, items)
	return nil
}

func (h *Handler) image(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.FromContext(r.Context())
	asset, err := h.service.ReadForUser(r.Context(), chi.URLParam(r, "assetID"), principal.UserID)
	if errors.Is(err, ErrNotFound) {
		return httpx.NewError(http.StatusNotFound, "NOT_FOUND", "The character image was not found.", nil)
	}
	if err != nil {
		return err
	}
	etag := ETag(asset.SHA256)
	w.Header().Set("Content-Type", asset.MIMEType)
	w.Header().Set("Content-Length", strconv.Itoa(len(asset.ImageData)))
	w.Header().Set("ETag", etag)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return nil
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(asset.ImageData)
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
			httpx.WriteError(w, r, httpx.NewError(http.StatusForbidden, "FORBIDDEN", "Only learners can select character images.", nil))
			return
		}
		next.ServeHTTP(w, r)
	})
}
