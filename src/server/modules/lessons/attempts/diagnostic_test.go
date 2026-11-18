package attempts

import "testing"

func TestValidateDiagnosticManifest(t *testing.T) {
	manifest := Manifest{
		Kind: AttemptDiagnostic, Target: VersionRef{ID: "diagnostic", Version: 1}, PlaybackPolicy: PlaybackRestricted,
		Groups: []Group{
			{VersionRef: VersionRef{ID: "listening", Version: 1}, ToeicPart: 2, Convention: ConventionStandard,
				Resources: []Resource{{VersionRef: VersionRef{ID: "audio", Version: 1}}},
				Questions: []Question{{VersionRef: VersionRef{ID: "lq", Version: 1}, Skill: SkillListening}}},
			{VersionRef: VersionRef{ID: "reading", Version: 1}, ToeicPart: 5, Convention: ConventionStandard,
				Questions: []Question{{VersionRef: VersionRef{ID: "rq", Version: 1}, Skill: SkillReading}}},
		},
	}
	if err := ValidateDiagnosticManifest(manifest); err != nil {
		t.Fatalf("valid manifest: %v", err)
	}

	tests := []struct {
		name string
		edit func(*Manifest)
	}{
		{"missing policy", func(m *Manifest) { m.PlaybackPolicy = "" }},
		{"unknown policy", func(m *Manifest) { m.PlaybackPolicy = "one-and-a-half" }},
		{"missing skill", func(m *Manifest) { m.Groups = m.Groups[:1] }},
		{"incomplete resource group", func(m *Manifest) { m.Groups[0].Resources = nil }},
		{"subset without source", func(m *Manifest) { m.Groups[0].Convention = ConventionSubset }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			copy := manifest
			copy.Groups = append([]Group(nil), manifest.Groups...)
			tc.edit(&copy)
			if err := ValidateDiagnosticManifest(copy); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}
