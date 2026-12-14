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
		{"missing key", map[string]string{"BIRDIE_ENABLED": "true", "BIRDIE_FREE_TIER_VERIFIED": "true"}, false, ErrInvalidConfiguration, "GEMINI_API_KEY"},
		{"unverified", map[string]string{"BIRDIE_ENABLED": "true", "GEMINI_API_KEY": "fixture"}, false, ErrInvalidConfiguration, "BIRDIE_FREE_TIER_VERIFIED"},
		{"invalid limit", map[string]string{"BIRDIE_ENABLED": "true", "GEMINI_API_KEY": "fixture", "BIRDIE_FREE_TIER_VERIFIED": "true", "BIRDIE_GLOBAL_DAILY_LIMIT": "0"}, false, ErrInvalidConfiguration, "BIRDIE_GLOBAL_DAILY_LIMIT"},
		{"verified", map[string]string{"BIRDIE_ENABLED": "true", "GEMINI_API_KEY": "fixture", "BIRDIE_FREE_TIER_VERIFIED": "true"}, true, nil, ""},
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
			if cfg.Enabled && (cfg.UserDailyLimit != 10 || cfg.GlobalDailyLimit != 100) {
				t.Fatal("unexpected default limits")
			}
		})
	}
}
