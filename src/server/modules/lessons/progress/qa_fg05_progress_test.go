package progress_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"littlebird/server/modules/lessons/progress"
	"littlebird/server/shared/auth"
)

type stubProgressReader struct {
	lessons        []progress.LessonProgress
	parts          []progress.PartTotals
	totalEXP       int
	nexusCompleted bool
	history        []progress.HistoryEntry
	studyInputs    progress.StudyInputs
}

func (s stubProgressReader) ProgressTotals(context.Context, string) ([]progress.LessonProgress, []progress.PartTotals, int, bool, error) {
	return s.lessons, s.parts, s.totalEXP, s.nexusCompleted, nil
}
func (s stubProgressReader) LessonHistory(context.Context, string, *progress.HistoryCursor, int) ([]progress.HistoryEntry, error) {
	return s.history, nil
}
func (s stubProgressReader) RecommendationInputs(context.Context, string) (progress.StudyInputs, error) {
	return s.studyInputs, nil
}

// TestQA_FG05_06_LevelThresholdsAndWeightedSkills covers PRG01-06 and PRG01-07.
func TestQA_FG05_06_LevelThresholdsAndWeightedSkills(t *testing.T) {
	cases := []struct {
		exp      int
		wantLvl  int
		wantNext *int
	}{
		{0, 1, intPtr(200)},
		{200, 2, intPtr(500)},
		{500, 3, intPtr(1000)},
		{7500, 10, nil},
	}
	for _, tc := range cases {
		summary, err := progress.Load(context.Background(), stubProgressReader{
			totalEXP: tc.exp,
			parts: []progress.PartTotals{
				{ToeicPart: 1, AttemptCount: 1, TotalCount: 4, CorrectCount: 3},  // Listening 3/4
				{ToeicPart: 2, AttemptCount: 1, TotalCount: 6, CorrectCount: 3},  // Listening 6/10 = 60%
				{ToeicPart: 5, AttemptCount: 1, TotalCount: 10, CorrectCount: 8}, // Reading 8/10 = 80%
			},
		}, "learner-1")
		if err != nil {
			t.Fatal(err)
		}
		if summary.Level != tc.wantLvl {
			t.Fatalf("EXP=%d: level=%d want %d", tc.exp, summary.Level, tc.wantLvl)
		}
		if (summary.NextLevelEXP == nil) != (tc.wantNext == nil) || (tc.wantNext != nil && *summary.NextLevelEXP != *tc.wantNext) {
			t.Fatalf("EXP=%d: nextLevelExp=%v want %v", tc.exp, summary.NextLevelEXP, tc.wantNext)
		}
		if summary.Skills[0].Skill != "listening" || summary.Skills[0].Accuracy == nil || *summary.Skills[0].Accuracy != 60 {
			t.Fatalf("weighted listening = %+v want 60%%", summary.Skills[0])
		}
		if summary.Skills[1].Skill != "reading" || summary.Skills[1].Accuracy == nil || *summary.Skills[1].Accuracy != 80 {
			t.Fatalf("weighted reading = %+v want 80%%", summary.Skills[1])
		}
	}
}

// TestQA_FG05_09_RecommendationsRankingAndBudget covers PRG01-09.
func TestQA_FG05_09_RecommendationsRankingAndBudget(t *testing.T) {
	activeID := "att-active"
	inputs := progress.StudyInputs{
		DailyMinutes: 30,
		WeakSkills:   []string{"reading"},
		Practice: []progress.PartTotals{
			{ToeicPart: 2, TotalCount: 10, CorrectCount: 4}, // 40% (<60% -> weak_practice_part)
			{ToeicPart: 1, TotalCount: 10, CorrectCount: 8}, // 80% (maintain_practice)
		},
		Lessons: []progress.LessonProgress{
			{LessonID: "l-resume", ActiveAttemptID: &activeID},
		},
		Candidates: []progress.StudyLesson{
			{ID: "l-maintain", Title: "Maintain P1", Part: 1},
			{ID: "l-weak-part", Title: "Weak P2", Part: 2},
			{ID: "l-placement-weak", Title: "Weak Reading P5", Part: 5},
			{ID: "l-resume", Title: "In Progress P6", Part: 6},
		},
	}

	recs := progress.RankStudy(inputs)
	if recs.PolicyVersion != "study-v1" || len(recs.Items) != 3 {
		t.Fatalf("daily=30 recs=%+v want 3 items", recs)
	}
	if recs.Items[0].Action != "resume" || recs.Items[0].LessonID != "l-resume" {
		t.Fatalf("rank[0] = %+v want resume l-resume", recs.Items[0])
	}
	if recs.Items[1].Reason != "weak_practice_part" || recs.Items[1].LessonID != "l-weak-part" {
		t.Fatalf("rank[1] = %+v want weak_practice_part l-weak-part", recs.Items[1])
	}
	if recs.Items[2].Reason != "placement_weak_skill" || recs.Items[2].LessonID != "l-placement-weak" {
		t.Fatalf("rank[2] = %+v want placement_weak_skill l-placement-weak", recs.Items[2])
	}

	inputs.DailyMinutes = 15
	if got := len(progress.RankStudy(inputs).Items); got != 2 {
		t.Fatalf("daily=15 len=%d want 2", got)
	}
	inputs.DailyMinutes = 10
	if got := len(progress.RankStudy(inputs).Items); got != 1 {
		t.Fatalf("daily=10 len=%d want 1", got)
	}
}

// TestQA_FG05_10_ProgressEndpointsRBACAndInvalidCursor covers PRG01-08 (invalid cursor/limit) and PRG01-10 (guest 401, admin 403).
func TestQA_FG05_10_ProgressEndpointsRBACAndInvalidCursor(t *testing.T) {
	reader := stubProgressReader{}
	r := chi.NewRouter()
	progress.NewHandler(reader).Register(r)
	progress.RegisterRecommendations(r, reader)

	endpoints := []string{"/progress/me", "/progress/me/history", "/progress/me/recommendations"}
	for _, ep := range endpoints {
		// Guest -> 401.
		req := httptest.NewRequest(http.MethodGet, ep, nil)
		res := httptest.NewRecorder()
		r.ServeHTTP(res, req)
		if res.Code != http.StatusUnauthorized {
			t.Fatalf("guest %s: got %d want 401", ep, res.Code)
		}
		// Admin -> 403.
		reqAdmin := httptest.NewRequest(http.MethodGet, ep, nil).WithContext(
			auth.WithPrincipal(context.Background(), auth.Principal{UserID: "admin-1", Role: auth.RoleAdmin}),
		)
		resAdmin := httptest.NewRecorder()
		r.ServeHTTP(resAdmin, reqAdmin)
		if resAdmin.Code != http.StatusForbidden {
			t.Fatalf("admin %s: got %d want 403", ep, resAdmin.Code)
		}
	}

	// PRG01-08: invalid cursor and out-of-range limit rejected with 400.
	for _, bad := range []string{"/progress/me/history?cursor=not-valid", "/progress/me/history?limit=0", "/progress/me/history?limit=999"} {
		req := httptest.NewRequest(http.MethodGet, bad, nil).WithContext(
			auth.WithPrincipal(context.Background(), auth.Principal{UserID: "learner-1", Role: auth.RoleLearner}),
		)
		res := httptest.NewRecorder()
		r.ServeHTTP(res, req)
		if res.Code != http.StatusBadRequest {
			t.Fatalf("invalid history query %s: got %d want 400", bad, res.Code)
		}
	}
}

func intPtr(v int) *int { return &v }
