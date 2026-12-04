package nexus

import (
	"slices"
	"strings"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/content"
)

var pretestSlots = [...]struct {
	part  int
	level attempts.QuestionLevel
}{
	{1, attempts.LevelStreetKid}, {1, attempts.LevelStreetKid},
	{2, attempts.LevelMercenary}, {2, attempts.LevelMercenary},
	{3, attempts.LevelSolo}, {4, attempts.LevelSolo},
	{5, attempts.LevelAfterlifeRegular}, {5, attempts.LevelAfterlifeRegular},
	{6, attempts.LevelAfterlifeRegular}, {7, attempts.LevelNetrunner},
}

func selectPretestQuestion(source attempts.Group, ref groupSelection) (attempts.Group, error) {
	if source.Convention != attempts.ConventionStandard || len(ref.QuestionIDs) != 1 || ref.QuestionVersion < 1 {
		return attempts.Group{}, ErrInsufficientCoverage
	}
	for _, question := range source.Questions {
		if question.ID != ref.QuestionIDs[0] || question.Version != ref.QuestionVersion {
			continue
		}
		return pretestSubset(source, question), nil
	}
	return attempts.Group{}, ErrInsufficientCoverage
}

func pretestSubset(source attempts.Group, question attempts.Question) attempts.Group {
	original := source.VersionRef
	source.SourceGroup = &original
	source.Convention = attempts.ConventionSubset
	source.VersionRef = question.VersionRef
	question.GroupID = source.ID
	question.Position = 1
	source.Questions = []attempts.Question{question}
	return source
}

func validatePretest(groups []attempts.Group) ([]attempts.Group, error) {
	if len(groups) != len(pretestSlots) {
		return nil, ErrInsufficientCoverage
	}
	ordered := slices.Clone(groups)
	seen := make(map[string]bool, len(groups))
	for i, slot := range pretestSlots {
		group := &ordered[i]
		if group.Convention != attempts.ConventionSubset || group.ToeicPart != slot.part || len(group.Questions) != 1 {
			return nil, ErrInsufficientCoverage
		}
		question := group.Questions[0]
		if seen[question.ID] || question.Level != slot.level {
			return nil, ErrInsufficientCoverage
		}
		seen[question.ID] = true
		if !usablePretestGroup(*group) {
			return nil, ErrInsufficientCoverage
		}
		group.Position = i + 1
	}
	if err := attempts.ValidateDiagnosticManifest(attempts.Manifest{
		Kind: attempts.AttemptDiagnostic, PlaybackPolicy: attempts.PlaybackRestricted, Groups: ordered,
	}); err != nil {
		return nil, ErrInsufficientCoverage
	}
	return ordered, nil
}

func usablePretestGroup(group attempts.Group) bool {
	if content.ValidateGroup(group) != nil {
		return false
	}
	for _, resource := range group.Resources {
		kind := resource.Kind
		required := (group.ToeicPart <= 4 && kind == attempts.ResourceAudio) ||
			(group.ToeicPart == 1 && kind == attempts.ResourcePhoto) ||
			(group.ToeicPart >= 6 && (kind == attempts.ResourcePassage || kind == attempts.ResourceDocument))
		publicMedia := !resource.Protected && (kind == attempts.ResourceAudio || kind == attempts.ResourcePhoto || kind == attempts.ResourceGraphic)
		if (required && resource.Protected) || ((required || publicMedia) && strings.TrimSpace(resource.Body) == "") {
			return false
		}
	}
	return true
}
