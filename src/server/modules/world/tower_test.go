package world

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"littlebird/server/shared/auth"
)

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

type fakeTowerService struct {
	state TowerState
	start func(ctx context.Context, ownerID string, floor int) (TowerStartResult, error)
}

func (f fakeTowerService) Tower(_ context.Context, _ string) (TowerState, error) {
	return f.state, nil
}

func (f fakeTowerService) StartTowerFloor(ctx context.Context, ownerID string, floor int, _ LessonStarter) (TowerStartResult, error) {
	return f.start(ctx, ownerID, floor)
}

func TestTowerHTTPRoutesAuthLockAndResume(t *testing.T) {
	svc := fakeTowerService{
		state: BuildTowerState(1, 50, true, []TowerLessonRef{{ID: "l1", Title: "L1"}}, nil),
		start: func(_ context.Context, _ string, floor int) (TowerStartResult, error) {
			switch floor {
			case 1:
				return TowerStartResult{Floor: 1, AttemptID: "att-1", Resumed: false}, nil
			case 2:
				return TowerStartResult{}, &FloorLockedError{Floor: 2, RequiredLevel: 3, CurrentLevel: 1}
			case 3:
				return TowerStartResult{Floor: 3, AttemptID: "att-3", Resumed: true}, nil
			default:
				return TowerStartResult{}, ErrNotFound
			}
		},
	}
	h := NewHandler(nil).WithTower(svc, nil).Routes()

	asLearner := func(req *http.Request) *http.Request {
		return req.WithContext(auth.WithPrincipal(req.Context(), auth.Principal{UserID: "learner-1", Role: auth.RoleLearner}))
	}

	t.Run("rejects unauthenticated tower read with 401", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/world/tower", nil))
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", rec.Code)
		}
	})

	t.Run("rejects non-learner role with 403", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/world/tower", nil)
		req = req.WithContext(auth.WithPrincipal(req.Context(), auth.Principal{UserID: "admin-1", Role: auth.RoleAdmin}))
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected 403, got %d", rec.Code)
		}
	})

	t.Run("returns 200 with 3 floors for learner", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, asLearner(httptest.NewRequest(http.MethodGet, "/world/tower", nil)))
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
		var env struct{ Data TowerState }
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if env.Data.Level != 1 || len(env.Data.Floors) != 3 || !env.Data.Floors[0].Unlocked || env.Data.Floors[1].Unlocked {
			t.Fatalf("unexpected tower state: %+v", env.Data)
		}
	})

	t.Run("starts unlocked floor with 201", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, asLearner(httptest.NewRequest(http.MethodPost, "/world/tower/floors/1/start", nil)))
		if rec.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d", rec.Code)
		}
	})

	t.Run("resumes active floor with 200", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, asLearner(httptest.NewRequest(http.MethodPost, "/world/tower/floors/3/start", nil)))
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
	})

	t.Run("denies locked floor with 403 FLOOR_LOCKED", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, asLearner(httptest.NewRequest(http.MethodPost, "/world/tower/floors/2/start", nil)))
		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected 403, got %d", rec.Code)
		}
		var env struct {
			Error struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil || env.Error.Code != "FLOOR_LOCKED" {
			t.Fatalf("expected FLOOR_LOCKED, got %s", rec.Body.String())
		}
	})

	t.Run("rejects invalid floor number with 404", func(t *testing.T) {
		for _, path := range []string{"/world/tower/floors/abc/start", "/world/tower/floors/9/start"} {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, asLearner(httptest.NewRequest(http.MethodPost, path, nil)))
			if rec.Code != http.StatusNotFound {
				t.Fatalf("%s: expected 404, got %d", path, rec.Code)
			}
		}
	})
}
