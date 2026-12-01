package media

import (
	"fmt"
	"net/url"
	"os"
	"strings"
)

const (
	stagingAppOrigin   = "https://staging-littlebird.shel.id.vn"
	stagingMediaOrigin = "https://media-staging.shel.id.vn"
	stagingBucket      = "littlebird-staging"
)

// ValidateConfigFromEnv rejects staging media and browser-origin drift before
// the API opens its database connection. Local and legacy environments retain
// their existing configuration behavior.
func ValidateConfigFromEnv() error {
	if os.Getenv("APP_ENV") != "staging" {
		return nil
	}
	return ValidateStagingConfig(os.Getenv("APP_BASE_URL"), os.Getenv("AUDIO_ALLOWED_ORIGINS"), os.Getenv("R2_PUBLIC_URL"), os.Getenv("R2_BUCKET"))
}

// ValidateStagingConfig returns field names only so configuration values and
// credentials cannot be copied into startup errors.
func ValidateStagingConfig(appOrigin, audioOrigins, mediaOrigin, bucket string) error {
	if !sameOrigin(appOrigin, stagingAppOrigin) {
		return fmt.Errorf("staging APP_BASE_URL must be the approved application origin")
	}
	if !sameOrigin(mediaOrigin, stagingMediaOrigin) {
		return fmt.Errorf("staging R2_PUBLIC_URL must be the approved media origin")
	}
	if strings.TrimSpace(bucket) != stagingBucket {
		return fmt.Errorf("staging R2_BUCKET must be the approved bucket")
	}
	if !sameOrigin(audioOrigins, stagingMediaOrigin) {
		return fmt.Errorf("staging AUDIO_ALLOWED_ORIGINS must be the approved media origin")
	}
	return nil
}

func sameOrigin(value, expected string) bool {
	u, err := url.Parse(value)
	return err == nil && u.Scheme == "https" && u.User == nil && u.Host != "" &&
		u.Path == "" && u.RawQuery == "" && u.Fragment == "" && u.String() == expected
}
