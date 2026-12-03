package birdie

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
	"sync"
	"time"
)

var ErrRateLimited = errors.New("RATE_LIMITED")

type ProviderBudget struct {
	Model    string // Empty means shared across both models.
	Window   time.Duration
	Requests int
	Tokens   int
}

type Quota struct {
	pool                   *pgxpool.Pool
	mu                     sync.Mutex
	now                    func() time.Time
	notBefore              time.Time
	userDaily, globalDaily int
	budgets                []ProviderBudget
	cooldown               map[string]time.Time
	calls                  []*Reservation
}

type Reservation struct {
	id           int64
	owner, model string
	when         time.Time
	tokens       int
	unsent       bool
	settled      bool
}

// NewQuota accepts only verified budgets and a safe starting time determined by deployment.
func NewQuota(now func() time.Time, notBefore time.Time, userDaily, globalDaily int, budgets []ProviderBudget) (*Quota, error) {
	if now == nil || notBefore.IsZero() || userDaily <= 0 || globalDaily < userDaily {
		return nil, ErrInvalidConfiguration
	}
	scope := map[string]bool{}
	for _, budget := range budgets {
		if budget.Window <= 0 || budget.Requests <= 0 || budget.Tokens <= 0 ||
			(budget.Model != "" && budget.Model != PrimaryModel && budget.Model != FallbackModel) {
			return nil, ErrInvalidConfiguration
		}
		scope[budget.Model] = true
	}
	if !scope[""] || !scope[PrimaryModel] || !scope[FallbackModel] {
		return nil, ErrInvalidConfiguration
	}
	return &Quota{now: now, notBefore: notBefore, userDaily: userDaily, globalDaily: globalDaily,
		budgets: append([]ProviderBudget(nil), budgets...), cooldown: map[string]time.Time{}}, nil
}

func (q *Quota) Reserve(owner, model string, tokens int) (*Reservation, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	now := q.now().UTC()
	if now.Before(q.notBefore) || owner == "" || tokens <= 0 || (model != PrimaryModel && model != FallbackModel) {
		return nil, ErrInvalidConfiguration
	}
	if now.Before(q.cooldown[""]) || now.Before(q.cooldown[model]) {
		return nil, ErrRateLimited
	}
	day := now.Truncate(24 * time.Hour)
	cutoff := day
	for _, budget := range q.budgets {
		if since := now.Add(-budget.Window); since.Before(cutoff) {
			cutoff = since
		}
	}
	current := q.calls[:0]
	daily, learner := 0, 0
	for _, call := range q.calls {
		if call.unsent || call.when.Before(cutoff) {
			continue
		}
		current = append(current, call)
		if !call.when.Before(day) {
			daily++
			if call.owner == owner {
				learner++
			}
		}
	}
	clear(q.calls[len(current):])
	q.calls = current
	if daily >= q.globalDaily || learner >= q.userDaily {
		return nil, ErrRateLimited
	}
	for _, budget := range q.budgets {
		if budget.Model != "" && budget.Model != model {
			continue
		}
		calls, remaining := 0, budget.Tokens
		since := now.Add(-budget.Window)
		for _, call := range q.calls {
			if !call.when.After(since) || (budget.Model != "" && call.model != model) {
				continue
			}
			calls++
			if call.tokens >= remaining {
				remaining = 0
			} else {
				remaining -= call.tokens
			}
		}
		if calls >= budget.Requests || remaining < tokens {
			return nil, ErrRateLimited
		}
	}
	call := &Reservation{owner: owner, model: model, when: now, tokens: tokens}
	q.calls = append(q.calls, call)
	return call, nil
}

// Reconcile keeps the conservative reservation unless verified provider usage is available,
// or the transport proves it wrote no request.
func (q *Quota) Reconcile(reservation *Reservation, verifiedTokens int, provenUnsent bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if reservation == nil || reservation.settled {
		return
	}
	reservation.settled = true
	if provenUnsent {
		reservation.unsent = true
	} else if verifiedTokens > 0 {
		reservation.tokens = verifiedTokens
	}
}

func (q *Quota) Cooldown(model string, until time.Time) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if (model == "" || model == PrimaryModel || model == FallbackModel) && until.After(q.cooldown[model]) {
		q.cooldown[model] = until
	}
}

// LearnerQuota reports application model-call allowance, not provider capacity.
type LearnerQuota struct {
	Limit     int       `json:"limit"`
	Remaining int       `json:"remaining"`
	ResetsAt  time.Time `json:"resetsAt"`
}

func (q *Quota) learnerQuota(ctx context.Context, owner string) (LearnerQuota, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	now := q.now().UTC()
	day := now.Truncate(24 * time.Hour)
	used := 0
	if q.pool != nil {
		if err := q.pool.QueryRow(ctx, "SELECT count(*) FROM birdie_quota_reservations WHERE learner_id=$1 AND reserved_at >= $2", owner, day).Scan(&used); err != nil {
			return LearnerQuota{}, ErrQuotaStorage
		}
	} else {
		for _, call := range q.calls {
			if call.owner == owner && !call.unsent && !call.when.Before(day) {
				used++
			}
		}
	}
	remaining := max(0, q.userDaily-used)
	return LearnerQuota{Limit: q.userDaily, Remaining: remaining, ResetsAt: day.Add(24 * time.Hour)}, nil
}
