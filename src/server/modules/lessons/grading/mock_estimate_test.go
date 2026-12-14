package grading

import (
	"testing"

	"littlebird/server/modules/lessons/attempts"
)

func TestEstimateMockDoesNotExtrapolate(t *testing.T) {
	table := make([]int, 101)
	for i := range table {
		table[i] = 5 + ((490*i/100)/5)*5
	}
	m := attempts.Manifest{Target: attempts.VersionRef{ID: "form"}}
	p := attempts.MockPolicy{ScoringVersion: "reviewed-v1", Scores: map[attempts.Skill][]int{attempts.SkillListening: table, attempts.SkillReading: table}}
	result := attempts.Result{SkillResults: []attempts.CategoryResult{{Skill: attempts.SkillListening, TotalCount: 100, CorrectCount: 100}, {Skill: attempts.SkillReading, TotalCount: 100, CorrectCount: 0}}}
	got := EstimateMock(result, m, p)
	if got.Status != "available" || got.EstimatedTotalScore == nil || *got.EstimatedTotalScore != 500 {
		t.Fatalf("estimate %+v", got)
	}
	result.SkillResults[1].TotalCount = 20
	got = EstimateMock(result, m, p)
	if got.Status != "partially_available" || got.EstimatedTotalScore != nil {
		t.Fatalf("short form %+v", got)
	}
	p.Scores[attempts.SkillReading] = []int{20}
	got = EstimateMock(result, m, p)
	if got.Status != "not_available" {
		t.Fatalf("invalid table %+v", got)
	}
}
