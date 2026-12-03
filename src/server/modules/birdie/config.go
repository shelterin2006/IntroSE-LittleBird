package birdie

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

const (
	PrimaryModel    = "qwen/qwen3.8-27b"
	FallbackModel   = "openai/gpt-oss-20b"
	TotalTimeout    = 15 * time.Second
	PrimaryTimeout  = 7 * time.Second
	ResponseBudget  = time.Second
	MaxOutputTokens = 600
)

var ErrInvalidConfiguration = errors.New("invalid Birdie configuration")

type Config struct {
	Enabled          bool
	APIKey           string
	UserDailyLimit   int
	GlobalDailyLimit int
}

func LoadConfig(env func(string) string) (Config, error) {
	enabled, err := settingBool(env("BIRDIE_ENABLED"))
	if err != nil {
		return Config{}, err
	}
	if !enabled {
		return Config{}, nil
	}

	verified, err := settingBool(env("BIRDIE_FREE_TIER_VERIFIED"))
	key := strings.TrimSpace(env("GROQ_API_KEY"))
	if err != nil || !verified || key == "" {
		return Config{}, ErrInvalidConfiguration
	}
	user, err := dailyLimit(env("BIRDIE_USER_DAILY_LIMIT"), 10)
	if err != nil {
		return Config{}, err
	}
	global, err := dailyLimit(env("BIRDIE_GLOBAL_DAILY_LIMIT"), 100)
	if err != nil || user > global {
		return Config{}, ErrInvalidConfiguration
	}
	return Config{Enabled: true, APIKey: key, UserDailyLimit: user, GlobalDailyLimit: global}, nil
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
