package attempts

import "fmt"

const FoundationDiagnosticScoringVersion = "foundation-v1"

// FoundationDiagnosticAdapter implements FG03's reviewed, deterministic placement rule.
// It consumes only the immutable attempt membership and FG04's exact base-grade counts;
// persistence remains in the caller's attempt transaction.
type FoundationDiagnosticAdapter struct{}

func NewFoundationDiagnosticAdapter() FoundationDiagnosticAdapter {
	return FoundationDiagnosticAdapter{}
}

func (FoundationDiagnosticAdapter) Derive(manifest Manifest, grade Result) (DiagnosticResult, error) {
	if err := ValidateDiagnosticManifest(manifest); err != nil {
		return DiagnosticResult{}, err
	}
	if grade.TotalCount <= 0 || grade.CorrectCount < 0 || grade.CorrectCount > grade.TotalCount ||
		grade.CorrectCount+grade.IncorrectAnsweredCount+grade.UnansweredCount != grade.TotalCount {
		return DiagnosticResult{}, fmt.Errorf("diagnostic grade counts are invalid")
	}

	membership := map[Skill]int{SkillListening: 0, SkillReading: 0}
	for _, group := range manifest.Groups {
		for _, question := range group.Questions {
			membership[question.Skill]++
		}
	}
	if membership[SkillListening]+membership[SkillReading] != grade.TotalCount {
		return DiagnosticResult{}, fmt.Errorf("diagnostic grade total does not match immutable membership")
	}

	weak := make([]Skill, 0, 2)
	for _, skill := range []Skill{SkillListening, SkillReading} {
		category, ok := diagnosticSkillCategory(grade.SkillResults, skill)
		if !ok || category.AssessmentStatus != "assessed" || category.TotalCount != membership[skill] ||
			category.CorrectCount+category.IncorrectAnsweredCount+category.UnansweredCount != category.TotalCount {
			return DiagnosticResult{}, fmt.Errorf("diagnostic %s counts do not match immutable membership", skill)
		}
		if category.CorrectCount*100 < category.TotalCount*60 {
			weak = append(weak, skill)
		}
	}

	stage := "practice_ready"
	if grade.CorrectCount*100 < grade.TotalCount*40 {
		stage = "foundation"
	} else if grade.CorrectCount*100 < grade.TotalCount*70 {
		stage = "developing"
	}
	return DiagnosticResult{
		AttemptID: grade.AttemptID, StartingStage: stage, WeakSkills: weak,
		ScoringVersion: FoundationDiagnosticScoringVersion,
	}, nil
}

func diagnosticSkillCategory(categories []CategoryResult, skill Skill) (CategoryResult, bool) {
	for _, category := range categories {
		if category.Skill == skill {
			return category, true
		}
	}
	return CategoryResult{}, false
}
