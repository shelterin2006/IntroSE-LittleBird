package main

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"littlebird/server/modules/content"
	"littlebird/server/modules/world"
	"littlebird/server/shared/httpx"
)

func validPlacementID(value string) bool {
	var id pgtype.UUID
	return id.Scan(value) == nil && id.Valid
}

type AuthorizeAdmin func(*http.Request, pgx.Tx) error

func registerWorldAdmin(r chi.Router, db *pgxpool.Pool, lessons *content.Service, guard func(http.Handler) http.Handler, authorize AuthorizeAdmin) {
	r.With(guard).Get("/api/v1/admin/world/maps", httpx.HandlerFunc(func(w http.ResponseWriter, r *http.Request) error {
		part, err := strconv.Atoi(r.URL.Query().Get("toeicPart"))
		if err != nil || part < 1 || part > 7 {
			return httpx.NewError(422, "VALIDATION_ERROR", "Choose TOEIC Part 1 through 7.", nil)
		}
		maps, err := world.Maps(r.Context(), db, part)
		if err != nil {
			return httpx.NewError(503, "PLACEMENT_UNAVAILABLE", "Training locations are temporarily unavailable.", nil)
		}
		httpx.WriteData(w, 200, maps)
		return nil
	}).ServeHTTP)
	r.With(guard).Post("/api/v1/admin/lessons/{lessonID}/publish-revision", httpx.HandlerFunc(func(w http.ResponseWriter, r *http.Request) error {
		var body struct {
			BaseRevision int64  `json:"baseRevision"`
			MapID        string `json:"mapId"`
			LocationID   string `json:"locationId"`
		}
		if err := httpx.DecodeJSON(w, r, &body); err != nil {
			return err
		}
		mapOK := validPlacementID(body.MapID)
		locationOK := validPlacementID(body.LocationID)
		if !mapOK || !locationOK || body.BaseRevision < 1 {
			return httpx.NewError(422, "VALIDATION_ERROR", "Select a map and training location and provide a draft revision.", nil)
		}
		row, err := lessons.PublishRevision(r.Context(), chi.URLParam(r, "lessonID"), content.PublicationRevision{
			BaseRevision: body.BaseRevision,
			Authorize:    func(_ context.Context, tx pgx.Tx) error { return authorize(r, tx) },
			Place: func(ctx context.Context, tx pgx.Tx, l content.Lesson) error {
				if err := world.PlacePublishedLesson(ctx, tx, l.ID, body.MapID, body.LocationID, l.ToeicPart); err != nil {
					if errors.Is(err, world.ErrStalePlacement) {
						return httpx.NewError(409, "PLACEMENT_STALE", "Refresh and select a compatible training location.", nil)
					}
					return httpx.NewError(503, "PLACEMENT_UNAVAILABLE", "Training placement is temporarily unavailable.", nil)
				}
				return nil
			},
		})
		if err != nil {
			var validation *content.ValidationError
			var lifecycle *content.LifecycleError
			switch {
			case errors.Is(err, content.ErrStaleDraft):
				return httpx.NewError(409, "STALE_VERSION", "Refresh the lesson draft before publishing.", nil)
			case errors.Is(err, content.ErrNotFound):
				return httpx.NewError(404, "NOT_FOUND", "Lesson draft was not found.", nil)
			case errors.As(err, &validation):
				return httpx.NewError(422, validation.Code, validation.Message, validation.Fields)
			case errors.As(err, &lifecycle):
				return httpx.NewError(409, "INVALID_LIFECYCLE", lifecycle.Message, nil)
			default:
				return err
			}
		}
		httpx.WriteData(w, 200, struct {
			LessonID string `json:"lessonId"`
			Version  int    `json:"version"`
		}{row.ID, row.Version})
		return nil
	}).ServeHTTP)
}
