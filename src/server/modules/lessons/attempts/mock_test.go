package attempts

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"littlebird/server/shared/auth"
)

func TestMockCutoffAndUnansweredOrdering(t *testing.T) {
	deadline := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, tt := range []struct {
		offset  time.Duration
		expired bool
	}{{-time.Microsecond, false}, {0, true}, {time.Microsecond, true}} {
		if got := mockExpired(deadline.Add(tt.offset), deadline); got != tt.expired {
			t.Fatalf("offset %v: %v", tt.offset, got)
		}
	}
	a := Attempt{Manifest: Manifest{Groups: []Group{{Questions: []Question{{VersionRef: VersionRef{ID: "a"}}, {VersionRef: VersionRef{ID: "b"}}}}}}, Answers: []Answer{{QuestionID: "a", SelectedOptionID: "choice"}}}
	if missing := mockUnanswered(a); len(missing) != 1 || missing[0] != 2 {
		t.Fatalf("missing=%v", missing)
	}
}

func TestMockProjectionDropsSecrets(t *testing.T) {
	state := mockState{attempt: Attempt{Status: StatusInProgress, Manifest: Manifest{Kind: AttemptTest, Groups: []Group{{Resources: []Resource{{Description: "protected transcript", Protected: true}}, Questions: []Question{{ToeicPart: 5, CorrectOptionID: "secret-key", Explanation: "secret explanation", Transcript: "private transcript"}}}}}}}
	for _, status := range []AttemptStatus{StatusInProgress, StatusSubmitted} {
		state.attempt.Status = status
		raw, err := json.Marshal(projectMock(state))
		if err != nil {
			t.Fatal(err)
		}
		for _, value := range []string{"secret-key", "secret explanation", "private transcript", "protected transcript", "correctOptionId", "questionSecrets"} {
			if strings.Contains(string(raw), value) {
				t.Fatalf("%s exposed %q", status, value)
			}
		}
	}
}

func TestMockRoutesProtectLobbyAtExactPath(t *testing.T) {
	r := chi.NewRouter()
	r.Route("/api/v1", func(r chi.Router) { NewHandler(nil).RegisterMocks(r) })
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/mock-exams", nil))
	if rec.Code != 401 {
		t.Fatalf("expected protected route, got %d", rec.Code)
	}
}

func TestMockScoreProjection(t *testing.T) {
	total, l, r := 990, 495, 495
	estimate := PracticeScoreEstimate{Status: "available", EstimatedTotalScore: &total, Skills: []SkillEstimate{{Skill: SkillListening, Status: "available", EstimatedScore: &l}, {Skill: SkillReading, Status: "available", EstimatedScore: &r}}}
	if got := mockScores(estimate, "table-v1", true); got.Status != "available" || got.Total == nil || *got.Total != 990 || !got.Full {
		t.Fatalf("scores: %+v", got)
	}
	estimate.Skills[0].Extrapolated = true
	if got := mockScores(estimate, "", true); got.Status != "unavailable" || got.Total != nil || got.Reading != nil || got.Full || got.Version == "" {
		t.Fatalf("fallback: %+v", got)
	}
}

// Embedded interfaces make unexpected persistence calls fail rather than pass silently.
type mockStateTestTx struct {
	mockTx
	attempt  Attempt
	active   *MockRef
	now      time.Time
	timing   MockTiming
	saved    int
	finished int
}

func (tx *mockStateTestTx) Attempt(context.Context, string) (Attempt, error) { return tx.attempt, nil }
func (tx *mockStateTestTx) MockTiming(context.Context, string) (MockTiming, error) {
	return tx.timing, nil
}
func (tx *mockStateTestTx) MockFormInfo(_ context.Context, id string) (MockForm, error) {
	return MockForm{ID: id, Scope: "mock_partial"}, nil
}
func (tx *mockStateTestTx) MockTime(context.Context) (time.Time, error) { return tx.now, nil }
func (tx *mockStateTestTx) SaveMockAnswer(context.Context, string, Answer) error {
	tx.saved++
	return nil
}
func (tx *mockStateTestTx) PutResult(context.Context, Result) error { return nil }
func (tx *mockStateTestTx) FinishMock(context.Context, string, time.Time, MockScores) error {
	tx.finished++
	tx.attempt.Status = StatusSubmitted
	return nil
}
func (tx *mockStateTestTx) Result(context.Context, string) (Result, error) { return Result{}, nil }
func (tx *mockStateTestTx) MockScores(context.Context, string) (MockScores, error) {
	return MockScores{}, nil
}
func (tx *mockStateTestTx) ActiveMock(context.Context, string) (*MockRef, error) {
	return tx.active, nil
}
func (tx *mockStateTestTx) LockMockOwner(context.Context, string) error { return nil }
func (tx *mockStateTestTx) WithinTransaction(_ context.Context, fn func(Transaction) error) error {
	return fn(tx)
}

func mockTestStore() *mockStateTestTx {
	gid := "452f6296-f8b3-402d-a725-3ce5d7b01001"
	qid := "452f6296-f8b3-402d-a725-3ce5d7b01002"
	oid := "452f6296-f8b3-402d-a725-3ce5d7b01003"
	q := Question{VersionRef: VersionRef{ID: qid, Version: 1}, GroupID: gid, Position: 1, ToeicPart: 5, Skill: SkillReading, Prompt: "Prompt", CorrectOptionID: oid, Explanation: "Stored text", Options: []Option{{ID: oid, Text: "One"}}}
	a := Attempt{ID: "452f6296-f8b3-402d-a725-3ce5d7b01004", OwnerID: "owner", Status: StatusInProgress, Manifest: Manifest{Kind: AttemptTest, Groups: []Group{{VersionRef: VersionRef{ID: gid, Version: 1}, Position: 1, ToeicPart: 5, Questions: []Question{q}}}}}
	now := time.Now().UTC()
	return &mockStateTestTx{attempt: a, now: now, timing: MockTiming{Deadline: now.Add(time.Second), Policy: MockPolicy{LimitSeconds: 1}}}
}

func TestMockStateRejectsLateAnswerAndGradesSavedSnapshotOnce(t *testing.T) {
	tx := mockTestStore()
	q := tx.attempt.Manifest.Groups[0].Questions[0]
	answer := Answer{QuestionID: q.ID, SelectedOptionID: q.CorrectOptionID}
	calls := 0
	s := NewService(tx, nil, nil, WithGrader(func(_ string, _ Manifest, answers []Answer) (Result, error) {
		calls++
		if len(answers) != 0 {
			t.Fatal("late answer reached grader")
		}
		return Result{}, nil
	}))
	ctx := context.Background()
	if _, err := s.mockState(ctx, tx, "foreign", tx.attempt.ID, mockAction{answer: &answer}); err != ErrNotFound {
		t.Fatal(err)
	}
	if state, err := s.mockState(ctx, tx, "owner", tx.attempt.ID, mockAction{answer: &answer}); err != nil || state.attempt.Status != StatusInProgress || tx.saved != 1 {
		t.Fatalf("open state=%+v err=%v saves=%d", state, err, tx.saved)
	}
	tx.now = tx.timing.Deadline
	if state, err := s.mockState(ctx, tx, "owner", tx.attempt.ID, mockAction{answer: &answer}); err != nil || state.attempt.Status != StatusSubmitted || tx.saved != 1 {
		t.Fatalf("expired state=%+v err=%v saves=%d", state, err, tx.saved)
	}
	if _, err := s.mockState(ctx, tx, "owner", tx.attempt.ID, mockAction{submit: true}); err != nil || calls != 1 || tx.finished != 1 {
		t.Fatalf("retry: err=%v calls=%d finished=%d", err, calls, tx.finished)
	}
}

func TestBirdieProviderRequiresOwnedSubmittedReviewAndNoActiveMock(t *testing.T) {
	tx := mockTestStore()
	s := NewService(tx, nil, nil)
	calls := 0
	h := NewHandler(s).WithMockBirdie(func(_ context.Context, owner, attemptID, questionID string) (string, error) {
		calls++
		if owner != tx.attempt.OwnerID || attemptID != tx.attempt.ID || questionID != tx.attempt.Manifest.Groups[0].Questions[0].ID {
			t.Fatal("review scope changed")
		}
		return "Extra explanation", nil
	})
	r := chi.NewRouter()
	h.RegisterMocks(r)
	q := tx.attempt.Manifest.Groups[0].Questions[0]
	call := func(owner string, status int) {
		t.Helper()
		req := httptest.NewRequest("POST", "/mock-exams/attempts/"+tx.attempt.ID+"/birdie", strings.NewReader(`{"questionId":"`+q.ID+`"}`))
		req = req.WithContext(auth.WithPrincipal(req.Context(), auth.Principal{UserID: owner, Role: auth.RoleLearner}))
		res := httptest.NewRecorder()
		r.ServeHTTP(res, req)
		if res.Code != status {
			t.Fatalf("got %d want %d: %s", res.Code, status, res.Body.String())
		}
	}
	call("owner", 409)
	tx.attempt.Status = StatusSubmitted
	call("foreign", 404)
	tx.active = &MockRef{ID: "another"}
	call("owner", 409)
	if calls != 0 {
		t.Fatalf("blocked requests reached provider %d times", calls)
	}
	tx.active = nil
	call("owner", 200)
	if calls != 1 {
		t.Fatalf("expected one provider call, got %d", calls)
	}
}
