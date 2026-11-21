package auth

import (
	"littlebird/server/shared/authorization"
	"net/http"
	"net/http/httptest"
	"testing"
)

func okHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
}

func TestRequireAdmin(t *testing.T) {
	cases := []struct {
		name      string
		principal *Principal
		want      int
	}{
		{"guest", nil, http.StatusUnauthorized},
		{"empty user id", &Principal{Role: RoleAdmin}, http.StatusUnauthorized},
		{"learner", &Principal{UserID: "u1", Role: RoleLearner}, http.StatusForbidden},
		{"admin", &Principal{UserID: "u2", Role: RoleAdmin}, http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/api/v1/admin/lessons", nil)
			if tc.principal != nil {
				r = r.WithContext(WithPrincipal(r.Context(), *tc.principal))
			}
			w := httptest.NewRecorder()
			RequireAdmin(okHandler()).ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatalf("status = %d, want %d", w.Code, tc.want)
			}
		})
	}
}

func TestDevPrincipalRefusesOutsideDevelopment(t *testing.T) {
	for _, env := range []string{"", "staging", "production"} {
		if _, _, err := DevPrincipal(env, RoleAdmin); err == nil {
			t.Errorf("APP_ENV=%q: expected error", env)
		}
	}
	if _, _, err := DevPrincipal("development", "root"); err == nil {
		t.Error("expected unknown DEV_PRINCIPAL value to be rejected")
	}
}

func TestDevPrincipalIgnoresRequestHeaders(t *testing.T) {
	mw, p, err := DevPrincipal("development", RoleLearner)
	if err != nil || p == nil {
		t.Fatalf("unexpected: %v %v", p, err)
	}
	r := httptest.NewRequest(http.MethodGet, "/api/v1/admin/lessons", nil)
	r.Header.Set("X-Role", RoleAdmin)
	w := httptest.NewRecorder()
	mw(RequireAdmin(okHandler())).ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", w.Code)
	}
}

func TestDevPrincipalEmptyIsPassThrough(t *testing.T) {
	mw, p, err := DevPrincipal("production", "")
	if err != nil || p != nil {
		t.Fatalf("unexpected: %v %v", p, err)
	}
	w := httptest.NewRecorder()
	mw(RequireAdmin(okHandler())).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", w.Code)
	}
}

func TestFG01PrincipalReachesContentGuard(t *testing.T) {
	for _, tc := range []struct {
		role string
		want int
	}{{"admin", 200}, {"learner", 403}} {
		r := httptest.NewRequest(http.MethodGet, "/api/v1/admin/lessons", nil)
		r = r.WithContext(authorization.WithPrincipal(r.Context(), authorization.Principal{UserID: "u1", Role: tc.role}))
		w := httptest.NewRecorder()
		RequireAdmin(okHandler()).ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Fatalf("role %s: got %d want %d", tc.role, w.Code, tc.want)
		}
	}
}
