package nexus

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/persistence"
	"littlebird/server/shared/auth"
	"littlebird/server/shared/httpx"
)

type groupSelection struct {
	attempts.VersionRef
	ToeicPart       int             `json:"toeicPart"`
	Format          attempts.Format `json:"format"`
	QuestionVersion int             `json:"questionVersion,omitempty"`
	QuestionIDs     []string        `json:"questionIds"`
	Resources       []struct {
		attempts.VersionRef
		Role     string `json:"role"`
		Position int    `json:"position"`
	} `json:"resources"`
}

type adminFormInput struct {
	BaseFormID string           `json:"baseFormId,omitempty"`
	Expected   json.RawMessage  `json:"expectedCurrent"`
	Title      string           `json:"title"`
	Groups     []groupSelection `json:"groups"`
	Revision   int              `json:"draftRevision"`
}

type adminForms struct {
	store     *FormStore
	authorize func(*http.Request, pgx.Tx) error
}

func RegisterAdmin(r chi.Router, store *FormStore, guard func(http.Handler) http.Handler, authorize func(*http.Request, pgx.Tx) error) {
	h := adminForms{store, authorize}
	const route = "/api/v1/admin/assessments/nexus/forms"
	r.With(guard).Get(route, httpx.HandlerFunc(h.list).ServeHTTP)
	r.With(guard).Get(route+"/candidates", httpx.HandlerFunc(h.candidates).ServeHTTP)
	r.With(guard).Get(route+"/{id}", httpx.HandlerFunc(h.detail).ServeHTTP)
	r.With(guard).Post(route, httpx.HandlerFunc(h.create).ServeHTTP)
	r.With(guard).Put(route+"/{id}", httpx.HandlerFunc(h.replace).ServeHTTP)
	r.With(guard).Post(route+"/{id}/publish", httpx.HandlerFunc(h.publish).ServeHTTP)
}

func validFormID(value string) bool {
	var id pgtype.UUID
	return id.Scan(value) == nil && id.Valid
}

func expectedCurrent(raw json.RawMessage, required bool) (*attempts.VersionRef, error) {
	var r *attempts.VersionRef
	if len(raw) == 0 && !required {
		return nil, nil
	}
	if len(raw) == 0 || json.Unmarshal(raw, &r) != nil || (r != nil && (!validFormID(r.ID) || r.Version < 1)) {
		return nil, httpx.NewError(422, "VALIDATION_ERROR", "Review and provide the expected current form.", nil)
	}
	if r != nil {
		var fields map[string]json.RawMessage
		if json.Unmarshal(raw, &fields) != nil || len(fields) != 2 {
			return nil, httpx.NewError(422, "VALIDATION_ERROR", "Provide only the expected form ID and version.", nil)
		}
	}
	return r, nil
}

func resolveSelection(ctx context.Context, db CurrentFormReader, input []groupSelection) ([]attempts.Group, error) {
	if len(input) != len(pretestSlots) {
		return nil, ErrInsufficientCoverage
	}
	out := make([]attempts.Group, 0, len(input))
	for _, ref := range input {
		if !validFormID(ref.ID) || len(ref.QuestionIDs) != 1 || ref.QuestionVersion < 1 || !validFormID(ref.QuestionIDs[0]) {
			return nil, ErrInsufficientCoverage
		}
		var raw []byte
		var difficulty *int
		var difficultyStatus *string
		err := db.QueryRow(ctx, `SELECT m.payload,q.difficulty_level,q.difficulty_status FROM questions q
    JOIN lessons l ON l.id=q.lesson_id JOIN fg04_lesson_manifests m ON m.lesson_id=l.id
    WHERE q.id=$1 AND l.status='published' AND m.content_version=l.version FOR SHARE OF l,m,q`, ref.QuestionIDs[0]).Scan(&raw, &difficulty, &difficultyStatus)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrInsufficientCoverage
		}
		if err != nil {
			return nil, err
		}
		lesson, err := persistence.DecodeLesson(raw)
		if err != nil {
			return nil, err
		}
		found := false
		for _, g := range lesson.Groups {
			if g.VersionRef != ref.VersionRef || g.Format != ref.Format || g.ToeicPart != ref.ToeicPart {
				continue
			}
			if len(ref.Resources) != len(g.Resources) {
				return nil, ErrInsufficientCoverage
			}
			for i, res := range ref.Resources {
				actual := g.Resources[i]
				if actual.VersionRef != res.VersionRef || actual.Role != res.Role || actual.Position != res.Position {
					return nil, ErrInsufficientCoverage
				}
			}
			g, err = selectPretestQuestion(g, ref)
			if err != nil {
				return nil, err
			}
			if !matchesSourceDifficulty(g.Questions[0], difficulty, difficultyStatus) {
				return nil, ErrStaleForm
			}
			out = append(out, g)
			found = true
			break
		}
		if !found {
			return nil, ErrInsufficientCoverage
		}
	}
	return out, nil
}

type formView struct {
	attempts.VersionRef
	Slug            string               `json:"slug"`
	Kind            string               `json:"kind"`
	Title           string               `json:"title"`
	Status          string               `json:"status"`
	DraftRevision   int                  `json:"draftRevision,omitempty"`
	ExpectedCurrent *attempts.VersionRef `json:"expectedCurrent"`
	Current         *attempts.VersionRef `json:"current"`
	Groups          []groupSelection     `json:"groups,omitempty"`
	SchemaVersion   int                  `json:"schemaVersion,omitempty"`
	ContentHash     string               `json:"contentHash,omitempty"`
}

func (h adminForms) view(ctx context.Context, row FormRevision) (formView, error) {
	out := formView{VersionRef: row.VersionRef, Slug: DefaultFormSlug, Kind: "nexus_checkpoint", Title: row.Title, Status: row.Status}
	var current attempts.VersionRef
	err := h.store.pool.QueryRow(ctx, "SELECT id::text,version FROM assessment_forms WHERE slug=$1 AND kind='nexus_checkpoint' AND status='published'", DefaultFormSlug).Scan(&current.ID, &current.Version)
	if err == nil {
		out.Current = &current
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return out, err
	}
	var payload []byte
	if row.Draft != nil {
		out.DraftRevision, out.ExpectedCurrent = row.Draft.Revision, row.Draft.ExpectedCurrent
		payload = row.Draft.Payload
	} else {
		if err := h.store.pool.QueryRow(ctx, "SELECT payload,schema_version,content_hash FROM assessment_manifests WHERE form_id=$1", row.ID).Scan(&payload, &out.SchemaVersion, &out.ContentHash); err != nil {
			return out, err
		}
	}
	manifest, err := persistence.DecodeManifest(payload)
	if err != nil {
		return out, err
	}
	for _, source := range manifest.Groups {
		out.Groups = append(out.Groups, describeSelection(source))
	}
	return out, nil
}

func describeSelection(source attempts.Group) groupSelection {
	g := groupSelection{VersionRef: source.VersionRef, ToeicPart: source.ToeicPart, Format: source.Format}
	if source.Convention == attempts.ConventionSubset && source.SourceGroup != nil && len(source.Questions) == 1 {
		g.VersionRef = *source.SourceGroup
		g.QuestionVersion = source.Questions[0].Version
	}
	for _, q := range source.Questions {
		g.QuestionIDs = append(g.QuestionIDs, q.ID)
	}
	for _, r := range source.Resources {
		g.Resources = append(g.Resources, struct {
			attempts.VersionRef
			Role     string `json:"role"`
			Position int    `json:"position"`
		}{r.VersionRef, r.Role, r.Position})
	}
	return g
}

func (h adminForms) candidates(w http.ResponseWriter, r *http.Request) error {
	part, err := strconv.Atoi(r.URL.Query().Get("part"))
	after := r.URL.Query().Get("after")
	if err != nil || part < 1 || part > 7 || (after != "" && !validFormID(after)) {
		return httpx.NewError(422, "VALIDATION_ERROR", "Select a TOEIC Part and a valid page cursor.", nil)
	}
	rows, err := h.store.pool.Query(r.Context(), `SELECT l.id::text,l.title,m.payload
FROM lessons l JOIN fg04_lesson_manifests m ON m.lesson_id=l.id
WHERE l.status='published' AND l.toeic_part=$1 AND (NULLIF($2,'')::uuid IS NULL OR l.id > NULLIF($2,'')::uuid)
ORDER BY l.id LIMIT 21`, part, after)
	if err != nil {
		return err
	}
	defer rows.Close()
	type candidate struct {
		groupSelection
		LessonTitle string `json:"lessonTitle"`
	}
	out := struct {
		Groups []candidate `json:"groups"`
		Next   string      `json:"next,omitempty"`
	}{Groups: []candidate{}}
	last := ""
	for i := 0; rows.Next(); i++ {
		if i == 20 {
			out.Next = last
			break
		}
		var title string
		var payload []byte
		if err := rows.Scan(&last, &title, &payload); err != nil {
			return err
		}
		lesson, err := persistence.DecodeLesson(payload)
		if err != nil {
			return err
		}
		for _, group := range lesson.Groups {
			if group.ToeicPart == part && group.Convention == attempts.ConventionStandard && len(group.Questions) > 0 {
				out.Groups = append(out.Groups, candidate{describeSelection(group), title})
			}
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	httpx.WriteData(w, 200, out)
	return nil
}

func (h adminForms) read(ctx context.Context, id string) (FormRevision, error) {
	if !validFormID(id) {
		return FormRevision{}, attempts.ErrNotFound
	}
	var row FormRevision
	var raw []byte
	err := h.store.pool.QueryRow(ctx, "SELECT id::text,version,title,status,draft_definition FROM assessment_forms WHERE slug=$1 AND kind='nexus_checkpoint' AND id=$2", DefaultFormSlug, id).Scan(&row.ID, &row.Version, &row.Title, &row.Status, &raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return row, attempts.ErrNotFound
	}
	if err != nil {
		return row, err
	}
	if row.Status == "draft" {
		row.Draft = &FormDraft{}
		err = json.Unmarshal(raw, row.Draft)
	}
	return row, err
}

func (h adminForms) respond(w http.ResponseWriter, r *http.Request, status int, row FormRevision, err error) error {
	if errors.Is(err, ErrStaleForm) {
		safe := map[string]any{"code": "STALE_VERSION", "message": "Refresh and review the current assessment version.", "requestId": httpx.RequestIDFrom(r.Context())}
		id := chi.URLParam(r, "id")
		if current, err := h.read(r.Context(), id); err == nil {
			if view, err := h.view(r.Context(), current); err == nil {
				details := map[string]any{"draftId": view.ID, "status": view.Status, "current": view.Current}
				if current.Draft != nil {
					details["draftRevision"] = view.DraftRevision
					details["expectedCurrent"] = view.ExpectedCurrent
				}
				safe["revision"] = details
			}
		}
		httpx.WriteJSON(w, 409, map[string]any{"error": safe})
		return nil
	}
	if errors.Is(err, attempts.ErrNotFound) {
		return httpx.NewError(404, "NOT_FOUND", "Assessment form was not found.", nil)
	}
	if errors.Is(err, ErrInsufficientCoverage) || errors.Is(err, ErrUnknownCoverage) {
		return httpx.NewError(422, "INVALID_FORM", "Select one published question for each of the ten approved NEXUS slots.", nil)
	}
	if err != nil {
		var apiErr *httpx.Error
		if errors.As(err, &apiErr) {
			return apiErr
		}
		return httpx.NewError(503, "FORM_UNAVAILABLE", "Assessment form is temporarily unavailable.", nil)
	}
	safe, err := h.view(r.Context(), row)
	if err != nil {
		return httpx.NewError(503, "FORM_UNAVAILABLE", "Assessment form is temporarily unavailable.", nil)
	}
	httpx.WriteData(w, status, safe)
	return nil
}

func (h adminForms) list(w http.ResponseWriter, r *http.Request) error {
	status := r.URL.Query().Get("status")
	if status != "" && status != "draft" && status != "published" && status != "archived" {
		return httpx.NewError(422, "VALIDATION_ERROR", "Invalid form status.", nil)
	}
	rows, err := h.store.pool.Query(r.Context(), `SELECT id::text,version,title,status FROM assessment_forms
 WHERE slug=$1 AND kind='nexus_checkpoint' AND ($2='' OR status=$2) ORDER BY version DESC`, DefaultFormSlug, status)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []formView{}
	for rows.Next() {
		f := formView{Kind: "nexus_checkpoint", Slug: DefaultFormSlug}
		if err := rows.Scan(&f.ID, &f.Version, &f.Title, &f.Status); err != nil {
			return err
		}
		out = append(out, f)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	httpx.WriteData(w, 200, out)
	return nil
}
func (h adminForms) detail(w http.ResponseWriter, r *http.Request) error {
	row, err := h.read(r.Context(), chi.URLParam(r, "id"))
	return h.respond(w, r, 200, row, err)
}
func (h adminForms) currentAuthority(r *http.Request) FormAuthority {
	return func(_ context.Context, tx pgx.Tx) error { return h.authorize(r, tx) }
}
func (h adminForms) create(w http.ResponseWriter, r *http.Request) error {
	var in adminFormInput
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		return err
	}
	expected, err := expectedCurrent(in.Expected, true)
	if err != nil {
		return err
	}
	if in.BaseFormID != "" {
		if _, err := h.read(r.Context(), in.BaseFormID); err != nil {
			return h.respond(w, r, 201, FormRevision{}, err)
		}
	}
	groups, err := resolveSelection(r.Context(), h.store.pool, in.Groups)
	if err != nil {
		return h.respond(w, r, 201, FormRevision{}, err)
	}
	principal, _ := auth.FromContext(r.Context())
	row, err := h.store.CreateDraft(r.Context(), principal.UserID, in.Title, expected, groups, h.currentAuthority(r))
	return h.respond(w, r, 201, row, err)
}
func (h adminForms) replace(w http.ResponseWriter, r *http.Request) error {
	id := chi.URLParam(r, "id")
	if !validFormID(id) {
		return h.respond(w, r, 200, FormRevision{}, attempts.ErrNotFound)
	}
	var in adminFormInput
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		return err
	}
	expected, err := expectedCurrent(in.Expected, false)
	if err != nil {
		return err
	}
	groups, err := resolveSelection(r.Context(), h.store.pool, in.Groups)
	if err != nil {
		return h.respond(w, r, 200, FormRevision{}, err)
	}
	row, err := h.store.UpdateDraft(r.Context(), id, in.Title, in.Revision, len(in.Expected) != 0, expected, groups, h.currentAuthority(r))
	return h.respond(w, r, 200, row, err)
}
func (h adminForms) publish(w http.ResponseWriter, r *http.Request) error {
	id := chi.URLParam(r, "id")
	if !validFormID(id) {
		return h.respond(w, r, 200, FormRevision{}, attempts.ErrNotFound)
	}
	var in struct {
		Revision int             `json:"draftRevision"`
		Expected json.RawMessage `json:"expectedCurrent"`
	}
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		return err
	}
	expected, err := expectedCurrent(in.Expected, true)
	if err != nil {
		return err
	}
	row, err := h.store.Publish(r.Context(), id, in.Revision, expected, h.currentAuthority(r))
	return h.respond(w, r, 200, row, err)
}
