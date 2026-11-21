// Package testsupport contains deterministic server-only FG04 fixtures. Protected keys,
// transcripts and spoken options in this package must never be compiled into frontend assets.
package testsupport

import (
	"fmt"
	"time"

	"littlebird/server/modules/lessons/attempts"
)

var fixtureTime = time.Date(2026, 11, 18, 0, 0, 0, 0, time.UTC)

// ExpandedLesson is the ten-group, 22-question FG04 structural fixture.
func ExpandedLesson() attempts.Lesson {
	specs := []struct {
		part     int
		format   attempts.Format
		count    int
		speakers int
	}{
		{1, attempts.FormatPhotoDescription, 1, 0},
		{2, attempts.FormatQuestionResponse, 1, 0},
		{3, attempts.FormatConversation, 3, 2},
		{3, attempts.FormatConversation, 3, 3},
		{4, attempts.FormatShortTalk, 3, 0},
		{5, attempts.FormatSentenceCompletion, 1, 0},
		{6, attempts.FormatTextCompletion, 4, 0},
		{7, attempts.FormatSinglePassage, 2, 0},
		{7, attempts.FormatDoublePassage, 2, 0},
		{7, attempts.FormatTriplePassage, 2, 0},
	}
	lesson := attempts.Lesson{
		VersionRef: attempts.VersionRef{ID: "fg04-expanded-lesson", Version: 1},
		Title:      "FG04 all-format original fixture", Description: "Project-authored structural test content.",
		Published: true, CreatedAt: fixtureTime,
	}
	for i, spec := range specs {
		lesson.Groups = append(lesson.Groups, fixtureGroup(i+1, spec.part, spec.format, spec.count, spec.speakers))
	}
	return lesson
}

// DiagnosticBaseline preserves FG03's separate two-lesson/six-question sample.
func DiagnosticBaseline() []attempts.Lesson {
	listening := attempts.Lesson{
		VersionRef: attempts.VersionRef{ID: "fg03-listening-baseline", Version: 1},
		Title:      "FG03 listening baseline", Published: true, CreatedAt: fixtureTime,
		Groups: []attempts.Group{fixtureGroup(1, 3, attempts.FormatConversation, 3, 2)},
	}
	reading := attempts.Lesson{
		VersionRef: attempts.VersionRef{ID: "fg03-reading-baseline", Version: 1},
		Title:      "FG03 reading baseline", Published: true, CreatedAt: fixtureTime.Add(time.Second),
		Groups: []attempts.Group{fixtureGroup(1, 7, attempts.FormatSinglePassage, 3, 0)},
	}
	return []attempts.Lesson{listening, reading}
}

// InvalidLessons returns named negative descriptors. Each value is independent.
func InvalidLessons() map[string]attempts.Lesson {
	base := ExpandedLesson()
	result := map[string]attempts.Lesson{}
	add := func(name string, edit func(*attempts.Lesson)) {
		copy := cloneLesson(base)
		edit(&copy)
		result[name] = copy
	}
	add("wrong-option-count", func(l *attempts.Lesson) { l.Groups[1].Questions[0].Options = l.Groups[1].Questions[0].Options[:2] })
	add("foreign-key", func(l *attempts.Lesson) { l.Groups[0].Questions[0].CorrectOptionID = "another-question-option" })
	add("duplicate-option", func(l *attempts.Lesson) {
		l.Groups[0].Questions[0].Options[1].Text = l.Groups[0].Questions[0].Options[0].Text
	})
	add("partial-group", func(l *attempts.Lesson) { l.Groups[2].Questions = l.Groups[2].Questions[:2] })
	add("missing-resource", func(l *attempts.Lesson) { l.Groups[4].Resources = nil })
	add("unavailable-resource", func(l *attempts.Lesson) { l.Groups[0].Resources[0].Available = false })
	add("duplicate-blank", func(l *attempts.Lesson) { l.Groups[6].Questions[1].BlankRef = l.Groups[6].Questions[0].BlankRef })
	add("invalid-insertion", func(l *attempts.Lesson) {
		l.Groups[7].Questions[0].InsertionPositions = []string{"I", "I", "III", "IV"}
	})
	add("missing-rights", func(l *attempts.Lesson) { l.Groups[0].Resources[0].Review.RightsBasis = "" })
	add("missing-review", func(l *attempts.Lesson) { l.Groups[0].Resources[0].Review.EducationalRef = "" })
	return result
}

func fixtureGroup(position, part int, format attempts.Format, questionCount, speakerCount int) attempts.Group {
	groupID := fmt.Sprintf("fixture-g%02d-%s", position, format)
	group := attempts.Group{
		VersionRef: attempts.VersionRef{ID: groupID, Version: 1}, ToeicPart: part, Format: format,
		Convention: attempts.ConventionStandard, Position: position, SpeakerCount: speakerCount,
		Instructions: "Choose the best answer.", Resources: fixtureResources(groupID, format),
	}
	for i := 1; i <= questionCount; i++ {
		questionID := fmt.Sprintf("%s-q%d", groupID, i)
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
			options = append(options, attempts.Option{
				ID: fmt.Sprintf("%s-o%d", questionID, oi+1), Label: string(rune('A' + oi)),
				Text: fmt.Sprintf("Original protected or visible choice %d for %s", oi+1, questionID),
			})
		}
		refs := make([]attempts.VersionRef, 0, len(group.Resources))
		for _, resource := range group.Resources {
			refs = append(refs, resource.VersionRef)
		}
		question := attempts.Question{
			VersionRef: attempts.VersionRef{ID: questionID, Version: 1}, GroupID: groupID, Position: i,
			Skill: skill, ToeicPart: part, Format: format, AnswerType: attempts.AnswerSingleChoice,
			Level: fixtureLevel(part, format, i), Topic: "workplace communication",
			SkillTags: []string{fixtureSkillTag(part, i)}, Options: options, CorrectOptionID: options[0].ID,
			Explanation: "The first choice matches the project-authored fixture context.", ResourceRefs: refs,
		}
		if part <= 2 {
			question.SpokenPrompt = "Protected project-authored spoken prompt."
			question.Transcript = "Protected project-authored transcript."
		} else {
			question.Prompt = fmt.Sprintf("Project-authored question %d?", i)
			if part <= 4 {
				question.Transcript = "Protected project-authored transcript."
			}
		}
		if part == 5 || part == 6 {
			question.BlankRef = fmt.Sprintf("%s-blank-%d", groupID, i)
		}
		if part == 7 && i == 1 {
			question.InsertionPositions = []string{"I", "II", "III", "IV"}
		}
		group.Questions = append(group.Questions, question)
	}
	return group
}

func fixtureLevel(part int, format attempts.Format, question int) attempts.QuestionLevel {
	switch {
	case part == 1:
		return attempts.LevelStreetKid
	case part == 2:
		return attempts.LevelMercenary
	case part == 3 || part == 4:
		return attempts.LevelSolo
	case part == 5 && question == 1:
		return attempts.LevelNewArrival
	case part == 6:
		return attempts.LevelAfterlifeRegular
	case format == attempts.FormatSinglePassage:
		return attempts.LevelNetrunner
	default:
		return attempts.LevelEliteMerc
	}
}

func fixtureResources(groupID string, format attempts.Format) []attempts.Resource {
	newResource := func(suffix string, kind attempts.ResourceKind, position int) attempts.Resource {
		id := groupID + "-" + suffix
		return attempts.Resource{
			VersionRef: attempts.VersionRef{ID: id, Version: 1}, Kind: kind, Role: suffix,
			Position: position, AccessRef: "/fg04dev/resources/" + id, Available: true,
			Review: attempts.ReviewRecord{Source: "project-authored fixture", RightsBasis: "project-authored", EducationalRef: "fixture-review-pending-human-approval"},
			Body:   "Server-only project-authored fixture resource.",
		}
	}
	switch format {
	case attempts.FormatPhotoDescription:
		return []attempts.Resource{newResource("photo", attempts.ResourcePhoto, 1), newResource("audio", attempts.ResourceAudio, 2)}
	case attempts.FormatQuestionResponse, attempts.FormatConversation, attempts.FormatShortTalk:
		resources := []attempts.Resource{newResource("audio", attempts.ResourceAudio, 1)}
		if format == attempts.FormatConversation || format == attempts.FormatShortTalk {
			resources = append(resources, newResource("graphic", attempts.ResourceGraphic, 2))
		}
		return resources
	case attempts.FormatTextCompletion:
		return []attempts.Resource{newResource("passage", attempts.ResourcePassage, 1)}
	case attempts.FormatSinglePassage:
		return []attempts.Resource{newResource("document-1", attempts.ResourceDocument, 1)}
	case attempts.FormatDoublePassage:
		return []attempts.Resource{newResource("document-1", attempts.ResourceDocument, 1), newResource("document-2", attempts.ResourceDocument, 2)}
	case attempts.FormatTriplePassage:
		return []attempts.Resource{newResource("document-1", attempts.ResourceDocument, 1), newResource("document-2", attempts.ResourceDocument, 2), newResource("document-3", attempts.ResourceDocument, 3)}
	default:
		return nil
	}
}

func fixtureSkillTag(part, question int) string {
	tags := map[int][]string{
		1: {"detail"}, 2: {"appropriate-response"}, 3: {"detail", "main-idea", "inference"},
		4: {"purpose", "detail", "intention"}, 5: {"grammar"},
		6: {"vocabulary", "grammar", "cohesion", "sentence-insertion"},
		7: {"main-idea", "cross-passage"},
	}
	values := tags[part]
	return values[(question-1)%len(values)]
}

func cloneLesson(source attempts.Lesson) attempts.Lesson {
	copy := source
	copy.Groups = append([]attempts.Group(nil), source.Groups...)
	for gi := range copy.Groups {
		copy.Groups[gi].Resources = append([]attempts.Resource(nil), source.Groups[gi].Resources...)
		copy.Groups[gi].Questions = append([]attempts.Question(nil), source.Groups[gi].Questions...)
		for qi := range copy.Groups[gi].Questions {
			q := &copy.Groups[gi].Questions[qi]
			original := source.Groups[gi].Questions[qi]
			q.Options = append([]attempts.Option(nil), original.Options...)
			q.SkillTags = append([]string(nil), original.SkillTags...)
			q.ResourceRefs = append([]attempts.VersionRef(nil), original.ResourceRefs...)
			q.InsertionPositions = append([]string(nil), original.InsertionPositions...)
		}
	}
	return copy
}
