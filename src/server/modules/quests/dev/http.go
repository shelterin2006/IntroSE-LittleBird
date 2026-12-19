package questdev

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/url"

	"github.com/go-chi/chi/v5"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/shared/auth"
	"littlebird/server/shared/httpx"
)

const (
	RoutePrefix        = "/dev/fg07/v0"
	CatalogRoutePrefix = "/quests"
)

func (s *Service) Register(router chi.Router) {
	s.registerRoutes(router, RoutePrefix+"/quests", RoutePrefix+"/attempts")
}

func (s *Service) RegisterCatalog(router chi.Router) {
	s.registerRoutes(router, CatalogRoutePrefix, CatalogRoutePrefix+"/attempts")
	learner := router.With(requireLearner)
	learner.Get(CatalogRoutePrefix+"/requirements", httpx.HandlerFunc(s.readActivationRequirementHTTP).ServeHTTP)
	learner.Get(CatalogRoutePrefix+"/checkpoint-lessons/{lessonID}", httpx.HandlerFunc(s.readCheckpointLessonHTTP).ServeHTTP)
}

func (s *Service) registerRoutes(router chi.Router, questPath, attemptPath string) {
	router.Group(func(r chi.Router) {
		r.Use(requireLearner)
		r.Get(questPath, httpx.HandlerFunc(s.readHTTP).ServeHTTP)
		r.Post(questPath+"/{questID}/checkpoints/{checkpointID}/launch", httpx.HandlerFunc(s.launchHTTP).ServeHTTP)
		r.Post(attemptPath+"/{attemptID}/submit", httpx.HandlerFunc(s.submitHTTP).ServeHTTP)
		r.Post(attemptPath+"/{attemptID}/abandon", httpx.HandlerFunc(s.abandonHTTP).ServeHTTP)
	})
}

func requireLearner(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		principal, ok := auth.FromContext(r.Context())
		if !ok {
			httpx.WriteError(w, r, httpx.NewError(http.StatusUnauthorized, "UNAUTHENTICATED",
				"Please sign in to continue.", nil))
			return
		}
		if principal.Role != auth.RoleLearner {
			httpx.WriteError(w, r, httpx.NewError(http.StatusForbidden, "FORBIDDEN",
				"This operation is not allowed.", nil))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Service) readHTTP(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.FromContext(r.Context())
	selected, err := parseScope(r.URL.RawQuery)
	if err != nil {
		return mapError(err)
	}
	snapshot, err := s.read(r.Context(), principal.UserID, selected)
	if err != nil {
		return mapError(err)
	}
	httpx.WriteData(w, http.StatusOK, snapshot)
	return nil
}

func parseScope(raw string) (scope, error) {
	values, err := url.ParseQuery(raw)
	if err != nil {
		return scope{}, attempts.ErrNotFound
	}
	var selected scope
	for key, members := range values {
		if len(members) != 1 {
			return scope{}, attempts.ErrNotFound
		}
		value := members[0]
		switch key {
		case "questId":
			if !referencePattern.MatchString(value) {
				return scope{}, attempts.ErrNotFound
			}
			selected.questID = value
		case "checkpointId":
			if !referencePattern.MatchString(value) {
				return scope{}, attempts.ErrNotFound
			}
			selected.checkpointID = value
		case "attemptId":
			if !uuidPattern.MatchString(value) {
				return scope{}, attempts.ErrNotFound
			}
			selected.attemptID = value
		default:
			return scope{}, attempts.ErrNotFound
		}
	}
	return selected, nil
}

func (s *Service) launchHTTP(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.FromContext(r.Context())
	questID, checkpointID := chi.URLParam(r, "questID"), chi.URLParam(r, "checkpointID")
	if !referencePattern.MatchString(questID) || !referencePattern.MatchString(checkpointID) {
		return mapError(attempts.ErrNotFound)
	}
	var body launchRequest
	if err := httpx.DecodeJSON(w, r, &body); err != nil {
		return err
	}
	switch body.Action {
	case "start", "replay":
		if !referencePattern.MatchString(body.OperationID) {
			return mapError(attempts.ErrConflict)
		}
	case "continue", "review":
		if body.OperationID != "" {
			return mapError(attempts.ErrConflict)
		}
	default:
		return mapError(attempts.ErrConflict)
	}
	result, err := s.launch(r.Context(), principal.UserID, questID, checkpointID, body)
	if err != nil {
		return mapError(err)
	}
	httpx.WriteData(w, http.StatusOK, result)
	return nil
}

func (s *Service) submitHTTP(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.FromContext(r.Context())
	attemptID := chi.URLParam(r, "attemptID")
	if !uuidPattern.MatchString(attemptID) {
		return mapError(attempts.ErrNotFound)
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1025))
	if err != nil {
		return err
	}
	payload := bytes.TrimSpace(body)
	if len(body) > 1024 || (len(payload) > 0 && (payload[0] != '{' || payload[len(payload)-1] != '}' ||
		len(bytes.TrimSpace(payload[1:len(payload)-1])) != 0)) {
		return httpx.NewError(http.StatusBadRequest, "MALFORMED_JSON", "The request body must be empty.", nil)
	}
	result, err := s.submit(r.Context(), principal.UserID, attemptID)
	if err != nil {
		return mapError(err)
	}
	status := http.StatusOK
	if result.Status == "pending" {
		status = http.StatusAccepted
	}
	httpx.WriteData(w, status, result)
	return nil
}

func mapError(err error) error {
	switch {
	case errors.Is(err, attempts.ErrNotFound):
		return httpx.NewError(http.StatusNotFound, "NOT_FOUND", "The requested resource was not found.", nil)
	case errors.Is(err, attempts.ErrConflict):
		return httpx.NewError(http.StatusConflict, "QUEST_ACTION_UNAVAILABLE", "This action is no longer available. Check the current quest status.", nil)
	default:
		return err
	}
}
