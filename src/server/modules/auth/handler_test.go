package auth

import (
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestRegisterRejectsPrivilegedFields(t *testing.T) {
	handler := NewHandler(nil, Config{})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(
		`{"email":"a@example.com","password":"correct horse battery staple","displayName":"Learner","role":"admin"}`,
	))
	response := httptest.NewRecorder()
	handler.Routes().ServeHTTP(response, req)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d; body=%s", response.Code, http.StatusBadRequest, response.Body.String())
	}
}

func TestCookieIsHttpOnlyAndSameSiteLax(t *testing.T) {
	cookie := sessionCookie("opaque-token", Config{CookieSecure: true}, 3600)
	if cookie.Name != sessionCookieName || cookie.Value != "opaque-token" {
		t.Fatalf("unexpected cookie identity: %#v", cookie)
	}
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/api" {
		t.Fatalf("unsafe cookie attributes: %#v", cookie)
	}
}

func TestLogoutRejectsUntrustedOrigin(t *testing.T) {
	handler := NewHandler(nil, Config{})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	request.Header.Set("Origin", "https://attacker.test")
	response := httptest.NewRecorder()
	handler.Routes().ServeHTTP(response, request)
	if response.Code != http.StatusForbidden || len(response.Result().Cookies()) != 0 {
		t.Fatalf("untrusted logout: status=%d cookies=%v", response.Code, response.Result().Cookies())
	}
}

func TestLoginRejectsUntrustedOrigin(t *testing.T) {
	handler := NewHandler(nil, Config{})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"email":"a@example.com","password":"password"}`))
	request.Header.Set("Origin", "https://attacker.test")
	response := httptest.NewRecorder()
	handler.Routes().ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("untrusted login status=%d, want 403", response.Code)
	}
}

func TestAuthRoutesRateLimitByClientIP(t *testing.T) {
	handler := NewHandler(nil, Config{RequestsPerWindow: 1, RateLimitWindow: time.Minute})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{}`))
	first := httptest.NewRecorder()
	handler.Routes().ServeHTTP(first, request)
	if first.Code == http.StatusTooManyRequests {
		t.Fatalf("first request unexpectedly rate limited: %d", first.Code)
	}

	request = httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{}`))
	second := httptest.NewRecorder()
	handler.Routes().ServeHTTP(second, request)
	if second.Code != http.StatusTooManyRequests {
		t.Fatalf("second request status=%d, want 429", second.Code)
	}
	if !strings.Contains(second.Body.String(), `"code":"rate_limited"`) {
		t.Fatalf("rate-limit response does not follow API error envelope: %s", second.Body.String())
	}
}

func TestLoginReportsUnavailableBackendSeparatelyFromBadCredentials(t *testing.T) {
	handler := NewHandler(nil, Config{SessionTTL: time.Hour})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"email":"a@example.com","password":"valid-password"}`))
	response := httptest.NewRecorder()
	handler.Routes().ServeHTTP(response, request)
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("missing auth backend status=%d, want 503", response.Code)
	}
}

func TestSessionCookieReachesBirdieAndClearsLegacyPath(t *testing.T) {
	jar, _ := cookiejar.New(nil)
	login, _ := url.Parse("https://littlebird.test/api/v1/auth/login")
	legacy := sessionCookie("old", Config{CookieSecure: true}, 3600)
	legacy.Path = "/api/v1"
	jar.SetCookies(login, []*http.Cookie{legacy})
	response := httptest.NewRecorder()
	http.SetCookie(response, sessionCookie("new", Config{CookieSecure: true}, 3600))
	clearLegacySessionCookie(response, Config{CookieSecure: true})
	jar.SetCookies(login, response.Result().Cookies())
	for _, path := range []string{"/api/birdie/availability", "/api/birdie/chat", "/api/v1/auth/me"} {
		target, _ := url.Parse("https://littlebird.test" + path)
		cookies := jar.Cookies(target)
		if len(cookies) != 1 || cookies[0].Value != "new" {
			t.Fatalf("cookie not available on %s", path)
		}
	}
}
