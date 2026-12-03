package content

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/persistence"
)

var ErrStaleDraft = errors.New("draft changed; refresh the editor")

// PublicationRevision supplies the application-owned authorization and FG06
// placement operations. Both run in the same transaction as the manifest write.
type PublicationRevision struct {
	BaseRevision int64
	Authorize    func(context.Context, pgx.Tx) error
	Place        func(context.Context, pgx.Tx, Lesson) error
}

type publicationDraft struct {
	Revision      int64
	Questions     []Question
	Teachings     []Teaching
	Groups        []attempts.Group
	HasDefinition bool
}

// draftRevision includes the authoritative rows and persisted metadata, so a
// change made through a legacy authoring route also invalidates a prior token.
func draftRevision(l Lesson, questions []Question, teachings []Teaching, raw []byte) (int64, error) {
	snapshot, err := json.Marshal(struct {
		Lesson    Lesson
		Questions []Question
		Teachings []Teaching
		Manifest  []byte
	}{l, questions, teachings, raw})
	if err != nil {
		return 0, err
	}
	sum := sha256.Sum256(snapshot)
	return int64(binary.BigEndian.Uint64(sum[:])&((1<<52)-1)) + 1, nil
}

func readPublicationDraft(ctx context.Context, tx pgx.Tx, l Lesson) (publicationDraft, error) {
	var draft publicationDraft
	var err error
	if draft.Questions, err = loadQuestions(ctx, tx, l.ID); err != nil {
		return draft, err
	}
	if draft.Teachings, err = loadTeachings(ctx, tx, l.ID); err != nil {
		return draft, err
	}
	var raw []byte
	err = tx.QueryRow(ctx, "SELECT payload FROM fg04_lesson_manifests WHERE lesson_id=$1 FOR UPDATE", l.ID).Scan(&raw)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return draft, err
	}
	draft.HasDefinition = err == nil
	if draft.HasDefinition {
		if saved, err := persistence.DecodeDraft(raw); err == nil && saved.LessonID == l.ID && saved.Revision == l.Version {
			draft.Groups = saved.Groups
		} else if legacy, err := persistence.DecodeLesson(raw); err == nil && legacy.ID == l.ID && legacy.Version == l.Version && (len(legacy.Groups) > 0 || legacy.IsTeachingOnly()) {
			draft.Groups = legacy.Groups
		} else {
			return draft, &ValidationError{Code: "PUBLICATION_INVALID", Message: "Fix the draft definition before publishing.", Fields: FieldErrors{"draftDefinition": "Invalid or stale draft definition"}}
		}
	}
	draft.Revision, err = draftRevision(l, draft.Questions, draft.Teachings, raw)
	return draft, err
}
