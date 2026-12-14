package delivery

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/shared/httpx"
)

// WritePreparation handles both the preflight and its media route. Callers
// resolve and authorize the same current activity before entering either route.
func WritePreparation(w http.ResponseWriter, r *http.Request, prepared Preparation, groups []attempts.Group, reader attempts.PinnedMediaReader) error {
	w.Header().Set("Cache-Control", "private, no-store")
	if resourceID := chi.URLParam(r, "resourceID"); resourceID != "" {
		return writePreparedMedia(w, r, prepared, groups, reader, resourceID)
	}
	for i := range prepared.Resources {
		resource := &prepared.Resources[i]
		if !strings.HasPrefix(resource.URL, "https://") {
			continue // Development fixtures already use an application-relative URL.
		}
		if reader == nil {
			return httpx.NewError(http.StatusServiceUnavailable, "MEDIA_UNAVAILABLE", "Required media is temporarily unavailable.", nil)
		}
		query := url.Values{
			"targetId":        {prepared.Target.ID},
			"version":         {strconv.Itoa(prepared.Target.Version)},
			"resourceVersion": {strconv.Itoa(resource.Version)},
		}
		if placementID := r.URL.Query().Get("placementId"); placementID != "" {
			query.Set("placementId", placementID)
		}
		if prepared.Target.Kind == "diagnostic" {
			query.Set("formId", prepared.Target.ID)
		}
		resource.URL = r.URL.EscapedPath() + "/media/" + url.PathEscape(resource.ID) + "?" + query.Encode()
	}
	httpx.WriteData(w, http.StatusOK, prepared)
	return nil
}

func writePreparedMedia(w http.ResponseWriter, r *http.Request, prepared Preparation, groups []attempts.Group, reader attempts.PinnedMediaReader, resourceID string) error {
	query := r.URL.Query()
	version := parseInt(query.Get("version"))
	resourceVersion := parseInt(query.Get("resourceVersion"))
	targetID := query.Get("targetId")
	if version < 1 || resourceVersion < 1 || targetID == "" {
		return httpx.NewError(http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Provide the prepared target and resource versions.", nil)
	}
	if targetID != prepared.Target.ID || version != prepared.Target.Version {
		return httpx.NewError(http.StatusConflict, "STALE_VERSION", "Prepare the current activity again.", nil)
	}
	ref := attempts.VersionRef{ID: resourceID, Version: resourceVersion}
	for _, descriptor := range prepared.Resources {
		if descriptor.VersionRef != ref || !strings.HasPrefix(descriptor.URL, "https://") {
			continue
		}
		for _, group := range groups {
			for _, resource := range group.Resources {
				if resource.VersionRef == ref && !resource.Protected && resource.Available && resource.Body == descriptor.URL {
					return writePreparedBytes(w, r, reader, resource, descriptor.MIME, prepared.Limits.AssetBytes)
				}
			}
		}
	}
	return httpx.NewError(http.StatusNotFound, "NOT_FOUND", "The requested preparation media is unavailable.", nil)
}

func writePreparedBytes(w http.ResponseWriter, r *http.Request, reader attempts.PinnedMediaReader, resource attempts.Resource, expectedMIME string, maxBytes int) error {
	if reader == nil {
		return httpx.NewError(http.StatusServiceUnavailable, "MEDIA_UNAVAILABLE", "Required media is temporarily unavailable.", nil)
	}
	data, mime, err := reader.ReadPinnedMedia(r.Context(), resource)
	if err != nil || mime != expectedMIME || len(data) == 0 || len(data) > maxBytes {
		return httpx.NewError(http.StatusServiceUnavailable, "MEDIA_UNAVAILABLE", "Required media is temporarily unavailable.", nil)
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
	return nil
}
