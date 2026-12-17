package birdie

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrQuotaStorage     = errors.New("QUOTA_STORAGE_UNAVAILABLE")
	ErrProviderCooldown = errors.New("PROVIDER_COOLDOWN")
)

func newPostgresQuota(ctx context.Context, pool *pgxpool.Pool, now func() time.Time, global int, budgets []ProviderBudget, confirmedClear bool) (*Quota, error) {
	q, err := NewQuota(now, time.Unix(0, 0), global, budgets)
	if err != nil {
		return nil, err
	}
	q.pool = pool
	// Unknown legacy application usage is held until the next local quota reset, once per database.
	initial := now().UTC().Truncate(24 * time.Hour).Add(24 * time.Hour)
	if confirmedClear {
		initial = time.Unix(0, 0)
	}
	if _, err = pool.Exec(ctx, "INSERT INTO birdie_quota_state VALUES ('bootstrap',$1) ON CONFLICT DO NOTHING", initial); err != nil {
		return nil, ErrQuotaStorage
	}
	return q, nil
}

func (q *Quota) locked(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := q.pool.Begin(ctx)
	if err != nil {
		return ErrQuotaStorage
	}
	defer tx.Rollback(context.WithoutCancel(ctx))
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(7093806280308)"); err != nil {
		return ErrQuotaStorage
	}
	if err := fn(tx); err != nil {
		return err
	}
	if tx.Commit(ctx) != nil {
		return ErrQuotaStorage
	}
	return nil
}

func (q *Quota) reserve(ctx context.Context, owner, model string, inputTokens, maxOutputTokens int) (*Reservation, error) {
	if q.pool == nil {
		return q.Reserve(owner, model, inputTokens, maxOutputTokens)
	}
	if owner == "" || inputTokens < 0 || maxOutputTokens <= 0 || (model != PrimaryModel && model != FallbackModel) {
		return nil, ErrInvalidConfiguration
	}
	r := &Reservation{}
	err := q.locked(ctx, func(tx pgx.Tx) error {
		now := q.now().UTC()
		var boot time.Time
		if tx.QueryRow(ctx, "SELECT blocked_until FROM birdie_quota_state WHERE scope='bootstrap'").Scan(&boot) != nil {
			return ErrQuotaStorage
		}
		if now.Before(boot) {
			return ErrRateLimited
		}
		var cooling bool
		if tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM birdie_quota_state WHERE scope IN ('provider',$1) AND blocked_until>$2)", "model:"+model, now).Scan(&cooling) != nil {
			return ErrQuotaStorage
		}
		if cooling {
			return ErrProviderCooldown
		}
		var global, learnerOutput int
		if tx.QueryRow(ctx, "SELECT count(*),COALESCE(sum(output_tokens) FILTER (WHERE learner_id=$1),0) FROM birdie_quota_reservations WHERE reserved_at >= $2", owner, now.Truncate(24*time.Hour)).Scan(&global, &learnerOutput) != nil {
			return ErrQuotaStorage
		}
		if global >= q.globalDaily {
			return ErrRateLimited
		}
		r.outputTokens = min(maxOutputTokens, LearnerDailyOutputTokens-learnerOutput)
		if r.outputTokens <= 0 {
			return ErrLearnerTokenLimit
		}
		tokens := inputTokens + r.outputTokens
		for _, b := range q.budgets {
			if b.Model != "" && b.Model != model {
				continue
			}
			var count int
			var used int64
			if tx.QueryRow(ctx, "SELECT count(*),COALESCE(sum(tokens),0) FROM birdie_quota_reservations WHERE reserved_at>$1 AND ($2='' OR model=$2)", now.Add(-b.Window), b.Model).Scan(&count, &used) != nil {
				return ErrQuotaStorage
			}
			if count >= b.Requests || used+int64(tokens) > int64(b.Tokens) {
				return ErrRateLimited
			}
		}
		if _, err := tx.Exec(ctx, "DELETE FROM birdie_quota_reservations WHERE reserved_at < $1", now.Add(-7*24*time.Hour)); err != nil {
			return ErrQuotaStorage
		}
		if tx.QueryRow(ctx, "INSERT INTO birdie_quota_reservations (learner_id,model,reserved_at,tokens,output_tokens) VALUES ($1,$2,$3,$4,$5) RETURNING id", owner, model, now, tokens, r.outputTokens).Scan(&r.id) != nil {
			return ErrQuotaStorage
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return r, nil
}

func (q *Quota) reconcile(ctx context.Context, r *Reservation, usage ModelResult) error {
	if q.pool == nil {
		q.Reconcile(r, usage, false)
		return nil
	}
	if usage.OutputTokens != nil && *usage.OutputTokens < 0 {
		usage.OutputTokens = nil
	}
	if usage.TotalTokens <= 0 && usage.OutputTokens == nil {
		return nil
	}
	return q.locked(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "UPDATE birdie_quota_reservations SET tokens=COALESCE(NULLIF($2,0),tokens),output_tokens=COALESCE($3,output_tokens),settled=true WHERE id=$1 AND NOT settled", r.id, max(0, usage.TotalTokens), usage.OutputTokens); err != nil {
			return ErrQuotaStorage
		}
		return nil
	})
}

func (q *Quota) modelInCooldown(ctx context.Context, model string) bool {
	now := q.now().UTC()
	if q.pool == nil {
		q.mu.Lock()
		defer q.mu.Unlock()
		return !now.Before(q.cooldown[""]) && now.Before(q.cooldown[model])
	}
	var modelOnly bool
	err := q.pool.QueryRow(ctx,
		"SELECT EXISTS(SELECT 1 FROM birdie_quota_state WHERE scope=$1 AND blocked_until>$2) AND NOT EXISTS(SELECT 1 FROM birdie_quota_state WHERE scope='provider' AND blocked_until>$2)",
		"model:"+model, now).Scan(&modelOnly)
	return err == nil && modelOnly
}

func (q *Quota) storeCooldown(ctx context.Context, model string, until time.Time) error {
	if q.pool == nil {
		q.Cooldown(model, until)
		return nil
	}
	scope := "provider"
	if model != "" {
		scope = "model:" + model
	}
	return q.locked(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "INSERT INTO birdie_quota_state VALUES ($1,$2) ON CONFLICT(scope) DO UPDATE SET blocked_until=GREATEST(birdie_quota_state.blocked_until,excluded.blocked_until)", scope, until); err != nil {
			return ErrQuotaStorage
		}
		return nil
	})
}
