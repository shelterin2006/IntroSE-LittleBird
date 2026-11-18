package grading_test

import (
	"testing"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/grading"
	"littlebird/server/modules/lessons/testsupport"
)

func TestGradeAllFormatsAndOutcomePatterns(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	manifest := attempts.Manifest{Kind: attempts.AttemptLesson, Target: lesson.VersionRef, Groups: lesson.Groups}
	questions := allQuestions(manifest)
	patterns := []struct {
		name                           string
		answers                        []attempts.Answer
		correct, incorrect, unanswered int
	}{
		{"all correct", answersFor(questions, func(q attempts.Question, _ int) string { return q.CorrectOptionID }), 22, 0, 0},
		{"all incorrect", answersFor(questions, func(q attempts.Question, _ int) string {
			if q.Options[0].ID == q.CorrectOptionID {
				return q.Options[1].ID
			}
			return q.Options[0].ID
		}), 0, 22, 0},
		{"all unanswered", nil, 0, 0, 22},
		{"mixed", answersFor(questions[:2], func(q attempts.Question, i int) string {
			if i == 0 {
				return q.CorrectOptionID
			}
			return q.Options[1].ID
		}), 1, 1, 20},
	}
	for _, tc := range patterns {
		t.Run(tc.name, func(t *testing.T) {
			result, err := grading.Grade("attempt", manifest, tc.answers)
			if err != nil {
				t.Fatal(err)
			}
			if result.TotalCount != 22 || result.CorrectCount != tc.correct || result.IncorrectAnsweredCount != tc.incorrect || result.UnansweredCount != tc.unanswered {
				t.Fatalf("counts=%#v", result)
			}
			if len(result.Feedback) != 22 || len(result.SkillResults) != 2 || len(result.PartResults) != 7 {
				t.Fatalf("result shape=%#v", result)
			}
			if result.CorrectCount+result.IncorrectAnsweredCount+result.UnansweredCount != result.TotalCount {
				t.Fatal("counts do not reconcile")
			}
		})
	}
}

func TestGradeNotAssessedAndAccuracyRounding(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	lesson.Groups = lesson.Groups[7:8]
	manifest := attempts.Manifest{Kind: attempts.AttemptLesson, Target: lesson.VersionRef, Groups: lesson.Groups}
	answers := []attempts.Answer{{QuestionID: lesson.Groups[0].Questions[0].ID, SelectedOptionID: lesson.Groups[0].Questions[0].CorrectOptionID}}
	result, err := grading.Grade("attempt", manifest, answers)
	if err != nil {
		t.Fatal(err)
	}
	if result.Accuracy != 50 {
		t.Fatalf("accuracy=%v", result.Accuracy)
	}
	if result.SkillResults[0].AssessmentStatus != "not_assessed" || result.SkillResults[0].Accuracy != nil {
		t.Fatalf("listening=%#v", result.SkillResults[0])
	}
	if result.PartResults[0].AssessmentStatus != "not_assessed" || result.PartResults[6].AssessmentStatus != "assessed" {
		t.Fatalf("parts=%#v", result.PartResults)
	}
}

func TestGradeRejectsCorruptMembershipAndSelections(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	manifest := attempts.Manifest{Kind: attempts.AttemptLesson, Target: lesson.VersionRef, Groups: lesson.Groups}
	tests := []struct {
		name string
		edit func(*attempts.Manifest) []attempts.Answer
	}{
		{"foreign answer", func(*attempts.Manifest) []attempts.Answer {
			return []attempts.Answer{{QuestionID: "foreign", SelectedOptionID: "x"}}
		}},
		{"foreign option", func(m *attempts.Manifest) []attempts.Answer {
			q := m.Groups[0].Questions[0]
			return []attempts.Answer{{QuestionID: q.ID, SelectedOptionID: "foreign"}}
		}},
		{"missing key", func(m *attempts.Manifest) []attempts.Answer {
			m.Groups[0].Questions[0].CorrectOptionID = ""
			return nil
		}},
		{"duplicate question", func(m *attempts.Manifest) []attempts.Answer {
			m.Groups[0].Questions = append(m.Groups[0].Questions, m.Groups[0].Questions[0])
			return nil
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			copy := manifest
			copy.Groups = append([]attempts.Group(nil), manifest.Groups...)
			copy.Groups[0].Questions = append([]attempts.Question(nil), manifest.Groups[0].Questions...)
			answers := tc.edit(&copy)
			if _, err := grading.Grade("attempt", copy, answers); err == nil {
				t.Fatal("corrupt input accepted")
			}
		})
	}
}

func TestLessonAndDiagnosticBaseGradesMatch(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	lessonManifest := attempts.Manifest{Kind: attempts.AttemptLesson, Target: lesson.VersionRef, Groups: lesson.Groups}
	diagnosticManifest := lessonManifest
	diagnosticManifest.Kind = attempts.AttemptDiagnostic
	answers := answersFor(allQuestions(lessonManifest)[:3], func(q attempts.Question, _ int) string { return q.CorrectOptionID })
	a, err := grading.Grade("same", lessonManifest, answers)
	if err != nil {
		t.Fatal(err)
	}
	b, err := grading.Grade("same", diagnosticManifest, answers)
	if err != nil {
		t.Fatal(err)
	}
	if a.CorrectCount != b.CorrectCount || a.UnansweredCount != b.UnansweredCount || a.Accuracy != b.Accuracy {
		t.Fatalf("lesson=%#v diagnostic=%#v", a, b)
	}
}

func allQuestions(manifest attempts.Manifest) []attempts.Question {
	var out []attempts.Question
	for _, group := range manifest.Groups {
		out = append(out, group.Questions...)
	}
	return out
}
func answersFor(questions []attempts.Question, selectOption func(attempts.Question, int) string) []attempts.Answer {
	out := make([]attempts.Answer, 0, len(questions))
	for i, q := range questions {
		out = append(out, attempts.Answer{QuestionID: q.ID, SelectedOptionID: selectOption(q, i)})
	}
	return out
}
