package testsupport

import (
	"reflect"
	"testing"
)

func TestRepairFixtureIsDeterministicAndComplete(t *testing.T) {
	a, err := NewRepairFixture("isolated", "run1")
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewRepairFixture("isolated", "run1")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, b) {
		t.Fatal("fixture changed for identical run")
	}
	if len(a.Lesson.Groups) != 10 || len(a.SourceItems) != 22 {
		t.Fatalf("groups/items = %d/%d", len(a.Lesson.Groups), len(a.SourceItems))
	}
	if a.SourceItems[0].SourceNumber != 1 || a.SourceItems[21].SourceNumber != 22 {
		t.Fatal("source numbering drift")
	}
	if a.LearnerA == a.LearnerB || a.Admin == a.LearnerA {
		t.Fatal("personas overlap")
	}
	for _, item := range a.SourceItems {
		if item.Difficulty != 5 || item.QuestionID == "" {
			t.Fatal("invalid synthetic source item")
		}
	}
}

func TestRepairFixtureRejectsSharedOrInvalidInputs(t *testing.T) {
	for _, tc := range []struct{ scope, run string }{{"staging", "run1"}, {"production", "run1"}, {"isolated", ""}, {"isolated", "../other"}, {"isolated", "UPPER"}} {
		if _, err := NewRepairFixture(tc.scope, tc.run); err == nil {
			t.Fatalf("accepted scope=%q run=%q", tc.scope, tc.run)
		}
	}
}

func TestRepairCleanupRequiresExactOwnershipAndNoReferences(t *testing.T) {
	if got := CleanupDecision("run1", "repair-qa/run1/audio/a.mp3", true, true, false); got != "eligible-for-reviewed-cleanup" {
		t.Fatal(got)
	}
	for _, tc := range []struct {
		key                        string
		owned, checked, referenced bool
	}{
		{"repair-qa/run2/audio/a.mp3", true, true, false},
		{"repair-qa/run1/", true, true, false},
		{"repair-qa/run1/../run2/audio/a.mp3", true, true, false},
		{"repair-qa/run1/audio/a.mp3", false, true, false},
		{"repair-qa/run1/audio/a.mp3", true, false, false},
		{"repair-qa/run1/audio/a.mp3", true, true, true},
	} {
		if got := CleanupDecision("run1", tc.key, tc.owned, tc.checked, tc.referenced); got != "retain" {
			t.Fatalf("unsafe cleanup: %q", tc.key)
		}
	}
}
