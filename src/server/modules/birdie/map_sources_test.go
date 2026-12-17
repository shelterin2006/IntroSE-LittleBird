package birdie

import (
	"context"
	"strings"
	"testing"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/delivery"
)

func TestMapRanksAcrossCatalogueBatches(t *testing.T) {
	fixture := func(id, body string) attempts.Lesson {
		return attempts.Lesson{
			VersionRef: attempts.VersionRef{ID: id, Version: 1},
			Title:      "Practice", Description: body,
		}
	}
	sources := lessonSources{
		allowLesson: func(ref attempts.VersionRef) bool { return ref.ID != "unapproved" },
		catalogue: func(_ context.Context, actor string, filter delivery.ListFilter) (delivery.LessonPage, error) {
			if actor != "learner" {
				t.Fatalf("catalogue actor = %q", actor)
			}
			if filter.Page == 1 {
				batch := make([]attempts.Lesson, filter.PageSize)
				batch[0] = fixture("first", "Ocean freight tracking is available.")
				batch[1] = fixture("unapproved", "Freight tracking update.")
				return delivery.LessonPage{Lessons: batch, Total: filter.PageSize + 1}, nil
			}
			return delivery.LessonPage{Lessons: []attempts.Lesson{fixture("second", "Check the freight tracking update.")}, Total: filter.PageSize + 1}, nil
		},
	}
	passages, err := sources.retrieve(t.Context(), "learner", ChatRequest{
		Context: Context{Type: WorldMap}, Message: "freight tracking update",
	})
	if err != nil || len(passages) != 2 || passages[0].ID != "lesson:second@1:1" || passages[1].ID != "lesson:first@1:1" {
		t.Fatalf("unexpected catalogue result: %+v, %v", passages, err)
	}
}

func TestPublishedSourcesExcludeProtectedAndUnapprovedText(t *testing.T) {
	approved := attempts.VersionRef{ID: "approved", Version: 2}
	sources := lessonSources{
		allowLesson:   func(attempts.VersionRef) bool { return true },
		allowQuestion: func(ref attempts.VersionRef) bool { return ref == approved || ref.ID == "listening" },
	}
	lesson := attempts.Lesson{
		VersionRef:  attempts.VersionRef{ID: "lesson", Version: 1},
		Title:       "Travel arrangements",
		Description: "Read a reservation.",
		Teachings: []attempts.Teaching{
			{ID: "before", Title: "Booking", Body: "Book a room early.", DisplayPhase: "before"},
			{ID: "after", Title: "Review", Body: "Hidden teaching.", DisplayPhase: "after"},
		},
		Groups: []attempts.Group{{Questions: []attempts.Question{
			{VersionRef: approved, ToeicPart: 5, Prompt: "Complete the booking form.", Explanation: "Hidden explanation."},
			{VersionRef: attempts.VersionRef{ID: "approved", Version: 1}, ToeicPart: 5, Prompt: "Unapproved prompt."},
			{VersionRef: attempts.VersionRef{ID: "listening", Version: 1}, ToeicPart: 2, Prompt: "Hidden listening prompt."},
		}}},
	}
	passages := sources.projectPublished(lesson)
	if len(passages) != 3 {
		t.Fatalf("expected lesson metadata, teaching and question prompt, got %+v", passages)
	}
	for _, passage := range passages {
		if strings.Contains(passage.Text, "Hidden") || strings.Contains(passage.Text, "Unapproved") {
			t.Fatalf("ineligible passage selected: %+v", passage)
		}
	}
}
