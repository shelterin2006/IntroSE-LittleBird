package content

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sort"

	"github.com/jackc/pgx/v5"
	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/persistence"
	"littlebird/server/shared/httpx"
)

type draftResourceRef struct {
	attempts.VersionRef
	Role     string `json:"role"`
	Position int    `json:"position"`
}

type draftGroupRef struct {
	attempts.VersionRef
	ToeicPart   int                `json:"toeicPart"`
	Format      attempts.Format    `json:"format"`
	QuestionIDs []string           `json:"questionIds"`
	Resources   []draftResourceRef `json:"resources"`
}

type draftTeaching struct {
	ID string `json:"id"`
	TeachingWrite
}

type LessonDraftDetail struct {
	ID          string          `json:"id"`
	Revision    int64           `json:"revision"`
	Composition string          `json:"composition"`
	ToeicPart   int             `json:"toeicPart"`
	Skill       string          `json:"skill"`
	Groups      []draftGroupRef `json:"groups"`
	Teachings   []draftTeaching `json:"teachings"`
}

func projectDraft(l Lesson, d publicationDraft) LessonDraftDetail {
	composition := "empty"
	if len(d.Questions) > 0 {
		composition = "question"
	}
	if len(d.Teachings) > 0 {
		if composition == "question" {
			composition = "mixed"
		} else {
			composition = "teaching"
		}
	}
	out := LessonDraftDetail{ID: l.ID, Revision: d.Revision, Composition: composition, ToeicPart: l.ToeicPart, Skill: l.Skill,
		Groups: []draftGroupRef{}, Teachings: []draftTeaching{}}
	for _, g := range d.Groups {
		row := draftGroupRef{VersionRef: g.VersionRef, ToeicPart: g.ToeicPart, Format: g.Format, QuestionIDs: []string{}, Resources: []draftResourceRef{}}
		for _, q := range g.Questions {
			row.QuestionIDs = append(row.QuestionIDs, q.ID)
		}
		for _, r := range g.Resources {
			row.Resources = append(row.Resources, draftResourceRef{r.VersionRef, r.Role, r.Position})
		}
		out.Groups = append(out.Groups, row)
	}
	for _, t := range d.Teachings {
		out.Teachings = append(out.Teachings, draftTeaching{t.ID, TeachingWrite{Kind: t.Kind, Title: t.Title, Body: t.Body, Position: t.Position, DisplayPhase: t.DisplayPhase}})
	}
	return out
}

func (s *Service) DraftDefinition(ctx context.Context, id string) (LessonDraftDetail, error) {
	if !validID(id) {
		return LessonDraftDetail{}, ErrNotFound
	}
	var result LessonDraftDetail
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		lesson, err := lockDraft(ctx, tx, id)
		if err != nil {
			return err
		}
		d, err := readPublicationDraft(ctx, tx, lesson)
		if err != nil {
			return err
		}
		result = projectDraft(lesson, d)
		return nil
	})
	return result, err
}

func (h *handler) draftDefinition(w http.ResponseWriter, r *http.Request) error {
	d, err := h.svc.DraftDefinition(r.Context(), pathID(r))
	if err != nil {
		return toHTTP(err)
	}
	httpx.WriteData(w, 200, d)
	return nil
}

type draftChanges struct {
	LessonPatch
	Groups    *[]draftGroupRef `json:"groups"`
	Teachings *[]draftTeaching `json:"teachings"`
}

// resolveDraftGroups accepts only references already resolved for this draft.
// The media registration adapter can extend the authorized resource catalog.
func resolveDraftGroups(lesson Lesson, draft publicationDraft, input []draftGroupRef, publishedAssets map[attempts.VersionRef]attempts.Resource) ([]attempts.Group, error) {
	knownGroups := map[attempts.VersionRef]attempts.Group{}
	knownQuestions := map[string]attempts.Question{}
	knownResources := map[attempts.VersionRef]attempts.Resource{}
	for ref, r := range publishedAssets {
		knownResources[ref] = r
	}
	rows := map[string]bool{}
	for _, q := range draft.Questions {
		rows[q.ID] = true
	}
	for _, g := range draft.Groups {
		knownGroups[g.VersionRef] = g
		for _, q := range g.Questions {
			knownQuestions[q.ID] = q
		}
		for _, r := range g.Resources {
			knownResources[r.VersionRef] = r
		}
	}
	seenGroup, seenQuestion := map[string]bool{}, map[string]bool{}
	out := make([]attempts.Group, 0, len(input))
	for i, ref := range input {
		if !validID(ref.ID) || seenGroup[ref.ID] || ref.Version < 1 || ref.ToeicPart != lesson.ToeicPart || ref.Format == "" {
			return nil, fmt.Errorf("group %d has an invalid identity, version, Part or format", i+1)
		}
		seenGroup[ref.ID] = true
		g, exists := knownGroups[ref.VersionRef]
		if !exists {
			if ref.Version != 1 {
				return nil, fmt.Errorf("group %d is missing its versioned draft definition", i+1)
			}
			g = attempts.Group{VersionRef: ref.VersionRef, ToeicPart: ref.ToeicPart, Format: ref.Format, Convention: attempts.ConventionStandard}
			if g.Format == attempts.FormatConversation {
				g.SpeakerCount = 2
			}
		} else if g.Format != ref.Format || g.ToeicPart != ref.ToeicPart {
			return nil, fmt.Errorf("group %d changes the identity of its stored definition", i+1)
		}
		if g.Format == attempts.FormatConversation && g.SpeakerCount == 0 {
			g.SpeakerCount = 2
		}
		g.Position = i + 1
		g.Questions, g.Resources = nil, nil
		resources := map[attempts.VersionRef]bool{}
		positions := map[int]bool{}
		for _, r := range ref.Resources {
			saved, ok := knownResources[r.VersionRef]
			if !ok || resources[r.VersionRef] || r.Position < 1 || positions[r.Position] || saved.Role != r.Role {
				return nil, fmt.Errorf("group %d references an unauthorized or ambiguous resource", i+1)
			}
			resources[r.VersionRef], positions[r.Position] = true, true
			saved.Position = r.Position
			g.Resources = append(g.Resources, saved)
		}
		sort.Slice(g.Resources, func(i, j int) bool { return g.Resources[i].Position < g.Resources[j].Position })
		for pos, id := range ref.QuestionIDs {
			if !rows[id] || seenQuestion[id] {
				return nil, fmt.Errorf("group %d references a missing or duplicate question", i+1)
			}
			seenQuestion[id] = true
			q, exists := knownQuestions[id]
			if !exists {
				q = attempts.Question{VersionRef: attempts.VersionRef{ID: id, Version: 1}, Level: attempts.LevelNewArrival}
			}
			q.Position = pos + 1
			refs := []attempts.VersionRef{}
			for _, r := range q.ResourceRefs {
				if resources[r] {
					refs = append(refs, r)
				}
			}
			q.ResourceRefs = refs
			g.Questions = append(g.Questions, q)
		}
		out = append(out, g)
	}
	return out, nil
}

func (s *Service) PatchDraftDefinition(ctx context.Context, id string, revision int64, changes draftChanges) (LessonDraftDetail, error) {
	if !validID(id) {
		return LessonDraftDetail{}, ErrNotFound
	}
	var out LessonDraftDetail
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		lesson, err := lockDraft(ctx, tx, id)
		if err != nil {
			return err
		}
		snapshot, err := readPublicationDraft(ctx, tx, lesson)
		if err != nil {
			return err
		}
		if revision != snapshot.Revision {
			return ErrStaleDraft
		}
		if changes.LessonPatch != (LessonPatch{}) {
			if fields := applyLessonPatch(&lesson, changes.LessonPatch); len(fields) > 0 {
				return invalid(fields)
			}
			lesson, err = updateLessonFields(ctx, tx, lesson)
			if err != nil {
				return mapWriteError(err)
			}
		}
		if changes.Groups != nil {
			assets, err := loadPublishedDraftMedia(ctx, tx, lesson.ToeicPart)
			if err != nil {
				return err
			}
			groups, err := resolveDraftGroups(lesson, snapshot, *changes.Groups, assets)
			if err != nil {
				return invalid(FieldErrors{"groups": err.Error()})
			}
			data, err := persistence.EncodeDraft(persistence.DraftDefinition{LessonID: id, Revision: lesson.Version, Groups: groups})
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO fg04_lesson_manifests(lesson_id,content_version,payload) VALUES($1,$2,$3)
     ON CONFLICT(lesson_id) DO UPDATE SET payload=EXCLUDED.payload,updated_at=now()`, id, lesson.Version, data); err != nil {
				return err
			}
		}
		if changes.Teachings != nil {
			for _, item := range *changes.Teachings {
				if item.ID != "" && !validID(item.ID) {
					return invalid(FieldErrors{"teachings": "Invalid teaching ID."})
				}
				if _, err := writeTeaching(ctx, tx, id, item.ID, item.TeachingWrite); err != nil {
					return err
				}
			}
		}
		snapshot, err = readPublicationDraft(ctx, tx, lesson)
		if err != nil {
			return err
		}
		out = projectDraft(lesson, snapshot)
		return nil
	})
	if err != nil {
		return LessonDraftDetail{}, err
	}
	return out, nil
}

func (h *handler) patchDraftDefinition(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		BaseRevision int64         `json:"baseRevision"`
		Changes      *draftChanges `json:"changes"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		return err
	}
	if req.Changes == nil || req.BaseRevision < 1 {
		return httpx.NewError(422, "VALIDATION_ERROR", "Provide changes and the current draft revision.", nil)
	}
	out, err := h.svc.PatchDraftDefinition(r.Context(), pathID(r), req.BaseRevision, *req.Changes)
	if errors.Is(err, ErrStaleDraft) {
		return httpx.NewError(409, "STALE_VERSION", "Refresh the draft before retrying.", nil)
	}
	if err != nil {
		return toHTTP(err)
	}
	httpx.WriteData(w, 200, out)
	return nil
}
