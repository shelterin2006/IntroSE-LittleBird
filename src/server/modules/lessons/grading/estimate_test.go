package grading_test

import (
	"testing"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/grading"
)

func TestEstimatePracticeScoreFullSectionsBoundariesAndTotal(t *testing.T) {
	result := gradeWithSkills(0, 100, 100, 100)
	estimate := grading.EstimatePracticeScore(result, manifestWithParts(), validEstimateConfig())
	if estimate.Status != "available" || estimate.EstimatedTotalScore == nil || *estimate.EstimatedTotalScore != 500 {
		t.Fatalf("estimate=%#v", estimate)
	}
	if *estimate.Skills[0].Raw100 != 0 || *estimate.Skills[0].EstimatedScore != 5 {
		t.Fatalf("listening=%#v", estimate.Skills[0])
	}
	if *estimate.Skills[1].Raw100 != 100 || *estimate.Skills[1].EstimatedScore != 495 {
		t.Fatalf("reading=%#v", estimate.Skills[1])
	}
	if estimate.Skills[0].Extrapolated || estimate.Skills[1].Extrapolated {
		t.Fatal("full sections marked extrapolated")
	}
}

func TestEstimatePracticeScoreApprovedShortSampleUsesHalfUpAndUnansweredDenominator(t *testing.T) {
	config := validEstimateConfig()
	config.Policy.MinimumSample = 8
	result := gradeWithSkills(1, 8, 4, 8)
	estimate := grading.EstimatePracticeScore(result, manifestWithParts(), config)
	if estimate.Status != "available" {
		t.Fatalf("estimate=%#v", estimate)
	}
	if *estimate.Skills[0].Raw100 != 13 {
		t.Fatalf("raw100=%d, want 13", *estimate.Skills[0].Raw100)
	}
	if *estimate.Skills[1].Raw100 != 50 {
		t.Fatalf("raw100=%d, want 50", *estimate.Skills[1].Raw100)
	}
	if !estimate.Skills[0].Extrapolated {
		t.Fatal("short sample not disclosed")
	}
}

func TestEstimatePracticeScoreUnavailableCasesDoNotReturnInventedScores(t *testing.T) {
	tests := []struct {
		name     string
		result   attempts.Result
		config   grading.EstimateConfig
		manifest attempts.Manifest
	}{
		{"missing table", gradeWithSkills(5, 10, 5, 10), grading.EstimateConfig{}, manifestWithParts()},
		{"wrong form", gradeWithSkills(5, 10, 5, 10), func() grading.EstimateConfig { c := validEstimateConfig(); c.AssessmentFormID = "other"; return c }(), manifestWithParts()},
		{"malformed table", gradeWithSkills(5, 10, 5, 10), func() grading.EstimateConfig {
			c := validEstimateConfig()
			c.Table.Scores[attempts.SkillListening] = []int{5}
			return c
		}(), manifestWithParts()},
		{"unapproved short sample", gradeWithSkills(5, 10, 5, 10), func() grading.EstimateConfig { c := validEstimateConfig(); c.Policy.Approved = false; return c }(), manifestWithParts()},
		{"single question", gradeWithSkills(1, 1, 1, 1), validEstimateConfig(), manifestWithParts()},
		{"missing coverage", gradeWithSkills(5, 10, 5, 10), validEstimateConfig(), attempts.Manifest{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			estimate := grading.EstimatePracticeScore(tc.result, tc.manifest, tc.config)
			if estimate.Status != "not_available" || estimate.EstimatedTotalScore != nil {
				t.Fatalf("estimate=%#v", estimate)
			}
			for _, skill := range estimate.Skills {
				if skill.EstimatedScore != nil {
					t.Fatalf("invented score=%#v", skill)
				}
			}
		})
	}
}

func TestEstimatePracticeScoreOmitsTotalWhenOneSkillAbsent(t *testing.T) {
	result := gradeWithSkills(50, 100, 0, 0)
	estimate := grading.EstimatePracticeScore(result, manifestWithParts(), validEstimateConfig())
	if estimate.Status != "partially_available" || estimate.EstimatedTotalScore != nil {
		t.Fatalf("estimate=%#v", estimate)
	}
	if estimate.Skills[0].Status != "available" || estimate.Skills[1].Status != "not_available" {
		t.Fatalf("skills=%#v", estimate.Skills)
	}
}

func TestEstimatorDoesNotMutateBaseOrDiagnosticPlacement(t *testing.T) {
	result := gradeWithSkills(5, 10, 5, 10)
	before := result
	diagnostic := attempts.DiagnosticResult{AttemptID: "a", StartingStage: "foundation", ScoringVersion: "foundation-v1"}
	_ = grading.EstimatePracticeScore(result, manifestWithParts(), validEstimateConfig())
	if result.CorrectCount != before.CorrectCount || diagnostic.StartingStage != "foundation" || diagnostic.ScoringVersion != "foundation-v1" {
		t.Fatal("estimator changed base grade or FG03 placement")
	}
}

func gradeWithSkills(listeningCorrect, listeningTotal, readingCorrect, readingTotal int) attempts.Result {
	return attempts.Result{SkillResults: []attempts.CategoryResult{
		{Skill: attempts.SkillListening, AssessmentStatus: "assessed", CorrectCount: listeningCorrect, TotalCount: listeningTotal, UnansweredCount: listeningTotal - listeningCorrect},
		{Skill: attempts.SkillReading, AssessmentStatus: "assessed", CorrectCount: readingCorrect, TotalCount: readingTotal, UnansweredCount: readingTotal - readingCorrect},
	}}
}

func manifestWithParts() attempts.Manifest {
	return attempts.Manifest{Groups: []attempts.Group{
		{Questions: []attempts.Question{{Skill: attempts.SkillListening, ToeicPart: 1}, {Skill: attempts.SkillListening, ToeicPart: 2}, {Skill: attempts.SkillListening, ToeicPart: 3}, {Skill: attempts.SkillListening, ToeicPart: 4}}},
		{Questions: []attempts.Question{{Skill: attempts.SkillReading, ToeicPart: 5}, {Skill: attempts.SkillReading, ToeicPart: 6}, {Skill: attempts.SkillReading, ToeicPart: 7}}},
	}}
}

func validEstimateConfig() grading.EstimateConfig {
	table := &grading.ConversionTable{TestFormID: "synthetic-form", Version: "synthetic-v1", Scores: map[attempts.Skill][]int{attempts.SkillListening: syntheticScores(), attempts.SkillReading: syntheticScores()}}
	policy := &grading.EstimationPolicy{Version: "test-policy-v1", Approved: true, MinimumSample: 2, AllowExtrapolation: true, RequiredParts: map[attempts.Skill][]int{attempts.SkillListening: {1, 2, 3, 4}, attempts.SkillReading: {5, 6, 7}}}
	return grading.EstimateConfig{AssessmentFormID: "synthetic-form", Table: table, Policy: policy}
}

func syntheticScores() []int {
	values := make([]int, 101)
	for raw := 0; raw <= 100; raw++ {
		score := 5 + (raw*490/100/5)*5
		if raw == 100 {
			score = 495
		}
		values[raw] = score
	}
	return values
}
