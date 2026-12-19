package profile

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/shared/auth"
)

func TestDecodeDiagnosticOverviewUsesPersistedAuthoritativeResult(t *testing.T) {
	weak := []attempts.Skill{attempts.SkillReading}
	accuracy := 0.75
	payload, err := json.Marshal(attempts.Result{
		SchemaVersion: 1, AttemptID: "payload-id", TotalCount: 4, CorrectCount: 3,
		IncorrectAnsweredCount: 1, Accuracy: accuracy, WeakSkills: &weak,
		SkillResults: []attempts.CategoryResult{{Skill: attempts.SkillReading, TotalCount: 2, CorrectCount: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	submitted := time.Date(2026, 11, 20, 8, 30, 0, 0, time.UTC)
	got, err := decodeDiagnosticOverview(payload, "database-id", submitted, "Mercenary", "fg03-v1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "submitted" || got.AttemptID != "database-id" || got.CorrectCount != 3 || got.Accuracy != accuracy {
		t.Fatalf("unexpected overview: %+v", got)
	}
	if len(got.WeakSkills) != 1 || got.WeakSkills[0] != attempts.SkillReading || got.StartingStage != "Mercenary" || got.ScoringVersion != "fg03-v1" {
		t.Fatalf("diagnostic extension was not preserved: %+v", got)
	}
	if got.SubmittedAt == nil || !got.SubmittedAt.Equal(submitted) || len(got.SkillResults) != 1 {
		t.Fatalf("submission details were not preserved: %+v", got)
	}
}

func TestDecodeDiagnosticOverviewRejectsInvalidStoredPayload(t *testing.T) {
	if _, err := decodeDiagnosticOverview([]byte(`{"totalCount":`), "id", time.Now(), "stage", "v1"); err == nil {
		t.Fatal("expected invalid persisted JSON to fail closed")
	}
}

type fakeRow struct {
	scan func(dest ...any) error
}

func (r fakeRow) Scan(dest ...any) error { return r.scan(dest...) }

type overviewStubDB struct {
	active *ActiveDiagnosticAttempt
}

func (db overviewStubDB) QueryRow(_ context.Context, sql string, _ ...any) pgx.Row {
	switch {
	case strings.Contains(sql, "FROM profiles p"):
		return fakeRow{scan: func(dest ...any) error {
			*dest[0].(*string) = "learner-1"
			*dest[1].(*string) = "V"
			*dest[2].(*string) = "Netrunner"
			*dest[3].(**string) = nil
			*dest[4].(*int) = 2
			*dest[5].(**string) = nil
			*dest[6].(**string) = nil
			*dest[7].(**int) = nil
			*dest[8].(**string) = nil
			*dest[9].(**string) = nil
			return nil
		}}
	case strings.Contains(sql, "FROM onboarding"):
		return fakeRow{scan: func(dest ...any) error {
			return pgx.ErrNoRows
		}}
	case strings.Contains(sql, "status='in_progress'"):
		return fakeRow{scan: func(dest ...any) error {
			if db.active == nil {
				return pgx.ErrNoRows
			}
			*dest[0].(*string) = db.active.ID
			*dest[1].(*time.Time) = db.active.StartedAt
			return nil
		}}
	default:
		return fakeRow{scan: func(dest ...any) error {
			return pgx.ErrNoRows
		}}
	}
}

func TestGetProfileMeIncludesActiveDiagnosticAttemptWhenInProgress(t *testing.T) {
	started := time.Date(2026, 12, 18, 10, 30, 0, 0, time.UTC)
	handler := &Handler{service: &Service{querier: overviewStubDB{
		active: &ActiveDiagnosticAttempt{ID: "attempt-active-1", StartedAt: started},
	}}}
	router := chi.NewRouter()
	handler.Register(router)

	req := httptest.NewRequest(http.MethodGet, "/profile/me", nil)
	req = req.WithContext(auth.WithPrincipal(req.Context(), auth.Principal{UserID: "learner-1", Role: auth.RoleLearner}))
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
	}
	var envelope struct {
		Data ProfileOverview `json:"data"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	for name, diag := range map[string]DiagnosticOverview{
		"diagnostic":      envelope.Data.Diagnostic,
		"nexusDiagnostic": envelope.Data.NexusDiagnostic,
	} {
		if diag.Status != "not_started" {
			t.Fatalf("%s.status = %q, want not_started", name, diag.Status)
		}
		if diag.SkillResults == nil || diag.WeakSkills == nil {
			t.Fatalf("%s slices must stay non-nil: %+v", name, diag)
		}
		if diag.ActiveAttempt == nil || diag.ActiveAttempt.ID != "attempt-active-1" || !diag.ActiveAttempt.StartedAt.Equal(started) {
			t.Fatalf("%s.activeAttempt = %+v, want attempt-active-1 @ %v", name, diag.ActiveAttempt, started)
		}
	}
}

func TestGetProfileMeOmitsActiveDiagnosticAttemptWhenNoneInProgress(t *testing.T) {
	handler := &Handler{service: &Service{querier: overviewStubDB{active: nil}}}
	router := chi.NewRouter()
	handler.Register(router)

	req := httptest.NewRequest(http.MethodGet, "/profile/me", nil)
	req = req.WithContext(auth.WithPrincipal(req.Context(), auth.Principal{UserID: "learner-1", Role: auth.RoleLearner}))
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
	}
	if strings.Contains(res.Body.String(), "activeAttempt") {
		t.Fatalf("expected activeAttempt to be omitted when none exists: %s", res.Body.String())
	}
}
