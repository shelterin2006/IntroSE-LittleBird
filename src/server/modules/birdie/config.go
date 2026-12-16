package birdie

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	experientialBaseURL    = "https://api.experientiallabs.ai/v1"
	PrimaryModel           = "deepseek-v4.1-flash-1214-uncensored:free"
	FallbackModel          = "gpt-6-luna:free"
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

	verified, err := settingBool(env("BIRDIE_FREE_TIER_VERIFIED"))
	if err != nil || !verified {
		return Config{}, fmt.Errorf("%w: BIRDIE_FREE_TIER_VERIFIED must be true", ErrInvalidConfiguration)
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

type ExperientialConfig struct {
	APIKey          string
	BaseURL         string
	MaxTokens       int
	ReasoningEffort string
}

func loadExperientialConfig(env func(string) string) (ExperientialConfig, error) {
	key := strings.TrimSpace(env("EXPLABS_API_KEY"))
	if key == "" {
		return ExperientialConfig{}, fmt.Errorf("%w: EXPLABS_API_KEY is required", ErrInvalidConfiguration)
	}
	if configured := strings.TrimRight(strings.TrimSpace(env("LLM_BASE_URL")), "/"); configured != "" && configured != experientialBaseURL {
		return ExperientialConfig{}, fmt.Errorf("%w: LLM_BASE_URL must be %s", ErrInvalidConfiguration, experientialBaseURL)
	}
	if model := strings.TrimSpace(env("LLM_MODEL")); model != "" && model != PrimaryModel {
		return ExperientialConfig{}, fmt.Errorf("%w: LLM_MODEL must be %s", ErrInvalidConfiguration, PrimaryModel)
	}
	maxTokens, err := dailyLimit(strings.TrimSpace(env("LLM_MAX_TOKENS")), MaxOutputTokens)
	if err != nil {
		return ExperientialConfig{}, fmt.Errorf("%w: LLM_MAX_TOKENS must be a positive integer", ErrInvalidConfiguration)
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
	return ExperientialConfig{APIKey: key, BaseURL: experientialBaseURL, MaxTokens: min(maxTokens, MaxOutputTokens), ReasoningEffort: effort}, nil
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
