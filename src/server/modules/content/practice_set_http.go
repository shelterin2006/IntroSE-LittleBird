package content

import (
	"context"
	"errors"
	"io"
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

func (h *handler) approvePracticeListeningGroup(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Cache-Control", "private, no-store")
	lessonID := strings.ToLower(chi.URLParam(r, "id"))
	if !validID(lessonID) {
		return toHTTP(ErrNotFound)
	}
	var request listeningApprovalRequest
	if err := httpx.DecodeJSON(w, r, &request); err != nil {
		return err
	}
	request.ReviewRef = strings.TrimSpace(request.ReviewRef)
	if request.ContentVersion < 1 || request.GroupVersion < 1 || !validID(request.GroupID) ||
		request.ReviewRef == "" || len(request.ReviewRef) > 1000 {
		return httpx.NewError(http.StatusBadRequest, "INVALID_LISTENING_APPROVAL", "Provide an exact source group version and its completeness review reference.", nil)
	}
	if err := h.svc.approveListeningGroup(r.Context(), lessonID, request); err != nil {
		return practicePublicationError(err)
	}
	httpx.WriteData(w, http.StatusOK, request)
	return nil
}

func (h *handler) reviewPracticeSet(w http.ResponseWriter, r *http.Request) error {
	revisionID, err := practiceActionRequest(w, r)
	if err != nil {
		return err
	}
	principal, _ := auth.FromContext(r.Context())
	if err := h.svc.reviewPracticeDraft(r.Context(), principal.UserID, revisionID); err != nil {
		return practicePublicationError(err)
	}
	httpx.WriteData(w, http.StatusOK, map[string]string{"revisionId": revisionID, "status": "reviewed"})
	return nil
}

func (h *handler) publishPracticeSet(w http.ResponseWriter, r *http.Request) error {
	revisionID, err := practiceActionRequest(w, r)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	binding, err := h.svc.publishPracticeDraft(ctx, revisionID)
	if err != nil {
		return practicePublicationError(err)
	}
	httpx.WriteData(w, http.StatusOK, binding)
	return nil
}

func practiceActionRequest(w http.ResponseWriter, r *http.Request) (string, error) {
	w.Header().Set("Cache-Control", "private, no-store")
	id := strings.ToLower(chi.URLParam(r, "revisionId"))
	if !validID(id) {
		return "", toHTTP(ErrNotFound)
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1024))
	if err != nil {
		return "", httpx.NewError(http.StatusBadRequest, "INVALID_PRACTICE_SET_REQUEST", "Provide an empty request body.", nil)
	}
	body := strings.TrimSpace(string(raw))
	if body != "" && body != "{}" {
		return "", httpx.NewError(http.StatusBadRequest, "INVALID_PRACTICE_SET_REQUEST", "Provide an empty request body.", nil)
	}
	return id, nil
}

func practicePublicationError(err error) error {
	switch {
	case errors.Is(err, errPracticeReviewRequired):
		return httpx.NewError(http.StatusConflict, "PRACTICE_SET_REVIEW_REQUIRED", "Review this exact revision before publishing.", nil)
	case errors.Is(err, errPracticeStale):
		return httpx.NewError(http.StatusConflict, "PRACTICE_SET_STALE", "This revision can no longer be published. Generate and review a new draft.", nil)
	case errors.Is(err, context.DeadlineExceeded), pgconn.SafeToRetry(err):
		return httpx.NewError(http.StatusServiceUnavailable, "PRACTICE_SET_UNAVAILABLE", "Practice set publication is temporarily unavailable.", nil)
	default:
		return toHTTP(err)
	}
}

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
