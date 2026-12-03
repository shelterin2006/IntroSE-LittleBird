package questdev

import (
	"errors"
	"testing"
	"time"

	"littlebird/server/modules/lessons/attempts"
)

func TestIndependentOutcomeOrderingAndReplayDeduplication(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		rewardDelay, zoneDelay int
		rewardFirst            bool
	}{
		{name: "reward-first", rewardDelay: 2, zoneDelay: 4, rewardFirst: true},
		{name: "unlock-first", rewardDelay: 4, zoneDelay: 2, rewardFirst: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			service := newQuestFixture(t)
			ctx := t.Context()
			now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
			service.now = func() time.Time { return now }
			if _, err := service.pool.Exec(ctx, `UPDATE fg07_dev.outcome_rules
				SET delay_seconds = CASE kind WHEN 'reward' THEN $1::int ELSE $2::int END`, tc.rewardDelay, tc.zoneDelay); err != nil {
				t.Fatal(err)
			}
			first := validLaunch(t, service, seedCheckpoint1, "start", "complete-first")
			makeCorrect(t, service, first.AttemptID)
			submitAndReconcile(t, service, first.AttemptID)
			partial := readSnapshot(t, service, testLearner1, scope{})
			if partial.Quests[0].Status != "in_progress" || partial.Quests[0].Checkpoints[1].Status != "available" ||
				len(partial.PendingRewards) != 0 || partial.Zones[0].UnlockPending {
				t.Fatalf("partial completion produced premature outcomes: %+v", partial)
			}
			second := validLaunch(t, service, seedCheckpoint2, "start", "complete-second")
			makeCorrect(t, service, second.AttemptID)
			submitAndReconcile(t, service, second.AttemptID)
			pending := readSnapshot(t, service, testLearner1, scope{})
			if pending.Quests[0].Status != "completed" || len(pending.Grants) != 0 || len(pending.PendingRewards) != 1 ||
				!pending.Zones[0].UnlockPending || pending.Zones[0].LockReason == "" || pending.Zones[0].Status != "locked" {
				t.Fatalf("pending promises were projected as confirmed: %+v", pending)
			}
			now = now.Add(3 * time.Second)
			if err := service.reconcile(ctx); err != nil {
				t.Fatal(err)
			}
			oneSettled := readSnapshot(t, service, testLearner1, scope{})
			if oneSettled.Revision <= pending.Revision {
				t.Fatalf("missing revision on first outcome: %+v", oneSettled)
			}
			if tc.rewardFirst {
				if len(oneSettled.Grants) != 1 || len(oneSettled.PendingRewards) != 0 || !oneSettled.Zones[0].UnlockPending ||
					oneSettled.Zones[0].LockReason != pending.Zones[0].LockReason {
					t.Fatalf("reward incorrectly changed pending zone: %+v", oneSettled)
				}
			} else if oneSettled.Zones[0].Status != "open" || oneSettled.Zones[0].LockReason != "" ||
				oneSettled.Zones[0].UnlockPending || len(oneSettled.PendingRewards) != 1 || len(oneSettled.Grants) != 0 {
				t.Fatalf("zone incorrectly changed pending reward: %+v", oneSettled)
			}
			now = now.Add(2 * time.Second)
			if err := service.reconcile(ctx); err != nil {
				t.Fatal(err)
			}
			confirmed := readSnapshot(t, service, testLearner1, scope{})
			if confirmed.Revision <= oneSettled.Revision || len(confirmed.Grants) != 1 || len(confirmed.PendingRewards) != 0 ||
				confirmed.Grants[0].ID != pending.PendingRewards[0].ID || confirmed.Zones[0].ID != seedZoneID ||
				confirmed.Zones[0].Status != "open" || confirmed.Zones[0].LockReason != "" {
				t.Fatalf("wrong identities or statuses after settling both: %+v", confirmed)
			}
			if _, err := service.launch(ctx, testLearner1, seedQuestID, seedCheckpoint2,
				launchRequest{Action: "replay", OperationID: "denied-by-authored-rule"}); !errors.Is(err, attempts.ErrConflict) {
				t.Fatalf("disabled replay was allowed: %v", err)
			}
			// Exercise deduplication for an outcome-bearing checkpoint that explicitly allows replay.
			if _, err := service.pool.Exec(ctx, `UPDATE fg07_dev.checkpoints
				SET replay_allowed = true WHERE quest_id = $1 AND id = $2`, seedQuestID, seedCheckpoint2); err != nil {
				t.Fatal(err)
			}
			replay := validLaunch(t, service, seedCheckpoint2, "replay", "new-replay-with-outcomes")
			makeCorrect(t, service, replay.AttemptID)
			submitAndReconcile(t, service, replay.AttemptID)
			before := recordCounts(t, service)
			if result, err := service.submit(ctx, testLearner1, replay.AttemptID); err != nil || result.Result == nil {
				t.Fatalf("replayed result retry did not recover stored grade: %+v, %v", result, err)
			}
			now = now.Add(time.Hour)
			if err := service.reconcile(ctx); err != nil {
				t.Fatal(err)
			}
			replayed := readSnapshot(t, service, testLearner1, scope{})
			if after := recordCounts(t, service); before != after || after[6] != 2 ||
				len(replayed.Grants) != 1 || replayed.Grants[0] != confirmed.Grants[0] ||
				len(replayed.Zones) != 1 || replayed.Zones[0] != confirmed.Zones[0] {
				t.Fatalf("replay or duplicate delivery changed confirmed outcomes: %v -> %v, %+v", before, after, replayed)
			}
		})
	}
}
