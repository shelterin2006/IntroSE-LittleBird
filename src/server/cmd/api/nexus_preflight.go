package main

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/delivery"
	"littlebird/server/modules/profile/nexus"
	"littlebird/server/shared/auth"
	"littlebird/server/shared/httpx"
)

func registerNexusPreflight(r chi.Router, pool *pgxpool.Pool, origin string) {
	r.Get("/diagnostics/nexus/preflight", httpx.HandlerFunc(func(w http.ResponseWriter, r *http.Request) error {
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
		snapshot, err := nexus.CurrentManifest(r.Context(), pool, false)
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
		httpx.WriteData(w, 200, output)
		return nil
	}).ServeHTTP)
}
