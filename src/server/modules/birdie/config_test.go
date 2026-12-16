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
		{"missing key", map[string]string{"BIRDIE_ENABLED": "true", "BIRDIE_FREE_TIER_VERIFIED": "true"}, false, ErrInvalidConfiguration, "EXPLABS_API_KEY"},
		{"unverified", map[string]string{"BIRDIE_ENABLED": "true", "EXPLABS_API_KEY": "fixture"}, false, ErrInvalidConfiguration, "BIRDIE_FREE_TIER_VERIFIED"},
		{"invalid limit", map[string]string{"BIRDIE_ENABLED": "true", "EXPLABS_API_KEY": "fixture", "BIRDIE_FREE_TIER_VERIFIED": "true", "BIRDIE_GLOBAL_DAILY_LIMIT": "0"}, false, ErrInvalidConfiguration, "BIRDIE_GLOBAL_DAILY_LIMIT"},
		{"verified", map[string]string{"BIRDIE_ENABLED": "true", "EXPLABS_API_KEY": "fixture", "BIRDIE_FREE_TIER_VERIFIED": "true"}, true, nil, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := LoadConfig(func(key string) string { return tc.env[key] })
			if !errors.Is(err, tc.wantErr) || cfg.Enabled != tc.wantEnabled {
				t.Fatalf("enabled=%v, error=%v", cfg.Enabled, err)
			}
			if err != nil && (!strings.Contains(err.Error(), tc.wantSetting) ||
				strings.Contains(err.Error(), "fixture") || strings.Contains(err.Error(), "maybe")) {
				t.Fatalf("expected a sanitized diagnostic naming %s", tc.wantSetting)
			}
			if cfg.Enabled && (cfg.GlobalDailyLimit != 100 || cfg.Experiential.MaxTokens != 1000 || cfg.Experiential.ReasoningEffort != "low") {
				t.Fatal("unexpected default limits")
			}
		})
	}
}

func TestLoadExperientialConfig(t *testing.T) {
	for _, tc := range []struct{ setting, value string }{
		{"LLM_BASE_URL", "https://example.test"},
		{"LLM_BASE_URL", experientialBaseURL + "/chat/completions"},
		{"LLM_MODEL", "unsupported-model"},
		{"LLM_MAX_TOKENS", "0"},
		{"LLM_REASONING_EFFORT", "medium"},
	} {
		t.Run(tc.setting+tc.value, func(t *testing.T) {
			env := map[string]string{"EXPLABS_API_KEY": "fixture-token", tc.setting: tc.value}
			_, err := loadExperientialConfig(func(key string) string { return env[key] })
			if !errors.Is(err, ErrInvalidConfiguration) || !strings.Contains(err.Error(), tc.setting) {
				t.Fatalf("expected error naming %s, got %v", tc.setting, err)
			}
		})
	}
	env := map[string]string{"EXPLABS_API_KEY": "fixture-token",
		"LLM_BASE_URL": experientialBaseURL + "/", "LLM_MODEL": PrimaryModel,
		"LLM_MAX_TOKENS": "400", "LLM_REASONING_EFFORT": "high"}
	cfg, err := loadExperientialConfig(func(key string) string { return env[key] })
	if err != nil || cfg.BaseURL != experientialBaseURL || cfg.MaxTokens != 400 || cfg.ReasoningEffort != "high" {
		t.Fatalf("unexpected provider settings or error: %v", err)
	}

	env["LLM_MAX_TOKENS"] = "1500"
	cfg, err = loadExperientialConfig(func(key string) string { return env[key] })
	if err != nil || cfg.MaxTokens != 1000 {
		t.Fatalf("expected the per-request cap of 1000 output tokens, got %d: %v", cfg.MaxTokens, err)
	}
}

func TestAgenticBoundsConstants(t *testing.T) {
	if TotalTimeout <= PrimaryTimeout+AgentPlanTimeout {
		t.Fatalf("TotalTimeout (%v) must exceed primary + plan budgets", TotalTimeout)
	}
	if PlannerMaxTokens <= 0 || PlannerMaxTokens > MaxOutputTokens {
		t.Fatalf("invalid PlannerMaxTokens: %d", PlannerMaxTokens)
	}
	if MaxRetrievalRounds != 2 || MaxToolCallsPerRequest != 4 || MaxAgentLLMCalls != 3 || maxWorkingExcerpts != 4 {
		t.Fatal("agentic bounds do not match contract")
	}
}
