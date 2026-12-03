package birdie

import (
	"context"
	"errors"
	"strings"
	"testing"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/delivery"
	"littlebird/server/modules/lessons/progress"
	"littlebird/server/modules/profile"
)

type practiceFixture struct {
	prefs    bool
	progress bool
	revoked  bool
}

func (f *practiceFixture) ReadOverview(context.Context, string) (profile.ProfileOverview, error) {
	if !f.prefs {
		return profile.ProfileOverview{}, profile.ErrNotFound
	}
	return profile.ProfileOverview{Goals: &profile.Onboarding{DailyStudyMinutes: 25}}, nil
}
func (f *practiceFixture) PartTotals(context.Context, string) ([]progress.PartTotals, error) {
	if !f.progress {
		return nil, nil
	}
	return []progress.PartTotals{{ToeicPart: 2, TotalCount: 0}, {ToeicPart: 5, TotalCount: 8, CorrectCount: 3}}, nil
}
func (f *practiceFixture) ListPublishedReadOnly(_ context.Context, actor string, filter delivery.ListFilter) (delivery.LessonPage, error) {
	if actor != "learner" {
		return delivery.LessonPage{}, attempts.ErrNotFound
	}
	return delivery.LessonPage{Lessons: []attempts.Lesson{{VersionRef: attempts.VersionRef{ID: "practice"}, Title: "Grammar", ToeicPart: filter.ToeicPart}}}, nil
}
func (f *practiceFixture) PublishedLessonReadOnly(_ context.Context, actor, id string) (attempts.Lesson, error) {
	if f.revoked || actor != "learner" {
		return attempts.Lesson{}, attempts.ErrNotFound
	}
	return attempts.Lesson{VersionRef: attempts.VersionRef{ID: id}, Title: "Grammar"}, nil
}

func TestPracticeProjection(t *testing.T) {
	for _, prefs := range []bool{false, true} {
		for _, progr := range []bool{false, true} {
			f := &practiceFixture{prefs: prefs, progress: progr}
			reader := StoredPracticeReader{Profiles: f, Progress: f, Lessons: f}
			out, err := reader.ResolvePractice(t.Context(), "learner", nil)
			if err != nil || (out.DailyStudyMinutes != nil) != prefs || (len(out.Observations) > 0) != progr ||
				(len(out.Candidates) > 0) != progr {
				t.Fatalf("available prefs=%v progress=%v: %+v %v", prefs, progr, out, err)
			}
			for _, observation := range out.Observations {
				if strings.Contains(observation, "Part 2:") {
					t.Fatal("unassessed part was treated as evidence")
				}
			}
			f.revoked = true
			if progr && !errors.Is(reader.RecheckCandidates(t.Context(), "learner", out.Candidates), ErrAIUnavailable) {
				t.Fatal("revoked candidate must invalidate output")
			}
		}
	}
}
