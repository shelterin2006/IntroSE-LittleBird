package attempts

import (
	"fmt"
	"strings"
)

const (
	PlaybackUnlimited  = "unlimited"
	PlaybackRestricted = "restricted"
)

// DiagnosticExtension is FG03's pure placement seam. Persistence remains inside the caller's
// shared attempt transaction through Transaction.PutDiagnosticResult.
type DiagnosticExtension interface {
	Derive(manifest Manifest, grade Result) (DiagnosticResult, error)
}

func ValidateDiagnosticManifest(manifest Manifest) error {
	if manifest.Kind != AttemptDiagnostic {
		return fmt.Errorf("manifest is not diagnostic")
	}
	if strings.TrimSpace(manifest.PlaybackPolicy) == "" {
		return fmt.Errorf("diagnostic playback policy is required")
	}
	if manifest.PlaybackPolicy != PlaybackUnlimited && manifest.PlaybackPolicy != PlaybackRestricted {
		return fmt.Errorf("unsupported diagnostic playback policy %q", manifest.PlaybackPolicy)
	}
	skills := map[Skill]bool{}
	for _, group := range manifest.Groups {
		if len(group.Questions) == 0 || len(group.Resources) == 0 && group.ToeicPart != 5 {
			return fmt.Errorf("diagnostic group %s is not resource-complete", group.ID)
		}
		if group.Convention == ConventionSubset && group.SourceGroup == nil {
			return fmt.Errorf("diagnostic subset %s has no source group", group.ID)
		}
		for _, question := range group.Questions {
			skills[question.Skill] = true
		}
	}
	if !skills[SkillListening] || !skills[SkillReading] {
		return fmt.Errorf("diagnostic must include listening and reading")
	}
	return nil
}
