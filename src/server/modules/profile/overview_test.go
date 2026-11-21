package profile

import (
	"encoding/json"
	"testing"
	"time"

	"littlebird/server/modules/lessons/attempts"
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
