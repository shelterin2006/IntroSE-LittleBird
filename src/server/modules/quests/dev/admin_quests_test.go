package questdev

import (
	"strings"
	"testing"
)

func TestQuestDefinitionValidation(t *testing.T) {
	const prereq = "50000000-0000-4000-8000-000000000001"
	const checkpoint = "50000000-0000-4000-8000-000000000002"
	for _, tc := range []struct {
		name string
		edit func(*questDefinition)
		ok   bool
	}{
		{name: "trimmed title, optional badge, zero activation and full checkpoint", ok: true},
		{name: "maximum title", ok: true, edit: func(d *questDefinition) { d.Title = strings.Repeat("ữ", 200) }},
		{name: "blank title", edit: func(d *questDefinition) { d.Title = "  " }},
		{name: "embedded null", edit: func(d *questDefinition) { d.Title = "bad\x00title" }},
		{name: "overlong title", edit: func(d *questDefinition) { d.Title = strings.Repeat("ữ", 201) }},
		{name: "overlong badge", edit: func(d *questDefinition) { d.RewardTitle = strings.Repeat("a", 201) }},
		{name: "no checkpoints", edit: func(d *questDefinition) { d.Checkpoints = nil }},
		{name: "too many checkpoints", edit: func(d *questDefinition) { d.Checkpoints = make([]questCheckpointInput, 11) }},
		{name: "invalid UUID", edit: func(d *questDefinition) { d.Rule.LessonID = "missing" }},
		{name: "missing activation score", edit: func(d *questDefinition) { d.Rule.MinimumCorrectPercent = nil }},
		{name: "negative activation score", edit: func(d *questDefinition) { *d.Rule.MinimumCorrectPercent = -1 }},
		{name: "activation above 100", edit: func(d *questDefinition) { *d.Rule.MinimumCorrectPercent = 101 }},
		{name: "checkpoint with blank title", edit: func(d *questDefinition) { d.Checkpoints[0].Title = " " }},
		{name: "checkpoint with missing score", edit: func(d *questDefinition) { d.Checkpoints[0].MinimumCorrectPercent = nil }},
		{name: "checkpoint with 1 percent", ok: true, edit: func(d *questDefinition) { *d.Checkpoints[0].MinimumCorrectPercent = 1 }},
		{name: "checkpoint with zero score", edit: func(d *questDefinition) { *d.Checkpoints[0].MinimumCorrectPercent = 0 }},
		{name: "checkpoint above 100", edit: func(d *questDefinition) { *d.Checkpoints[0].MinimumCorrectPercent = 101 }},
		{name: "prerequisite reused", edit: func(d *questDefinition) { d.Checkpoints[0].LessonID = prereq }},
		{name: "checkpoint reused", edit: func(d *questDefinition) { d.Checkpoints = append(d.Checkpoints, d.Checkpoints[0]) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			zero, hundred := 0, 100
			definition := questDefinition{
				Title: " Quest title ", Rule: activationRuleInput{LessonID: prereq, MinimumCorrectPercent: &zero},
				Checkpoints: []questCheckpointInput{{
					Title: " Checkpoint ", activationRuleInput: activationRuleInput{LessonID: checkpoint, MinimumCorrectPercent: &hundred},
				}},
			}
			if tc.edit != nil {
				tc.edit(&definition)
			}
			lessons, err := definition.normalize()
			if (err == nil) != tc.ok {
				t.Fatalf("normalize = %v, want valid %v", err, tc.ok)
			}
			if tc.ok && (len(lessons) != 2 || lessons[0] != prereq || lessons[1] != checkpoint ||
				definition.Checkpoints[0].Title != "Checkpoint" || strings.TrimSpace(definition.Title) != definition.Title) {
				t.Fatalf("unexpected normalized definition %+v with lessons %v", definition, lessons)
			}
		})
	}
}
