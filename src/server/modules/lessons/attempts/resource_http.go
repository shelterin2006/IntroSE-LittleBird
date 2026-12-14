package attempts

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"littlebird/server/shared/auth"
	"littlebird/server/shared/httpx"
)

// PinnedMediaReader returns bytes verified against the server-owned pinned
// reference. Implementations must bound reads and verify immutable identity.
type PinnedMediaReader interface {
	ReadPinnedMedia(context.Context, Resource) ([]byte, string, error)
}

func (h *Handler) WithPinnedMedia(reader PinnedMediaReader) *Handler {
	h.media = reader
	return h
}

func (s *Service) ReadResource(ctx context.Context, ownerID, attemptID string, ref VersionRef) (Resource, error) {
	var found Resource
	err := s.transactions.WithinTransaction(ctx, func(tx Transaction) error {
		attempt, err := s.ownedAttempt(ctx, tx, ownerID, attemptID, AttemptAccessResource)
		if err != nil {
			return err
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

func (h *Handler) readRequestedResource(r *http.Request) (Resource, error) {
	version, err := strconv.Atoi(r.URL.Query().Get("version"))
	if err != nil || version < 1 {
		return Resource{}, httpx.NewError(http.StatusUnprocessableEntity, "VALIDATION_ERROR", "A positive resource version is required.", map[string]string{"version": "Required positive integer"})
	}
	principal, _ := auth.FromContext(r.Context())
	resource, err := h.service.ReadResource(r.Context(), principal.UserID, chi.URLParam(r, "attemptID"), VersionRef{ID: chi.URLParam(r, "resourceID"), Version: version})
	if err != nil {
		return Resource{}, mapDomainError(err)
	}
	return resource, nil
}

func (h *Handler) resource(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Cache-Control", "private, no-store")
	resource, err := h.readRequestedResource(r)
	if err != nil {
		return err
	}
	content := resource.Body
	isMedia := resource.Kind == ResourceAudio || resource.Kind == ResourcePhoto || resource.Kind == ResourceGraphic
	if isMedia && (strings.HasPrefix(content, "https://") || strings.HasPrefix(content, "http://")) {
		content = r.URL.EscapedPath() + "/bytes?version=" + strconv.Itoa(resource.Version)
	}
	payload := struct {
		ID      string       `json:"id"`
		Version int          `json:"version"`
		Kind    ResourceKind `json:"kind"`
		Content string       `json:"content"`
	}{ID: resource.ID, Version: resource.Version, Kind: resource.Kind, Content: content}
	httpx.WriteData(w, http.StatusOK, payload)
	return nil
}

func (h *Handler) resourceBytes(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Cache-Control", "private, no-store")
	resource, err := h.readRequestedResource(r)
	if err != nil {
		return err
	}
	if h.media == nil {
		return httpx.NewError(http.StatusServiceUnavailable, "MEDIA_UNAVAILABLE", "Required media is temporarily unavailable.", nil)
	}
	data, mime, err := h.media.ReadPinnedMedia(r.Context(), resource)
	if err != nil || len(data) == 0 || len(data) > 24<<20 || !pinnedMIME(resource.Kind, mime) {
		return httpx.NewError(http.StatusServiceUnavailable, "MEDIA_UNAVAILABLE", "Required media is temporarily unavailable.", nil)
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
	return nil
}

func pinnedMIME(kind ResourceKind, mime string) bool {
	switch mime {
	case "audio/mpeg", "audio/wav", "audio/ogg", "audio/mp4":
		return kind == ResourceAudio
	case "image/png", "image/jpeg", "image/webp":
		return kind == ResourcePhoto || kind == ResourceGraphic
	default:
		return false
	}
}
