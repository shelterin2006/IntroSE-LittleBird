package questdev

import (
	"errors"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"

	"littlebird/server/modules/lessons/attempts"
)

func TestUnitCheckpointProjection(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		record                 checkpointRecord
		wantStatus, wantReason string
		wantActions            []string
	}{
		{name: "prerequisite lock", record: checkpointRecord{prerequisiteTitle: "First briefing", activeAttempt: unitAttempt},
			wantStatus: "locked", wantReason: "Complete First briefing first."},
		{name: "unavailable lesson", record: checkpointRecord{prerequisiteSatisfied: true, replayAllowed: true, completed: true, reviewAttempt: unitAttempt},
			wantStatus: "locked", wantReason: "The linked activity is unavailable."},
		{name: "start", record: checkpointRecord{prerequisiteSatisfied: true, published: true},
			wantStatus: "available", wantActions: []string{"start"}},
		{name: "continue", record: checkpointRecord{prerequisiteSatisfied: true, published: true, activeAttempt: unitAttempt},
			wantStatus: "in_progress", wantActions: []string{"continue"}},
		{name: "incomplete allows review and another start", record: checkpointRecord{prerequisiteSatisfied: true, published: true, reviewAttempt: unitAttempt},
			wantStatus: "available", wantActions: []string{"review", "start"}},
		{name: "review without replay permission", record: checkpointRecord{prerequisiteSatisfied: true, published: true, completed: true, reviewAttempt: unitAttempt},
			wantStatus: "completed", wantActions: []string{"review"}},
		{name: "explicit replay permission", record: checkpointRecord{prerequisiteSatisfied: true, published: true, completed: true, replayAllowed: true, reviewAttempt: unitAttempt},
			wantStatus: "completed", wantActions: []string{"review", "replay"}},
		{name: "active replay retains prior completion and entitlement", record: checkpointRecord{prerequisiteSatisfied: true, published: true, completed: true,
			replayAllowed: true, reviewAttempt: unitOldAttempt, activeAttempt: unitAttempt},
			wantStatus: "completed", wantActions: []string{"continue", "review"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.record.Checkpoint = Checkpoint{ID: unitCheckpoint, LessonID: "linked-lesson"}
			got := tc.record.project()
			if got.ID != unitCheckpoint || got.LessonID != "linked-lesson" || got.Status != tc.wantStatus || got.LockReason != tc.wantReason ||
				got.AllowedActions == nil || !slices.Equal(got.AllowedActions, tc.wantActions) {
				t.Fatalf("checkpoint = %+v; want %s, %q, actions %v", got, tc.wantStatus, tc.wantReason, tc.wantActions)
			}
		})
	}
}

func TestUnitQuestProjection(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		states                 []string
		wantStatus, wantReason string
	}{
		{"available with a locked successor", []string{"available", "locked"}, "available", ""},
		{"started with a locked successor", []string{"in_progress", "locked"}, "in_progress", ""},
		{"one completion with remaining work", []string{"completed", "available"}, "in_progress", ""},
		{"all complete", []string{"completed", "completed"}, "completed", ""},
		{"all locked uses the first reason", []string{"locked", "locked"}, "locked", "first"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			quest := Quest{Checkpoints: []Checkpoint{
				{ID: "ordered-z", Status: tc.states[0], LockReason: "first"},
				{ID: "ordered-a", Status: tc.states[1], LockReason: "second"},
			}}
			projectQuest(&quest)
			if quest.Status != tc.wantStatus || quest.LockReason != tc.wantReason ||
				quest.Checkpoints[0].ID != "ordered-z" || quest.Checkpoints[1].ID != "ordered-a" {
				t.Fatalf("quest = %+v; want %s, %q, and unchanged order", quest, tc.wantStatus, tc.wantReason)
			}
		})
	}
}

func TestUnitResolveScopeRequiresMatchingOwnedBinding(t *testing.T) {
	entireBinding := scope{questID: unitQuest, checkpointID: unitCheckpoint, attemptID: unitAttempt}
	for _, tc := range []struct {
		name     string
		selected scope
		steps    []statement
		want     scope
		denied   bool
	}{
		{name: "collection", selected: scope{}},
		{name: "attempt alone resolves its quest and checkpoint", selected: scope{attemptID: unitAttempt},
			steps: []statement{bindingRead(true)}, want: entireBinding},
		{name: "matching full reference", selected: entireBinding, steps: []statement{bindingRead(true)}, want: entireBinding},
		{name: "foreign binding", selected: entireBinding, steps: []statement{bindingRead(false)}, denied: true},
		{name: "absent binding", selected: entireBinding, steps: []statement{
			{sql: "FROM fg07_dev.bindings b", args: []any{unitAttempt, unitOwner}, err: pgx.ErrNoRows},
		}, denied: true},
		{name: "different quest for same attempt", selected: scope{questID: "other", attemptID: unitAttempt},
			steps: []statement{bindingRead(true)}, denied: true},
		{name: "different checkpoint for same attempt", selected: scope{checkpointID: "other", attemptID: unitAttempt},
			steps: []statement{bindingRead(true)}, denied: true},
		{name: "checkpoint without parent", selected: scope{checkpointID: unitCheckpoint}, denied: true},
		{name: "invalid attempt", selected: scope{attemptID: "wrong-id"}, denied: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := newScriptedStore(t, tc.steps...)
			got, err := resolveScope(t.Context(), store, unitOwner, tc.selected)
			if tc.denied {
				if !errors.Is(err, attempts.ErrNotFound) || got != (scope{}) {
					t.Fatalf("private scope identified %+v, %v", got, err)
				}
			} else if got != tc.want || err != nil {
				t.Fatalf("scope = %+v, %v; want %+v", got, err, tc.want)
			}
		})
	}
}

func TestUnitReadSubmissionProjectsEvidenceForRequestedAttempt(t *testing.T) {
	passes, fails := true, false
	for _, tc := range []struct {
		name, want string
		selected   scope
		evidence   *bool
		missing    bool
	}{
		{name: "collection without recorded intent", missing: true},
		{name: "exact attempt with no evaluation", selected: scope{questID: unitQuest, checkpointID: unitCheckpoint, attemptID: unitAttempt}, want: "pending"},
		{name: "older requested attempt retains its own definitive result", selected: scope{questID: unitQuest, checkpointID: unitCheckpoint, attemptID: unitOldAttempt},
			evidence: &fails, want: "confirmed_incomplete"},
		{name: "qualified result", selected: scope{questID: unitQuest, checkpointID: unitCheckpoint, attemptID: unitAttempt},
			evidence: &passes, want: "confirmed_complete"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			step := statement{sql: "LEFT JOIN fg07_dev.evaluations", args: []any{unitOwner, tc.selected.questID, tc.selected.checkpointID, tc.selected.attemptID},
				values: []any{unitQuest, unitCheckpoint, tc.selected.attemptID, tc.evidence}}
			if tc.missing {
				step.err = pgx.ErrNoRows
			}
			got, err := readSubmission(t.Context(), newScriptedStore(t, step), unitOwner, tc.selected)
			if err != nil {
				t.Fatal(err)
			}
			if tc.missing {
				if got != nil {
					t.Fatalf("missing intent projected a submission: %+v", got)
				}
				return
			}
			want := Submission{QuestID: unitQuest, CheckpointID: unitCheckpoint, AttemptID: tc.selected.attemptID, Status: tc.want}
			if got == nil || *got != want {
				t.Fatalf("submission = %+v; want %+v", got, want)
			}
		})
	}
}
