package birdie

import (
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestNewRuntimeIdentifiesInvalidSettings(t *testing.T) {
	validWindows := `[{"seconds":60,"requests":2,"tokens":10000},
		{"model":"` + PrimaryModel + `","seconds":60,"requests":2,"tokens":10000},
		{"model":"` + FallbackModel + `","seconds":60,"requests":2,"tokens":10000}]`
	for _, tc := range []struct {
		name        string
		windows     string
		imageCost   string
		wantSetting string
	}{
		{"malformed windows", "fixture-invalid", "2048", "BIRDIE_PROVIDER_WINDOWS"},
		{"invalid duration", `[{"seconds":604801,"requests":2,"tokens":10000}]`, "2048", "BIRDIE_PROVIDER_WINDOWS"},
		{"missing scopes", `[{"model":"` + PrimaryModel + `","seconds":60,"requests":2,"tokens":10000}]`, "2048", "BIRDIE_PROVIDER_WINDOWS"},
		{"invalid image cost", validWindows, "fixture-invalid", "BIRDIE_IMAGE_TOKEN_COST"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("BIRDIE_ENABLED", "true")
			t.Setenv("BIRDIE_FREE_TIER_VERIFIED", "true")
			t.Setenv("CLOUDFLARE_ACCOUNT_ID", "0123456789abcdef0123456789abcdef")
			t.Setenv("CLOUDFLARE_API_TOKEN", "fixture-secret")
			t.Setenv("BIRDIE_PROVIDER_WINDOWS", tc.windows)
			t.Setenv("BIRDIE_IMAGE_TOKEN_COST", tc.imageCost)

			// Invalid settings must stop initialization before any database access.
			service, err := NewRuntime(&pgxpool.Pool{}, nil, nil, false)
			if service != nil || !errors.Is(err, ErrInvalidConfiguration) {
				t.Fatal("invalid settings must leave Birdie disabled")
			}
			if !strings.Contains(err.Error(), tc.wantSetting) || strings.Contains(err.Error(), "fixture-") {
				t.Fatalf("expected a sanitized diagnostic naming %s", tc.wantSetting)
			}
		})
	}
}
