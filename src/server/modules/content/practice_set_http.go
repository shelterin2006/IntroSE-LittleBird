package content

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/shared/auth"
	"littlebird/server/shared/httpx"
)

var practiceIdempotencyKey = regexp.MustCompile(`^[!-~]{1,128}$`)

func (h *handler) generatePracticeSet(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Cache-Control", "private, no-store")
	var request practiceDraftRequest
	if err := httpx.DecodeJSON(w, r, &request); err != nil {
		var decodeErr *httpx.Error
		if errors.As(err, &decodeErr) && decodeErr.Status == http.StatusUnprocessableEntity {
			return httpx.NewError(http.StatusBadRequest, decodeErr.Code, decodeErr.Message, decodeErr.Fields)
		}
		return err
	}
	if _, ok := attempts.DefinitionForLevel(request.TargetLevel); !ok || len(request.SetKey) > 100 || !slugPattern.MatchString(request.SetKey) {
		return httpx.NewError(http.StatusBadRequest, "INVALID_PRACTICE_SET_REQUEST", "Provide a target level from 1 to 10 and a valid set key.", nil)
	}
	locationID := strings.ToLower(chi.URLParam(r, "locationId"))
	if !validID(locationID) {
		return toHTTP(ErrNotFound)
	}
	keys := r.Header.Values("Idempotency-Key")
	key := r.Header.Get("Idempotency-Key")
	if len(keys) > 1 || (len(keys) == 1 && !practiceIdempotencyKey.MatchString(key)) {
		return httpx.NewError(http.StatusBadRequest, "INVALID_IDEMPOTENCY_KEY", "Provide one valid idempotency key.", nil)
	}
	principal, _ := auth.FromContext(r.Context())
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	draft, replay, err := h.svc.generatePracticeDraft(ctx, principal.UserID, locationID, key, request)
	if err != nil {
		var pgErr *pgconn.PgError
		switch {
		case errors.Is(err, errNoMatchingPracticeSet):
			return httpx.NewError(http.StatusUnprocessableEntity, "NO_MATCHING_SET", "No eligible question combination satisfies this zone and level.", nil)
		case errors.Is(err, errPracticeIdempotencyConflict):
			return httpx.NewError(http.StatusConflict, "IDEMPOTENCY_CONFLICT", "That idempotency key was used for another request.", nil)
		case errors.Is(ctx.Err(), context.DeadlineExceeded),
			pgconn.SafeToRetry(err),
			errors.As(err, &pgErr) && (pgErr.Code == "42P01" || pgErr.Code == "42703" || pgErr.Code == "40001" || pgErr.Code == "40P01"):
			return httpx.NewError(http.StatusServiceUnavailable, "PRACTICE_SET_UNAVAILABLE", "Question set generation is temporarily unavailable.", nil)
		default:
			return toHTTP(err)
		}
	}
	status := http.StatusCreated
	if replay {
		status = http.StatusOK
	}
	httpx.WriteData(w, status, draft)
	return nil
}
