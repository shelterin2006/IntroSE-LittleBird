package questdev

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"

	"littlebird/server/modules/lessons/attempts"
)

func TestPausedQuestDoesNotExposeBoundAttempts(t *testing.T) {
	for _, tc := range []struct {
		name    string
		step    statement
		wantErr error
	}{
		{name: "standalone", step: statement{err: pgx.ErrNoRows}},
		{name: "bound", step: bindingRead(true), wantErr: attempts.ErrNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			step := tc.step
			step.sql = "FROM fg07_dev.bindings"
			step.args = []any{unitAttempt, unitOwner}
			db := newScriptedStore(t, step)
			if binding, err := guardPausedAttempt(t.Context(), db, unitOwner, unitAttempt); binding != nil || !errors.Is(err, tc.wantErr) {
				t.Fatalf("binding = %+v, error = %v", binding, err)
			}
		})
	}
}

func TestUnitQuestGuardUsesAuthorizedBindingAndDurableIntent(t *testing.T) {
	for _, tc := range []struct {
		name        string
		action      attempts.AttemptAccessAction
		steps       []statement
		wantBinding *Binding
		wantErr     error
	}{
		{name: "restore pending for the owning learner", action: attempts.AttemptAccessRead, steps: []statement{
			bindingRead(true),
			{sql: "a.status = 'in_progress'", args: []any{unitAttempt}, values: []any{true}},
		}, wantBinding: &Binding{ContractVersion: ContractVersion, QuestID: unitQuest, CheckpointID: unitCheckpoint, AttemptID: unitAttempt, SubmitPending: true}},
		{name: "own attempt without a pending intent", action: attempts.AttemptAccessRead, steps: []statement{
			bindingRead(true),
			{sql: "a.status = 'in_progress'", args: []any{unitAttempt}, values: []any{false}},
		}, wantBinding: &unitBinding},
		{name: "foreign learner is denied", action: attempts.AttemptAccessRead, steps: []statement{bindingRead(false)}, wantErr: attempts.ErrNotFound},
		{name: "bound lesson resource", action: attempts.AttemptAccessResource, steps: []statement{bindingRead(true)}},
		{name: "save before acceptance", action: attempts.AttemptAccessSave, steps: []statement{
			bindingRead(true),
			{sql: "SELECT EXISTS (SELECT 1 FROM fg07_dev.intents", args: []any{unitAttempt}, values: []any{false}},
		}},
		{name: "save after acceptance is denied", action: attempts.AttemptAccessSave, steps: []statement{
			bindingRead(true),
			{sql: "SELECT EXISTS (SELECT 1 FROM fg07_dev.intents", args: []any{unitAttempt}, values: []any{true}},
		}, wantErr: attempts.ErrConflict},
		{name: "generic submit of bound attempt is denied", action: attempts.AttemptAccessSubmit, steps: []statement{
			bindingRead(true),
		}, wantErr: attempts.ErrNotFound},
		{name: "standalone attempt preserves generic submit", action: attempts.AttemptAccessSubmit, steps: []statement{
			{sql: "FROM fg07_dev.bindings", args: []any{unitAttempt, unitOwner}, err: pgx.ErrNoRows},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := guardAttempt(t.Context(), newScriptedStore(t, tc.steps...), unitOwner, unitAttempt, tc.action)
			if !errors.Is(err, tc.wantErr) ||
				(tc.wantBinding == nil && got != nil) ||
				(tc.wantBinding != nil && (got == nil || *got != *tc.wantBinding)) {
				t.Fatalf("attempt guard returned %+v, %v; want %+v, %v", got, err, tc.wantBinding, tc.wantErr)
			}
		})
	}
}

func TestUnitQuestPriorLaunchPreservesOnlyMatchingReplay(t *testing.T) {
	request := launchRequest{Action: "replay", OperationID: "one-replay"}
	for _, tc := range []struct {
		name, want string
		matching   bool
		rowErr     error
		wantErr    error
	}{
		{name: "matching operation returns prior attempt", matching: true, want: unitOldAttempt},
		{name: "mismatched request is denied", wantErr: attempts.ErrConflict},
		{name: "new operation has no prior attempt", rowErr: pgx.ErrNoRows},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := newScriptedStore(t, statement{
				sql: "op.owner_id = $1 AND op.operation_id = $2", args: []any{unitOwner, request.OperationID, unitQuest, unitCheckpoint, request.Action},
				values: []any{unitOldAttempt, tc.matching}, err: tc.rowErr,
			})
			got, err := priorLaunch(t.Context(), store, unitOwner, unitQuest, unitCheckpoint, request)
			if got != tc.want || !errors.Is(err, tc.wantErr) {
				t.Fatalf("repeat launch returned %q, %v; want %q, %v", got, err, tc.want, tc.wantErr)
			}
		})
	}
}

func TestUnitQuestSubmitIntentAdvancesRevisionOnce(t *testing.T) {
	attemptStatus := func(status attempts.AttemptStatus) statement {
		return statement{sql: "AND owner_id = $2 FOR UPDATE", args: []any{unitAttempt, unitOwner}, values: []any{string(status)}}
	}
	inserted := statement{sql: "INSERT INTO fg07_dev.intents", args: []any{unitAttempt}, tag: "INSERT 0 1"}
	alreadyRecorded := statement{sql: "INSERT INTO fg07_dev.intents", args: []any{unitAttempt}, tag: "INSERT 0 0"}
	for _, tc := range []struct {
		name    string
		steps   []statement
		wantErr error
		bound   bool
	}{
		{name: "accept current owned attempt", steps: []statement{
			bindingRead(true), ownerLock(11), attemptStatus(attempts.StatusInProgress), inserted, revisionWrite(),
		}, bound: true},
		{name: "stored intent can recover submission without another revision", steps: []statement{
			bindingRead(true), ownerLock(12), attemptStatus(attempts.StatusSubmitted), alreadyRecorded,
		}, bound: true},
		{name: "foreign attempt has no intent", steps: []statement{bindingRead(false)}, wantErr: attempts.ErrNotFound},
		{name: "absent binding has no intent", steps: []statement{
			{sql: "FROM fg07_dev.bindings", args: []any{unitAttempt, unitOwner}, err: pgx.ErrNoRows},
		}, wantErr: attempts.ErrNotFound},
		{name: "ineligible attempt state writes nothing", steps: []statement{
			bindingRead(true), ownerLock(11), attemptStatus("other"),
		}, bound: true, wantErr: attempts.ErrConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := recordSubmitIntent(t.Context(), newScriptedStore(t, tc.steps...), unitOwner, unitAttempt)
			want := SubmitResult{}
			if tc.bound {
				want = SubmitResult{Binding: unitBinding, Status: "pending"}
			}
			if got != want || !errors.Is(err, tc.wantErr) {
				t.Fatalf("intent = %+v, %v; want %+v, %v", got, err, want, tc.wantErr)
			}
		})
	}
}

func TestUnitQuestSubmitAcceptsOnlyResultForBoundAttempt(t *testing.T) {
	for _, tc := range []struct {
		name, resultAttempt string
		gradeErr            error
		confirmed           bool
	}{
		{name: "interrupted grading remains pending", gradeErr: errors.New("interrupted"), resultAttempt: unitAttempt},
		{name: "missing result remains pending"},
		{name: "older attempt remains pending", resultAttempt: unitOldAttempt},
		{name: "exact stored result is returned", resultAttempt: unitAttempt, confirmed: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pending := SubmitResult{Binding: unitBinding, Status: "pending"}
			grade := attempts.Result{AttemptID: tc.resultAttempt, TotalCount: 10, CorrectCount: 7}
			got := resolveSubmitResult(t.Context(), pending, grade, tc.gradeErr)
			if !tc.confirmed {
				if got != pending {
					t.Fatalf("unconfirmed grade changed the pending envelope: %+v", got)
				}
				return
			}
			if got.Status != "submitted" || got.Binding != unitBinding || got.Result == nil ||
				got.Result.AttemptID != unitAttempt || got.Result.CorrectCount != 7 || got.Result.TotalCount != 10 {
				t.Fatalf("stored grade changed: %+v", got)
			}
		})
	}
}
