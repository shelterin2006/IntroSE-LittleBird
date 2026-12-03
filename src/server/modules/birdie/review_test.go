package birdie

import (
	"context"
	"errors"
	"testing"

	"littlebird/server/modules/lessons/attempts"
)

type approvedFixture struct{}

func (approvedFixture) AllowQuestion(attempts.VersionRef) bool { return true }
func (approvedFixture) AllowResource(attempts.VersionRef) bool { return true }

type fixtureImage struct{}

func (fixtureImage) ReadPinnedMedia(context.Context, attempts.Resource) ([]byte, string, error) {
	return []byte("fixture bytes"), "image/png", nil
}

func TestReviewProjectionUsesPinnedFeedback(t *testing.T) {
	r := SubmittedReviewReader{Approval: approvedFixture{}, Media: fixtureImage{}}
	ref := attempts.VersionRef{ID: "media", Version: 3}
	q := attempts.Question{VersionRef: attempts.VersionRef{ID: "question", Version: 1}, ToeicPart: 1,
		Transcript: "A person is sitting.", ResourceRefs: []attempts.VersionRef{ref},
		Options:         []attempts.Option{{ID: "a", Label: "A", Text: "Sitting"}, {ID: "b", Label: "B", Text: "Walking"}},
		CorrectOptionID: "b"}
	selection := "b"
	f := attempts.ItemFeedback{CorrectOptionID: "a", SelectedOptionID: &selection}
	group := attempts.Group{Resources: []attempts.Resource{{VersionRef: ref, Kind: attempts.ResourcePhoto, Available: true}}}
	out, err := r.project(t.Context(), group, q, f)
	if err != nil || out.Correct != "A. Sitting" || out.Selected != "B. Walking" || !out.RequiresImage || len(out.Images) != 1 {
		t.Fatalf("unexpected pinned projection: %+v %v", out, err)
	}
	if _, err := r.project(t.Context(), attempts.Group{}, q, f); !errors.Is(err, ErrInsufficientContext) {
		t.Fatalf("missing photo: %v", err)
	}
}
