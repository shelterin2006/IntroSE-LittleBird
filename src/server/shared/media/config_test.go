package media

import (
	"strings"
	"testing"
)

func TestValidStagingConfig(t *testing.T) {
	if err := ValidateStagingConfig(stagingAppOrigin, stagingMediaOrigin, stagingMediaOrigin, stagingBucket); err != nil {
		t.Fatal(err)
	}
}

func TestStagingConfigFailsClosedWithoutDisclosingValues(t *testing.T) {
	cases := []struct{ name, app, audio, media, bucket string }{
		{"missing app", "", stagingMediaOrigin, stagingMediaOrigin, stagingBucket},
		{"wrong app", "https://private-value.invalid", stagingMediaOrigin, stagingMediaOrigin, stagingBucket},
		{"wrong audio", stagingAppOrigin, "https://private-value.invalid", stagingMediaOrigin, stagingBucket},
		{"multiple audio", stagingAppOrigin, stagingMediaOrigin + ",https://other.invalid", stagingMediaOrigin, stagingBucket},
		{"wrong media", stagingAppOrigin, stagingMediaOrigin, "https://private-value.invalid", stagingBucket},
		{"wrong bucket", stagingAppOrigin, stagingMediaOrigin, stagingMediaOrigin, "private-value"},
		{"media path", stagingAppOrigin, stagingMediaOrigin, stagingMediaOrigin + "/object", stagingBucket},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateStagingConfig(tc.app, tc.audio, tc.media, tc.bucket)
			if err == nil || strings.Contains(err.Error(), "private-value") {
				t.Fatalf("unsafe error: %v", err)
			}
		})
	}
}

func TestNonStagingConfigPreservesLegacyBehavior(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("APP_BASE_URL", "")
	t.Setenv("R2_BUCKET", "")
	if err := ValidateConfigFromEnv(); err != nil {
		t.Fatal(err)
	}
}

func TestStagingEnvironmentValidation(t *testing.T) {
	t.Setenv("APP_ENV", "staging")
	t.Setenv("APP_BASE_URL", stagingAppOrigin)
	t.Setenv("AUDIO_ALLOWED_ORIGINS", stagingMediaOrigin)
	t.Setenv("R2_PUBLIC_URL", stagingMediaOrigin)
	t.Setenv("R2_BUCKET", stagingBucket)
	if err := ValidateConfigFromEnv(); err != nil {
		t.Fatal(err)
	}
	t.Setenv("R2_BUCKET", "private-value")
	if err := ValidateConfigFromEnv(); err == nil || strings.Contains(err.Error(), "private-value") {
		t.Fatalf("staging drift was accepted or disclosed: %v", err)
	}
}
