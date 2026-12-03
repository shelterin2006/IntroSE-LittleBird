package birdie

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/delivery"
	lessonpostgres "littlebird/server/modules/lessons/persistence/postgres"
	"littlebird/server/modules/profile"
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

// NewRuntime uses the existing attempt persistence. Enabling another assessment
// mode requires coordinating its start writes with the fallback dispatch gate.
func NewRuntime(pool *pgxpool.Pool, media attempts.PinnedMediaReader, client *http.Client, questAttempts bool) (*Service, error) {
	cfg, err := LoadConfig(os.Getenv)
	if err != nil || !cfg.Enabled {
		return nil, err
	}
	if pool == nil {
		return nil, ErrInvalidConfiguration
	}
	var limits []struct {
		Model    string `json:"model"`
		Seconds  int    `json:"seconds"`
		Requests int    `json:"requests"`
		Tokens   int    `json:"tokens"`
	}
	if json.Unmarshal([]byte(os.Getenv("BIRDIE_PROVIDER_WINDOWS")), &limits) != nil {
		return nil, ErrInvalidConfiguration
	}

	budgets := make([]ProviderBudget, 0, len(limits))
	for _, l := range limits {
		if l.Seconds <= 0 || l.Seconds > 7*24*60*60 {
			return nil, ErrInvalidConfiguration
		}
		window := time.Duration(l.Seconds) * time.Second
		budgets = append(budgets, ProviderBudget{Model: l.Model, Window: window, Requests: l.Requests, Tokens: l.Tokens})
	}
	cost, err := strconv.Atoi(os.Getenv("BIRDIE_IMAGE_TOKEN_COST"))
	if err != nil || cost <= 0 {
		return nil, ErrInvalidConfiguration
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	quota, err := newPostgresQuota(ctx, pool, time.Now, cfg.UserDailyLimit, cfg.GlobalDailyLimit, budgets, os.Getenv("BIRDIE_QUOTA_BOOTSTRAP") == "confirmed-clear")
	if err != nil {
		return nil, err
	}

	store := lessonpostgres.NewStore(pool)
	review := SubmittedReviewReader{Pool: pool, Media: media, QuestAttempts: questAttempts, Approval: approvedVersions{
		questions:        versionList(os.Getenv("BIRDIE_APPROVED_QUESTIONS")),
		resources:        versionList(os.Getenv("BIRDIE_APPROVED_RESOURCES")),
		textAlternatives: versionList(os.Getenv("BIRDIE_APPROVED_TEXT_ALTERNATIVES")),
	}}
	practice := StoredPracticeReader{Profiles: profile.NewService(pool), Progress: store, Lessons: delivery.NewSQLContentReader(pool)}
	return &Service{
		Policy: AssessmentPolicy{EnabledModes: []AssessmentMode{Lesson}, Readers: map[AssessmentMode]StateReader{
			Lesson: store.HasActiveAttempt, // The shared table covers lesson and placement attempts.
		}},
		Resolver:  ContextResolver{Review: review, Practice: practice},
		Generator: NewGroqClient(cfg.APIKey, client), Quota: quota, ImageTokenCost: cost,
		DispatchFallback: PostgresFallback(pool, review),
	}, nil
}
