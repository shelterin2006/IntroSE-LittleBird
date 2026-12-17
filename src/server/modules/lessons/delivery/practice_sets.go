package delivery

import (
	"context"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"littlebird/server/modules/lessons/attempts"
	lessoncontent "littlebird/server/modules/lessons/content"
	"littlebird/server/modules/lessons/persistence"
	"littlebird/server/shared/auth"
	"littlebird/server/shared/contentlang"
	"littlebird/server/shared/httpx"
)

type practicePlacementReader interface {
	PracticePlacements(context.Context, string, string, string) ([]persistence.PracticePlacement, error)
	TrainingZone(context.Context, string, string, int) (*string, error)
}

func (h *Handler) trainingZone(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Cache-Control", "private, no-store")
	part := parseInt(chi.URLParam(r, "part"))
	if part < 1 || part > 7 {
		return mapError(attempts.ErrNotFound)
	}
	reader, supported := h.service.content.(practicePlacementReader)
	if !supported {
		return mapError(attempts.ErrNotFound)
	}
	principal, _ := auth.FromContext(r.Context())
	id, err := reader.TrainingZone(r.Context(), principal.UserID, chi.URLParam(r, "mapSlug"), part)
	if errors.Is(err, attempts.ErrConflict) {
		return httpx.NewError(http.StatusConflict, "AMBIGUOUS_TRAINING_ZONE", "This map has several zones for the same Part. Use a zone-specific link.", nil)
	}
	if err != nil {
		return mapError(err)
	}
	httpx.WriteData(w, http.StatusOK, map[string]*string{"locationId": id})
	return nil
}

type practiceSummary struct {
	LessonSummary
	PlacementID string `json:"placementId"`
}

func (s *Service) practicePlacements(ctx context.Context, ownerID, locationID, placementID string) ([]persistence.PracticePlacement, error) {
	reader, supported := s.content.(practicePlacementReader)
	if !supported {
		return nil, attempts.ErrNotFound
	}
	items, err := reader.PracticePlacements(ctx, ownerID, locationID, placementID)
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		if err := lessoncontent.ValidateLesson(item.Lesson); err != nil {
			return nil, err
		}
	}
	return items, nil
}

func (h *Handler) practiceList(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Cache-Control", "private, no-store")
	principal, _ := auth.FromContext(r.Context())
	items, err := h.service.practicePlacements(r.Context(), principal.UserID, chi.URLParam(r, "locationID"), "")
	if err != nil {
		return mapError(err)
	}
	summaries := make([]practiceSummary, 0, len(items))
	baseSummaries := make([]LessonSummary, 0, len(items))
	for _, item := range items {
		baseSummaries = append(baseSummaries, projectSummary(item.Lesson))
	}
	h.localizeSummaries(r.Context(), contentlang.FromRequest(r), baseSummaries)
	for i, item := range items {
		summaries = append(summaries, practiceSummary{LessonSummary: baseSummaries[i], PlacementID: item.ID})
	}
	httpx.WriteData(w, http.StatusOK, summaries)
	return nil
}

func (h *Handler) practiceLesson(r *http.Request) (attempts.Lesson, error) {
	principal, _ := auth.FromContext(r.Context())
	items, err := h.service.practicePlacements(r.Context(), principal.UserID, chi.URLParam(r, "locationID"), chi.URLParam(r, "placementID"))
	if err != nil {
		return attempts.Lesson{}, err
	}
	if len(items) != 1 {
		return attempts.Lesson{}, attempts.ErrNotFound
	}
	return items[0].Lesson, nil
}

func (h *Handler) practiceDetail(w http.ResponseWriter, r *http.Request) error {
	lesson, err := h.practiceLesson(r)
	if err != nil {
		return mapError(err)
	}
	projected := ProjectLesson(lesson)
	h.localizeLesson(r.Context(), contentlang.FromRequest(r), &projected)
	httpx.WriteData(w, http.StatusOK, projected)
	return nil
}

func (h *Handler) practicePreflight(w http.ResponseWriter, r *http.Request) error {
	lesson, err := h.practiceLesson(r)
	if err != nil {
		return mapError(err)
	}
	prepared, err := DescribePreparation(PreparedTarget{lesson.VersionRef, "lesson"}, "question", "question", lesson.Groups, h.service.mediaOrigin)
	if err != nil {
		return httpx.NewError(http.StatusServiceUnavailable, "MEDIA_UNAVAILABLE", "Required practice media is unavailable.", nil)
	}
	return WritePreparation(w, r, prepared, lesson.Groups, h.service.media)
}
