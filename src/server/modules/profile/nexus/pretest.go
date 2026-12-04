package nexus

import (
	"slices"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/content"
)

var pretestSlots = [...]struct{ part, difficulty int }{
	{1, 3}, {1, 3}, {2, 3}, {2, 4}, {3, 3}, {4, 5}, {5, 2}, {5, 2}, {6, 3}, {7, 5},
}

func selectPretestQuestion(source attempts.Group, ref groupSelection) (attempts.Group, error) {
	if source.Convention != attempts.ConventionStandard || len(ref.QuestionIDs) != 1 || ref.QuestionVersion < 1 {
		return attempts.Group{}, ErrInsufficientCoverage
	}
	for _, question := range source.Questions {
		if question.ID != ref.QuestionIDs[0] || question.Version != ref.QuestionVersion {
			continue
		}
		original := source.VersionRef
		source.SourceGroup = &original
		source.Convention = attempts.ConventionSubset
		source.ID = question.ID
		source.Version = question.Version
		question.GroupID = source.ID
		question.Position = 1
		source.Questions = []attempts.Question{question}
		return source, nil
	}
	return attempts.Group{}, ErrInsufficientCoverage
}

func isPretest(groups []attempts.Group) bool {
	return slices.ContainsFunc(groups, func(group attempts.Group) bool {
		return group.Convention == attempts.ConventionSubset
	})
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
		if seen[question.ID] || question.DifficultyLevel == nil || *question.DifficultyLevel != slot.difficulty ||
			question.DifficultyStatus == nil || (*question.DifficultyStatus != "reviewed" && *question.DifficultyStatus != "automatic_estimate") {
			return nil, ErrInsufficientCoverage
		}
		seen[question.ID] = true
		if err := content.ValidateGroup(*group); err != nil {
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
