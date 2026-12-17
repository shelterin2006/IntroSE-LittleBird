package content

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Field bounds from data-model.md.
const (
	maxSlug        = 100
	maxTitle       = 200
	maxDescription = 4000
	maxPrompt      = 20000
	maxPassage     = 20000
	maxExplanation = 10000
	maxOptionText  = 2000
	minOptions     = 3
	maxOptions     = 4
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// optionLabels are the only allowed labels, in order: 3 options use A–C, 4 options use A–D.
var optionLabels = []string{"A", "B", "C", "D"}

func checkText(fe FieldErrors, field, value string, required bool, max int) {
	if required && strings.TrimSpace(value) == "" {
		fe[field] = "This field is required"
		return
	}
	if utf8.RuneCountInString(value) > max {
		fe[field] = fmt.Sprintf("Must be at most %d characters", max)
	}
}

func checkSlug(fe FieldErrors, slug string) {
	switch {
	case slug == "":
		fe["slug"] = "This field is required"
	case len(slug) > maxSlug:
		fe["slug"] = fmt.Sprintf("Must be at most %d characters", maxSlug)
	case !slugPattern.MatchString(slug):
		fe["slug"] = "Use lowercase letters, digits and single hyphens, e.g. reading-part5-basics"
	}
}

func checkPart(fe FieldErrors, part int) {
	if part < 1 || part > 7 {
		fe["toeicPart"] = "Choose a TOEIC part from 1 to 7"
	}
}

func checkSkill(fe FieldErrors, skill string) {
	if skill != SkillListening && skill != SkillReading {
		fe["skill"] = "Choose listening or reading"
	}
}

// normalizeLessonCreate trims identifiers and titles in place.
func normalizeLessonCreate(in *LessonCreate) {
	in.Slug = strings.TrimSpace(in.Slug)
	in.Title = strings.TrimSpace(in.Title)
	in.Skill = strings.TrimSpace(in.Skill)
}

// ValidateLessonCreate checks a new lesson. Skill/part consistency is checked at publication so a
// draft can be saved while it is being corrected.
func ValidateLessonCreate(in LessonCreate) FieldErrors {
	fe := FieldErrors{}
	checkSlug(fe, in.Slug)
	checkText(fe, "title", in.Title, true, maxTitle)
	checkText(fe, "description", in.Description, false, maxDescription)
	checkPart(fe, in.ToeicPart)
	checkSkill(fe, in.Skill)
	return fe
}

// applyLessonPatch validates the provided fields and applies them to l.
func applyLessonPatch(l *Lesson, in LessonPatch) FieldErrors {
	fe := FieldErrors{}
	if in.Slug != nil {
		l.Slug = strings.TrimSpace(*in.Slug)
		checkSlug(fe, l.Slug)
	}
	if in.Title != nil {
		l.Title = strings.TrimSpace(*in.Title)
		checkText(fe, "title", l.Title, true, maxTitle)
	}
	if in.Description != nil {
		l.Description = *in.Description
		checkText(fe, "description", l.Description, false, maxDescription)
	}
	if in.ToeicPart != nil {
		l.ToeicPart = *in.ToeicPart
		checkPart(fe, l.ToeicPart)
	}
	if in.Skill != nil {
		l.Skill = strings.TrimSpace(*in.Skill)
		checkSkill(fe, l.Skill)
	}
	return fe
}

func emptyToNil(s *string) *string {
	if s == nil || strings.TrimSpace(*s) == "" {
		return nil
	}
	return s
}

// normalizeQuestionWrite trims labels and option text, defaults the type and drops empty optionals.
func normalizeQuestionWrite(in *QuestionWrite) {
	if in.Type == "" {
		in.Type = TypeSingleChoice
	}
	for i := range in.Options {
		in.Options[i].Label = strings.ToUpper(strings.TrimSpace(in.Options[i].Label))
		in.Options[i].Text = strings.TrimSpace(in.Options[i].Text)
	}
	in.CorrectOptionLabel = strings.ToUpper(strings.TrimSpace(in.CorrectOptionLabel))
	if in.AudioURL != nil {
		trimmed := strings.TrimSpace(*in.AudioURL)
		in.AudioURL = &trimmed
	}
	in.AudioURL = emptyToNil(in.AudioURL)
	in.Passage = emptyToNil(in.Passage)
}

// ValidateQuestionWrite checks a complete question payload. Saved questions already satisfy the
// structural publication rules (3–4 options, one key, explanation), so drafts stay consistent.
func ValidateQuestionWrite(in QuestionWrite, audio AudioPolicy) FieldErrors {
	fe := FieldErrors{}
	for field, message := range ValidateQuestionMetadata(in.SourceNumber, in.DifficultyLevel, in.DifficultyStatus) {
		fe[field] = message
	}
	checkText(fe, "prompt", in.Prompt, true, maxPrompt)
	if in.Position < 1 {
		fe["position"] = "Position must be 1 or greater"
	}
	if in.Type != TypeSingleChoice {
		fe["type"] = "Only single_choice questions are supported"
	}

	if len(in.Options) < minOptions || len(in.Options) > maxOptions {
		fe["options"] = "Provide 3 or 4 options"
	} else {
		seenText := map[string]bool{}
		for i, o := range in.Options {
			if o.Label != optionLabels[i] {
				fe[fmt.Sprintf("options[%d].label", i)] = fmt.Sprintf("Option %d must be labeled %s", i+1, optionLabels[i])
			}
			textField := fmt.Sprintf("options[%d].text", i)
			checkText(fe, textField, o.Text, true, maxOptionText)
			if _, hasErr := fe[textField]; !hasErr {
				key := strings.ToLower(strings.TrimSpace(o.Text))
				if seenText[key] {
					fe[textField] = "Option text must be distinct"
				}
				seenText[key] = true
			}
		}
		found := false
		for _, o := range in.Options {
			if o.Label == in.CorrectOptionLabel {
				found = true
			}
		}
		if !found {
			fe["correctOptionLabel"] = "Choose the correct answer from this question's options"
		}
	}

	checkText(fe, "explanation", in.Explanation, true, maxExplanation)
	if in.Passage != nil {
		checkText(fe, "passage", *in.Passage, false, maxPassage)
	}
	if in.AudioURL != nil {
		if msg := audio.Check(*in.AudioURL); msg != "" {
			fe["audioUrl"] = msg
		}
	}
	return fe
}

// ValidatePublish checks the complete lesson against the publication rules. Question field paths use
// the question's index in position order, matching the "questions" array of the lesson detail.
func ValidatePublish(l Lesson, questions []Question, audio AudioPolicy) FieldErrors {
	fe := FieldErrors{}
	listening := l.ToeicPart >= 1 && l.ToeicPart <= 4
	switch {
	case listening && l.Skill != SkillListening:
		fe["skill"] = "Parts 1–4 must use the listening skill"
	case !listening && l.Skill != SkillReading:
		fe["skill"] = "Parts 5–7 must use the reading skill"
	}
	if len(questions) == 0 {
		fe["questions"] = "Add at least one question before publishing"
	}

	for i, q := range questions {
		prefix := fmt.Sprintf("questions[%d]", i)
		if len(q.Options) < minOptions || len(q.Options) > maxOptions {
			fe[prefix+".options"] = "Provide 3 or 4 options"
		}
		seen := map[string]bool{}
		keyFound := false
		for _, o := range q.Options {
			if seen[o.Label] {
				fe[prefix+".options"] = "Option labels must be unique"
			}
			seen[o.Label] = true
			if o.ID == q.CorrectOptionID {
				keyFound = true
			}
		}
		if !keyFound {
			fe[prefix+".correctOptionLabel"] = "Choose the correct answer"
		}
		if strings.TrimSpace(q.Explanation) == "" {
			fe[prefix+".explanation"] = "Add an explanation"
		}
		switch {
		case q.AudioURL == nil && listening:
			fe[prefix+".audioUrl"] = "Listening questions need audio"
		case q.AudioURL != nil:
			if msg := audio.Check(*q.AudioURL); msg != "" {
				fe[prefix+".audioUrl"] = msg
			}
		}
	}
	return fe
}
