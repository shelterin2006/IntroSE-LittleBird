package questdev

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func TestUnitQuestReconciliationKeepsUnmatchedOrRepeatedGradeFromChangingState(t *testing.T) {
	now := time.Date(2026, 1, 5, 18, 0, 0, 0, time.UTC)
	writeFailure := errors.New("write rejected")
	for _, tc := range []struct {
		name           string
		correct, total int
		minimumPercent int
		qualified      bool
		alreadyWritten bool
		ownerMissing   bool
		writeErr       error
	}{
		{name: "at the threshold", correct: 4, total: 5, minimumPercent: 80, qualified: true},
		{name: "below the threshold without rounding up", correct: 2, total: 3, minimumPercent: 67},
		{name: "full score", correct: 3, total: 3, minimumPercent: 100, qualified: true},
		{name: "empty score does not qualify", minimumPercent: 100},
		{name: "duplicate or unmatched result leaves revision unchanged", correct: 4, total: 5,
			minimumPercent: 80, qualified: true, alreadyWritten: true},
		{name: "owner removed after grade was loaded", ownerMissing: true},
		{name: "write failure stops reconciliation", correct: 4, total: 5, minimumPercent: 80, qualified: true, writeErr: writeFailure},
	} {
		t.Run(tc.name, func(t *testing.T) {
			grade := committedGrade{ownerID: unitOwner, questID: unitQuest, checkpointID: unitCheckpoint, attemptID: unitAttempt,
				ruleVersion: 2, minimumPercent: tc.minimumPercent, correct: tc.correct, total: tc.total}
			lock := ownerLock(11)
			steps := []statement{lock}
			clockRead := false
			wantQueued := !tc.ownerMissing && !tc.alreadyWritten && tc.writeErr == nil && tc.qualified
			if tc.ownerMissing {
				steps[0].err = pgx.ErrNoRows
			} else {
				write := statement{
					sql:  "AND b.attempt_id = $4 AND b.rule_version = $5 AND b.minimum_correct_percent = $7",
					args: []any{unitOwner, unitQuest, unitCheckpoint, unitAttempt, grade.ruleVersion, tc.qualified, tc.minimumPercent},
					tag:  "INSERT 0 1", err: tc.writeErr,
				}
				if tc.alreadyWritten {
					write.tag = "INSERT 0 0"
				}
				steps = append(steps, write)
				if write.tag == "INSERT 0 1" && tc.writeErr == nil {
					steps = append(steps, statement{sql: "SET active = false", args: []any{unitAttempt}, tag: "UPDATE 1"})
					if wantQueued {
						steps = append(steps, statement{sql: "FROM fg07_dev.outcome_rules WHERE quest_id = $2 AND checkpoint_id = $3",
							args: []any{unitOwner, unitQuest, unitCheckpoint, now}, tag: "INSERT 0 2"})
					}
					steps = append(steps, revisionWrite())
				}
			}
			err := recordEvaluation(t.Context(), newScriptedStore(t, steps...), grade, func() time.Time {
				clockRead = true
				return now
			})
			if !errors.Is(err, tc.writeErr) || clockRead != wantQueued {
				t.Fatalf("reconciliation err = %v and clock read %t; want %v and clock read %t", err, clockRead, tc.writeErr, wantQueued)
			}
		})
	}
}
