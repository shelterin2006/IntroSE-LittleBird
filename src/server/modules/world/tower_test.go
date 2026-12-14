package world

import "testing"

func TestBuildTowerStateLevelBoundaries(t *testing.T) {
	lessons := []TowerLessonRef{
		{ID: "lesson-1", Title: "Part 5 Grammar"},
		{ID: "lesson-2", Title: "Part 6 Vocabulary"},
		{ID: "lesson-3", Title: "Part 7 Reading"},
	}

	cases := []struct {
		level  int
		unlock [3]bool
	}{
		{level: 1, unlock: [3]bool{true, false, false}},
		{level: 2, unlock: [3]bool{true, false, false}},
		{level: 3, unlock: [3]bool{true, true, false}},
		{level: 4, unlock: [3]bool{true, true, false}},
		{level: 5, unlock: [3]bool{true, true, true}},
		{level: 10, unlock: [3]bool{true, true, true}},
	}

	for _, tc := range cases {
		state := BuildTowerState(tc.level, 0, true, lessons, nil)
		if len(state.Floors) != 3 {
			t.Fatalf("level %d: expected 3 floors, got %d", tc.level, len(state.Floors))
		}
		for i, want := range tc.unlock {
			got := state.Floors[i].Unlocked
			if got != want {
				t.Fatalf("level %d floor %d: unlocked=%v want %v", tc.level, i+1, got, want)
			}
			wantStatus := FloorStatusLocked
			if want {
				wantStatus = FloorStatusAvailable
			}
			if state.Floors[i].Status != wantStatus {
				t.Fatalf("level %d floor %d: status=%q want %q", tc.level, i+1, state.Floors[i].Status, wantStatus)
			}
		}
	}
}

func TestBuildTowerStateProgressAndBestScoreRetention(t *testing.T) {
	lessons := []TowerLessonRef{
		{ID: "l1", Title: "L1"},
		{ID: "l2", Title: "L2"},
		{ID: "l3", Title: "L3"},
	}
	var s1 TowerAttemptSummary
	// Simulate newest submitted attempt first (lower score 2/5), then earlier higher score (4/5).
	MergeTowerBestScore(&s1, "att-latest", 2, 5)
	MergeTowerBestScore(&s1, "att-best", 4, 5)
	if s1.LastSubmittedAttemptID != "att-latest" {
		t.Fatalf("expected latest submitted attempt id, got %q", s1.LastSubmittedAttemptID)
	}
	if s1.BestCorrectCount == nil || *s1.BestCorrectCount != 4 || *s1.BestTotalCount != 5 {
		t.Fatalf("best score not preserved: %+v", s1)
	}

	s2 := TowerAttemptSummary{ActiveAttemptID: "att-active-2"}
	state := BuildTowerState(3, 550, true, lessons, map[string]TowerAttemptSummary{
		"l1": s1,
		"l2": s2,
	})
	if state.Floors[0].Status != FloorStatusCleared || *state.Floors[0].BestCorrectCount != 4 {
		t.Fatalf("floor 1 should be cleared with best 4/5: %+v", state.Floors[0])
	}
	if state.Floors[1].Status != FloorStatusInProgress || state.Floors[1].ActiveAttemptID != "att-active-2" {
		t.Fatalf("floor 2 should be in_progress: %+v", state.Floors[1])
	}
	if state.Floors[2].Status != FloorStatusLocked {
		t.Fatalf("floor 3 should stay locked at Lv 3: %+v", state.Floors[2])
	}
}

func TestBindTowerLessonsDeterministicFallback(t *testing.T) {
	if got := BindTowerLessons(nil); len(got) != 0 {
		t.Fatalf("expected empty binding when no lessons exist, got %+v", got)
	}
	one := BindTowerLessons([]TowerLessonRef{{ID: "only", Title: "Only"}})
	for f := 1; f <= 3; f++ {
		if one[f].ID != "only" {
			t.Fatalf("floor %d: expected fallback to 'only', got %+v", f, one[f])
		}
	}
}
