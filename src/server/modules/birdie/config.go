package birdie

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	PrimaryModel    = "gemini-3.1-flash-lite"
	FallbackModel   = "gemini-3.5-flash-lite"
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
		return Config{}, fmt.Errorf("%w: BIRDIE_ENABLED must be a boolean", ErrInvalidConfiguration)
	}
	if !enabled {
		return Config{}, nil
	}

	verified, err := settingBool(env("BIRDIE_FREE_TIER_VERIFIED"))
	if err != nil || !verified {
		return Config{}, fmt.Errorf("%w: BIRDIE_FREE_TIER_VERIFIED must be true", ErrInvalidConfiguration)
	}
	key := strings.TrimSpace(env("GEMINI_API_KEY"))
	if key == "" {
		return Config{}, fmt.Errorf("%w: GEMINI_API_KEY is required", ErrInvalidConfiguration)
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
