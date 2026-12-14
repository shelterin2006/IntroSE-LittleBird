package world

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"littlebird/server/internal/fg07devtest"
	"littlebird/server/modules/lessons/attempts"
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
	s1 := TowerAttemptSummary{LastSubmittedAttemptID: "att-latest"}
	// Simulate newest submitted attempt first (lower score 2/5), then earlier higher score (4/5).
	MergeTowerBestScore(&s1, 2, 5)
	MergeTowerBestScore(&s1, 4, 5)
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

	// Fallback-bound locked floors must not leak attempt scores from an earlier unlocked floor.
	fallback := BuildTowerState(1, 0, true, lessons[:1], map[string]TowerAttemptSummary{"l1": s1})
	if fallback.Floors[1].BestCorrectCount != nil || fallback.Floors[1].LastSubmittedAttemptID != "" {
		t.Fatalf("locked floor 2 must not expose attempt summary: %+v", fallback.Floors[1])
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

	t.Run("maps attempts.ErrNotFound to 404 NOT_FOUND", func(t *testing.T) {
		missingSvc := fakeTowerService{
			start: func(_ context.Context, _ string, _ int) (TowerStartResult, error) {
				return TowerStartResult{}, attempts.ErrNotFound
			},
		}
		mh := NewHandler(nil).WithTower(missingSvc, nil).Routes()
		rec := httptest.NewRecorder()
		mh.ServeHTTP(rec, asLearner(httptest.NewRequest(http.MethodPost, "/world/tower/floors/1/start", nil)))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected 404 for attempts.ErrNotFound, got %d: %s", rec.Code, rec.Body.String())
		}
	})
}

type sqlStubStarter struct {
	fn func(ctx context.Context, ownerID, lessonID string) (attempts.Attempt, error)
}

func (s sqlStubStarter) StartLesson(ctx context.Context, ownerID, lessonID string) (attempts.Attempt, error) {
	return s.fn(ctx, ownerID, lessonID)
}

func TestStoreTowerPostgresIntegration(t *testing.T) {
	pool := fg07devtest.OpenDatabase(t)
	ctx := context.Background()

	adminID := "00000000-0000-4000-8000-000000000101"
	learnerID := "00000000-0000-4000-8000-000000000102"
	for _, u := range []struct{ id, email, role string }{
		{adminID, "tower-admin@test.local", "admin"},
		{learnerID, "tower-learner@test.local", "learner"},
	} {
		if _, err := pool.Exec(ctx, `INSERT INTO users (id,email,password_hash,role) VALUES ($1,$2,'!x',$3)`, u.id, u.email, u.role); err != nil {
			t.Fatal(err)
		}
	}

	// Lesson A: placed ONLY on a Level 2 locked map -> must NOT be bound to Tower floors.
	lockedMapID := "00000000-0000-4000-8000-000000000201"
	lockedLocID := "00000000-0000-4000-8000-000000000202"
	lockedLessonID := "00000000-0000-4000-8000-000000000203"
	if _, err := pool.Exec(ctx, `INSERT INTO game_maps (id,slug,title,asset_key,required_level,status) VALUES ($1,'lv2-map','Locked Map','maps/lv2.png',2,'published')`, lockedMapID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO map_locations (id,map_id,slug,title,kind,toeic_part,x,y,position,required_level,status) VALUES ($1,$2,'lv2-loc','Locked Zone','training',5,10,20,1,2,'published')`, lockedLocID, lockedMapID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO lessons (id,slug,title,description,toeic_part,skill,status,version,created_by,published_at) VALUES ($1,'a-locked','Locked Map Lesson','desc',5,'reading','published',1,$2,now())`, lockedLessonID, adminID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO fg04_lesson_manifests (lesson_id,content_version,payload) VALUES ($1,1,'{}'::jsonb)`, lockedLessonID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO questions (lesson_id,prompt,position,explanation) VALUES ($1,'Q locked',1,'Exp')`, lockedLessonID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO lesson_placements (location_id,lesson_id,position,required_level,status) VALUES ($1,$2,1,2,'published')`, lockedLocID, lockedLessonID); err != nil {
		t.Fatal(err)
	}

	// Lesson B: unplaced published lesson -> eligible for Floor 1.
	openLessonID := "00000000-0000-4000-8000-000000000301"
	if _, err := pool.Exec(ctx, `INSERT INTO lessons (id,slug,title,description,toeic_part,skill,status,version,created_by,published_at) VALUES ($1,'b-open','Open Tower Lesson','desc',5,'reading','published',1,$2,now())`, openLessonID, adminID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO fg04_lesson_manifests (lesson_id,content_version,payload) VALUES ($1,1,'{}'::jsonb)`, openLessonID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO questions (lesson_id,prompt,position,explanation) VALUES ($1,'Q open',1,'Exp')`, openLessonID); err != nil {
		t.Fatal(err)
	}

	store := NewStore(pool)
	state, err := store.Tower(ctx, learnerID)
	if err != nil {
		t.Fatalf("Tower: %v", err)
	}
	if state.Level != 1 || state.ScanComplete {
		t.Fatalf("unexpected initial state: %+v", state)
	}
	if state.Floors[0].LessonID != openLessonID {
		t.Fatalf("expected locked-map lesson to be excluded and open lesson %s bound, got %+v", openLessonID, state.Floors[0])
	}
	if state.Floors[1].Unlocked || state.Floors[2].Unlocked {
		t.Fatalf("expected floors 2 and 3 locked at level 1: %+v", state.Floors)
	}

	// Starting Floor 2 at Level 1 must return FloorLockedError.
	if _, err := store.StartTowerFloor(ctx, learnerID, 2, sqlStubStarter{}); err == nil {
		t.Fatal("expected FloorLockedError for floor 2 at level 1")
	} else {
		var locked *FloorLockedError
		if !errors.As(err, &locked) || locked.Floor != 2 || locked.RequiredLevel != 3 || locked.CurrentLevel != 1 {
			t.Fatalf("unexpected lock error: %v", err)
		}
	}

	// Concurrent StartTowerFloor calls on Floor 1 must serialize via advisory lock and create only 1 attempt.
	activeAttemptID := "00000000-0000-4000-8000-000000000401"
	var startCalls atomic.Int32
	starter := sqlStubStarter{fn: func(ctx context.Context, ownerID, lessonID string) (attempts.Attempt, error) {
		startCalls.Add(1)
		time.Sleep(40 * time.Millisecond)
		if _, err := pool.Exec(ctx, `
			INSERT INTO lesson_attempts (id,owner_id,kind,target_id,content_version,status,manifest,started_at)
			VALUES ($1,$2,'lesson',$3,1,'in_progress','{}'::jsonb,now())`, activeAttemptID, ownerID, lessonID); err != nil {
			return attempts.Attempt{}, err
		}
		return attempts.Attempt{ID: activeAttemptID}, nil
	}}

	var wg sync.WaitGroup
	results := make([]TowerStartResult, 2)
	errs := make([]error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			results[idx], errs[idx] = store.StartTowerFloor(ctx, learnerID, 1, starter)
		}(i)
	}
	wg.Wait()
	for i, e := range errs {
		if e != nil {
			t.Fatalf("concurrent start %d failed: %v", i, e)
		}
		if results[i].AttemptID != activeAttemptID {
			t.Fatalf("concurrent start %d returned %q want %q", i, results[i].AttemptID, activeAttemptID)
		}
	}
	if startCalls.Load() != 1 {
		t.Fatalf("expected exactly 1 StartLesson call under advisory lock, got %d", startCalls.Load())
	}
	if results[0].Resumed == results[1].Resumed {
		t.Fatalf("expected one created (Resumed=false) and one resumed (Resumed=true), got %+v", results)
	}

	// Submit earlier higher-scoring attempt (4/5) and newer lower-scoring attempt (2/5) -> cleared with best 4/5 and latest ID.
	olderSubmittedID := activeAttemptID
	newerSubmittedID := "00000000-0000-4000-8000-000000000402"
	now := time.Now().UTC()
	if _, err := pool.Exec(ctx, `UPDATE lesson_attempts SET status='submitted', submitted_at=$2 WHERE id=$1`, olderSubmittedID, now.Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO attempt_results (attempt_id,schema_version,total_count,correct_count,incorrect_answered_count,unanswered_count,payload) VALUES ($1,1,5,4,1,0,'{}'::jsonb)`, olderSubmittedID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO lesson_attempts (id,owner_id,kind,target_id,content_version,status,manifest,started_at,submitted_at) VALUES ($1,$2,'lesson',$3,1,'submitted','{}'::jsonb,$4,$4)`, newerSubmittedID, learnerID, openLessonID, now); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO attempt_results (attempt_id,schema_version,total_count,correct_count,incorrect_answered_count,unanswered_count,payload) VALUES ($1,1,5,2,3,0,'{}'::jsonb)`, newerSubmittedID); err != nil {
		t.Fatal(err)
	}

	cleared, err := store.Tower(ctx, learnerID)
	if err != nil {
		t.Fatalf("Tower after submit: %v", err)
	}
	f1 := cleared.Floors[0]
	if f1.Status != FloorStatusCleared || f1.LastSubmittedAttemptID != newerSubmittedID || f1.BestCorrectCount == nil || *f1.BestCorrectCount != 4 || *f1.BestTotalCount != 5 {
		t.Fatalf("expected cleared floor 1 with latest=%s and best=4/5, got %+v", newerSubmittedID, f1)
	}
}
