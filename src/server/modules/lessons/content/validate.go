// Package content validates the privileged immutable descriptors consumed from FG02.
package content

import (
	"fmt"
	"strings"

	"littlebird/server/modules/lessons/attempts"
)

type Issue struct {
	Path    string `json:"path"`
	Message string `json:"message"`
}

type ValidationError struct{ Issues []Issue }

func (e *ValidationError) Error() string                 { return "invalid lesson content" }
func (e *ValidationError) ValidationIssues() []Issue     { return append([]Issue(nil), e.Issues...) }
func (e *ValidationError) ValidationIssuesPresent() bool { return len(e.Issues) > 0 }

// ValidateGroup checks a standalone bank group without inventing a lesson envelope.
func ValidateGroup(group attempts.Group) error {
	var issues []Issue
	validateGroup(group, "group", func(path, message string) {
		issues = append(issues, Issue{Path: path, Message: message})
	})
	if len(issues) != 0 {
		return &ValidationError{Issues: issues}
	}
	return nil
}

func ValidateLesson(lesson attempts.Lesson) error {
	issues := []Issue{}
	add := func(path, message string) { issues = append(issues, Issue{Path: path, Message: message}) }
	if strings.TrimSpace(lesson.ID) == "" || lesson.Version < 1 {
		add("lesson", "id and positive version are required")
	}
	if strings.TrimSpace(lesson.Title) == "" {
		add("title", "title is required")
	}
	if !lesson.Published {
		add("published", "lesson is unavailable for a new attempt")
	}
	if len(lesson.Groups) == 0 {
		add("groups", "at least one complete group is required")
	}

	groupIDs, groupPositions := map[string]bool{}, map[int]bool{}
	for gi, group := range lesson.Groups {
		path := fmt.Sprintf("groups[%d]", gi)
		validateGroup(group, path, add)
		key := fmt.Sprintf("%s@%d", group.ID, group.Version)
		if groupIDs[key] {
			add(path, "group identity/version must be unique")
		}
		groupIDs[key] = true
		if groupPositions[group.Position] {
			add(path+".position", "group position must be unique")
		}
		groupPositions[group.Position] = true
	}
	if len(issues) > 0 {
		return &ValidationError{Issues: issues}
	}
	return nil
}

func validateGroup(group attempts.Group, path string, add func(string, string)) {
	expectedFormat, expectedSkill, ok := classification(group.ToeicPart, group.Format)
	if strings.TrimSpace(group.ID) == "" || group.Version < 1 {
		add(path, "id and positive version are required")
	}
	if group.Position < 1 {
		add(path+".position", "position must be positive")
	}
	if !ok || expectedFormat != group.Format {
		add(path+".format", "format is not valid for the TOEIC part")
	}
	if group.Convention != attempts.ConventionStandard && group.Convention != attempts.ConventionSubset {
		add(path+".convention", "convention must be standard or instructional_subset")
	}
	if group.Convention == attempts.ConventionSubset && (group.SourceGroup == nil || group.SourceGroup.ID == "" || group.SourceGroup.Version < 1) {
		add(path+".sourceGroup", "instructional subsets require an original group/version")
	}
	if group.Convention == attempts.ConventionStandard && group.SourceGroup != nil {
		add(path+".sourceGroup", "standard groups cannot declare a source subset")
	}
	if len(group.Questions) == 0 {
		add(path+".questions", "group must contain questions")
	}
	if group.Convention == attempts.ConventionStandard {
		expected := standardQuestionCount(group.ToeicPart)
		if expected > 0 && len(group.Questions) != expected {
			add(path+".questions", fmt.Sprintf("standard Part %d group requires %d questions", group.ToeicPart, expected))
		}
	}
	if group.Format == attempts.FormatConversation && group.SpeakerCount != 2 && group.SpeakerCount != 3 {
		add(path+".speakerCount", "conversation requires two or three speakers")
	}

	resourceIDs, resourcePositions := map[string]bool{}, map[int]bool{}
	kinds := map[attempts.ResourceKind]int{}
	for ri, resource := range group.Resources {
		rp := fmt.Sprintf("%s.resources[%d]", path, ri)
		if resource.ID == "" || resource.Version < 1 || resource.Position < 1 {
			add(rp, "id, positive version and positive position are required")
		}
		key := fmt.Sprintf("%s@%d", resource.ID, resource.Version)
		if resourceIDs[key] {
			add(rp, "resource identity/version must be unique")
		}
		resourceIDs[key] = true
		if resourcePositions[resource.Position] {
			add(rp+".position", "resource position must be unique")
		}
		resourcePositions[resource.Position] = true
		if resource.Role == "" || resource.AccessRef == "" || !resource.Available {
			add(rp, "role, access reference and readiness are required")
		}
		if resource.Review.Source == "" || resource.Review.RightsBasis == "" || resource.Review.EducationalRef == "" {
			add(rp+".review", "source, rights basis and educational review reference are required")
		}
		kinds[resource.Kind]++
	}
	validateRequiredResources(group, kinds, path, add)

	questionIDs, questionPositions, blanks := map[string]bool{}, map[int]bool{}, map[string]bool{}
	for qi, question := range group.Questions {
		qp := fmt.Sprintf("%s.questions[%d]", path, qi)
		validateQuestion(question, group, expectedSkill, resourceIDs, qp, add)
		key := fmt.Sprintf("%s@%d", question.ID, question.Version)
		if questionIDs[key] {
			add(qp, "question identity/version must be unique")
		}
		questionIDs[key] = true
		if questionPositions[question.Position] {
			add(qp+".position", "question position must be unique")
		}
		questionPositions[question.Position] = true
		if question.BlankRef != "" {
			if blanks[question.BlankRef] {
				add(qp+".blankRef", "blank must map to exactly one question")
			}
			blanks[question.BlankRef] = true
		}
	}
	if group.Format == attempts.FormatTextCompletion && group.Convention == attempts.ConventionStandard && len(blanks) != 4 {
		add(path+".questions", "standard Part 6 requires four distinct blank mappings")
	}
}

func validateQuestion(q attempts.Question, group attempts.Group, expectedSkill attempts.Skill, resources map[string]bool, path string, add func(string, string)) {
	if q.ID == "" || q.Version < 1 || q.Position < 1 {
		add(path, "id, positive version and positive position are required")
	}
	if q.GroupID != group.ID || q.ToeicPart != group.ToeicPart || q.Format != group.Format || q.Skill != expectedSkill {
		add(path, "question classification must match its group and Part skill")
	}
	if q.AnswerType != attempts.AnswerSingleChoice {
		add(path+".answerType", "only SINGLE_CHOICE is supported")
	}
	if _, ok := attempts.DefinitionForLevel(q.Level); !ok {
		add(path+".level", "level must be between 1 and 10")
	}
	if strings.TrimSpace(q.Topic) == "" || len(q.SkillTags) == 0 {
		add(path, "topic and at least one skill tag are required")
	}
	if group.ToeicPart >= 3 && strings.TrimSpace(q.Prompt) == "" {
		add(path+".prompt", "Parts 3-7 require a textual prompt")
	}
	if (group.ToeicPart == 5 || group.ToeicPart == 6) && q.BlankRef == "" {
		add(path+".blankRef", "completion questions require a blank mapping")
	}
	if q.Explanation == "" {
		add(path+".explanation", "an original explanation is required")
	}
	expectedOptions := 4
	if group.ToeicPart == 2 || (group.ToeicPart == 5 && group.LegacyFlatPart5 && len(q.Options) == 3) {
		expectedOptions = 3
	}
	if len(q.Options) != expectedOptions {
		add(path+".options", fmt.Sprintf("Part %d requires %d options", group.ToeicPart, expectedOptions))
	}
	seenIDs, seenText := map[string]bool{}, map[string]bool{}
	labels := []string{"A", "B", "C", "D"}
	keyFound := false
	for i, option := range q.Options {
		op := fmt.Sprintf("%s.options[%d]", path, i)
		if i >= len(labels) || option.Label != labels[i] {
			add(op+".label", "options must use ordered labels A-C or A-D")
		}
		if option.ID == "" || seenIDs[option.ID] {
			add(op+".id", "option id must be nonempty and unique")
		}
		seenIDs[option.ID] = true
		text := strings.ToLower(strings.TrimSpace(option.Text))
		if text == "" || seenText[text] {
			add(op+".text", "protected/or visible option text must be nonempty and distinct")
		}
		seenText[text] = true
		if option.ID == q.CorrectOptionID {
			keyFound = true
		}
	}
	if !keyFound {
		add(path+".correctOptionId", "key must identify one option from the same question version")
	}
	for i, ref := range q.ResourceRefs {
		if !resources[fmt.Sprintf("%s@%d", ref.ID, ref.Version)] {
			add(fmt.Sprintf("%s.resourceRefs[%d]", path, i), "resource must belong to the same group/version manifest")
		}
	}
	if len(q.InsertionPositions) > 0 {
		if group.ToeicPart != 7 || len(q.InsertionPositions) != 4 {
			add(path+".insertionPositions", "Part 7 insertion requires exactly four positions")
		}
		seen := map[string]bool{}
		for _, marker := range q.InsertionPositions {
			marker = strings.TrimSpace(marker)
			if marker == "" || seen[marker] {
				add(path+".insertionPositions", "insertion positions must be nonempty and distinct")
			}
			seen[marker] = true
		}
	}
}

func classification(part int, format attempts.Format) (attempts.Format, attempts.Skill, bool) {
	m := map[int]struct {
		format attempts.Format
		skill  attempts.Skill
	}{
		1: {attempts.FormatPhotoDescription, attempts.SkillListening},
		2: {attempts.FormatQuestionResponse, attempts.SkillListening},
		3: {attempts.FormatConversation, attempts.SkillListening},
		4: {attempts.FormatShortTalk, attempts.SkillListening},
		5: {attempts.FormatSentenceCompletion, attempts.SkillReading},
		6: {attempts.FormatTextCompletion, attempts.SkillReading},
	}
	if part == 7 {
		ok := format == attempts.FormatSinglePassage || format == attempts.FormatDoublePassage || format == attempts.FormatTriplePassage
		return format, attempts.SkillReading, ok
	}
	v, ok := m[part]
	return v.format, v.skill, ok && v.format == format
}

func standardQuestionCount(part int) int {
	switch part {
	case 1, 2, 5:
		return 1
	case 3, 4:
		return 3
	case 6:
		return 4
	default:
		return 0
	}
}

func validateRequiredResources(group attempts.Group, kinds map[attempts.ResourceKind]int, path string, add func(string, string)) {
	require := func(kind attempts.ResourceKind, count int) {
		if kinds[kind] != count {
			add(path+".resources", fmt.Sprintf("format requires exactly %d %s resource(s)", count, kind))
		}
	}
	switch group.Format {
	case attempts.FormatPhotoDescription:
		require(attempts.ResourcePhoto, 1)
		require(attempts.ResourceAudio, 1)
	case attempts.FormatQuestionResponse, attempts.FormatConversation, attempts.FormatShortTalk:
		require(attempts.ResourceAudio, 1)
	case attempts.FormatTextCompletion:
		if kinds[attempts.ResourcePassage]+kinds[attempts.ResourceDocument] != 1 {
			add(path+".resources", "Part 6 requires one passage/document")
		}
	case attempts.FormatSinglePassage, attempts.FormatDoublePassage, attempts.FormatTriplePassage:
		expected := map[attempts.Format]int{attempts.FormatSinglePassage: 1, attempts.FormatDoublePassage: 2, attempts.FormatTriplePassage: 3}[group.Format]
		if kinds[attempts.ResourcePassage]+kinds[attempts.ResourceDocument] != expected {
			add(path+".resources", fmt.Sprintf("Part 7 format requires %d ordered documents", expected))
		}
	}
}
