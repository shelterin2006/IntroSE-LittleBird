package birdie

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	defaultProviderBaseURL = "https://api.blacklionshop.com/v1"
	experientialBaseURL    = "https://api.experientiallabs.ai/v1"
	PrimaryModel           = "deepseek-v4.1-flash"
	FallbackModel          = "glm-5.3-flash"
	DefaultMaxConcurrency  = 3
	maxAllowedConcurrency  = 10
	TotalTimeout           = 60 * time.Second
	PrimaryTimeout         = 25 * time.Second
	AgentPlanTimeout       = 20 * time.Second
	AgentStepTimeout       = 20 * time.Second
	ResponseBudget         = time.Second
	MaxOutputTokens        = 1000
	PlannerMaxTokens       = 384
	MaxRetrievalRounds     = 2
	MaxToolCallsPerRequest = 4
	MaxToolCallsPerRound   = 2
	MaxAgentLLMCalls       = 3
)

var ErrInvalidConfiguration = errors.New("invalid Birdie configuration")

type Config struct {
	Enabled          bool
	Experiential     ExperientialConfig
	GlobalDailyLimit int
}

func LoadConfig(env func(string) string) (Config, error) {
	enabled, err := settingBool(env("BIRDIE_ENABLED"))
	if err != nil {
		return Config{}, fmt.Errorf("%w: BIRDIE_ENABLED must be a boolean", ErrInvalidConfiguration)
	}
	if !enabled {
		return Config{}, nil
	}

	verified, err := providerVerified(env)
	if err != nil || !verified {
		return Config{}, fmt.Errorf("%w: BIRDIE_FREE_TIER_VERIFIED (or BIRDIE_PROVIDER_VERIFIED) must be true", ErrInvalidConfiguration)
	}
	experiential, err := loadExperientialConfig(env)
	if err != nil {
		return Config{}, err
	}
	global, err := dailyLimit(env("BIRDIE_GLOBAL_DAILY_LIMIT"), 100)
	if err != nil {
		return Config{}, fmt.Errorf("%w: BIRDIE_GLOBAL_DAILY_LIMIT must be a positive integer", ErrInvalidConfiguration)
	}
	return Config{Enabled: true, Experiential: experiential, GlobalDailyLimit: global}, nil
}

func providerVerified(env func(string) string) (bool, error) {
	verifiedRaw := strings.TrimSpace(env("BIRDIE_PROVIDER_VERIFIED"))
	if verifiedRaw == "" {
		verifiedRaw = strings.TrimSpace(env("BIRDIE_FREE_TIER_VERIFIED"))
	}
	return settingBool(verifiedRaw)
}

type ExperientialConfig struct {
	APIKey          string
	BaseURL         string
	MaxTokens       int
	ReasoningEffort string
	MaxConcurrency  int
}

func loadExperientialConfig(env func(string) string) (ExperientialConfig, error) {
	baseURL := defaultProviderBaseURL
	if configured := strings.TrimRight(strings.TrimSpace(env("LLM_BASE_URL")), "/"); configured != "" {
		switch configured {
		case defaultProviderBaseURL, experientialBaseURL:
			baseURL = configured
		default:
			return ExperientialConfig{}, fmt.Errorf("%w: LLM_BASE_URL must be %s or %s", ErrInvalidConfiguration, defaultProviderBaseURL, experientialBaseURL)
		}
	}
	key := strings.TrimSpace(env("LLM_API_KEY"))
	if key == "" && baseURL == experientialBaseURL {
		key = strings.TrimSpace(env("EXPLABS_API_KEY"))
	}
	if key == "" {
		return ExperientialConfig{}, fmt.Errorf("%w: LLM_API_KEY is required for the configured provider", ErrInvalidConfiguration)
	}
	if model := strings.TrimSpace(env("LLM_MODEL")); model != "" && model != PrimaryModel {
		return ExperientialConfig{}, fmt.Errorf("%w: LLM_MODEL must be %s", ErrInvalidConfiguration, PrimaryModel)
	}
	if fallback := strings.TrimSpace(env("LLM_FALLBACK_MODEL")); fallback != "" && fallback != FallbackModel {
		return ExperientialConfig{}, fmt.Errorf("%w: LLM_FALLBACK_MODEL must be %s", ErrInvalidConfiguration, FallbackModel)
	}
	maxTokens, err := dailyLimit(strings.TrimSpace(env("LLM_MAX_TOKENS")), MaxOutputTokens)
	if err != nil {
		return ExperientialConfig{}, fmt.Errorf("%w: LLM_MAX_TOKENS must be a positive integer", ErrInvalidConfiguration)
	}
	maxConcurrency, err := dailyLimit(strings.TrimSpace(env("LLM_MAX_CONCURRENCY")), DefaultMaxConcurrency)
	if err != nil || maxConcurrency > maxAllowedConcurrency {
		return ExperientialConfig{}, fmt.Errorf("%w: LLM_MAX_CONCURRENCY must be between 1 and %d", ErrInvalidConfiguration, maxAllowedConcurrency)
	}
	effort := strings.TrimSpace(env("LLM_REASONING_EFFORT"))
	if effort == "" {
		effort = "low"
	}
	switch effort {
	case "none", "low", "high", "max":
	default:
		return ExperientialConfig{}, fmt.Errorf("%w: LLM_REASONING_EFFORT must be none, low, high or max", ErrInvalidConfiguration)
	}
	return ExperientialConfig{
		APIKey:          key,
		BaseURL:         baseURL,
		MaxTokens:       min(maxTokens, MaxOutputTokens),
		ReasoningEffort: effort,
		MaxConcurrency:  maxConcurrency,
	}, nil
}

func settingBool(value string) (bool, error) {
	if value == "" {
		return false, nil
	}
	result, err := strconv.ParseBool(value)
	if err != nil {
		return false, ErrInvalidConfiguration
	}
	return result, nil
}

func dailyLimit(value string, fallback int) (int, error) {
	if value == "" {
		return fallback, nil
	}
	limit, err := strconv.Atoi(value)
	if err != nil || limit <= 0 {
		return 0, ErrInvalidConfiguration
	}
	return limit, nil
}
