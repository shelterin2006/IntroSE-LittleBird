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

type approvedDocument struct{ resource attempts.VersionRef }

func (approvedDocument) AllowQuestion(attempts.VersionRef) bool       { return true }
func (a approvedDocument) AllowResource(ref attempts.VersionRef) bool { return a.resource == ref }

func TestPart7ReviewRequiresApprovedPinnedDocument(t *testing.T) {
	ref := attempts.VersionRef{ID: "reading-document", Version: 3}
	question := attempts.Question{
		VersionRef: attempts.VersionRef{ID: "question", Version: 2},
		ToeicPart:  7, Prompt: "When does the store close?",
		ResourceRefs: []attempts.VersionRef{ref},
		Options:      []attempts.Option{{ID: "a", Label: "A", Text: "At six"}, {ID: "b", Label: "B", Text: "At seven"}},
	}
	selection := "b"
	feedback := attempts.ItemFeedback{CorrectOptionID: "a", SelectedOptionID: &selection}
	document := attempts.Resource{VersionRef: ref, Kind: attempts.ResourceDocument, Available: true, Body: "The store closes at six."}
	group := attempts.Group{Resources: []attempts.Resource{document}}
	reader := SubmittedReviewReader{Approval: approvedDocument{resource: ref}}

	projected, err := reader.project(t.Context(), group, question, feedback)
	if err != nil {
		t.Fatal(err)
	}
	if projected.Passage != document.Body+"\n" || len(projected.References) != 2 ||
		projected.References[1] != "resource:reading-document@3" || projected.RequiresImage {
		t.Fatalf("document projection is not pinned: %+v", projected)
	}

	group.Resources[0].Version++
	if _, err := reader.project(t.Context(), group, question, feedback); !errors.Is(err, ErrInsufficientContext) {
		t.Fatalf("wrong pinned document version: %v", err)
	}
	group.Resources[0] = document
	reader.Approval = approvedDocument{}
	if _, err := reader.project(t.Context(), group, question, feedback); !errors.Is(err, ErrInsufficientContext) {
		t.Fatalf("unapproved document: %v", err)
	}
}

func TestFormatReviewOptionsIncludesCorrectAnswerWithoutLearnerSelection(t *testing.T) {
	options := []attempts.Option{
		{ID: "opt-a", Label: "A", Text: "Although"},
		{ID: "opt-b", Label: "B", Text: "Despite"},
		{ID: "opt-c", Label: "C", Text: "Because"},
	}
	got := formatReviewOptions(options, "opt-b")
	want := "Options: A. Although | B. Despite | C. Because\nCorrect answer: B. Despite"
	if got != want {
		t.Fatalf("formatReviewOptions = %q, want %q", got, want)
	}
	if formatReviewOptions(nil, "opt-b") != "" {
		t.Fatal("empty options should return empty summary")
	}
}
