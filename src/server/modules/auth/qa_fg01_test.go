package auth

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"littlebird/server/shared/authorization"
)

// TestQA_FG01_01_LoginLogoutAndWrongPassword covers ACC02-01 through ACC02-06:
// valid login (HttpOnly/SameSite=Lax cookie), email normalization, logout revocation,
// and identical generic 401 invalid_credentials for wrong password, unknown email,
// and disabled account.
func TestQA_FG01_01_LoginLogoutAndWrongPassword(t *testing.T) {
	pool := authDatabase(t)
	ctx := context.Background()
	h := NewHandler(pool, Config{SessionTTL: time.Hour, RequestsPerWindow: 100}, profileProbe)
	router := h.Routes()

	reg := authRequest(router, http.MethodPost, "/api/v1/auth/register",
		`{"email":"map3.demo@littlebird.local","password":"LittleBird123!","displayName":"Map3 Learner"}`)
	if reg.Code != http.StatusCreated {
		t.Fatalf("register: got %d (%s)", reg.Code, reg.Body.String())
	}

	// ACC02-01: Valid credentials -> 200, HttpOnly SameSite=Lax cookie, /auth/me returns learner.
	login := authRequest(router, http.MethodPost, "/api/v1/auth/login",
		`{"email":"map3.demo@littlebird.local","password":"LittleBird123!"}`)
	if login.Code != http.StatusOK {
		t.Fatalf("ACC02-01 valid login: got %d (%s)", login.Code, login.Body.String())
	}
	cookies := login.Result().Cookies()
	if len(cookies) == 0 || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteLaxMode {
		t.Fatalf("ACC02-01 cookie flags invalid: %+v", cookies)
	}
	me := authRequest(router, http.MethodGet, "/api/v1/auth/me", "", cookies...)
	if me.Code != http.StatusOK || !strings.Contains(me.Body.String(), `"role":"learner"`) {
		t.Fatalf("ACC02-01 authenticated /auth/me: got %d (%s)", me.Code, me.Body.String())
	}

	// ACC02-02: Mixed-case & whitespace email normalizes cleanly on login.
	normLogin := authRequest(router, http.MethodPost, "/api/v1/auth/login",
		`{"email":"  MAP3.DEMO@LittleBird.LOCAL  ","password":"LittleBird123!"}`)
	if normLogin.Code != http.StatusOK {
		t.Fatalf("ACC02-02 normalized email login: got %d (%s)", normLogin.Code, normLogin.Body.String())
	}

	// ACC02-03: Logout -> 204; replaying the revoked cookie must fail with 401.
	logout := authRequest(router, http.MethodPost, "/api/v1/auth/logout", "", cookies...)
	if logout.Code != http.StatusNoContent {
		t.Fatalf("ACC02-03 logout: got %d (%s)", logout.Code, logout.Body.String())
	}
	afterLogout := authRequest(router, http.MethodGet, "/api/v1/auth/me", "", cookies...)
	if afterLogout.Code != http.StatusUnauthorized {
		t.Fatalf("ACC02-03 replayed cookie after logout: got %d want 401", afterLogout.Code)
	}

	// ACC02-04: Wrong password -> 401 invalid_credentials without issuing any session cookie.
	wrong := authRequest(router, http.MethodPost, "/api/v1/auth/login",
		`{"email":"map3.demo@littlebird.local","password":"WrongPassword999!"}`)
	if wrong.Code != http.StatusUnauthorized || !strings.Contains(wrong.Body.String(), `"invalid_credentials"`) {
		t.Fatalf("ACC02-04 wrong password: got %d (%s)", wrong.Code, wrong.Body.String())
	}
	if len(wrong.Result().Cookies()) != 0 {
		t.Fatalf("ACC02-04 wrong password must not set session cookies, got %v", wrong.Result().Cookies())
	}

	// ACC02-05: Unknown email -> same 401 invalid_credentials (no user enumeration).
	unknown := authRequest(router, http.MethodPost, "/api/v1/auth/login",
		`{"email":"nobody@littlebird.local","password":"LittleBird123!"}`)
	if unknown.Code != http.StatusUnauthorized || !strings.Contains(unknown.Body.String(), `"invalid_credentials"`) {
		t.Fatalf("ACC02-05 unknown email: got %d (%s)", unknown.Code, unknown.Body.String())
	}

	// ACC02-06: Disabled account -> same 401 invalid_credentials.
	if _, err := pool.Exec(ctx, `UPDATE users SET status='disabled' WHERE email='map3.demo@littlebird.local'`); err != nil {
		t.Fatal(err)
	}
	disabled := authRequest(router, http.MethodPost, "/api/v1/auth/login",
		`{"email":"map3.demo@littlebird.local","password":"LittleBird123!"}`)
	if disabled.Code != http.StatusUnauthorized || !strings.Contains(disabled.Body.String(), `"invalid_credentials"`) {
		t.Fatalf("ACC02-06 disabled account: got %d (%s)", disabled.Code, disabled.Body.String())
	}
}

// TestQA_FG01_02_RoleAccessAndExpiredSession covers ACC02-07 through ACC02-09:
// learner accesses learner routes (200) and is denied admin routes (403);
// admin accesses admin routes (200) and is denied learner routes (403);
// guest and expired sessions receive 401 on both.
func TestQA_FG01_02_RoleAccessAndExpiredSession(t *testing.T) {
	pool := authDatabase(t)
	ctx := context.Background()
	h := NewHandler(pool, Config{SessionTTL: time.Hour, RequestsPerWindow: 100}, profileProbe)
	authRoutes := h.Routes()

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

	// ACC02-07: Role enforcement.
	assertStatus("ACC02-07 learner->learn", "/api/v1/learn/probe", http.StatusOK, learnerCookies...)
	assertStatus("ACC02-07 learner->admin", "/api/v1/admin/probe", http.StatusForbidden, learnerCookies...)
	assertStatus("ACC02-07 admin->admin", "/api/v1/admin/probe", http.StatusOK, adminCookies...)
	assertStatus("ACC02-07 admin->learn", "/api/v1/learn/probe", http.StatusForbidden, adminCookies...)

	// ACC02-08: Guest (no session cookie).
	assertStatus("ACC02-08 guest->learn", "/api/v1/learn/probe", http.StatusUnauthorized)
	assertStatus("ACC02-08 guest->admin", "/api/v1/admin/probe", http.StatusUnauthorized)

	// ACC02-09: Expired session in PostgreSQL -> 401 on both learner and admin endpoints.
	if _, err := pool.Exec(ctx, `UPDATE sessions SET expires_at = $1 WHERE user_id = (SELECT id FROM users WHERE email='map3.demo@littlebird.local')`,
		time.Now().Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	assertStatus("ACC02-09 expired->learn", "/api/v1/learn/probe", http.StatusUnauthorized, learnerCookies...)
	assertStatus("ACC02-09 expired->admin", "/api/v1/admin/probe", http.StatusUnauthorized, learnerCookies...)
}
