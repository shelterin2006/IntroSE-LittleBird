package content

import (
	"context"
	"errors"
	"testing"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/testsupport"
)

func TestSelectorTreatsListeningGroupsAsIndivisible(t *testing.T) {
	blueprint := practiceBlueprint{part: 3, level: 2, tags: []string{"main-idea"}, minItems: 3, maxItems: 3}
	cases := []struct {
		name string
		edit func(*ratedPracticeGroup, *practiceBlueprint)
	}{
		{"missing proof", func(group *ratedPracticeGroup, _ *practiceBlueprint) { group.approval.ListeningCompletenessRef = "" }},
		{"missing rating", func(group *ratedPracticeGroup, _ *practiceBlueprint) {
			delete(group.ratings, group.group.Questions[1].VersionRef)
		}},
		{"wrong level", func(group *ratedPracticeGroup, _ *practiceBlueprint) { group.group.Questions[1].Level = 1 }},
		{"wrong tag", func(group *ratedPracticeGroup, _ *practiceBlueprint) {
			group.group.Questions[1].SkillTags = []string{"word-choice"}
		}},
		{"wrong Part", func(_ *ratedPracticeGroup, b *practiceBlueprint) { b.part = 4 }},
		{"unlinked audio", func(group *ratedPracticeGroup, _ *practiceBlueprint) { group.group.Questions[1].ResourceRefs = nil }},
		{"approved subset", func(group *ratedPracticeGroup, _ *practiceBlueprint) {
			source := group.group.VersionRef
			group.group.SourceGroup = &source
			group.group.Convention = attempts.ConventionSubset
		}},
		{"count too high", func(_ *ratedPracticeGroup, b *practiceBlueprint) { b.minItems, b.maxItems = 1, 2 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			group := testsupport.PracticeGroup(3)
			candidate := ratedPracticeGroup{group: group, ratings: map[attempts.VersionRef]int{},
				approval: practiceGroupApproval{ListeningCompletenessRef: "original source review"}}
			for _, q := range group.Questions {
				candidate.ratings[q.VersionRef] = 2
			}
			policy := blueprint
			tc.edit(&candidate, &policy)
			var err error
			if candidate.approval.ListeningDigest, err = practiceGroupDigest(candidate.group); err != nil {
				t.Fatal(err)
			}
			if _, err := selectPracticeSet(context.Background(), policy, 5000, []ratedPracticeGroup{candidate}); !errors.Is(err, errNoMatchingPracticeSet) {
				t.Fatalf("selected a partial or ineligible group: %v", err)
			}
		})
	}
}

func TestSelectorSkipsWholeListeningExerciseThatCannotFit(t *testing.T) {
	makeCandidate := func(part, rating int, id string) ratedPracticeGroup {
		t.Helper()
		group := testsupport.PracticeGroup(part)
		group.ID = id
		ratings := make(map[attempts.VersionRef]int)
		for i := range group.Questions {
			q := &group.Questions[i]
			q.GroupID = id
			q.ID += "-" + id
			ratings[q.VersionRef] = rating
		}
		digest, err := practiceGroupDigest(group)
		if err != nil {
			t.Fatal(err)
		}
		return ratedPracticeGroup{group: group, ratings: ratings, approval: practiceGroupApproval{
			ListeningCompletenessRef: "whole source exercise", ListeningDigest: digest,
		}}
	}
	blueprint := practiceBlueprint{part: 3, level: 2, tags: []string{"main-idea"}, minItems: 3, maxItems: 3}
	tooHard := makeCandidate(3, 6, "first")
	other := makeCandidate(3, 2, "second")
	selected, err := selectPracticeSet(context.Background(), blueprint, 5000, []ratedPracticeGroup{tooHard, other})
	if err != nil || len(selected.groups) != 1 || len(selected.groups[0].group.Questions) != 3 ||
		selected.groups[0].group.ID != "second" || selected.difficultyHundredths != 30000 {
		t.Fatalf("wanted the full alternative exercise at 300.00; got %+v (%v)", selected, err)
	}
}
