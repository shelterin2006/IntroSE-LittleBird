package attempts

import (
	"context"
	"fmt"
)

func (s *Service) Submit(ctx context.Context, ownerID, attemptID string) (Result, error) {
	var result Result
	err := s.transactions.WithinTransaction(ctx, func(tx Transaction) error {
		attempt, err := s.ownedAttempt(ctx, tx, ownerID, attemptID, AttemptAccessSubmit)
		if err != nil {
			return err
		}
		if attempt.Manifest.Kind == AttemptTest {
			return ErrNotFound
		}
		if attempt.Status == StatusSubmitted {
			result, err = tx.Result(ctx, attemptID)
			return err
		}
		if attempt.Status != StatusInProgress {
			return ErrConflict
		}
		if s.grade == nil {
			return fmt.Errorf("authoritative grader is not configured")
		}
		result, err = s.grade(attempt.ID, attempt.Manifest, attempt.Answers)
		if err != nil {
			return err
		}
		if s.estimate == nil {
			unavailable := PracticeScoreEstimate{
				Status: "not_available", MethodVersion: "unconfigured", UnavailableReason: "estimation is not configured",
				Skills: []SkillEstimate{{Skill: SkillListening, Status: "not_available", UnavailableReason: "estimation is not configured"}, {Skill: SkillReading, Status: "not_available", UnavailableReason: "estimation is not configured"}},
			}
			result.PracticeScoreEstimate = &unavailable
		} else {
			estimate := s.estimate(result, attempt.Manifest)
			result.PracticeScoreEstimate = &estimate
		}
		var diagnosticResult *DiagnosticResult
		if attempt.Manifest.Kind == AttemptDiagnostic {
			if err := ValidateDiagnosticManifest(attempt.Manifest); err != nil {
				return err
			}
			if s.diagnostic == nil {
				return fmt.Errorf("diagnostic extension is not configured")
			}
			derived, deriveErr := s.diagnostic.Derive(attempt.Manifest, result)
			if deriveErr != nil {
				return deriveErr
			}
			weakSkills := append([]Skill(nil), derived.WeakSkills...)
			result.StartingStage = derived.StartingStage
			result.WeakSkills = &weakSkills
			result.ScoringVersion = derived.ScoringVersion
			diagnosticResult = &derived
		}
		if err := tx.PutResult(ctx, result); err != nil {
			return err
		}
		if diagnosticResult != nil {
			if err := tx.PutDiagnosticResult(ctx, *diagnosticResult); err != nil {
				return err
			}
		}
		now := s.clock.Now().UTC()
		attempt.Status, attempt.SubmittedAt, attempt.Result = StatusSubmitted, &now, nil
		if err := tx.PutAttempt(ctx, attempt); err != nil {
			return err
		}
		if attempt.Manifest.Kind == AttemptLesson {
			amount := attempt.Manifest.CompletionEXP
			if amount == 0 {
				// Attempts started before FG05 have no reward in their snapshot.
				amount = 10
			}
			return tx.AwardLessonCompletion(ctx, attempt.ID, amount)
		}
		return nil
	})
	return result, err
}
