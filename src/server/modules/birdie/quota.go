package birdie

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
	"sync"
	"time"
)

const LearnerDailyOutputTokens = 1000

var (
	ErrRateLimited       = errors.New("RATE_LIMITED")
	ErrLearnerTokenLimit = errors.New("LEARNER_TOKEN_LIMIT")
)

type ProviderBudget struct {
	Model    string // Empty means shared across both models.
	Window   time.Duration
	Requests int
	Tokens   int
}

type Quota struct {
	pool        *pgxpool.Pool
	mu          sync.Mutex
	now         func() time.Time
	notBefore   time.Time
	globalDaily int
	budgets     []ProviderBudget
	cooldown    map[string]time.Time
	calls       []*Reservation
}

type Reservation struct {
	id           int64
	owner, model string
	when         time.Time
	tokens       int
	outputTokens int
	unsent       bool
	settled      bool
}

// NewQuota accepts only verified budgets and a safe starting time determined by deployment.
func NewQuota(now func() time.Time, notBefore time.Time, globalDaily int, budgets []ProviderBudget) (*Quota, error) {
	if now == nil || notBefore.IsZero() || globalDaily <= 0 {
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
	return &Quota{now: now, notBefore: notBefore, globalDaily: globalDaily,
		budgets: append([]ProviderBudget(nil), budgets...), cooldown: map[string]time.Time{}}, nil
}

func (q *Quota) Reserve(owner, model string, inputTokens, maxOutputTokens int) (*Reservation, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	now := q.now().UTC()
	if now.Before(q.notBefore) || owner == "" || inputTokens < 0 || maxOutputTokens <= 0 || (model != PrimaryModel && model != FallbackModel) {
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
	daily, learnerOutput := 0, 0
	for _, call := range q.calls {
		if call.unsent || call.when.Before(cutoff) {
			continue
		}
		current = append(current, call)
		if !call.when.Before(day) {
			daily++
			if call.owner == owner {
				learnerOutput += call.outputTokens
			}
		}
	}
	clear(q.calls[len(current):])
	q.calls = current
	if daily >= q.globalDaily {
		return nil, ErrRateLimited
	}
	outputTokens := min(maxOutputTokens, LearnerDailyOutputTokens-learnerOutput)
	if outputTokens <= 0 {
		return nil, ErrLearnerTokenLimit
	}
	tokens := inputTokens + outputTokens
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
	call := &Reservation{owner: owner, model: model, when: now, tokens: tokens, outputTokens: outputTokens}
	q.calls = append(q.calls, call)
	return call, nil
}

// Reconcile keeps the conservative reservation unless verified provider usage is available,
// or the transport proves it wrote no request.
func (q *Quota) Reconcile(reservation *Reservation, usage ModelResult, provenUnsent bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if reservation == nil || reservation.settled {
		return
	}
	reservation.settled = true
	if provenUnsent {
		reservation.unsent = true
	} else {
		if usage.TotalTokens > 0 {
			reservation.tokens = usage.TotalTokens
		}
		if usage.OutputTokens != nil && *usage.OutputTokens >= 0 {
			reservation.outputTokens = *usage.OutputTokens
		}
	}
}

func (q *Quota) Cooldown(model string, until time.Time) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if (model == "" || model == PrimaryModel || model == FallbackModel) && until.After(q.cooldown[model]) {
		q.cooldown[model] = until
	}
}

// LearnerQuota reports the learner?s remaining output token budget.
type LearnerQuota struct {
	LimitTokens     int       `json:"limitTokens"`
	RemainingTokens int       `json:"remainingTokens"`
	ResetsAt        time.Time `json:"resetsAt"`
}

func (q *Quota) learnerQuota(ctx context.Context, owner string) (LearnerQuota, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	now := q.now().UTC()
	day := now.Truncate(24 * time.Hour)
	used := 0
	if q.pool != nil {
		if err := q.pool.QueryRow(ctx, "SELECT COALESCE(sum(output_tokens),0) FROM birdie_quota_reservations WHERE learner_id=$1 AND reserved_at >= $2", owner, day).Scan(&used); err != nil {
			return LearnerQuota{}, ErrQuotaStorage
		}
	} else {
		for _, call := range q.calls {
			if call.owner == owner && !call.unsent && !call.when.Before(day) {
				used += call.outputTokens
			}
		}
	}
	remaining := max(0, LearnerDailyOutputTokens-used)
	return LearnerQuota{LimitTokens: LearnerDailyOutputTokens, RemainingTokens: remaining, ResetsAt: day.Add(24 * time.Hour)}, nil
}
