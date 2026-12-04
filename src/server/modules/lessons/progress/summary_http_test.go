package progress

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"littlebird/server/shared/auth"
)

type summaryFixture struct {
	totals         []PartTotals
	exp            int
	nexusCompleted bool
}

func (s summaryFixture) ProgressTotals(_ context.Context, owner string) ([]LessonProgress, []PartTotals, int, bool, error) {
	if owner != "learner" {
		return nil, nil, 0, false, nil
	}
	return nil, s.totals, s.exp, s.nexusCompleted, nil
}

func (summaryFixture) LessonHistory(context.Context, string, *HistoryCursor, int) ([]HistoryEntry, error) {
	return nil, nil
}

func TestSummaryReportsExperienceAndWeightedSkills(t *testing.T) {
	router := chi.NewRouter()
	NewHandler(summaryFixture{exp: 200, totals: []PartTotals{
		{ToeicPart: 1, CorrectCount: 1, TotalCount: 1},
		{ToeicPart: 2, CorrectCount: 1, TotalCount: 3},
		{ToeicPart: 7, CorrectCount: 0, TotalCount: 2},
	}}).Register(router)
	r := httptest.NewRequest("GET", "/progress/me", nil)
	r = r.WithContext(auth.WithPrincipal(r.Context(), auth.Principal{UserID: "learner", Role: auth.RoleLearner}))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, r)
	var body struct {
		Data struct {
			Lessons      []LessonProgress
			Parts        []PartProgress
			TotalExp     int
			Level        int
			LevelName    string
			LevelMinExp  int
			NextLevelExp *int
			Skills       []struct {
				Skill                    string
				CorrectCount, TotalCount int
				Accuracy                 *float64
			}
		}
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || w.Code != 200 {
		t.Fatalf("summary response: %d %s (%v)", w.Code, w.Body.String(), err)
	}
	got := body.Data
	if got.Lessons == nil || len(got.Parts) != 7 || got.TotalExp != 200 || got.Level != 2 || len(got.Skills) != 2 ||
		got.LevelName != "Street Kid" || got.LevelMinExp != 200 || got.NextLevelExp == nil || *got.NextLevelExp != 500 {
		t.Fatalf("summary: %s", w.Body.String())
	}
	if listening := got.Skills[0]; listening.Skill != "listening" || listening.CorrectCount != 2 ||
		listening.TotalCount != 4 || listening.Accuracy == nil || *listening.Accuracy != 50 {
		t.Fatalf("listening: %+v", listening)
	}
	if reading := got.Skills[1]; reading.Skill != "reading" || reading.TotalCount != 2 ||
		reading.Accuracy == nil || *reading.Accuracy != 0 {
		t.Fatalf("reading: %+v", reading)
	}
	if got.Parts[1].Accuracy == nil || *got.Parts[1].Accuracy != 33.33 || got.Parts[2].Accuracy != nil {
		t.Fatalf("parts: %+v", got.Parts)
	}
}

func TestSummaryUsesExperienceLevelThresholds(t *testing.T) {
	minima := []int{0, 200, 500, 1000, 1700, 2500, 3500, 4700, 6000, 7500}
	for _, tc := range []struct{ exp, level int }{
		{0, 1}, {199, 1}, {200, 2}, {499, 2}, {500, 3}, {999, 3}, {1000, 4},
		{1699, 4}, {1700, 5}, {2499, 5}, {2500, 6}, {3499, 6}, {3500, 7},
		{4699, 7}, {4700, 8}, {5999, 8}, {6000, 9}, {7499, 9}, {7500, 10}, {9000, 10},
	} {
		summary, err := Load(context.Background(), summaryFixture{exp: tc.exp}, "learner")
		if err != nil || summary.TotalEXP != tc.exp || summary.Level != tc.level {
			t.Fatalf("exp=%d: summary=%+v, err=%v; want level=%d", tc.exp, summary, err, tc.level)
		}
		if len(summary.Skills) != 2 || summary.Skills[0].Accuracy != nil || summary.Skills[1].Accuracy != nil {
			t.Fatalf("skills without evidence: %+v", summary.Skills)
		}
		next := summary.NextLevelEXP
		if summary.LevelName == "" || summary.LevelMinEXP != minima[tc.level-1] ||
			(tc.level == 10 && next != nil) || (tc.level < 10 && (next == nil || *next != minima[tc.level])) {
			t.Fatalf("exp=%d: incorrect level display: %+v", tc.exp, summary)
		}
	}
}

func TestNexusCompletionInstallsChipsWithoutChangingScores(t *testing.T) {
	fixture := summaryFixture{nexusCompleted: true, totals: []PartTotals{{ToeicPart: 1, TotalCount: 2}}}
	summary, err := Load(context.Background(), fixture, "learner")
	if err != nil || !summary.NexusCompleted || len(summary.Parts) != 7 {
		t.Fatalf("expected completed NEXUS: %+v (%v)", summary, err)
	}
	for _, part := range summary.Parts {
		if !part.ChipInstalled || part.CorrectCount != 0 {
			t.Fatalf("unexpected chip or score: %+v", part)
		}
	}
	if summary.Parts[0].Accuracy == nil || *summary.Parts[0].Accuracy != 0 || summary.Parts[1].Accuracy != nil {
		t.Fatal("zero score and unassessed evidence must remain distinct")
	}
	other, err := Load(context.Background(), fixture, "other")
	if err != nil || other.NexusCompleted || other.Parts[0].ChipInstalled {
		t.Fatalf("completion crossed learner boundary: %+v (%v)", other, err)
	}
}
