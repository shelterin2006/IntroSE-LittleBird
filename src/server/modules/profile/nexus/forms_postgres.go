package nexus

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"littlebird/server/modules/lessons/attempts"
	lessoncontent "littlebird/server/modules/lessons/content"
	"littlebird/server/modules/lessons/persistence"
)

const DefaultFormSlug = "nexus-checkpoint"
const formSchemaVersion = 1

var ErrStaleForm = errors.New("NEXUS form revision changed")

type FormStore struct{ pool *pgxpool.Pool }

func NewFormStore(pool *pgxpool.Pool) *FormStore { return &FormStore{pool: pool} }

type FormDraft struct {
	Revision        int                  `json:"draftRevision"`
	ExpectedCurrent *attempts.VersionRef `json:"expectedCurrent"`
	Payload         json.RawMessage      `json:"payload"`
}

type FormRevision struct {
	attempts.VersionRef
	Title  string
	Status string
	Draft  *FormDraft
}

type FormAuthority func(context.Context, pgx.Tx) error

func sameCurrent(a, b *attempts.VersionRef) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func validateForm(title string, groups []attempts.Group, initial bool) (string, []attempts.Group, error) {
	title = strings.TrimSpace(title)
	if title == "" || utf8.RuneCountInString(title) > 200 {
		return "", nil, fmt.Errorf("%w: NEXUS title must contain 1 to 200 characters", ErrInsufficientCoverage)
	}
	if isPretest(groups) {
		ordered, err := validatePretest(groups)
		return title, ordered, err
	}
	if !initial {
		ordered := slices.Clone(groups)
		seenGroups, seenQuestions := map[string]bool{}, map[string]bool{}
		for i, group := range ordered {
			if group.Convention != attempts.ConventionStandard || seenGroups[group.ID] {
				return "", nil, ErrInsufficientCoverage
			}
			group.Position = 1
			if err := lessoncontent.ValidateLesson(attempts.Lesson{VersionRef: attempts.VersionRef{ID: "nexus-source", Version: 1}, Title: title, Published: true, Groups: []attempts.Group{group}}); err != nil {
				return "", nil, fmt.Errorf("%w: %v", ErrInsufficientCoverage, err)
			}
			seenGroups[group.ID] = true
			for _, question := range group.Questions {
				if seenQuestions[question.ID] {
					return "", nil, ErrInsufficientCoverage
				}
				seenQuestions[question.ID] = true
			}
			ordered[i].Position = i + 1
		}
		if err := attempts.ValidateDiagnosticManifest(attempts.Manifest{Kind: attempts.AttemptDiagnostic, PlaybackPolicy: attempts.PlaybackRestricted, Groups: ordered}); err != nil {
			return "", nil, fmt.Errorf("%w: %v", ErrInsufficientCoverage, err)
		}
		return title, ordered, nil
	}
	if len(groups) != len(defaultSlots) {
		return "", nil, ErrInsufficientCoverage
	}
	ordered, err := SelectDefault(Inventory{Groups: groups, Complete: true})
	if err != nil {
		return "", nil, err
	}
	for i, g := range groups {
		if g.VersionRef != ordered[i].VersionRef {
			return "", nil, fmt.Errorf("%w: group at slot %d is incompatible", ErrInsufficientCoverage, i+1)
		}
	}
	return title, ordered, nil
}

func (s *FormStore) write(ctx context.Context, authorize FormAuthority, fn func(pgx.Tx, *attempts.VersionRef) error) error {
	if authorize == nil {
		return attempts.ErrForbidden
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// A per-slug lock also serializes creation when no form row exists.
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", DefaultFormSlug); err != nil {
			return err
		}
		if err := authorize(ctx, tx); err != nil {
			return err
		}
		var current attempts.VersionRef
		err := tx.QueryRow(ctx, `SELECT id::text,version FROM assessment_forms
     WHERE slug=$1 AND kind='nexus_checkpoint' AND status='published' FOR UPDATE`, DefaultFormSlug).Scan(&current.ID, &current.Version)
		if errors.Is(err, pgx.ErrNoRows) {
			return fn(tx, nil)
		}
		if err != nil {
			return err
		}
		return fn(tx, &current)
	})
}

// CreateDraft accepts groups resolved by a trusted source adapter.
func (s *FormStore) CreateDraft(ctx context.Context, actor, title string, expected *attempts.VersionRef, groups []attempts.Group, authorize FormAuthority) (FormRevision, error) {
	title, groups, err := validateForm(title, groups, expected == nil)
	if err != nil {
		return FormRevision{}, err
	}
	var out FormRevision
	err = s.write(ctx, authorize, func(tx pgx.Tx, current *attempts.VersionRef) error {
		if !sameCurrent(current, expected) {
			return ErrStaleForm
		}
		// Reserve the identity before encoding it into the draft snapshot.
		if err := tx.QueryRow(ctx, `SELECT gen_random_uuid()::text,COALESCE(max(version),0)+1 FROM assessment_forms WHERE slug=$1`, DefaultFormSlug).Scan(&out.ID, &out.Version); err != nil {
			return err
		}
		out.Title, out.Status = title, "draft"
		draft, err := encodeFormDraft(out.VersionRef, 1, expected, groups)
		if err != nil {
			return err
		}
		raw, err := json.Marshal(draft)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO assessment_forms (id,slug,title,version,kind,created_by,draft_definition)
    VALUES ($1,$2,$3,$4,'nexus_checkpoint',$5,$6)`, out.ID, DefaultFormSlug, title, out.Version, actor, raw); err != nil {
			return err
		}
		out.Draft = &draft
		return replaceRefs(ctx, tx, out.ID, groups)
	})
	if err != nil {
		return FormRevision{}, err
	}
	return out, nil
}

func encodeFormDraft(ref attempts.VersionRef, revision int, expected *attempts.VersionRef, groups []attempts.Group) (FormDraft, error) {
	payload, err := persistence.EncodeManifest(attempts.Manifest{Kind: attempts.AttemptDiagnostic, Target: ref, PlaybackPolicy: attempts.PlaybackRestricted, Groups: groups})
	return FormDraft{Revision: revision, ExpectedCurrent: expected, Payload: payload}, err
}

func replaceRefs(ctx context.Context, tx pgx.Tx, id string, groups []attempts.Group) error {
	if _, err := tx.Exec(ctx, "DELETE FROM assessment_question_refs WHERE form_id=$1", id); err != nil {
		return err
	}
	for _, g := range groups {
		for _, q := range g.Questions {
			if _, err := tx.Exec(ctx, "INSERT INTO assessment_question_refs (form_id,question_id) VALUES ($1,$2)", id, q.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

func readDraft(ctx context.Context, tx pgx.Tx, id string) (FormRevision, error) {
	var row FormRevision
	var body []byte
	err := tx.QueryRow(ctx, `SELECT id::text,version,title,status,draft_definition FROM assessment_forms
 WHERE id=$1 AND slug=$2 AND kind='nexus_checkpoint' FOR UPDATE`, id, DefaultFormSlug).Scan(&row.ID, &row.Version, &row.Title, &row.Status, &body)
	if errors.Is(err, pgx.ErrNoRows) {
		return row, attempts.ErrNotFound
	}
	if err != nil {
		return row, err
	}
	if row.Status != "draft" {
		return row, ErrStaleForm
	}
	row.Draft = &FormDraft{}
	if err := json.Unmarshal(body, row.Draft); err != nil {
		return row, err
	}
	return row, nil
}

// UpdateDraft preserves the existing expected-current value unless the caller
// explicitly rebases from a freshly observed value.
func (s *FormStore) UpdateDraft(ctx context.Context, id, title string, revision int, rebase bool, expected *attempts.VersionRef, groups []attempts.Group, authorize FormAuthority) (FormRevision, error) {
	var out FormRevision
	err := s.write(ctx, authorize, func(tx pgx.Tx, current *attempts.VersionRef) error {
		row, err := readDraft(ctx, tx, id)
		if err != nil {
			return err
		}
		if revision != row.Draft.Revision {
			return ErrStaleForm
		}
		if rebase {
			if !sameCurrent(current, expected) {
				return ErrStaleForm
			}
		} else {
			expected = row.Draft.ExpectedCurrent
		}
		title, groups, err := validateForm(title, groups, expected == nil)
		if err != nil {
			return err
		}
		draft, err := encodeFormDraft(row.VersionRef, revision+1, expected, groups)
		if err != nil {
			return err
		}
		raw, err := json.Marshal(draft)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "UPDATE assessment_forms SET title=$2,draft_definition=$3 WHERE id=$1", id, title, raw); err != nil {
			return err
		}
		if err := replaceRefs(ctx, tx, id, groups); err != nil {
			return err
		}
		row.Title, row.Draft = title, &draft
		out = row
		return nil
	})
	if err != nil {
		return FormRevision{}, err
	}
	return out, nil
}

func (s *FormStore) Publish(ctx context.Context, id string, revision int, expected *attempts.VersionRef, authorize FormAuthority) (FormRevision, error) {
	var out FormRevision
	err := s.write(ctx, authorize, func(tx pgx.Tx, current *attempts.VersionRef) error {
		row, err := readDraft(ctx, tx, id)
		if err != nil {
			return err
		}
		if row.Draft.Revision != revision || !sameCurrent(row.Draft.ExpectedCurrent, expected) || !sameCurrent(current, expected) {
			return ErrStaleForm
		}
		snapshot, err := persistence.DecodeManifest(row.Draft.Payload)
		if err != nil {
			return err
		}
		if snapshot.Target != row.VersionRef || snapshot.Kind != attempts.AttemptDiagnostic {
			return errors.New("invalid NEXUS draft snapshot")
		}
		if _, _, err := validateForm(row.Title, snapshot.Groups, expected == nil); err != nil {
			return err
		}
		if current != nil {
			if _, err := tx.Exec(ctx, "UPDATE assessment_forms SET status='archived' WHERE id=$1 AND status='published'", current.ID); err != nil {
				return err
			}
		}
		canonical, err := persistence.EncodeManifest(snapshot)
		if err != nil {
			return err
		}
		if isPretest(snapshot.Groups) {
			refs := make([]groupSelection, 0, len(snapshot.Groups))
			for _, group := range snapshot.Groups {
				refs = append(refs, describeSelection(group))
			}
			groups, err := resolveSelection(ctx, tx, refs)
			if errors.Is(err, ErrInsufficientCoverage) {
				return ErrStaleForm
			}
			if err != nil {
				return err
			}
			_, snapshot.Groups, err = validateForm(row.Title, groups, expected == nil)
			if err != nil {
				return err
			}
			currentPayload, err := persistence.EncodeManifest(snapshot)
			if err != nil {
				return err
			}
			if !bytes.Equal(canonical, currentPayload) {
				return ErrStaleForm
			}
		}
		hash := sha256.Sum256(canonical)
		if _, err := tx.Exec(ctx, `INSERT INTO assessment_manifests (form_id,schema_version,payload,content_hash) VALUES ($1,$2,$3,$4)`, id, formSchemaVersion, canonical, hex.EncodeToString(hash[:])); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "UPDATE assessment_forms SET status='published',draft_definition=NULL,published_at=now() WHERE id=$1", id); err != nil {
			return err
		}
		row.Draft, row.Status = nil, "published"
		out = row
		return nil
	})
	if err != nil {
		return FormRevision{}, err
	}
	return out, nil
}

type CurrentFormReader interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

// CurrentManifest resolves the approved default form without rewriting any
// frozen snapshot. A start transaction locks the current form while pinning it.
func CurrentManifest(ctx context.Context, db CurrentFormReader, lock bool) (attempts.Manifest, error) {
	query := `SELECT f.id::text, f.version, m.payload FROM assessment_forms f
 JOIN assessment_manifests m ON m.form_id=f.id
 WHERE f.slug=$1 AND f.kind='nexus_checkpoint' AND f.status='published' AND f.required_level=1`
	if lock {
		query += " FOR SHARE OF f"
	}
	var target attempts.VersionRef
	var raw []byte
	err := db.QueryRow(ctx, query, DefaultFormSlug).Scan(&target.ID, &target.Version, &raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return attempts.Manifest{}, attempts.ErrNotFound
	}
	if err != nil {
		return attempts.Manifest{}, err
	}
	snapshot, err := persistence.DecodeManifest(raw)
	if err != nil || snapshot.Target != target || snapshot.Kind != attempts.AttemptDiagnostic {
		return attempts.Manifest{}, attempts.ErrUnavailable
	}
	return snapshot, nil
}
