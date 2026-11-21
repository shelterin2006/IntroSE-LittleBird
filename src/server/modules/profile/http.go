package profile

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/server/shared/auth"
	"littlebird/server/shared/httpx"
)

type Handler struct{ service *Service }

func NewHandler(pool *pgxpool.Pool) *Handler { return &Handler{service: NewService(pool)} }

func (h *Handler) Register(router chi.Router) {
	router.With(requireLearner).Get("/profile/me", httpx.HandlerFunc(h.profile).ServeHTTP)
	router.With(requireLearner).Patch("/profile/me", httpx.HandlerFunc(h.updateProfile).ServeHTTP)
	router.With(requireLearner).Get("/onboarding/me", httpx.HandlerFunc(h.onboarding).ServeHTTP)
	router.With(requireLearner).Put("/onboarding/me", httpx.HandlerFunc(h.complete).ServeHTTP)
}

func (h *Handler) updateProfile(w http.ResponseWriter, r *http.Request) error {
	var input ProfilePatch
	if err := httpx.DecodeJSON(w, r, &input); err != nil {
		return err
	}
	principal, _ := auth.FromContext(r.Context())
	result, err := h.service.UpdateProfile(r.Context(), principal.UserID, input)
	if err != nil {
		return mapError(err)
	}
	httpx.WriteData(w, http.StatusOK, result)
	return nil
}

func (h *Handler) profile(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.FromContext(r.Context())
	result, err := h.service.ReadOverview(r.Context(), principal.UserID)
	if err != nil {
		return mapError(err)
	}
	httpx.WriteData(w, http.StatusOK, result)
	return nil
}

func (h *Handler) onboarding(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.FromContext(r.Context())
	result, ok, err := h.service.ReadOnboarding(r.Context(), principal.UserID)
	if err != nil {
		return mapError(err)
	}
	if !ok {
		httpx.WriteData(w, http.StatusOK, nil)
		return nil
	}
	httpx.WriteData(w, http.StatusOK, result)
	return nil
}

func (h *Handler) complete(w http.ResponseWriter, r *http.Request) error {
	var input CompleteOnboardingInput
	if err := httpx.DecodeJSON(w, r, &input); err != nil {
		return err
	}
	if fields := ValidateOnboarding(input); fields != nil {
		return httpx.NewError(http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Some onboarding fields are invalid.", fields)
	}
	principal, _ := auth.FromContext(r.Context())
	result, err := h.service.CompleteOnboarding(r.Context(), principal.UserID, input)
	if err != nil {
		return mapError(err)
	}
	httpx.WriteData(w, http.StatusOK, result)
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
			httpx.WriteError(w, r, httpx.NewError(http.StatusForbidden, "FORBIDDEN", "Only learners can complete onboarding.", nil))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func mapError(err error) error {
	var validation *ProfileValidationError
	if errors.As(err, &validation) {
		return httpx.NewError(http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Some profile fields are invalid.", validation.Fields)
	}
	if errors.Is(err, ErrNotFound) {
		return httpx.NewError(http.StatusNotFound, "NOT_FOUND", "The learner profile was not found.", nil)
	}
	if errors.Is(err, ErrVersionConflict) {
		return httpx.NewError(http.StatusConflict, "PROFILE_VERSION_CONFLICT", "The profile changed in another session. Reload and try again.", nil)
	}
	if errors.Is(err, ErrInvalidCharacter) {
		return httpx.NewError(http.StatusUnprocessableEntity, "CHARACTER_NOT_SELECTABLE", "Choose an active character image.", map[string]string{"characterAssetId": "Not selectable"})
	}
	return err
}
