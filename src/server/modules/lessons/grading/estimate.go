package grading

import (
	"fmt"
	"math"
	"strings"

	"littlebird/server/modules/lessons/attempts"
)

const EstimateMethodVersion = "form-lookup-v1"

type ConversionTable struct {
	TestFormID string
	Version    string
	Scores     map[attempts.Skill][]int
}

type EstimationPolicy struct {
	Version            string
	Approved           bool
	MinimumSample      int
	AllowExtrapolation bool
	RequiredParts      map[attempts.Skill][]int
}

type EstimateConfig struct {
	AssessmentFormID string
	Table            *ConversionTable
	Policy           *EstimationPolicy
}

// EstimatePracticeScore applies only a reviewed form-specific lookup. Configuration problems
// produce an explicit unavailable result and never invalidate the authoritative base grade.
func EstimatePracticeScore(result attempts.Result, manifest attempts.Manifest, config EstimateConfig) attempts.PracticeScoreEstimate {
	estimate := attempts.PracticeScoreEstimate{Status: "not_available", MethodVersion: EstimateMethodVersion, Skills: []attempts.SkillEstimate{}}
	if config.Table != nil {
		estimate.TestFormID = config.Table.TestFormID
		estimate.ConversionTableVersion = config.Table.Version
	}
	if config.Policy != nil {
		estimate.PolicyVersion = config.Policy.Version
	}
	configReason := validateEstimateConfig(config)
	parts := assessedParts(manifest)
	available := 0
	for _, skill := range []attempts.Skill{attempts.SkillListening, attempts.SkillReading} {
		category := findSkillResult(result, skill)
		item := attempts.SkillEstimate{Skill: skill, Status: "not_available", SampleCount: category.TotalCount, CorrectCount: category.CorrectCount}
		reason := configReason
		if reason == "" {
			reason = skillEligibilityReason(skill, category, parts, config.Policy)
		}
		if reason == "" {
			raw := category.CorrectCount
			extrapolated := false
			if category.TotalCount != 100 {
				raw = int(math.Floor(100*float64(category.CorrectCount)/float64(category.TotalCount) + 0.5))
				extrapolated = true
			}
			score := config.Table.Scores[skill][raw]
			item.Status, item.Raw100, item.EstimatedScore, item.Extrapolated = "available", intPtr(raw), intPtr(score), extrapolated
			available++
		} else {
			item.UnavailableReason = reason
		}
		estimate.Skills = append(estimate.Skills, item)
	}
	switch available {
	case 2:
		estimate.Status = "available"
		total := *estimate.Skills[0].EstimatedScore + *estimate.Skills[1].EstimatedScore
		estimate.EstimatedTotalScore = &total
	case 1:
		estimate.Status = "partially_available"
		estimate.UnavailableReason = "only one skill has an approved estimate"
	default:
		estimate.UnavailableReason = configReason
		if estimate.UnavailableReason == "" {
			estimate.UnavailableReason = "no skill has an approved estimate"
		}
	}
	return estimate
}

func validateEstimateConfig(config EstimateConfig) string {
	if config.Table == nil {
		return "conversion table is missing"
	}
	if config.Table.TestFormID == "" || config.AssessmentFormID == "" || config.Table.TestFormID != config.AssessmentFormID {
		return "conversion table does not match the assessment form"
	}
	if config.Table.Version == "" {
		return "conversion table version is missing"
	}
	for _, skill := range []attempts.Skill{attempts.SkillListening, attempts.SkillReading} {
		values := config.Table.Scores[skill]
		if len(values) != 101 {
			return fmt.Sprintf("%s conversion table must contain 101 entries", skill)
		}
		previous := 0
		for _, value := range values {
			if value < 5 || value > 495 || value%5 != 0 || value < previous {
				return fmt.Sprintf("%s conversion table is invalid", skill)
			}
			previous = value
		}
	}
	return ""
}

func skillEligibilityReason(skill attempts.Skill, category attempts.CategoryResult, parts map[attempts.Skill]map[int]bool, policy *EstimationPolicy) string {
	if category.TotalCount == 0 {
		return "skill is not assessed"
	}
	if category.TotalCount == 100 {
		return ""
	}
	if category.TotalCount == 1 {
		return "single-question samples are not eligible"
	}
	if policy == nil || !policy.Approved || !policy.AllowExtrapolation || policy.Version == "" {
		return "short-sample estimation policy is unavailable or unapproved"
	}
	if category.TotalCount < policy.MinimumSample {
		return "sample is below the approved minimum"
	}
	for _, part := range policy.RequiredParts[skill] {
		if !parts[skill][part] {
			return "sample does not cover the approved Parts"
		}
	}
	return ""
}

func assessedParts(manifest attempts.Manifest) map[attempts.Skill]map[int]bool {
	result := map[attempts.Skill]map[int]bool{attempts.SkillListening: {}, attempts.SkillReading: {}}
	for _, group := range manifest.Groups {
		for _, question := range group.Questions {
			if result[question.Skill] != nil {
				result[question.Skill][question.ToeicPart] = true
			}
		}
	}
	return result
}

func findSkillResult(result attempts.Result, skill attempts.Skill) attempts.CategoryResult {
	for _, category := range result.SkillResults {
		if category.Skill == skill {
			return category
		}
	}
	return attempts.CategoryResult{Skill: skill, AssessmentStatus: "not_assessed"}
}

func intPtr(value int) *int { return &value }

// EstimateMock uses only the approved conversion bundled in a published form.
func EstimateMock(result attempts.Result, manifest attempts.Manifest, policy attempts.MockPolicy) attempts.PracticeScoreEstimate {
	if policy.ScoringVersion == "" || len(policy.ScoringVersion) > 100 || strings.TrimSpace(policy.ScoringVersion) != policy.ScoringVersion || policy.Scores == nil {
		return EstimatePracticeScore(result, manifest, EstimateConfig{})
	}
	id := manifest.Target.ID
	return EstimatePracticeScore(result, manifest, EstimateConfig{AssessmentFormID: id, Table: &ConversionTable{TestFormID: id, Version: policy.ScoringVersion, Scores: policy.Scores}})
}
