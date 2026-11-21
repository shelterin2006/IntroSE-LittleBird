package content_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"littlebird/server/modules/lessons/attempts"
	lessoncontent "littlebird/server/modules/lessons/content"
)

func TestValidateLesson_AllNineFormats(t *testing.T) {
	formats := []struct {
		part   int
		format attempts.Format
	}{
		{1, attempts.FormatPhotoDescription},
		{2, attempts.FormatQuestionResponse},
		{3, attempts.FormatConversation},
		{4, attempts.FormatShortTalk},
		{5, attempts.FormatSentenceCompletion},
		{6, attempts.FormatTextCompletion},
		{7, attempts.FormatSinglePassage},
		{7, attempts.FormatDoublePassage},
		{7, attempts.FormatTriplePassage},
	}
	for _, tc := range formats {
		t.Run(string(tc.format), func(t *testing.T) {
			lesson := validLesson(validGroup(tc.part, tc.format))
			if err := lessoncontent.ValidateLesson(lesson); err != nil {
				t.Fatalf("ValidateLesson() error = %v; issues = %#v", err, validationIssues(err))
			}
		})
	}
}

func TestValidateLesson_AcceptsEveryQuestionLevel(t *testing.T) {
	for level := attempts.LevelNewArrival; level <= attempts.LevelNightCityLegend; level++ {
		t.Run(fmt.Sprintf("Lv%d", level), func(t *testing.T) {
			lesson := validLesson(validGroup(5, attempts.FormatSentenceCompletion))
			lesson.Groups[0].Questions[0].Level = level
			if err := lessoncontent.ValidateLesson(lesson); err != nil {
				t.Fatalf("level %d rejected: %v", level, err)
			}
		})
	}
}

func TestValidateLesson_RejectsStructuralViolations(t *testing.T) {
	tests := []struct {
		name string
		edit func(*attempts.Lesson)
		path string
	}{
		{"part 2 needs three options", func(l *attempts.Lesson) {
			l.Groups[0].Questions[0].Options = append(l.Groups[0].Questions[0].Options, attempts.Option{ID: "extra", Label: "D", Text: "extra"})
		}, "options"},
		{"duplicate protected spoken option", func(l *attempts.Lesson) {
			l.Groups[0].Questions[0].Options[1].Text = l.Groups[0].Questions[0].Options[0].Text
		}, "text"},
		{"foreign key", func(l *attempts.Lesson) { l.Groups[0].Questions[0].CorrectOptionID = "foreign" }, "correctOptionId"},
		{"unavailable resource", func(l *attempts.Lesson) { l.Groups[0].Resources[0].Available = false }, "resources"},
		{"missing rights review", func(l *attempts.Lesson) { l.Groups[0].Resources[0].Review.RightsBasis = "" }, "review"},
		{"part 6 duplicate blank", func(l *attempts.Lesson) { l.Groups[0].Questions[1].BlankRef = l.Groups[0].Questions[0].BlankRef }, "blankRef"},
		{"invalid insertion markers", func(l *attempts.Lesson) {
			q := &l.Groups[0].Questions[0]
			q.InsertionPositions = []string{"I", "I", "III", "IV"}
		}, "insertionPositions"},
		{"subset needs source", func(l *attempts.Lesson) {
			l.Groups[0].Convention = attempts.ConventionSubset
			l.Groups[0].SourceGroup = nil
		}, "sourceGroup"},
		{"classification mismatch", func(l *attempts.Lesson) { l.Groups[0].Questions[0].Skill = attempts.SkillReading }, "questions"},
		{"invalid question level", func(l *attempts.Lesson) { l.Groups[0].Questions[0].Level = 11 }, "level"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var group attempts.Group
			switch tc.name {
			case "part 6 duplicate blank":
				group = validGroup(6, attempts.FormatTextCompletion)
			case "invalid insertion markers":
				group = validGroup(7, attempts.FormatSinglePassage)
				group.Questions[0].InsertionPositions = []string{"I", "II", "III", "IV"}
			default:
				group = validGroup(2, attempts.FormatQuestionResponse)
			}
			lesson := validLesson(group)
			tc.edit(&lesson)
			err := lessoncontent.ValidateLesson(lesson)
			if err == nil {
				t.Fatal("ValidateLesson() unexpectedly succeeded")
			}
			issues := validationIssues(err)
			found := false
			for _, issue := range issues {
				if contains(issue.Path, tc.path) {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("issues %#v do not contain path %q", issues, tc.path)
			}
		})
	}
}

func validationIssues(err error) []lessoncontent.Issue {
	var validation *lessoncontent.ValidationError
	if errors.As(err, &validation) {
		return validation.Issues
	}
	return nil
}

func contains(value, fragment string) bool {
	for i := 0; i+len(fragment) <= len(value); i++ {
		if value[i:i+len(fragment)] == fragment {
			return true
		}
	}
	return false
}

func validLesson(group attempts.Group) attempts.Lesson {
	return attempts.Lesson{
		VersionRef: attempts.VersionRef{ID: "lesson-1", Version: 1},
		Title:      "Fixture lesson", Description: "Original test content", Published: true,
		CreatedAt: time.Date(2026, 11, 18, 0, 0, 0, 0, time.UTC), Groups: []attempts.Group{group},
	}
}

func validGroup(part int, format attempts.Format) attempts.Group {
	groupID := fmt.Sprintf("group-%d-%s", part, format)
	group := attempts.Group{
		VersionRef: attempts.VersionRef{ID: groupID, Version: 1}, ToeicPart: part, Format: format,
		Convention: attempts.ConventionStandard, Position: 1, Instructions: "Choose the best answer.",
	}
	if format == attempts.FormatConversation {
		group.SpeakerCount = 2
	}
	group.Resources = validResources(format)
	count := 1
	if part == 3 || part == 4 {
		count = 3
	}
	if part == 6 {
		count = 4
	}
	for i := 1; i <= count; i++ {
		questionID := fmt.Sprintf("question-%d", i)
		skill := attempts.SkillReading
		if part <= 4 {
			skill = attempts.SkillListening
		}
		optionCount := 4
		if part == 2 {
			optionCount = 3
		}
		options := make([]attempts.Option, 0, optionCount)
		for oi := 0; oi < optionCount; oi++ {
			options = append(options, attempts.Option{ID: fmt.Sprintf("%s-option-%d", questionID, oi), Label: string(rune('A' + oi)), Text: fmt.Sprintf("Original option %d for question %d", oi+1, i)})
		}
		refs := make([]attempts.VersionRef, 0, len(group.Resources))
		for _, resource := range group.Resources {
			refs = append(refs, resource.VersionRef)
		}
		question := attempts.Question{
			VersionRef: attempts.VersionRef{ID: questionID, Version: 1}, GroupID: groupID, Position: i,
			Skill: skill, ToeicPart: part, Format: format, AnswerType: attempts.AnswerSingleChoice,
			Level: attempts.LevelNetrunner, Topic: "workplace", SkillTags: []string{"detail"},
			Options: options, CorrectOptionID: options[0].ID, Explanation: "The first option matches the original fixture.",
			ResourceRefs: refs,
		}
		if part >= 3 {
			question.Prompt = fmt.Sprintf("Question %d?", i)
		}
		if part == 5 || part == 6 {
			question.BlankRef = fmt.Sprintf("blank-%d", i)
		}
		group.Questions = append(group.Questions, question)
	}
	return group
}

func validResources(format attempts.Format) []attempts.Resource {
	resource := func(id string, kind attempts.ResourceKind, position int) attempts.Resource {
		return attempts.Resource{
			VersionRef: attempts.VersionRef{ID: id, Version: 1}, Kind: kind, Role: string(kind), Position: position,
			AccessRef: "/fixtures/" + id, Available: true,
			Review: attempts.ReviewRecord{Source: "original fixture", RightsBasis: "project-authored", EducationalRef: "review-pending-fixture"},
		}
	}
	switch format {
	case attempts.FormatPhotoDescription:
		return []attempts.Resource{resource("photo", attempts.ResourcePhoto, 1), resource("audio", attempts.ResourceAudio, 2)}
	case attempts.FormatQuestionResponse, attempts.FormatConversation, attempts.FormatShortTalk:
		return []attempts.Resource{resource("audio", attempts.ResourceAudio, 1)}
	case attempts.FormatTextCompletion:
		return []attempts.Resource{resource("passage", attempts.ResourcePassage, 1)}
	case attempts.FormatSinglePassage:
		return []attempts.Resource{resource("passage-1", attempts.ResourcePassage, 1)}
	case attempts.FormatDoublePassage:
		return []attempts.Resource{resource("passage-1", attempts.ResourcePassage, 1), resource("passage-2", attempts.ResourcePassage, 2)}
	case attempts.FormatTriplePassage:
		return []attempts.Resource{resource("passage-1", attempts.ResourcePassage, 1), resource("passage-2", attempts.ResourcePassage, 2), resource("passage-3", attempts.ResourcePassage, 3)}
	default:
		return nil
	}
}
