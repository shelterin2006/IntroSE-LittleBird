package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestApplicationMountsAuthAndDoesNotExposeGuestIdentity(t *testing.T) {
	router := NewRouter(nil, Config{})
	res := httptest.NewRecorder()
	router.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil))
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("guest identity status=%d want=401", res.Code)
	}
	if res.Header().Get("X-Request-Id") == "" {
		t.Fatal("request has no correlation ID")
	}
	if !strings.Contains(res.Body.String(), `"requestId":"`+res.Header().Get("X-Request-Id")+`"`) {
		t.Fatalf("error envelope request ID differs from response header: %s", res.Body.String())
	}
}

func TestConfigRejectsInsecureProductionCookies(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("AUTH_COOKIE_SECURE", "false")
	if _, err := ConfigFromEnv(); err == nil {
		t.Fatal("production accepted insecure session cookies")
	}
}

func TestConfigHasSafeDevelopmentDefaults(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("AUTH_COOKIE_SECURE", "false")
	t.Setenv("AUTH_SESSION_TTL", "1h")
	t.Setenv("PORT", "8080")
	config, err := ConfigFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if config.Address != ":8080" || config.Auth.CookieSecure || config.Auth.SessionTTL.Seconds() != 3600 {
		t.Fatalf("unexpected application config: %#v", config)
	}
}
