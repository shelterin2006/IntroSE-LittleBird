package world

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"littlebird/server/shared/auth"
	"littlebird/server/shared/contentlang"
	"littlebird/server/shared/httpx"
)

func RegisterLearner(r chi.Router, pool *pgxpool.Pool) {
	r.Get("/world/sectors/{part}/activities", httpx.HandlerFunc(func(w http.ResponseWriter, r *http.Request) error {
		w.Header().Set("Cache-Control", "private, no-store")
		principal, ok := auth.FromContext(r.Context())
		if !ok {
			return httpx.NewError(401, "UNAUTHENTICATED", "Sign in is required.", nil)
		}
		if principal.Role != "learner" {
			return httpx.NewError(403, "FORBIDDEN", "Learner access is required.", nil)
		}
		part, err := strconv.Atoi(chi.URLParam(r, "part"))
		if err != nil || part < 1 || part > 7 {
			return httpx.NewError(422, "VALIDATION_ERROR", "Choose TOEIC Part 1 through 7.", nil)
		}
		locationID := r.URL.Query().Get("locationId")
		if locationID != "" {
			if _, ok := uuid(locationID); !ok {
				return httpx.NewError(422, "VALIDATION_ERROR", "Choose a valid training zone.", nil)
			}
		}
		activities, err := SectorActivitiesForLearner(r.Context(), pool, principal.UserID, part, locationID)
		if err != nil {
			return mapError(err)
		}
		if lang := contentlang.FromRequest(r); lang != "" && len(activities) > 0 {
			ids := make([]string, len(activities))
			for i := range activities {
				ids[i] = activities[i].LessonID
			}
			if byID, err := contentlang.NewStore(pool).Lookup(r.Context(), contentlang.EntityLesson, lang, ids); err == nil {
				for i := range activities {
					if tr, ok := byID[activities[i].LessonID]; ok && tr.Title != "" {
						activities[i].Title = tr.Title
					}
				}
			}
		}
		httpx.WriteData(w, 200, activities)
		return nil
	}).ServeHTTP)
}
