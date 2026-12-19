package world

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"littlebird/server/shared/auth"
)

func TestQA_FG06_17_NaturalNumericTestOrdering(t *testing.T) {
	// Lexicographic SQL input places Test 10 immediately after Test 1 and before Test 2.
	lex := []int{1, 10, 2, 3, 4, 5, 6, 7, 8, 9}
	activities := make([]Activity, 0, len(lex)+2)
	// Assigned placed gigs must keep their configured placement order ahead of unplaced tests.
	activities = append(activities,
		Activity{LessonID: "placed-b", PlacementID: "pl-1", Title: "Assigned Gig B", Kind: "question"},
		Activity{LessonID: "placed-a", PlacementID: "pl-2", Title: "Assigned Gig A", Kind: "question"},
	)
	for _, n := range lex {
		activities = append(activities, Activity{
			LessonID: fmt.Sprintf("ets-t%d-p5", n),
			Title:    fmt.Sprintf("ETS 2024 Test %d · Part 5", n),
			Kind:     "question",
		})
	}
	sortUnplacedActivities(activities)

	if activities[0].LessonID != "placed-b" || activities[1].LessonID != "placed-a" {
		t.Fatalf("placed activities lost configured order: %+v", activities[:2])
	}
	got := make([]string, 0, 10)
	for _, a := range activities[2:] {
		got = append(got, a.Title)
	}
	want := make([]string, 0, 10)
	for n := 1; n <= 10; n++ {
		want = append(want, fmt.Sprintf("ETS 2024 Test %d · Part 5", n))
	}
	if !slices.Equal(got, want) {
		t.Fatalf("FG06-17 FAIL: numeric order mismatch\ngot:  %v\nwant: %v", got, want)
	}
}

func TestQA_FG06_19_TowerUnlockProgressAndFallbackIsolation(t *testing.T) {
	t.Run("floor 2 locked below level 3, unlocks at 500 EXP (level 3), preserves floor 1 best score on reload", func(t *testing.T) {
		lessons := []TowerLessonRef{
			{ID: "l1", Title: "Part 5 Floor 1"},
			{ID: "l2", Title: "Part 6 Floor 2"},
			{ID: "l3", Title: "Part 7 Floor 3"},
		}
		lvBefore, ok := levelForEXP(490)
		if !ok || lvBefore != 2 {
			t.Fatalf("expected level 2 at 490 EXP, got %d (%v)", lvBefore, ok)
		}
		before := BuildTowerState(lvBefore, 490, true, lessons, nil)
		if !before.Floors[0].Unlocked || before.Floors[1].Unlocked || before.Floors[1].Status != FloorStatusLocked {
			t.Fatalf("expected floor 1 unlocked and floor 2 locked at Lv 2: %+v", before.Floors)
		}

		lvAfter, ok := levelForEXP(500)
		if !ok || lvAfter != 3 {
			t.Fatalf("expected level 3 at 500 EXP, got %d (%v)", lvAfter, ok)
		}
		s1 := TowerAttemptSummary{LastSubmittedAttemptID: "att-f1"}
		MergeTowerBestScore(&s1, 4, 5)
		after := BuildTowerState(lvAfter, 500, true, lessons, map[string]TowerAttemptSummary{"l1": s1})
		if after.Floors[0].Status != FloorStatusCleared || after.Floors[0].BestCorrectCount == nil || *after.Floors[0].BestCorrectCount != 4 || *after.Floors[0].BestTotalCount != 5 {
			t.Fatalf("floor 1 cleared progress/score not preserved after reload: %+v", after.Floors[0])
		}
		if !after.Floors[1].Unlocked || after.Floors[1].Status != FloorStatusAvailable {
			t.Fatalf("floor 2 must unlock as available at 500 EXP (Lv 3): %+v", after.Floors[1])
		}

		currentState := before
		svc := fakeTowerService{
			state: before,
			start: func(_ context.Context, _ string, floor int) (TowerStartResult, error) {
				for _, f := range currentState.Floors {
					if f.Floor == floor {
						if !f.Unlocked {
							return TowerStartResult{}, &FloorLockedError{Floor: floor, RequiredLevel: f.RequiredLevel, CurrentLevel: currentState.Level}
						}
						return TowerStartResult{Floor: floor, AttemptID: "att-f2", Resumed: false}, nil
					}
				}
				return TowerStartResult{}, ErrNotFound
			},
		}
		asLearner := func(req *http.Request) *http.Request {
			return req.WithContext(auth.WithPrincipal(req.Context(), auth.Principal{UserID: "tower-qa", Role: auth.RoleLearner}))
		}
		h := NewHandler(nil).WithTower(svc, nil).Routes()
		rec1 := httptest.NewRecorder()
		h.ServeHTTP(rec1, asLearner(httptest.NewRequest(http.MethodPost, "/world/tower/floors/2/start", nil)))
		if rec1.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for locked floor 2, got %d", rec1.Code)
		}
		currentState = after
		rec2 := httptest.NewRecorder()
		h.ServeHTTP(rec2, asLearner(httptest.NewRequest(http.MethodPost, "/world/tower/floors/2/start", nil)))
		if rec2.Code != http.StatusCreated {
			t.Fatalf("expected 201 for unlocked floor 2 at Lv 3, got %d: %s", rec2.Code, rec2.Body.String())
		}
		var env struct{ Data TowerStartResult }
		if err := json.Unmarshal(rec2.Body.Bytes(), &env); err != nil || env.Data.Floor != 2 || env.Data.AttemptID != "att-f2" {
			t.Fatalf("unexpected floor 2 start payload: %s", rec2.Body.String())
		}
	})

	t.Run("FG06-BUG-07: newly unlocked fallback-bound floor 2 must not inherit floor 1 cleared status or score", func(t *testing.T) {
		s1 := TowerAttemptSummary{LastSubmittedAttemptID: "att-f1"}
		MergeTowerBestScore(&s1, 4, 5)
		state := BuildTowerState(3, 500, true, []TowerLessonRef{{ID: "l1", Title: "Shared Drill"}}, map[string]TowerAttemptSummary{
			"l1": s1,
		})
		if state.Floors[0].Status != FloorStatusCleared || state.Floors[0].BestCorrectCount == nil || *state.Floors[0].BestCorrectCount != 4 {
			t.Fatalf("floor 1 should stay cleared with 4/5: %+v", state.Floors[0])
		}
		if !state.Floors[1].Unlocked || state.Floors[1].Status != FloorStatusAvailable || state.Floors[1].BestCorrectCount != nil || state.Floors[1].LastSubmittedAttemptID != "" {
			t.Fatalf("FG06-BUG-07 FAIL: newly unlocked floor 2 leaked floor 1 progress/score: %+v", state.Floors[1])
		}
	})
}
