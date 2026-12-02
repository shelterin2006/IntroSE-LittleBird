package testsupport

import (
	"fmt"
	"path"
	"regexp"
	"strings"

	"littlebird/server/modules/lessons/attempts"
)

var repairRunID = regexp.MustCompile(`^[a-z0-9]{1,24}$`)

// RepairFixture is synthetic, in-memory test data. It has no database or object-store writer.
type RepairFixture struct {
	RunID       string
	LearnerA    string
	LearnerB    string
	Admin       string
	Lesson      attempts.Lesson
	SourceItems []SourceItem
}

type SourceItem struct {
	QuestionID   string
	SourceNumber int
	Difficulty   int
}

// NewRepairFixture accepts only an isolated test scope and a bounded run token.
// Callers must separately authorize any persistence or staging operation.
func NewRepairFixture(scope, runID string) (RepairFixture, error) {
	if scope != "isolated" || !repairRunID.MatchString(runID) {
		return RepairFixture{}, fmt.Errorf("repair fixtures require an isolated scope and valid run ID")
	}
	lesson := ExpandedLesson()
	lesson.ID = "repair-qa-" + runID + "-lesson"
	items := make([]SourceItem, 0, 22)
	number := 1
	for _, group := range lesson.Groups {
		for _, question := range group.Questions {
			items = append(items, SourceItem{QuestionID: question.ID, SourceNumber: number, Difficulty: 5})
			number++
		}
	}
	return RepairFixture{
		RunID: runID, LearnerA: "repair-qa-" + runID + "-learner-a",
		LearnerB: "repair-qa-" + runID + "-learner-b", Admin: "repair-qa-" + runID + "-admin",
		Lesson: lesson, SourceItems: items,
	}, nil
}

// CleanupDecision is conservative: only exact run-owned, verified-unreferenced
// objects can be proposed for separately authorized removal.
func CleanupDecision(runID, key string, ownershipVerified, referencesChecked, referenced bool) string {
	if !repairRunID.MatchString(runID) || !strings.HasPrefix(key, "repair-qa/"+runID+"/") ||
		len(key) <= len("repair-qa/"+runID+"/") ||
		path.Clean(key) != key ||
		!ownershipVerified || !referencesChecked || referenced {
		return "retain"
	}
	return "eligible-for-reviewed-cleanup"
}
