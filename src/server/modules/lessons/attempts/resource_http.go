package attempts

import (
	"context"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"littlebird/server/shared/auth"
	"littlebird/server/shared/httpx"
)

func (s *Service) ReadResource(ctx context.Context, ownerID, attemptID string, ref VersionRef) (Resource, error) {
	var found Resource
	err := s.transactions.WithinTransaction(ctx, func(tx Transaction) error {
		attempt, err := tx.Attempt(ctx, attemptID)
		if err != nil {
			return err
		}
		if attempt.OwnerID != ownerID {
			return ErrNotFound
		}
		matched := false
		for _, group := range attempt.Manifest.Groups {
			for _, resource := range group.Resources {
				if resource.ID == ref.ID && resource.Version == ref.Version {
					found, matched = resource, true
					break
				}
			}
		}
		if !matched {
			return ErrNotFound
		}
		if found.Protected && attempt.Status != StatusSubmitted {
			return ErrConflict
		}
		if !found.Available {
			return ErrUnavailable
		}
		return nil
	})
	return found, err
}

func (h *Handler) resource(w http.ResponseWriter, r *http.Request) error {
	version, err := strconv.Atoi(r.URL.Query().Get("version"))
	if err != nil || version < 1 {
		return httpx.NewError(http.StatusUnprocessableEntity, "VALIDATION_ERROR", "A positive resource version is required.", map[string]string{"version": "Required positive integer"})
	}
	principal, _ := auth.FromContext(r.Context())
	resource, err := h.service.ReadResource(r.Context(), principal.UserID, chi.URLParam(r, "attemptID"), VersionRef{ID: chi.URLParam(r, "resourceID"), Version: version})
	if err != nil {
		return mapDomainError(err)
	}
	payload := struct {
		ID      string       `json:"id"`
		Version int          `json:"version"`
		Kind    ResourceKind `json:"kind"`
		Content string       `json:"content"`
	}{ID: resource.ID, Version: resource.Version, Kind: resource.Kind, Content: resource.Body}
	httpx.WriteData(w, http.StatusOK, payload)
	return nil
}
