package birdie

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestDurableQuotaRestart(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL required")
	}
	ctx := t.Context()
	p, e := pgxpool.New(ctx, url)
	if e != nil {
		t.Fatal(e)
	}
	defer p.Close()
	// Use a disposable schema to isolate quota records from running application.
	schema := "birdie_test_" + time.Now().Format("150405000000")
	if _, e = p.Exec(ctx, "CREATE SCHEMA "+schema); e != nil {
		t.Fatal(e)
	}
	defer p.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
	cfg, _ := pgxpool.ParseConfig(url)
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	db, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	for _, sql := range []string{"CREATE TABLE birdie_quota_state(scope text primary key,blocked_until timestamptz not null)", "CREATE TABLE birdie_quota_reservations(id bigint generated always as identity primary key,learner_id uuid,model text,reserved_at timestamptz,tokens int,settled boolean default false)"} {
		if _, e = db.Exec(ctx, sql); e != nil {
			t.Fatal(e)
		}
	}
	now := time.Now().UTC()
	clock := func() time.Time { return now }
	makeQ := func(clear bool) *Quota {
		q, e := newPostgresQuota(ctx, db, clock, 10, 10, testBudgets(1000), clear)
		if e != nil {
			t.Fatal(e)
		}
		return q
	}
	q := makeQ(true)
	owner := "00000000-0000-4000-8000-000000000001"
	r, e := q.reserve(ctx, owner, PrimaryModel, 100)
	if e != nil {
		t.Fatal(e)
	}
	q = makeQ(false)
	status, err := q.learnerQuota(ctx, owner)
	if err != nil || status.Remaining != 9 || status.Limit != 10 {
		t.Fatalf("durable quota status: %+v %v", status, err)
	}
	other, err := q.learnerQuota(ctx, "00000000-0000-4000-8000-000000000002")
	if err != nil || other.Remaining != 10 {
		t.Fatalf("other learner quota: %+v %v", other, err)
	}
	var count atomic.Int32
	var group sync.WaitGroup
	for i := 0; i < 20; i++ {
		group.Go(func() {
			if _, e := q.reserve(ctx, owner, FallbackModel, 100); e == nil {
				count.Add(1)
			}
		})
	}
	group.Wait()
	if count.Load() != 9 {
		t.Fatalf("restart/concurrency allowed %d want 9", count.Load())
	}
	if e = q.reconcile(ctx, r, 10); e != nil {
		t.Fatal(e)
	}
	now = now.Add(24 * time.Hour)
	if _, e = q.reserve(ctx, owner, PrimaryModel, 100); e != nil {
		t.Fatal(e)
	}
	if e = q.storeCooldown(ctx, "", now.Add(time.Minute)); e != nil {
		t.Fatal(e)
	}
	if _, e = makeQ(false).reserve(ctx, owner, FallbackModel, 1); e != ErrProviderCooldown {
		t.Fatalf("cooldown lost: %v", e)
	}
	now = now.Add(time.Minute)
	if _, e = q.reserve(ctx, owner, FallbackModel, 1); e != nil {
		t.Fatal(e)
	}
}
