package world

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/shared/auth"
	"littlebird/server/shared/contentlang"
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

type TowerService interface {
	Tower(context.Context, string) (TowerState, error)
	StartTowerFloor(context.Context, string, int, LessonStarter) (TowerStartResult, error)
}

type Handler struct {
	reader       Reader
	tower        TowerService
	starter      LessonStarter
	translations contentlang.Reader
}

func NewHandler(reader Reader) *Handler { return &Handler{reader: reader} }

func (h *Handler) WithTranslations(translations contentlang.Reader) *Handler {
	h.translations = translations
	return h
}

func (h *Handler) WithTower(tower TowerService, starter LessonStarter) *Handler {
	h.tower = tower
	h.starter = starter
	return h
}

func (h *Handler) Routes() http.Handler {
	router := chi.NewRouter()
	h.Register(router)
	return router
}

func (h *Handler) Register(router chi.Router) {
	router.With(requireLearner).Get("/world/maps", httpx.HandlerFunc(h.maps).ServeHTTP)
	router.With(requireLearner).Get("/world/maps/{mapID}/zones/{zoneID}", httpx.HandlerFunc(h.zone).ServeHTTP)
	router.With(requireLearner).Get("/world/maps/{mapID}/gigs", httpx.HandlerFunc(h.mapGigs).ServeHTTP)
	if h.tower != nil {
		router.With(requireLearner).Get("/world/tower", httpx.HandlerFunc(h.towerState).ServeHTTP)
		router.With(requireLearner).Post("/world/tower/floors/{floor}/start", httpx.HandlerFunc(h.startTowerFloor).ServeHTTP)
	}
}

func (h *Handler) towerState(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.FromContext(r.Context())
	state, err := h.tower.Tower(r.Context(), principal.UserID)
	if err != nil {
		return mapError(err)
	}
	w.Header().Set("Cache-Control", "private, no-store")
	httpx.WriteData(w, http.StatusOK, state)
	return nil
}

func (h *Handler) startTowerFloor(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.FromContext(r.Context())
	floor, err := strconv.Atoi(chi.URLParam(r, "floor"))
	if err != nil {
		return mapError(ErrNotFound)
	}
	res, err := h.tower.StartTowerFloor(r.Context(), principal.UserID, floor, h.starter)
	if err != nil {
		return mapError(err)
	}
	w.Header().Set("Cache-Control", "private, no-store")
	status := http.StatusCreated
	if res.Resumed {
		status = http.StatusOK
	}
	httpx.WriteData(w, status, res)
	return nil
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
	if h.translations != nil && len(gigs) > 0 {
		if lang := contentlang.FromRequest(r); lang != "" {
			ids := make([]string, len(gigs))
			for i := range gigs {
				ids[i] = gigs[i].LessonID
			}
			if byID, err := h.translations.Lookup(r.Context(), contentlang.EntityLesson, lang, ids); err == nil {
				for i := range gigs {
					if tr, ok := byID[gigs[i].LessonID]; ok && tr.Title != "" {
						gigs[i].Title = tr.Title
					}
				}
			}
		}
	}
	w.Header().Set("Cache-Control", "private, no-store")
	httpx.WriteData(w, http.StatusOK, gigs)
	return nil
}

func mapError(err error) error {
	var floorLocked *FloorLockedError
	switch {
	case errors.As(err, &floorLocked):
		return httpx.NewError(http.StatusForbidden, "FLOOR_LOCKED", floorLocked.Error(), nil)
	case errors.Is(err, ErrFloorUnavailable), errors.Is(err, attempts.ErrNotFound):
		return httpx.NewError(http.StatusNotFound, "NOT_FOUND", "No published test is available for this tower floor.", nil)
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
