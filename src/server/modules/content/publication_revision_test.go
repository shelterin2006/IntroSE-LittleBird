package content

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestDraftRevisionTracksAuthoritativeContent(t *testing.T) {
	l := Lesson{ID: "lesson", Title: "Draft", Version: 1}
	q := []Question{{ID: "question", CorrectOptionID: "a"}}
	before, err := draftRevision(l, q, nil, nil)
	if err != nil || before < 1 || before >= 1<<53 {
		t.Fatalf("revision %d: %v", before, err)
	}
	same, err := draftRevision(l, q, nil, nil)
	if err != nil || same != before {
		t.Fatal("unstable revision")
	}
	q[0].CorrectOptionID = "b"
	after, err := draftRevision(l, q, nil, nil)
	if err != nil || after == before {
		t.Fatal("answer edit did not invalidate revision")
	}
}

func TestPublishRevisionRollsBackPlacementFailureAndRejectsStale(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	row := e.createLesson("revision-publication", 5, SkillReading)
	e.addQuestion(row.ID, 1, "")
	var snapshot publicationDraft
	if err := e.svc.inTx(ctx, func(tx pgx.Tx) error {
		lesson, err := lockDraft(ctx, tx, row.ID)
		if err != nil {
			return err
		}
		snapshot, err = readPublicationDraft(ctx, tx, lesson)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	authorizationDenied := errors.New("authorization was revoked")
	placementFailed := errors.New("placement failed")
	calls := 0
	revision := PublicationRevision{BaseRevision: snapshot.Revision, Authorize: func(context.Context, pgx.Tx) error { return authorizationDenied },
		Place: func(context.Context, pgx.Tx, Lesson) error { calls++; return placementFailed }}
	if _, err := e.svc.PublishRevision(ctx, row.ID, revision); !errors.Is(err, authorizationDenied) || calls != 0 {
		t.Fatalf("authorization result: %v", err)
	}
	revision.Authorize = func(context.Context, pgx.Tx) error { return nil }
	revision.BaseRevision++
	if _, err := e.svc.PublishRevision(ctx, row.ID, revision); !errors.Is(err, ErrStaleDraft) || calls != 0 {
		t.Fatalf("stale result: %v", err)
	}
	revision.BaseRevision--
	if _, err := e.svc.PublishRevision(ctx, row.ID, revision); !errors.Is(err, placementFailed) || calls != 1 {
		t.Fatalf("rollback result: %v", err)
	}
	var status string
	var manifests int
	if err := e.pool.QueryRow(ctx, `SELECT status,(SELECT count(*) FROM fg04_lesson_manifests WHERE lesson_id=$1) FROM lessons WHERE id=$1`, row.ID).Scan(&status, &manifests); err != nil || status != StatusDraft || manifests != 0 {
		t.Fatalf("rollback status=%s manifests=%d err=%v", status, manifests, err)
	}
	revision.Place = func(_ context.Context, _ pgx.Tx, l Lesson) error {
		if l.Status != StatusPublished || l.PublishedAt == nil {
			return errors.New("missing published metadata")
		}
		return nil
	}
	if got, err := e.svc.PublishRevision(ctx, row.ID, revision); err != nil || got.Status != StatusPublished {
		t.Fatalf("publish: %+v %v", got, err)
	}
}

func TestPatchDraftDefinitionPreservesUnmodifiedCollections(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	lesson := e.createLesson("versioned-edit", 5, SkillReading)
	e.addQuestion(lesson.ID, 1, "")
	start, err := e.svc.DraftDefinition(ctx, lesson.ID)
	if err != nil || start.Composition != "question" {
		t.Fatalf("draft: %+v %v", start, err)
	}
	input := []draftTeaching{{TeachingWrite: TeachingWrite{Kind: "strategy", Title: "Draft notes", Body: "Keep this body.", Position: 1}}}
	next, err := e.svc.PatchDraftDefinition(ctx, lesson.ID, start.Revision, draftChanges{Teachings: &input})
	if err != nil || next.Composition != "mixed" || next.Revision == start.Revision {
		t.Fatalf("edit: %+v %v", next, err)
	}
	title := "New title"
	change := draftChanges{LessonPatch: LessonPatch{Title: &title}}
	if _, err := e.svc.PatchDraftDefinition(ctx, lesson.ID, start.Revision, change); !errors.Is(err, ErrStaleDraft) {
		t.Fatalf("stale edit: %v", err)
	}
	after, err := e.svc.PatchDraftDefinition(ctx, lesson.ID, next.Revision, change)
	if err != nil || after.Composition != "mixed" || len(after.Teachings) != 1 || after.Teachings[0].Body != "Keep this body." {
		t.Fatalf("unchanged collections: %+v %v", after, err)
	}
}
