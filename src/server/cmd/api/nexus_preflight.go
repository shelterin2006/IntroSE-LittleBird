package main

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/delivery"
	"littlebird/server/modules/profile/nexus"
	"littlebird/server/shared/auth"
	"littlebird/server/shared/httpx"
)

func registerNexusPreflight(r chi.Router, forms nexus.CurrentFormReader, origin string, reader attempts.PinnedMediaReader) {
	handler := httpx.HandlerFunc(func(w http.ResponseWriter, r *http.Request) error {
		w.Header().Set("Cache-Control", "private, no-store")
		p, ok := auth.FromContext(r.Context())
		if !ok {
			return httpx.NewError(401, "UNAUTHENTICATED", "Sign in is required.", nil)
		}
		if p.Role != "learner" {
			return httpx.NewError(403, "FORBIDDEN", "Learner access is required.", nil)
		}
		formID, rawVersion := r.URL.Query().Get("formId"), r.URL.Query().Get("version")
		version := 0
		if formID != "" || rawVersion != "" {
			parsed, err := strconv.Atoi(rawVersion)
			if !validPlacementID(formID) || err != nil || parsed < 1 {
				return httpx.NewError(422, "VALIDATION_ERROR", "Provide both a form ID and positive version.", nil)
			}
			version = parsed
		}
		snapshot, err := nexus.CurrentManifest(r.Context(), forms, false)
		if errors.Is(err, attempts.ErrNotFound) {
			return httpx.NewError(404, "NOT_FOUND", "The default NEXUS assessment is unavailable.", nil)
		}
		if err != nil {
			return httpx.NewError(503, "MEDIA_UNAVAILABLE", "The default NEXUS assessment is temporarily unavailable.", nil)
		}
		if formID != "" && (formID != snapshot.Target.ID || version != snapshot.Target.Version) {
			return httpx.NewError(409, "STALE_VERSION", "Prepare the current assessment.", nil)
		}
		output, err := delivery.DescribePreparation(delivery.PreparedTarget{VersionRef: snapshot.Target, Kind: "diagnostic"}, "diagnostic", "", snapshot.Groups, origin)
		if err != nil {
			return httpx.NewError(503, "MEDIA_UNAVAILABLE", "Assessment media is unavailable.", nil)
		}
		return delivery.WritePreparation(w, r, output, snapshot.Groups, reader)
	})
	r.Get("/diagnostics/nexus/preflight", handler.ServeHTTP)
	r.Get("/diagnostics/nexus/preflight/media/{resourceID}", handler.ServeHTTP)
}
