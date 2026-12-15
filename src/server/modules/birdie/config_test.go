package birdie

import (
	"errors"
	"strings"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	for _, tc := range []struct {
		name        string
		env         map[string]string
		wantEnabled bool
		wantErr     error
		wantSetting string
	}{
		{"disabled by default", nil, false, nil, ""},
		{"invalid flag", map[string]string{"BIRDIE_ENABLED": "maybe"}, false, ErrInvalidConfiguration, "BIRDIE_ENABLED"},
		{"missing key", map[string]string{"BIRDIE_ENABLED": "true", "BIRDIE_FREE_TIER_VERIFIED": "true"}, false, ErrInvalidConfiguration, "CLOUDFLARE_API_TOKEN"},
		{"unverified", map[string]string{"BIRDIE_ENABLED": "true", "CLOUDFLARE_API_TOKEN": "fixture"}, false, ErrInvalidConfiguration, "BIRDIE_FREE_TIER_VERIFIED"},
		{"invalid limit", map[string]string{"BIRDIE_ENABLED": "true", "CLOUDFLARE_API_TOKEN": "fixture", "BIRDIE_FREE_TIER_VERIFIED": "true", "BIRDIE_GLOBAL_DAILY_LIMIT": "0"}, false, ErrInvalidConfiguration, "BIRDIE_GLOBAL_DAILY_LIMIT"},
		{"verified", map[string]string{"BIRDIE_ENABLED": "true", "CLOUDFLARE_API_TOKEN": "fixture", "BIRDIE_FREE_TIER_VERIFIED": "true"}, true, nil, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := LoadConfig(func(key string) string {
				if key == "CLOUDFLARE_ACCOUNT_ID" {
					return "0123456789abcdef0123456789abcdef"
				}
				return tc.env[key]
			})
			if !errors.Is(err, tc.wantErr) || cfg.Enabled != tc.wantEnabled {
				t.Fatalf("enabled=%v, error=%v", cfg.Enabled, err)
			}
			if err != nil && (!strings.Contains(err.Error(), tc.wantSetting) ||
				strings.Contains(err.Error(), "fixture") || strings.Contains(err.Error(), "maybe")) {
				t.Fatalf("expected a sanitized diagnostic naming %s", tc.wantSetting)
			}
			if cfg.Enabled && (cfg.UserDailyLimit != 10 || cfg.GlobalDailyLimit != 100 || cfg.WorkersAI.MaxTokens != 500 || cfg.WorkersAI.ReasoningEffort != "low") {
				t.Fatal("unexpected default limits")
			}
		})
	}
}

func TestLoadWorkersAIConfig(t *testing.T) {
	const account = "0123456789abcdef0123456789abcdef"
	const baseURL = "https://api.cloudflare.com/client/v4/accounts/" + account + "/ai/v1"
	for _, tc := range []struct{ setting, value string }{
		{"CLOUDFLARE_ACCOUNT_ID", "wrong"},
		{"LLM_BASE_URL", "https://example.test"},
		{"LLM_BASE_URL", baseURL + "/chat/completions"},
		{"LLM_MODEL", "unsupported-model"},
		{"LLM_MAX_TOKENS", "0"},
		{"LLM_REASONING_EFFORT", "minimal"},
	} {
		t.Run(tc.setting+tc.value, func(t *testing.T) {
			env := map[string]string{"CLOUDFLARE_ACCOUNT_ID": account, "CLOUDFLARE_API_TOKEN": "fixture-token", tc.setting: tc.value}
			_, err := loadWorkersAIConfig(func(key string) string { return env[key] })
			if !errors.Is(err, ErrInvalidConfiguration) || !strings.Contains(err.Error(), tc.setting) {
				t.Fatalf("expected error naming %s, got %v", tc.setting, err)
			}
		})
	}
	env := map[string]string{"CLOUDFLARE_ACCOUNT_ID": account, "CLOUDFLARE_API_TOKEN": "fixture-token",
		"LLM_BASE_URL": baseURL + "/", "LLM_MODEL": PrimaryModel,
		"LLM_MAX_TOKENS": "400", "LLM_REASONING_EFFORT": "medium"}
	cfg, err := loadWorkersAIConfig(func(key string) string { return env[key] })
	if err != nil || cfg.BaseURL != baseURL || cfg.MaxTokens != 400 || cfg.ReasoningEffort != "medium" {
		t.Fatalf("unexpected provider settings or error: %v", err)
	}
}
