package birdie

import (
	"context"
	"errors"
	"testing"
)

func TestAssessmentPolicy(t *testing.T) {
	for _, mode := range []AssessmentMode{Lesson, Placement, Scene, ZoneTrial, MockTest} {
		t.Run(string(mode), func(t *testing.T) {
			active := false
			readErr := error(nil)
			p := AssessmentPolicy{EnabledModes: []AssessmentMode{mode}, Readers: map[AssessmentMode]StateReader{
				mode: func(_ context.Context, actor string) (bool, error) {
					if actor != "learner" {
						t.Fatal("state check must use the authenticated actor")
					}
					return active, readErr
				},
			}}
			if err := p.Check(t.Context(), "learner"); err != nil {
				t.Fatal(err)
			}
			active = true
			if err := p.Check(t.Context(), "learner"); !errors.Is(err, ErrAssessmentActive) {
				t.Fatal(err)
			}
			active = false
			readErr = errors.New("fixture unavailable")
			if err := p.Check(t.Context(), "learner"); !errors.Is(err, ErrPolicyUnavailable) {
				t.Fatal(err)
			}
			delete(p.Readers, mode)
			if err := p.Check(t.Context(), "learner"); !errors.Is(err, ErrPolicyUnavailable) {
				t.Fatal(err)
			}
		})
	}
}
