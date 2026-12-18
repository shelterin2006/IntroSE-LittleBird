package auth

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"littlebird/server/shared/authorization"
)

// TestQA_FG01_01_LoginLogoutAndWrongPassword verifies QA case FG01-01:
// valid login opens a session (200), logout revokes it (204), old session and
// wrong password are rejected (401).
func TestQA_FG01_01_LoginLogoutAndWrongPassword(t *testing.T) {
	pool := authDatabase(t)
	h := NewHandler(pool, Config{SessionTTL: time.Hour, RequestsPerWindow: 100}, profileProbe)
	router := h.Routes()

	reg := authRequest(router, http.MethodPost, "/api/v1/auth/register",
		`{"email":"map3.demo@littlebird.local","password":"LittleBird123!","displayName":"Map3 Learner"}`)
	if reg.Code != http.StatusCreated {
		t.Fatalf("register: got %d (%s)", reg.Code, reg.Body.String())
	}

	// Valid credentials -> 200 and session cookie grants access to /auth/me.
	login := authRequest(router, http.MethodPost, "/api/v1/auth/login",
		`{"email":"map3.demo@littlebird.local","password":"LittleBird123!"}`)
	if login.Code != http.StatusOK {
		t.Fatalf("valid login: got %d (%s)", login.Code, login.Body.String())
	}
	cookies := login.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("valid login did not set session cookie")
	}
	me := authRequest(router, http.MethodGet, "/api/v1/auth/me", "", cookies...)
	if me.Code != http.StatusOK || !strings.Contains(me.Body.String(), `"role":"learner"`) {
		t.Fatalf("authenticated /auth/me: got %d (%s)", me.Code, me.Body.String())
	}

	// Logout -> 204; replaying the revoked cookie must fail with 401.
	logout := authRequest(router, http.MethodPost, "/api/v1/auth/logout", "", cookies...)
	if logout.Code != http.StatusNoContent {
		t.Fatalf("logout: got %d (%s)", logout.Code, logout.Body.String())
	}
	afterLogout := authRequest(router, http.MethodGet, "/api/v1/auth/me", "", cookies...)
	if afterLogout.Code != http.StatusUnauthorized {
		t.Fatalf("replayed cookie after logout: got %d want 401", afterLogout.Code)
	}

	// Wrong password -> 401 without issuing any session cookie.
	wrong := authRequest(router, http.MethodPost, "/api/v1/auth/login",
		`{"email":"map3.demo@littlebird.local","password":"WrongPassword999!"}`)
	if wrong.Code != http.StatusUnauthorized {
		t.Fatalf("wrong password login: got %d want 401 (%s)", wrong.Code, wrong.Body.String())
	}
	if len(wrong.Result().Cookies()) != 0 {
		t.Fatalf("wrong password login must not set session cookies, got %v", wrong.Result().Cookies())
	}
}

// TestQA_FG01_02_RoleAccessAndExpiredSession verifies QA case FG01-02:
// learner accesses learner routes (200) and is denied admin routes (403);
// admin accesses admin routes (200) and is denied learner routes (403);
// guest and expired sessions receive 401 on both.
func TestQA_FG01_02_RoleAccessAndExpiredSession(t *testing.T) {
	pool := authDatabase(t)
	ctx := context.Background()
	h := NewHandler(pool, Config{SessionTTL: time.Hour, RequestsPerWindow: 100}, profileProbe)
	authRoutes := h.Routes()

	// Seed learner and admin accounts.
	for _, body := range []string{
		`{"email":"map3.demo@littlebird.local","password":"LittleBird123!","displayName":"Map3 Learner"}`,
		`{"email":"admin.demo@littlebird.local","password":"LittleBird123!","displayName":"Admin Operator"}`,
	} {
		if res := authRequest(authRoutes, http.MethodPost, "/api/v1/auth/register", body); res.Code != http.StatusCreated {
			t.Fatalf("register %s: got %d (%s)", body, res.Code, res.Body.String())
		}
	}
	if _, err := pool.Exec(ctx, `UPDATE users SET role='admin' WHERE email='admin.demo@littlebird.local'`); err != nil {
		t.Fatal(err)
	}

	learnerLogin := authRequest(authRoutes, http.MethodPost, "/api/v1/auth/login",
		`{"email":"map3.demo@littlebird.local","password":"LittleBird123!"}`)
	if learnerLogin.Code != http.StatusOK {
		t.Fatalf("learner login: %d", learnerLogin.Code)
	}
	learnerCookies := learnerLogin.Result().Cookies()

	adminLogin := authRequest(authRoutes, http.MethodPost, "/api/v1/auth/login",
		`{"email":"admin.demo@littlebird.local","password":"LittleBird123!"}`)
	if adminLogin.Code != http.StatusOK {
		t.Fatalf("admin login: %d", adminLogin.Code)
	}
	adminCookies := adminLogin.Result().Cookies()

	mux := http.NewServeMux()
	okHandler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.Handle("/api/v1/learn/probe", Authenticate(pool, authorization.RequireRole("learner", okHandler)))
	mux.Handle("/api/v1/admin/probe", Authenticate(pool, authorization.RequireRole("admin", okHandler)))

	assertStatus := func(label, path string, want int, cookies ...*http.Cookie) {
		t.Helper()
		res := authRequest(mux, http.MethodGet, path, "", cookies...)
		if res.Code != want {
			t.Fatalf("%s (%s): got %d want %d (%s)", label, path, res.Code, want, res.Body.String())
		}
	}

	// Role enforcement.
	assertStatus("learner->learn", "/api/v1/learn/probe", http.StatusOK, learnerCookies...)
	assertStatus("learner->admin", "/api/v1/admin/probe", http.StatusForbidden, learnerCookies...)
	assertStatus("admin->admin", "/api/v1/admin/probe", http.StatusOK, adminCookies...)
	assertStatus("admin->learn", "/api/v1/learn/probe", http.StatusForbidden, adminCookies...)

	// Guest (no session cookie).
	assertStatus("guest->learn", "/api/v1/learn/probe", http.StatusUnauthorized)
	assertStatus("guest->admin", "/api/v1/admin/probe", http.StatusUnauthorized)

	// Expire the learner's session in PostgreSQL -> 401 on both learner and admin endpoints.
	if _, err := pool.Exec(ctx, `UPDATE sessions SET expires_at = $1 WHERE user_id = (SELECT id FROM users WHERE email='map3.demo@littlebird.local')`,
		time.Now().Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	assertStatus("expired->learn", "/api/v1/learn/probe", http.StatusUnauthorized, learnerCookies...)
	assertStatus("expired->admin", "/api/v1/admin/probe", http.StatusUnauthorized, learnerCookies...)
}
