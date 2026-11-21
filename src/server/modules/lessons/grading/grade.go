// Package grading implements storage-independent authoritative FG04 grading.
package grading

import (
	"fmt"
	"math"

	"littlebird/server/modules/lessons/attempts"
)

const (
	OutcomeCorrect           = "correct"
	OutcomeIncorrectAnswered = "incorrect_answered"
	OutcomeUnanswered        = "unanswered"
)

func Grade(attemptID string, manifest attempts.Manifest, saved []attempts.Answer) (attempts.Result, error) {
	if attemptID == "" || len(manifest.Groups) == 0 {
		return attempts.Result{}, fmt.Errorf("attempt and nonempty membership are required")
	}
	answers := map[string]string{}
	for _, answer := range saved {
		if answer.QuestionID == "" || answer.SelectedOptionID == "" {
			return attempts.Result{}, fmt.Errorf("saved answer is incomplete")
		}
		if _, exists := answers[answer.QuestionID]; exists {
			return attempts.Result{}, fmt.Errorf("duplicate saved answer for %s", answer.QuestionID)
		}
		answers[answer.QuestionID] = answer.SelectedOptionID
	}
	result := attempts.Result{SchemaVersion: 1, AttemptID: attemptID, Feedback: []attempts.ItemFeedback{}}
	skillCounts := map[attempts.Skill]*counts{attempts.SkillListening: {}, attempts.SkillReading: {}}
	partCounts := map[int]*counts{}
	for part := 1; part <= 7; part++ {
		partCounts[part] = &counts{}
	}
	seenQuestions := map[string]bool{}
	for _, group := range manifest.Groups {
		if len(group.Questions) == 0 {
			return attempts.Result{}, fmt.Errorf("group %s is empty", group.ID)
		}
		for _, question := range group.Questions {
			if seenQuestions[question.ID] {
				return attempts.Result{}, fmt.Errorf("duplicate question %s", question.ID)
			}
			seenQuestions[question.ID] = true
			if question.CorrectOptionID == "" || len(question.Options) == 0 {
				return attempts.Result{}, fmt.Errorf("question %s has no key/options", question.ID)
			}
			if skillCounts[question.Skill] == nil || partCounts[question.ToeicPart] == nil {
				return attempts.Result{}, fmt.Errorf("question %s has invalid classification", question.ID)
			}
			validOptions := map[string]bool{}
			keyFound := false
			for _, option := range question.Options {
				if option.ID == "" || validOptions[option.ID] {
					return attempts.Result{}, fmt.Errorf("question %s has corrupt options", question.ID)
				}
				validOptions[option.ID] = true
				if option.ID == question.CorrectOptionID {
					keyFound = true
				}
			}
			if !keyFound {
				return attempts.Result{}, fmt.Errorf("question %s key is not in options", question.ID)
			}
			selected, answered := answers[question.ID]
			if answered && !validOptions[selected] {
				return attempts.Result{}, fmt.Errorf("question %s selection is not in options", question.ID)
			}
			outcome, correct := OutcomeUnanswered, false
			if answered {
				if selected == question.CorrectOptionID {
					outcome, correct = OutcomeCorrect, true
				} else {
					outcome = OutcomeIncorrectAnswered
				}
			}
			var selectedPtr *string
			if answered {
				value := selected
				selectedPtr = &value
			}
			feedback := attempts.ItemFeedback{
				QuestionID: question.ID, QuestionVersion: question.Version, GroupID: group.ID, GroupVersion: group.Version,
				Skill: question.Skill, ToeicPart: question.ToeicPart, SelectedOptionID: selectedPtr,
				CorrectOptionID: question.CorrectOptionID, IsCorrect: correct, Outcome: outcome,
				Explanation: question.Explanation, ReviewResourceRefs: append([]attempts.VersionRef(nil), question.ReviewResourceRefs...), Evidence: question.Evidence,
			}
			result.Feedback = append(result.Feedback, feedback)
			increment(skillCounts[question.Skill], outcome)
			increment(partCounts[question.ToeicPart], outcome)
		}
	}
	for questionID := range answers {
		if !seenQuestions[questionID] {
			return attempts.Result{}, fmt.Errorf("answer references foreign question %s", questionID)
		}
	}
	if len(result.Feedback) == 0 {
		return attempts.Result{}, fmt.Errorf("attempt has no questions")
	}
	overall := counts{}
	for _, item := range result.Feedback {
		increment(&overall, item.Outcome)
	}
	result.TotalCount, result.CorrectCount, result.IncorrectAnsweredCount, result.UnansweredCount = overall.total, overall.correct, overall.incorrect, overall.unanswered
	result.Accuracy = accuracy(overall.correct, overall.total)
	for _, skill := range []attempts.Skill{attempts.SkillListening, attempts.SkillReading} {
		result.SkillResults = append(result.SkillResults, categoryForSkill(skill, *skillCounts[skill]))
	}
	for part := 1; part <= 7; part++ {
		result.PartResults = append(result.PartResults, categoryForPart(part, *partCounts[part]))
	}
	return result, nil
}

type counts struct{ total, correct, incorrect, unanswered int }

func increment(c *counts, outcome string) {
	c.total++
	switch outcome {
	case OutcomeCorrect:
		c.correct++
	case OutcomeIncorrectAnswered:
		c.incorrect++
	case OutcomeUnanswered:
		c.unanswered++
	}
}
func accuracy(correct, total int) float64 {
	if total == 0 {
		return 0
	}
	return math.Round((float64(correct)*100/float64(total))*100) / 100
}

func categoryForSkill(skill attempts.Skill, c counts) attempts.CategoryResult {
	result := category(c)
	result.Skill = skill
	return result
}
func categoryForPart(part int, c counts) attempts.CategoryResult {
	result := category(c)
	result.ToeicPart = part
	return result
}
func category(c counts) attempts.CategoryResult {
	result := attempts.CategoryResult{AssessmentStatus: "not_assessed", TotalCount: c.total, CorrectCount: c.correct, IncorrectAnsweredCount: c.incorrect, UnansweredCount: c.unanswered}
	if c.total > 0 {
		value := accuracy(c.correct, c.total)
		result.AssessmentStatus = "assessed"
		result.Accuracy = &value
	}
	return result
}
