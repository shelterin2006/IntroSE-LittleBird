package attempts

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"littlebird/server/shared/auth"
)

type levelMockStore struct {
	exp     int
	forms   []MockForm
	started int
}

type levelMockTx struct {
	Transaction
	store *levelMockStore
}

func (s *levelMockStore) WithinTransaction(_ context.Context, fn func(Transaction) error) error {
	return fn(&levelMockTx{store: s})
}

func (t *levelMockTx) MockForms(_ context.Context, id string) ([]MockForm, error) {
	if id == "" {
		return t.store.forms, nil
	}
	for _, f := range t.store.forms {
		if f.ID == id {
			return []MockForm{f}, nil
		}
	}
	return nil, nil
}
func (t *levelMockTx) MockFormInfo(_ context.Context, id string) (MockForm, error) {
	return t.store.forms[0], nil
}
func (t *levelMockTx) LockMockOwner(_ context.Context, _ string) error       { return nil }
func (t *levelMockTx) ActiveMock(_ context.Context, _ string) (*MockRef, error) { return nil, nil }
func (t *levelMockTx) DueMocks(_ context.Context, _ int) ([]string, error)   { return nil, nil }
func (t *levelMockTx) MockTime(_ context.Context) (time.Time, error)         { return time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC), nil }
func (t *levelMockTx) MockTiming(_ context.Context, _ string) (MockTiming, error) {
	return MockTiming{}, ErrNotFound
}
func (t *levelMockTx) PutAttempt(_ context.Context, _ Attempt) error {
	t.store.started++
	return nil
}
func (t *levelMockTx) InsertMockTiming(_ context.Context, _, _ string, _ MockTiming) error { return nil }
func (t *levelMockTx) SaveMockPosition(_ context.Context, _ string, _ int) error          { return nil }
func (t *levelMockTx) SaveMockAnswer(_ context.Context, _ string, _ Answer) error         { return nil }
func (t *levelMockTx) FinishMock(_ context.Context, _ string, _ time.Time, _ MockScores) error {
	return nil
}
func (t *levelMockTx) MockScores(_ context.Context, _ string) (MockScores, error) { return MockScores{}, nil }
func (t *levelMockTx) LearnerExperience(_ context.Context, _ string) (int, error) {
	return t.store.exp, nil
}

type fixedMockIDs struct{}

func (fixedMockIDs) NewID() string { return "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa" }

type fixedMockClock struct{}

func (fixedMockClock) Now() time.Time { return time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC) }

func TestMockExamRequiresLevel10(t *testing.T) {
	formID := "60000000-0000-4000-8000-000000000002"
	store := &levelMockStore{
		exp: ExperienceToNightCityLegend - 1, // 7499 EXP = Level 9
		forms: []MockForm{{
			ID:           formID,
			Title:        "ETS Full Mock",
			Scope:        "mock_full",
			LimitSeconds: 7200,
			Manifest: Manifest{
				Kind:   AttemptTest,
				Target: VersionRef{ID: formID, Version: 1},
			},
			Policy: MockPolicy{LimitSeconds: 7200},
		}},
	}
	svc := NewService(store, fixedMockIDs{}, fixedMockClock{})
	r := chi.NewRouter()
	NewHandler(svc).RegisterMocks(r)

	withLearner := func(req *http.Request) *http.Request {
		return req.WithContext(auth.WithPrincipal(req.Context(), auth.Principal{UserID: "learner-1", Role: auth.RoleLearner}))
	}

	// Level 9 (7499 EXP): lobby reports locked, start returns 403 MOCK_LOCKED.
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, withLearner(httptest.NewRequest(http.MethodGet, "/mock-exams", nil)))
	if rec.Code != 200 {
		t.Fatalf("lobby status = %d, want 200", rec.Code)
	}
	var lobby struct {
		Data struct {
			Level         int  `json:"level"`
			RequiredLevel int  `json:"requiredLevel"`
			Exp           int  `json:"exp"`
			RequiredExp   int  `json:"requiredExp"`
			Unlocked      bool `json:"unlocked"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &lobby); err != nil {
		t.Fatal(err)
	}
	if lobby.Data.Unlocked || lobby.Data.Level != 9 || lobby.Data.RequiredLevel != 10 || lobby.Data.RequiredExp != ExperienceToNightCityLegend {
		t.Fatalf("lv9 lobby = %+v, want locked lv9/req10/7500", lobby.Data)
	}

	startRec := httptest.NewRecorder()
	r.ServeHTTP(startRec, withLearner(httptest.NewRequest(http.MethodPost, "/mock-exams/"+formID+"/attempts", nil)))
	if startRec.Code != http.StatusForbidden {
		t.Fatalf("lv9 start status = %d, want 403; body=%s", startRec.Code, startRec.Body.String())
	}
	if store.started != 0 {
		t.Fatalf("expected 0 attempts created while locked, got %d", store.started)
	}

	// Level 10 (7500 EXP): lobby reports unlocked, start returns 201.
	store.exp = ExperienceToNightCityLegend
	rec10 := httptest.NewRecorder()
	r.ServeHTTP(rec10, withLearner(httptest.NewRequest(http.MethodGet, "/mock-exams", nil)))
	if err := json.Unmarshal(rec10.Body.Bytes(), &lobby); err != nil {
		t.Fatal(err)
	}
	if !lobby.Data.Unlocked || lobby.Data.Level != 10 {
		t.Fatalf("lv10 lobby = %+v, want unlocked lv10", lobby.Data)
	}

	start10 := httptest.NewRecorder()
	r.ServeHTTP(start10, withLearner(httptest.NewRequest(http.MethodPost, "/mock-exams/"+formID+"/attempts", nil)))
	if start10.Code != http.StatusCreated {
		t.Fatalf("lv10 start status = %d, want 201; body=%s", start10.Code, start10.Body.String())
	}
	if store.started != 1 {
		t.Fatalf("expected 1 attempt created at lv10, got %d", store.started)
	}
}
