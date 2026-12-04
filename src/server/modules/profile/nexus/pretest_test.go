package nexus

import (
	"slices"
	"testing"

	"littlebird/server/modules/lessons/attempts"
)

func pretestFixture(t *testing.T) []attempts.Group {
	t.Helper()
	var result []attempts.Group
	for i, slot := range pretestSlots {
		index := slices.IndexFunc(sourceGroups(), func(g attempts.Group) bool { return g.ToeicPart == slot.part })
		source := sourceGroups()[index]
		question := &source.Questions[0]
		question.ID += string(rune('a' + i))
		question.DifficultyLevel = new(slot.difficulty)
		ref := groupSelection{QuestionIDs: []string{question.ID}, QuestionVersion: question.Version}
		subset, err := selectPretestQuestion(source, ref)
		if err != nil || len(subset.Questions) != 1 || subset.SourceGroup == nil || *subset.SourceGroup != source.VersionRef ||
			len(subset.Resources) != len(source.Resources) || subset.Questions[0].CorrectOptionID != question.CorrectOptionID {
			t.Fatalf("slot %d did not preserve its source and context: %v", i, err)
		}
		ref.QuestionVersion++
		if _, err := selectPretestQuestion(source, ref); err == nil {
			t.Fatal("stale question was accepted")
		}
		result = append(result, subset)
	}
	return result
}

func TestPretestRequiresTenDistinctQuestionsAtRevisedDifficulties(t *testing.T) {
	groups := pretestFixture(t)
	_, ordered, err := validateForm("New NEXUS", groups, true)
	if err != nil || len(ordered) != 10 {
		t.Fatalf("valid ten-question pretest failed: %v", err)
	}
	if _, err := validatePretest(groups[:9]); err == nil {
		t.Fatal("accepted nine questions")
	}
	groups[1] = groups[0]
	if _, err := validatePretest(groups); err == nil {
		t.Fatal("accepted duplicate question")
	}
	groups = pretestFixture(t)
	groups[3].Questions[0].DifficultyLevel = new(5)
	if _, err := validatePretest(groups); err == nil {
		t.Fatal("accepted incorrect difficulty")
	}
}
