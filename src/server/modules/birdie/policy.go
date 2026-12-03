package birdie

import (
	"context"
	"errors"
)

var (
	ErrAssessmentActive  = errors.New("ASSESSMENT_ACTIVE")
	ErrPolicyUnavailable = errors.New("POLICY_UNAVAILABLE")
)

type AssessmentMode string

const (
	Lesson    AssessmentMode = "lesson"
	Placement AssessmentMode = "placement"
	Scene     AssessmentMode = "scene"
	ZoneTrial AssessmentMode = "zone_trial"
	MockTest  AssessmentMode = "mock_test"
)

type StateReader func(context.Context, string) (bool, error)

type AssessmentPolicy struct {
	EnabledModes []AssessmentMode
	Readers      map[AssessmentMode]StateReader
}

func (p AssessmentPolicy) Check(ctx context.Context, actorID string) error {
	if actorID == "" || len(p.EnabledModes) == 0 || ctx.Err() != nil {
		return ErrPolicyUnavailable
	}
	for _, mode := range p.EnabledModes {
		read := p.Readers[mode]
		if read == nil {
			return ErrPolicyUnavailable
		}
		active, err := read(ctx, actorID)
		if err != nil {
			return ErrPolicyUnavailable
		}
		if active {
			return ErrAssessmentActive
		}
	}
	return nil
}
