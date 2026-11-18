package testsupport

import (
	"testing"

	lessoncontent "littlebird/server/modules/lessons/content"
)

func TestExpandedLessonCoversTenGroupsAndTwentyTwoQuestions(t *testing.T) {
	lesson := ExpandedLesson()
	if len(lesson.Groups) != 10 {
		t.Fatalf("groups = %d, want 10", len(lesson.Groups))
	}
	questions := 0
	formats := map[string]bool{}
	speakers := map[int]bool{}
	for _, group := range lesson.Groups {
		questions += len(group.Questions)
		formats[string(group.Format)] = true
		if group.ToeicPart == 3 {
			speakers[group.SpeakerCount] = true
		}
	}
	if questions != 22 {
		t.Fatalf("questions = %d, want 22", questions)
	}
	if len(formats) != 9 {
		t.Fatalf("formats = %d, want 9", len(formats))
	}
	if !speakers[2] || !speakers[3] {
		t.Fatalf("Part 3 speaker coverage = %#v", speakers)
	}
	if err := lessoncontent.ValidateLesson(lesson); err != nil {
		t.Fatalf("expanded fixture invalid: %v", err)
	}
}

func TestDiagnosticBaselineRemainsSeparateSixQuestionFixture(t *testing.T) {
	lessons := DiagnosticBaseline()
	if len(lessons) != 2 {
		t.Fatalf("lessons = %d, want 2", len(lessons))
	}
	questions := 0
	for _, lesson := range lessons {
		if err := lessoncontent.ValidateLesson(lesson); err != nil {
			t.Fatalf("baseline fixture invalid: %v", err)
		}
		for _, group := range lesson.Groups {
			questions += len(group.Questions)
		}
	}
	if questions != 6 {
		t.Fatalf("questions = %d, want 6", questions)
	}
}

func TestEveryNamedInvalidFixtureFailsValidation(t *testing.T) {
	for name, lesson := range InvalidLessons() {
		t.Run(name, func(t *testing.T) {
			if err := lessoncontent.ValidateLesson(lesson); err == nil {
				t.Fatal("invalid fixture passed validation")
			}
		})
	}
}
