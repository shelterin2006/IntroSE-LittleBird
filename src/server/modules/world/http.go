package world

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"littlebird/server/shared/auth"
	"littlebird/server/shared/httpx"
)

var (
	ErrNotFound  = errors.New("map or zone not found")
	ErrMapLocked = errors.New("map is locked")
)

type Zone struct {
	MapID      string `json:"mapId,omitempty"`
	ID         string `json:"id"`
	LocationID string `json:"locationId"`
	Name       string `json:"name"`
	ToeicPart  int    `json:"toeicPart,omitempty"`
	Available  bool   `json:"available"`
}

type Map struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	RequiredLevel int    `json:"requiredLevel"`
	Unlocked      bool   `json:"unlocked"`
	Zones         []Zone `json:"zones,omitempty"`
}

func (m Map) MarshalJSON() ([]byte, error) {
	type plain Map
	if !m.Unlocked {
		m.Zones = nil
		return json.Marshal(plain(m))
	}
	zones := m.Zones
	if zones == nil {
		zones = []Zone{}
	}
	return json.Marshal(struct {
		plain
		Zones []Zone `json:"zones"`
	}{plain: plain(m), Zones: zones})
}

type MapGig struct {
	LocationID  string `json:"locationId"`
	LessonID    string `json:"lessonId"`
	PlacementID string `json:"placementId"`
	Title       string `json:"title"`
	ToeicPart   int    `json:"toeicPart"`
	Kind        string `json:"kind"`
}

type State struct {
	Level int   `json:"level"`
	Maps  []Map `json:"maps"`
}

type Reader interface {
	Maps(context.Context, string) (State, error)
	Zone(context.Context, string, string, string) (Zone, error)
	MapGigs(context.Context, string, string) ([]MapGig, error)
}

type Handler struct{ reader Reader }

func NewHandler(reader Reader) *Handler { return &Handler{reader: reader} }

func (h *Handler) Routes() http.Handler {
	router := chi.NewRouter()
	h.Register(router)
	return router
}

func (h *Handler) Register(router chi.Router) {
	router.With(requireLearner).Get("/world/maps", httpx.HandlerFunc(h.maps).ServeHTTP)
	router.With(requireLearner).Get("/world/maps/{mapID}/zones/{zoneID}", httpx.HandlerFunc(h.zone).ServeHTTP)
	router.With(requireLearner).Get("/world/maps/{mapID}/gigs", httpx.HandlerFunc(h.mapGigs).ServeHTTP)
}

func (h *Handler) maps(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.FromContext(r.Context())
	state, err := h.reader.Maps(r.Context(), principal.UserID)
	if err != nil {
		return mapError(err)
	}
	w.Header().Set("Cache-Control", "private, no-store")
	httpx.WriteData(w, http.StatusOK, state)
	return nil
}

func (h *Handler) zone(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.FromContext(r.Context())
	zone, err := h.reader.Zone(r.Context(), principal.UserID, chi.URLParam(r, "mapID"), chi.URLParam(r, "zoneID"))
	if err != nil {
		return mapError(err)
	}
	w.Header().Set("Cache-Control", "private, no-store")
	httpx.WriteData(w, http.StatusOK, zone)
	return nil
}

func (h *Handler) mapGigs(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.FromContext(r.Context())
	gigs, err := h.reader.MapGigs(r.Context(), principal.UserID, chi.URLParam(r, "mapID"))
	if err != nil {
		return mapError(err)
	}
	if gigs == nil {
		gigs = []MapGig{}
	}
	w.Header().Set("Cache-Control", "private, no-store")
	httpx.WriteData(w, http.StatusOK, gigs)
	return nil
}

func mapError(err error) error {
	switch {
	case errors.Is(err, ErrNotFound):
		return httpx.NewError(http.StatusNotFound, "NOT_FOUND", "The requested map or zone is unavailable.", nil)
	case errors.Is(err, ErrMapLocked):
		return httpx.NewError(http.StatusForbidden, "MAP_LOCKED", "This map requires a higher level.", nil)
	default:
		return httpx.NewError(http.StatusServiceUnavailable, "WORLD_UNAVAILABLE", "World progress is temporarily unavailable.", nil)
	}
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
			httpx.WriteError(w, r, httpx.NewError(http.StatusForbidden, "FORBIDDEN", "Only learners can explore maps.", nil))
			return
		}
		next.ServeHTTP(w, r)
	})
}
