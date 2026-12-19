package birdie

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/delivery"
)

type approvedVersions struct {
	questions        map[string]bool
	resources        map[string]bool
	textAlternatives map[string]bool
}

func (a approvedVersions) AllowQuestion(ref attempts.VersionRef) bool {
	return a.questions[ref.ID+"@"+strconv.Itoa(ref.Version)]
}
func (a approvedVersions) AllowResource(ref attempts.VersionRef) bool {
	return a.resources[ref.ID+"@"+strconv.Itoa(ref.Version)]
}

func (a approvedVersions) AllowTextAlternative(ref attempts.VersionRef) bool {
	return a.textAlternatives[ref.ID+"@"+strconv.Itoa(ref.Version)]
}

func versionList(value string) map[string]bool {
	out := map[string]bool{}
	for _, ref := range strings.Split(value, ",") {
		if ref = strings.TrimSpace(ref); ref != "" {
			out[ref] = true
		}
	}
	return out
}

func autoApprovePublished(env func(string) string, ragEnabled bool) (bool, error) {
	appEnv := env("APP_ENV")
	if !ragEnabled || (appEnv != "staging" && appEnv != "production") {
		return false, nil
	}
	enabled, err := settingBool(env("BIRDIE_AUTO_APPROVE_PUBLISHED"))
	if err != nil {
		return false, fmt.Errorf("%w: BIRDIE_AUTO_APPROVE_PUBLISHED must be a boolean", ErrInvalidConfiguration)
	}
	return enabled, nil
}

func NewRuntime(pool *pgxpool.Pool, media attempts.PinnedMediaReader, client *http.Client, questAttempts bool) (*Service, error) {
	cfg, err := LoadConfig(os.Getenv)
	if err != nil || !cfg.Enabled {
		return nil, err
	}
	if pool == nil {
		return nil, fmt.Errorf("%w: Birdie requires a PostgreSQL pool", ErrInvalidConfiguration)
	}
	ragEnabled, err := settingBool(os.Getenv("BIRDIE_RAG_ENABLED"))
	if err != nil {
		return nil, err
	}
	autoApprove, err := autoApprovePublished(os.Getenv, ragEnabled)
	if err != nil {
		return nil, err
	}
	var limits []struct {
		Model    string `json:"model"`
		Seconds  int    `json:"seconds"`
		Requests int    `json:"requests"`
		Tokens   int    `json:"tokens"`
	}
	if json.Unmarshal([]byte(os.Getenv("BIRDIE_PROVIDER_WINDOWS")), &limits) != nil {
		return nil, fmt.Errorf("%w: BIRDIE_PROVIDER_WINDOWS must be a JSON array of provider limits", ErrInvalidConfiguration)
	}

	budgets := make([]ProviderBudget, 0, len(limits))
	for _, l := range limits {
		if l.Seconds <= 0 || l.Seconds > 7*24*60*60 {
			return nil, fmt.Errorf("%w: BIRDIE_PROVIDER_WINDOWS seconds must be between 1 and 604800", ErrInvalidConfiguration)
		}
		window := time.Duration(l.Seconds) * time.Second
		budgets = append(budgets, ProviderBudget{Model: l.Model, Window: window, Requests: l.Requests, Tokens: l.Tokens})
	}
	cost, err := strconv.Atoi(os.Getenv("BIRDIE_IMAGE_TOKEN_COST"))
	if err != nil || cost <= 0 {
		return nil, fmt.Errorf("%w: BIRDIE_IMAGE_TOKEN_COST must be a positive integer", ErrInvalidConfiguration)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	quota, err := newPostgresQuota(ctx, pool, time.Now, cfg.GlobalDailyLimit, budgets, os.Getenv("BIRDIE_QUOTA_BOOTSTRAP") == "confirmed-clear")
	if errors.Is(err, ErrInvalidConfiguration) {
		return nil, fmt.Errorf("%w: BIRDIE_PROVIDER_WINDOWS requires shared and per-model limits with positive requests and tokens", ErrInvalidConfiguration)
	}
	if err != nil {
		return nil, fmt.Errorf("initialize Birdie quota (check database access and migrations 0022 and 0023): %w", ErrQuotaStorage)
	}

	review := SubmittedReviewReader{Pool: pool, Media: media, QuestAttempts: questAttempts, autoApprovePublished: autoApprove, Approval: approvedVersions{
		questions:        versionList(os.Getenv("BIRDIE_APPROVED_QUESTIONS")),
		resources:        versionList(os.Getenv("BIRDIE_APPROVED_RESOURCES")),
		textAlternatives: versionList(os.Getenv("BIRDIE_APPROVED_TEXT_ALTERNATIVES")),
	}}
	resolver := ContextResolver{Review: review, Profile: SQLProfileReader{Pool: pool}}
	if ragEnabled {
		approvedLessons := versionList(os.Getenv("BIRDIE_APPROVED_LESSONS"))
		reader := delivery.NewSQLContentReader(pool)
		resolver.sources = &lessonSources{
			lesson:    reader.PublishedLessonReadOnly,
			catalogue: reader.ListPublishedReadOnly,
			review:    review.ResolveSourceReview,
			allowQuestion: func(ref attempts.VersionRef) bool {
				return autoApprove || review.Approval.AllowQuestion(ref)
			},
			allowLesson: func(ref attempts.VersionRef) bool {
				return autoApprove || approvedLessons[ref.ID+"@"+strconv.Itoa(ref.Version)]
			},
		}
	}
	return &Service{
		Resolver:         resolver,
		Generator:        NewExperientialClient(cfg.Experiential, client),
		Quota:            quota,
		ActiveAssessment: hasActiveMockAttempt(pool),
		ImageTokenCost:   cost,
		DispatchFallback: PostgresFallback(pool, review),
	}, nil
}

func hasActiveMockAttempt(pool *pgxpool.Pool) func(context.Context, string) (bool, error) {
	return func(ctx context.Context, actor string) (bool, error) {
		var active bool
		err := pool.QueryRow(ctx, `SELECT EXISTS (
			SELECT 1 FROM lesson_attempts
			WHERE owner_id = $1 AND kind = 'test' AND status = 'in_progress'
		)`, actor).Scan(&active)
		if err != nil {
			return false, ErrPolicyUnavailable
		}
		return active, nil
	}
}
