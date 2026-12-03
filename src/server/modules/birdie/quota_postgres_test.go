package birdie

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/database"
)

func TestDurableQuotaRestart(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL required")
	}
	ctx := t.Context()
	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	schema := fmt.Sprintf("birdie_test_%d", time.Now().UnixNano())
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer admin.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	migration, err := fs.ReadFile(database.Migrations, "migrations/0022_birdie_quota.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, string(migration)); err != nil {
		t.Fatal(err)
	}

	utcMidnight := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	now := utcMidnight.Add(-time.Second).In(time.FixedZone("ICT", 7*60*60))
	clock := func() time.Time { return now }
	makeQuota := func(p *pgxpool.Pool, confirmedClear bool) *Quota {
		t.Helper()
		q, err := newPostgresQuota(ctx, p, clock, 10, 12, testBudgets(1000), confirmedClear)
		if err != nil {
			t.Fatal(err)
		}
		return q
	}
	first := makeQuota(pool, false)
	const owner = "00000000-0000-4000-8000-000000000001"
	const other = "00000000-0000-4000-8000-000000000002"
	if _, err := first.reserve(ctx, owner, PrimaryModel, 1); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("unknown prior usage allowed a model call: %v", err)
	}
	pool.Close()
	reopened, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	quota := makeQuota(reopened, true)
	if _, err := quota.reserve(ctx, owner, PrimaryModel, 1); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("restart changed the bootstrap decision: %v", err)
	}
	now = utcMidnight.In(now.Location())
	reservation, err := quota.reserve(ctx, owner, PrimaryModel, 100)
	if err != nil {
		t.Fatal(err)
	}
	if err := quota.reconcile(ctx, reservation, 10); err != nil {
		t.Fatal(err)
	}
	secondPool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer secondPool.Close()
	second := makeQuota(secondPool, false)
	assertRemaining := func(q *Quota, actor string, remaining int, reset time.Time) {
		t.Helper()
		status, err := q.learnerQuota(ctx, actor)
		if err != nil || status.Remaining != remaining || status.Limit != 10 || !status.ResetsAt.Equal(reset) {
			t.Fatalf("quota status: %+v %v (want %d remaining and reset %v)", status, err, remaining, reset)
		}
	}
	reset := utcMidnight.Add(24 * time.Hour)
	assertRemaining(second, owner, 9, reset)
	assertRemaining(second, other, 10, reset)

	var reserved atomic.Int32
	var group sync.WaitGroup
	for i := range 20 {
		q := quota
		if i%2 == 0 {
			q = second
		}
		group.Go(func() {
			if _, err := q.reserve(ctx, owner, FallbackModel, 1); err == nil {
				reserved.Add(1)
			} else if !errors.Is(err, ErrRateLimited) {
				t.Errorf("unexpected reservation result: %v", err)
			}
		})
	}
	group.Wait()
	if reserved.Load() != 9 {
		t.Fatalf("concurrent instances allowed %d calls, want 9", reserved.Load())
	}
	assertRemaining(quota, owner, 0, reset)
	assertRemaining(quota, other, 10, reset)
	for range 2 {
		if _, err := second.reserve(ctx, other, PrimaryModel, 1); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := quota.reserve(ctx, other, PrimaryModel, 1); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("shared application cap bypassed: %v", err)
	}

	now = reset.Add(-time.Second).In(now.Location())
	assertRemaining(quota, owner, 0, reset)
	now = reset.In(now.Location())
	assertRemaining(second, owner, 10, reset.Add(24*time.Hour))
	if err := quota.storeCooldown(ctx, PrimaryModel, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, err := second.reserve(ctx, owner, PrimaryModel, 1); !errors.Is(err, ErrProviderCooldown) {
		t.Fatalf("model cooldown lost: %v", err)
	}
	if _, err := second.reserve(ctx, owner, FallbackModel, 1); err != nil {
		t.Fatalf("model cooldown affected fallback: %v", err)
	}
	if err := quota.storeCooldown(ctx, "", now.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	restarted := makeQuota(secondPool, false)
	if _, err := restarted.reserve(ctx, other, FallbackModel, 1); !errors.Is(err, ErrProviderCooldown) {
		t.Fatalf("shared cooldown lost: %v", err)
	}
	now = now.Add(2 * time.Minute)
	if _, err := restarted.reserve(ctx, other, FallbackModel, 1); err != nil {
		t.Fatal(err)
	}
}
