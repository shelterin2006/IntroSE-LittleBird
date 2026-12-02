package questdev

import (
	"reflect"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func TestUnitQuestProjectsRewardAndZoneIndependently(t *testing.T) {
	reward := Outcome{ID: "broadcast-badge", Title: "Broadcast badge"}
	zone := Outcome{ID: "practice-grounds", Title: "Practice grounds"}
	const reason = "Complete both briefings to unlock"
	for _, tc := range []struct {
		name            string
		recorded        bool
		rewardConfirmed bool
		zoneConfirmed   bool
		wantGrants      []Outcome
		wantPending     []Outcome
		wantZone        Zone
	}{
		{name: "no reward evidence gives only the locked zone",
			wantZone: Zone{Outcome: zone, Status: "locked", LockReason: reason}},
		{name: "both recorded and pending", recorded: true, wantPending: []Outcome{reward},
			wantZone: Zone{Outcome: zone, Status: "locked", LockReason: reason, UnlockPending: true}},
		{name: "reward first keeps zone pending", recorded: true, rewardConfirmed: true, wantGrants: []Outcome{reward},
			wantZone: Zone{Outcome: zone, Status: "locked", LockReason: reason, UnlockPending: true}},
		{name: "zone first retains pending reward", recorded: true, zoneConfirmed: true,
			wantPending: []Outcome{reward}, wantZone: Zone{Outcome: zone, Status: "open"}},
		{name: "both confirmed once per identity", recorded: true, rewardConfirmed: true, zoneConfirmed: true,
			wantGrants: []Outcome{reward}, wantZone: Zone{Outcome: zone, Status: "open"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			snapshot := Snapshot{}
			projectOutcome(&snapshot, reward, "reward", "", tc.recorded, tc.rewardConfirmed)
			projectOutcome(&snapshot, zone, "zone", reason, tc.recorded, tc.zoneConfirmed)
			if !reflect.DeepEqual(snapshot.Grants, tc.wantGrants) || !reflect.DeepEqual(snapshot.PendingRewards, tc.wantPending) ||
				len(snapshot.Zones) != 1 || snapshot.Zones[0] != tc.wantZone {
				t.Fatalf("projection = %+v, want grants %v, pending %v, zone %+v", snapshot, tc.wantGrants, tc.wantPending, tc.wantZone)
			}
		})
	}
}

func TestUnitQuestDuplicateOrEarlyOutcomeLeavesRevisionUnchanged(t *testing.T) {
	now := time.Date(2026, 1, 5, 18, 0, 0, 0, time.UTC)
	reward := dueOutcome{ownerID: unitOwner, kind: "reward", id: "same-by-kind"}
	zone := dueOutcome{ownerID: unitOwner, kind: "zone", id: reward.id}
	for _, tc := range []struct {
		name        string
		outcome     dueOutcome
		updated     bool
		absentOwner bool
	}{
		{name: "new reward bumps once", outcome: reward, updated: true},
		{name: "same key in another kind can be confirmed", outcome: zone, updated: true},
		{name: "record not due leaves revision unchanged", outcome: reward},
		{name: "repeated confirmation leaves revision unchanged", outcome: zone},
		{name: "deleted learner leaves no update", outcome: reward, absentOwner: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			steps := []statement{ownerLock(20)}
			if tc.absentOwner {
				steps[0].err = pgx.ErrNoRows
			} else {
				update := statement{sql: "NOT confirmed AND due_at <= $4",
					args: []any{unitOwner, tc.outcome.kind, tc.outcome.id, now}, tag: "UPDATE 0"}
				if tc.updated {
					update.tag = "UPDATE 1"
				}
				steps = append(steps, update)
				if tc.updated {
					steps = append(steps, revisionWrite())
				}
			}
			if err := recordOutcomeConfirmation(t.Context(), newScriptedStore(t, steps...), tc.outcome, now); err != nil {
				t.Fatal(err)
			}
		})
	}
}
