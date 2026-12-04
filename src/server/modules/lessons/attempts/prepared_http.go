package attempts

import (
	"context"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"littlebird/server/shared/auth"
	"littlebird/server/shared/httpx"
)

var ErrStalePreparation = errors.New("the prepared activity version changed")

// PreparedLessonAccess is implemented by the transaction adapter that owns
// current placement authorization. The check must run before PutAttempt.
type PreparedLessonAccess interface {
	AuthorizePreparedLesson(ctx context.Context, ownerID, lessonID, placementID string) error
}

func (s *Service) StartPreparedLesson(ctx context.Context, ownerID string, target VersionRef, placementID string) (Attempt, error) {
	var out Attempt
	err := s.transactions.WithinTransaction(ctx, func(tx Transaction) error {
		lesson, err := tx.AuthorizedLessonForStart(ctx, ownerID, target.ID)
		if err != nil {
			return err
		}
		access, ok := tx.(PreparedLessonAccess)
		if !ok {
			return ErrUnavailable
		}
		if err := access.AuthorizePreparedLesson(ctx, ownerID, target.ID, placementID); err != nil {
			return err
		}
		if lesson.VersionRef != target {
			return ErrStalePreparation
		}
		if lesson.IsTeachingOnly() {
			return teachingOnlyStartError{}
		}
		if len(lesson.Groups) == 0 {
			return ErrUnavailable
		}
		out = Attempt{ID: s.ids.NewID(), OwnerID: ownerID, Status: StatusInProgress, StartedAt: s.clock.Now().UTC(),
			Manifest: Manifest{Kind: AttemptLesson, Target: target, PlaybackPolicy: PlaybackRestricted,
				CompletionEXP: lesson.CompletionEXP, Groups: lesson.Groups}}
		return tx.PutAttempt(ctx, out)
	})
	if err != nil {
		return Attempt{}, err
	}
	return out, nil
}

type preparedStartRequest struct {
	TargetID    string `json:"targetId"`
	Version     int    `json:"version"`
	PlacementID string `json:"placementId,omitempty"`
}

func preparedUUID(value string) bool {
	var id pgtype.UUID
	return id.Scan(value) == nil && id.Valid
}

func (h *Handler) startPreparedLesson(w http.ResponseWriter, r *http.Request) error {
	var input preparedStartRequest
	if err := httpx.DecodeJSON(w, r, &input); err != nil {
		return err
	}
	if !preparedUUID(input.TargetID) || input.TargetID != chi.URLParam(r, "lessonID") || input.Version < 1 ||
		(input.PlacementID != "" && !preparedUUID(input.PlacementID)) {
		return httpx.NewError(422, "VALIDATION_ERROR", "Provide the matching lesson ID, a positive version and a valid placement ID.", nil)
	}
	p, _ := auth.FromContext(r.Context())
	result, err := h.service.StartPreparedLesson(r.Context(), p.UserID, VersionRef{ID: input.TargetID, Version: input.Version}, input.PlacementID)
	var teachingOnly teachingOnlyStartError
	switch {
	case errors.As(err, &teachingOnly):
		return httpx.NewError(409, "WRONG_ACTIVITY_KIND", teachingOnly.Error(), nil)
	case errors.Is(err, ErrStalePreparation):
		return httpx.NewError(409, "STALE_VERSION", "Prepare the activity again before starting.", nil)
	case err != nil:
		return mapDomainError(err)
	}
	httpx.WriteData(w, 201, projectAttempt(result))
	return nil
}

func (s *Service) StartPreparedPractice(ctx context.Context, ownerID, locationID, placementID string, target VersionRef) (Attempt, error) {
	practice := &PracticePlacement{LocationID: locationID, PlacementID: placementID}
	return s.startLesson(ctx, ownerID, practice, func(tx Transaction) (Lesson, error) {
		lesson, err := tx.PracticeLessonForStart(ctx, ownerID, locationID, placementID)
		if err != nil {
			return Lesson{}, err
		}
		if lesson.VersionRef != target {
			return Lesson{}, ErrStalePreparation
		}
		return lesson, nil
	})
}

func (h *Handler) startPreparedPractice(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Cache-Control", "private, no-store")
	var input preparedStartRequest
	if err := httpx.DecodeJSON(w, r, &input); err != nil {
		return err
	}
	locationID, placementID := chi.URLParam(r, "locationID"), chi.URLParam(r, "placementID")
	if !preparedUUID(input.TargetID) || input.Version < 1 || input.PlacementID != "" {
		return httpx.NewError(http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Provide the prepared practice lesson ID and version.", nil)
	}
	p, _ := auth.FromContext(r.Context())
	result, err := h.service.StartPreparedPractice(r.Context(), p.UserID, locationID, placementID, VersionRef{ID: input.TargetID, Version: input.Version})
	if errors.Is(err, ErrStalePreparation) {
		return httpx.NewError(http.StatusConflict, "STALE_VERSION", "Prepare the current practice set before starting.", nil)
	}
	if err != nil {
		return mapDomainError(err)
	}
	httpx.WriteData(w, http.StatusCreated, projectAttempt(result))
	return nil
}

type PreparedDiagnosticAccess interface {
	CurrentDiagnostic(context.Context) (Manifest, error)
}

func (s *Service) StartPreparedDiagnostic(ctx context.Context, owner string, target VersionRef) (Attempt, error) {
	var out Attempt
	err := s.transactions.WithinTransaction(ctx, func(tx Transaction) error {
		source, ok := tx.(PreparedDiagnosticAccess)
		if !ok {
			return ErrUnavailable
		}
		snapshot, err := source.CurrentDiagnostic(ctx)
		if err != nil {
			return err
		}
		if snapshot.Target != target {
			return ErrStalePreparation
		}
		if err := ValidateDiagnosticManifest(snapshot); err != nil {
			return ErrUnavailable
		}
		out = Attempt{ID: s.ids.NewID(), OwnerID: owner, Status: StatusInProgress, StartedAt: s.clock.Now().UTC(), Manifest: snapshot}
		return tx.PutAttempt(ctx, out)
	})
	if err != nil {
		return Attempt{}, err
	}
	return out, nil
}

func (h *Handler) startPreparedDiagnostic(w http.ResponseWriter, r *http.Request) error {
	var input preparedStartRequest
	if err := httpx.DecodeJSON(w, r, &input); err != nil {
		return err
	}
	if !preparedUUID(input.TargetID) || input.Version < 1 || input.PlacementID != "" {
		return httpx.NewError(422, "VALIDATION_ERROR", "Provide the exact form ID and version.", nil)
	}
	p, _ := auth.FromContext(r.Context())
	result, err := h.service.StartPreparedDiagnostic(r.Context(), p.UserID, VersionRef{ID: input.TargetID, Version: input.Version})
	if errors.Is(err, ErrStalePreparation) {
		return httpx.NewError(409, "STALE_VERSION", "Prepare the current assessment before starting.", nil)
	}
	if err != nil {
		return mapDomainError(err)
	}
	httpx.WriteData(w, 201, projectAttempt(result))
	return nil
}
