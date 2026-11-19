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

func TestFoundationDiagnosticAdapterUsesExactImmutableCounts(t *testing.T) {
	manifest := Manifest{
		Kind: AttemptDiagnostic, Target: VersionRef{ID: "diagnostic", Version: 1}, PlaybackPolicy: PlaybackRestricted,
		Groups: []Group{
			{VersionRef: VersionRef{ID: "listening", Version: 1}, ToeicPart: 2, Convention: ConventionStandard,
				Resources: []Resource{{VersionRef: VersionRef{ID: "audio", Version: 1}}},
				Questions: []Question{{VersionRef: VersionRef{ID: "l1", Version: 1}, Skill: SkillListening}, {VersionRef: VersionRef{ID: "l2", Version: 1}, Skill: SkillListening}}},
			{VersionRef: VersionRef{ID: "reading", Version: 1}, ToeicPart: 5, Convention: ConventionStandard,
				Questions: []Question{{VersionRef: VersionRef{ID: "r1", Version: 1}, Skill: SkillReading}, {VersionRef: VersionRef{ID: "r2", Version: 1}, Skill: SkillReading}}},
		},
	}
	result := Result{
		AttemptID: "attempt", TotalCount: 4, CorrectCount: 2, IncorrectAnsweredCount: 1, UnansweredCount: 1,
		SkillResults: []CategoryResult{
			{Skill: SkillListening, AssessmentStatus: "assessed", TotalCount: 2, CorrectCount: 2},
			{Skill: SkillReading, AssessmentStatus: "assessed", TotalCount: 2, IncorrectAnsweredCount: 1, UnansweredCount: 1},
		},
	}
	placement, err := NewFoundationDiagnosticAdapter().Derive(manifest, result)
	if err != nil {
		t.Fatal(err)
	}
	if placement.StartingStage != "developing" || placement.ScoringVersion != FoundationDiagnosticScoringVersion ||
		len(placement.WeakSkills) != 1 || placement.WeakSkills[0] != SkillReading {
		t.Fatalf("placement=%+v", placement)
	}

	result.SkillResults[1].TotalCount = 3
	if _, err := NewFoundationDiagnosticAdapter().Derive(manifest, result); err == nil {
		t.Fatal("mismatched immutable skill membership was accepted")
	}
}

func TestFoundationDiagnosticAdapterThresholdBoundaries(t *testing.T) {
	manifest := Manifest{
		Kind: AttemptDiagnostic, Target: VersionRef{ID: "diagnostic", Version: 1}, PlaybackPolicy: PlaybackRestricted,
		Groups: []Group{
			{VersionRef: VersionRef{ID: "listening", Version: 1}, ToeicPart: 2, Convention: ConventionStandard,
				Resources: []Resource{{VersionRef: VersionRef{ID: "audio", Version: 1}}}, Questions: diagnosticQuestions("l", SkillListening, 5)},
			{VersionRef: VersionRef{ID: "reading", Version: 1}, ToeicPart: 5, Convention: ConventionStandard,
				Questions: diagnosticQuestions("r", SkillReading, 5)},
		},
	}
	for _, tc := range []struct {
		correct int
		stage   string
	}{{3, "foundation"}, {4, "developing"}, {6, "developing"}, {7, "practice_ready"}} {
		listeningCorrect := tc.correct / 2
		readingCorrect := tc.correct - listeningCorrect
		result := Result{AttemptID: "attempt", TotalCount: 10, CorrectCount: tc.correct, UnansweredCount: 10 - tc.correct,
			SkillResults: []CategoryResult{
				{Skill: SkillListening, AssessmentStatus: "assessed", TotalCount: 5, CorrectCount: listeningCorrect, UnansweredCount: 5 - listeningCorrect},
				{Skill: SkillReading, AssessmentStatus: "assessed", TotalCount: 5, CorrectCount: readingCorrect, UnansweredCount: 5 - readingCorrect},
			}}
		placement, err := NewFoundationDiagnosticAdapter().Derive(manifest, result)
		if err != nil || placement.StartingStage != tc.stage {
			t.Fatalf("correct=%d placement=%+v err=%v", tc.correct, placement, err)
		}
	}
}

func diagnosticQuestions(prefix string, skill Skill, count int) []Question {
	questions := make([]Question, 0, count)
	for index := 0; index < count; index++ {
		questions = append(questions, Question{VersionRef: VersionRef{ID: prefix + string(rune('a'+index)), Version: 1}, Skill: skill})
	}
	return questions
}
