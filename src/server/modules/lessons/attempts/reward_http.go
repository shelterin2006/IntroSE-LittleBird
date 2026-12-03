package attempts

import (
	"context"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"littlebird/server/shared/auth"
	"littlebird/server/shared/httpx"
)

type RewardReader interface {
	LessonReward(ctx context.Context, ownerID, attemptID string) (int, error)
}

func RegisterReward(router chi.Router, reader RewardReader) {
	read := requireLearner(httpx.HandlerFunc(func(w http.ResponseWriter, r *http.Request) error {
		principal, _ := auth.FromContext(r.Context())
		id := chi.URLParam(r, "attemptID")
		amount, err := reader.LessonReward(r.Context(), principal.UserID, id)
		switch {
		case errors.Is(err, ErrNotFound):
			return mapDomainError(err)
		case errors.Is(err, ErrConflict):
			return httpx.NewError(http.StatusConflict, "ATTEMPT_NOT_SUBMITTED", "Submit the lesson to see its reward.", nil)
		case err != nil:
			return httpx.NewError(http.StatusServiceUnavailable, "RESOURCE_UNAVAILABLE", "The reward is temporarily unavailable.", nil)
		}
		httpx.WriteData(w, http.StatusOK, struct {
			AttemptID  string `json:"attemptId"`
			ExpAwarded int    `json:"expAwarded"`
		}{id, amount})
		return nil
	}))
	router.Get("/attempts/{attemptID}/reward", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		read.ServeHTTP(w, r)
	})
}
