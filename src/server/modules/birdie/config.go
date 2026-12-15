package birdie

import (
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	PrimaryModel    = "@cf/qwen/qwen3.8-27b"
	FallbackModel   = "@cf/openai/gpt-oss-20b"
	TotalTimeout    = 15 * time.Second
	PrimaryTimeout  = 7 * time.Second
	ResponseBudget  = time.Second
	MaxOutputTokens = 500
)

var ErrInvalidConfiguration = errors.New("invalid Birdie configuration")

type Config struct {
	Enabled          bool
	WorkersAI        WorkersAIConfig
	UserDailyLimit   int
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
	workersAI, err := loadWorkersAIConfig(env)
	if err != nil {
		return Config{}, err
	}
	user, err := dailyLimit(env("BIRDIE_USER_DAILY_LIMIT"), 10)
	if err != nil {
		return Config{}, fmt.Errorf("%w: BIRDIE_USER_DAILY_LIMIT must be a positive integer", ErrInvalidConfiguration)
	}
	global, err := dailyLimit(env("BIRDIE_GLOBAL_DAILY_LIMIT"), 100)
	if err != nil {
		return Config{}, fmt.Errorf("%w: BIRDIE_GLOBAL_DAILY_LIMIT must be a positive integer", ErrInvalidConfiguration)
	}
	if user > global {
		return Config{}, fmt.Errorf("%w: BIRDIE_USER_DAILY_LIMIT exceeds BIRDIE_GLOBAL_DAILY_LIMIT", ErrInvalidConfiguration)
	}
	return Config{Enabled: true, WorkersAI: workersAI, UserDailyLimit: user, GlobalDailyLimit: global}, nil
}

type WorkersAIConfig struct {
	APIKey          string
	BaseURL         string
	MaxTokens       int
	ReasoningEffort string
}

func loadWorkersAIConfig(env func(string) string) (WorkersAIConfig, error) {
	key := strings.TrimSpace(env("CLOUDFLARE_API_TOKEN"))
	if key == "" {
		return WorkersAIConfig{}, fmt.Errorf("%w: CLOUDFLARE_API_TOKEN is required", ErrInvalidConfiguration)
	}
	accountID := strings.TrimSpace(env("CLOUDFLARE_ACCOUNT_ID"))
	if _, err := hex.DecodeString(accountID); len(accountID) != 32 || err != nil {
		return WorkersAIConfig{}, fmt.Errorf("%w: CLOUDFLARE_ACCOUNT_ID must be a 32-digit hexadecimal account ID", ErrInvalidConfiguration)
	}
	baseURL := "https://api.cloudflare.com/client/v4/accounts/" + accountID + "/ai/v1"
	if configured := strings.TrimRight(strings.TrimSpace(env("LLM_BASE_URL")), "/"); configured != "" && configured != baseURL {
		return WorkersAIConfig{}, fmt.Errorf("%w: LLM_BASE_URL must match the Cloudflare account endpoint", ErrInvalidConfiguration)
	}
	if model := strings.TrimSpace(env("LLM_MODEL")); model != "" && model != PrimaryModel {
		return WorkersAIConfig{}, fmt.Errorf("%w: LLM_MODEL must be %s", ErrInvalidConfiguration, PrimaryModel)
	}
	maxTokens, err := dailyLimit(strings.TrimSpace(env("LLM_MAX_TOKENS")), MaxOutputTokens)
	if err != nil {
		return WorkersAIConfig{}, fmt.Errorf("%w: LLM_MAX_TOKENS must be a positive integer", ErrInvalidConfiguration)
	}
	effort := strings.TrimSpace(env("LLM_REASONING_EFFORT"))
	if effort == "" {
		effort = "low"
	}
	switch effort {
	case "low", "medium", "xhigh":
	default:
		return WorkersAIConfig{}, fmt.Errorf("%w: LLM_REASONING_EFFORT must be low, medium or xhigh", ErrInvalidConfiguration)
	}
	return WorkersAIConfig{APIKey: key, BaseURL: baseURL, MaxTokens: maxTokens, ReasoningEffort: effort}, nil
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
