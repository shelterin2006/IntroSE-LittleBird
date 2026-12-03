package content

import (
	"context"
	"net/http"
	"sort"

	"github.com/jackc/pgx/v5"
	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/persistence"
	"littlebird/server/shared/httpx"
)

type draftMediaCandidate struct {
	attempts.VersionRef
	Kind        attempts.ResourceKind `json:"kind"`
	Role        string                `json:"role"`
	Description string                `json:"description,omitempty"`
}

// loadPublishedDraftMedia returns only stable, unprotected media references
// suitable for the target Part. Body remains private throughout the operation.
func loadPublishedDraftMedia(ctx context.Context, tx pgx.Tx, part int) (map[attempts.VersionRef]attempts.Resource, error) {
	rows, err := tx.Query(ctx, `SELECT m.payload FROM lessons l JOIN fg04_lesson_manifests m ON m.lesson_id=l.id
 WHERE l.status='published' AND l.toeic_part=$1 ORDER BY l.id`, part)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[attempts.VersionRef]attempts.Resource{}
	conflicts := map[attempts.VersionRef]bool{}
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		l, err := persistence.DecodeLesson(raw)
		if err != nil {
			return nil, err
		}
		if !l.Published {
			continue
		}
		for _, g := range l.Groups {
			if g.ToeicPart != part {
				continue
			}
			for _, r := range g.Resources {
				if r.ID == "" || r.Version < 1 || !r.Available || r.Protected || r.Role == "" || r.Body == "" ||
					r.Review.Source == "" || r.Review.RightsBasis == "" || r.Review.EducationalRef == "" {
					continue
				}
				if conflicts[r.VersionRef] {
					continue
				}
				if old, ok := out[r.VersionRef]; ok && (old.Body != r.Body || old.Role != r.Role || old.Kind != r.Kind) {
					delete(out, r.VersionRef)
					conflicts[r.VersionRef] = true
					continue
				}
				out[r.VersionRef] = r
			}
		}
	}
	return out, rows.Err()
}

func (s *Service) draftMediaCandidates(ctx context.Context, id string) ([]draftMediaCandidate, error) {
	if !validID(id) {
		return nil, ErrNotFound
	}
	out := []draftMediaCandidate{}
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		lesson, err := lockDraft(ctx, tx, id)
		if err != nil {
			return err
		}
		assets, err := loadPublishedDraftMedia(ctx, tx, lesson.ToeicPart)
		if err != nil {
			return err
		}
		for _, r := range assets {
			out = append(out, draftMediaCandidate{r.VersionRef, r.Kind, r.Role, r.Description})
		}
		sort.Slice(out, func(i, j int) bool {
			if out[i].ID == out[j].ID {
				return out[i].Version < out[j].Version
			}
			return out[i].ID < out[j].ID
		})
		return nil
	})
	return out, err
}

func (h *handler) mediaCandidates(w http.ResponseWriter, r *http.Request) error {
	out, err := h.svc.draftMediaCandidates(r.Context(), pathID(r))
	if err != nil {
		return toHTTP(err)
	}
	httpx.WriteData(w, 200, out)
	return nil
}

func (h *handler) mediaRegistrationUnavailable(_ http.ResponseWriter, _ *http.Request) error {
	return httpx.NewError(503, "MEDIA_UNAVAILABLE", "New private media registration is unavailable. You can select existing media.", nil)
}
