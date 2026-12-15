package birdie

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func testBudgets(tokens int) []ProviderBudget {
	return []ProviderBudget{
		{Window: time.Minute, Requests: 100, Tokens: tokens},
		{Model: PrimaryModel, Window: time.Minute, Requests: 100, Tokens: tokens},
		{Model: FallbackModel, Window: time.Minute, Requests: 100, Tokens: tokens},
	}
}

func TestQuotaReservesAcrossModels(t *testing.T) {
	now := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
	q, err := NewQuota(func() time.Time { return now }, now.Add(time.Second), 100, testBudgets(100))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := q.Reserve("a", PrimaryModel, 0, 1); err == nil {
		t.Fatal("restart window should deny usage")
	}
	now = now.Add(time.Second)
	primary, err := q.Reserve("a", PrimaryModel, 0, 60)
	if err != nil {
		t.Fatal(err)
	}
	q.Reconcile(primary, ModelResult{}, false)
	if _, err := q.Reserve("a", FallbackModel, 0, 41); err == nil {
		t.Fatal("missing usage must keep the reservation")
	}
	fallback, err := q.Reserve("a", FallbackModel, 0, 40)
	if err != nil {
		t.Fatal(err)
	}
	q.Reconcile(fallback, ModelResult{}, true)
	if _, err := q.Reserve("a", FallbackModel, 0, 40); err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Minute)
	if _, err := q.Reserve("a", FallbackModel, 0, 1); err != nil {
		t.Fatalf("learner still has output tokens after window reset: %v", err)
	}
	now = now.AddDate(0, 0, 1)
	if _, err := q.Reserve("a", FallbackModel, 0, 100); err != nil {
		t.Fatal(err)
	}
}

func TestQuotaConcurrentSharedCap(t *testing.T) {
	now := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
	q, err := NewQuota(func() time.Time { return now }, now, 100, testBudgets(10))
	if err != nil {
		t.Fatal(err)
	}
	var count atomic.Int32
	var workers sync.WaitGroup
	for i := 0; i < 30; i++ {
		workers.Go(func() {
			if _, err := q.Reserve("a", PrimaryModel, 0, 1); err == nil {
				count.Add(1)
			}
		})
	}
	workers.Wait()
	if count.Load() != 10 {
		t.Fatalf("allowed %d, want 10", count.Load())
	}
}

func TestQuotaCooldownScope(t *testing.T) {
	now := time.Now().UTC()
	q, err := NewQuota(func() time.Time { return now }, now, 100, testBudgets(100))
	if err != nil {
		t.Fatal(err)
	}
	q.Cooldown(PrimaryModel, now.Add(time.Second))
	if _, err := q.Reserve("a", PrimaryModel, 0, 1); err == nil {
		t.Fatal("primary cooldown should block primary")
	}
	if _, err := q.Reserve("a", FallbackModel, 0, 1); err != nil {
		t.Fatal(err)
	}
	q.Cooldown("", now.Add(time.Second))
	if _, err := q.Reserve("a", FallbackModel, 0, 1); err == nil {
		t.Fatal("shared cooldown should block fallback")
	}
}

func TestLearnerQuotaUsesOwnOutputTokensAndUTCReset(t *testing.T) {
	now := time.Date(2026, 12, 3, 23, 59, 0, 0, time.UTC)
	q, err := NewQuota(func() time.Time { return now }, now.Add(-time.Hour), 100, testBudgets(10000))
	if err != nil {
		t.Fatal(err)
	}
	for _, owner := range []string{"alice", "alice", "bob"} {
		if _, err = q.Reserve(owner, PrimaryModel, 0, 10); err != nil {
			t.Fatal(err)
		}
	}
	status, err := q.learnerQuota(t.Context(), "alice")
	if err != nil || status.RemainingTokens != 9980 || status.LimitTokens != 10000 || status.ResetsAt != now.Truncate(24*time.Hour).Add(24*time.Hour) {
		t.Fatalf("wrong quota: %+v %v", status, err)
	}
	now = now.Add(2 * time.Minute)
	status, err = q.learnerQuota(t.Context(), "alice")
	if err != nil || status.RemainingTokens != 10000 {
		t.Fatalf("quota did not reset: %+v %v", status, err)
	}
}
