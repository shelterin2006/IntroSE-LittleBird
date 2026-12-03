package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/database"
	"littlebird/server/shared/authorization"
	"littlebird/server/shared/db"
)

func authDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	var suffix [8]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		t.Fatal(err)
	}
	schema := "auth_test_" + hex.EncodeToString(suffix[:])
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = admin.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE")
		_ = admin.Close(ctx)
	})
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := db.ApplyMigrations(ctx, pool, database.Migrations, "migrations"); err != nil {
		t.Fatal(err)
	}
	// The test-only profile adapter exercises the agreed FG03 transaction contract.
	// It does not claim that the production FG03 module has been implemented.
	if _, err := pool.Exec(ctx, `CREATE TABLE profile_probe (
		user_id uuid PRIMARY KEY REFERENCES users(id), display_name text NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	return pool
}

func profileProbe(ctx context.Context, tx pgx.Tx, userID, displayName string) error {
	_, err := tx.Exec(ctx, `INSERT INTO profile_probe VALUES ($1,$2)`, userID, displayName)
	return err
}

func authRequest(router http.Handler, method, path, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://example.com")
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	return res
}

const registrationBody = `{"email":" Learner@Example.com ","password":"correct horse battery staple","displayName":"Phúc"}`
const loginBody = `{"email":"learner@example.com","password":"correct horse battery staple"}`

func TestConcurrentRegistrationCreatesExactlyOneUserAndProfile(t *testing.T) {
	pool := authDatabase(t)
	router := NewHandler(pool, Config{SessionTTL: time.Hour, RequestsPerWindow: 100}, profileProbe).Routes()
	var wg sync.WaitGroup
	results := make(chan int, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- authRequest(router, "POST", "/api/v1/auth/register", registrationBody).Code
		}()
	}
	wg.Wait()
	close(results)
	counts := map[int]int{}
	for status := range results {
		counts[status]++
	}
	if counts[201] != 1 || counts[409] != 1 {
		t.Fatalf("concurrent registration statuses=%v", counts)
	}
	var users, profiles int
	if err := pool.QueryRow(context.Background(), `SELECT (SELECT count(*) FROM users),(SELECT count(*) FROM profile_probe)`).Scan(&users, &profiles); err != nil || users != 1 || profiles != 1 {
		t.Fatalf("users=%d profiles=%d err=%v", users, profiles, err)
	}
}

func TestRegistrationAndSessionLifecycle(t *testing.T) {
	pool := authDatabase(t)
	h := NewHandler(pool, Config{SessionTTL: time.Hour, RequestsPerWindow: 100}, profileProbe)
	router := h.Routes()
	registered := authRequest(router, "POST", "/api/v1/auth/register", registrationBody)
	if registered.Code != 201 || len(registered.Result().Cookies()) != 0 {
		t.Fatalf("register: %d %s", registered.Code, registered.Body.String())
	}
	var users, profiles int
	if err := pool.QueryRow(context.Background(), `SELECT (SELECT count(*) FROM users), (SELECT count(*) FROM profile_probe)`).Scan(&users, &profiles); err != nil || users != 1 || profiles != 1 {
		t.Fatalf("registration counts users=%d profiles=%d err=%v", users, profiles, err)
	}
	duplicate := authRequest(router, "POST", "/api/v1/auth/register", registrationBody)
	if duplicate.Code != 409 {
		t.Fatalf("duplicate: %d %s", duplicate.Code, duplicate.Body.String())
	}
	login := authRequest(router, "POST", "/api/v1/auth/login", loginBody)
	if login.Code != 200 || len(login.Result().Cookies()) != 2 {
		t.Fatalf("login: %d %s", login.Code, login.Body.String())
	}
	cookie := login.Result().Cookies()[0]
	me := authRequest(router, "GET", "/api/v1/auth/me", "", cookie)
	if me.Code != 200 || !strings.Contains(me.Body.String(), `"role":"learner"`) {
		t.Fatalf("me: %d %s", me.Code, me.Body.String())
	}
	secondLogin := authRequest(router, "POST", "/api/v1/auth/login", loginBody)
	if secondLogin.Code != 200 {
		t.Fatalf("second login: %d %s", secondLogin.Code, secondLogin.Body.String())
	}
	currentCookie := secondLogin.Result().Cookies()[0]
	// Browsers send cookies with the more specific legacy path first.
	logout := authRequest(router, "POST", "/api/v1/auth/logout", "", cookie, currentCookie)
	cleared := logout.Result().Cookies()
	if logout.Code != 204 || len(cleared) != 2 || cleared[0].MaxAge != -1 || cleared[1].MaxAge != -1 ||
		cleared[0].Path != "/api/v1" || cleared[1].Path != "/api" {
		t.Fatalf("logout: %d %v", logout.Code, cleared)
	}
	for _, token := range []*http.Cookie{cookie, currentCookie} {
		if res := authRequest(router, "GET", "/api/v1/auth/me", "", token); res.Code != 401 {
			t.Fatalf("revoked session accepted: %d", res.Code)
		}
	}
	if res := authRequest(router, "POST", "/api/v1/auth/logout", "", cookie); res.Code != 204 {
		t.Fatalf("repeat logout: %d", res.Code)
	}
}

func TestCurrentUserMigratesOnlyValidLegacySessions(t *testing.T) {
	pool := authDatabase(t)
	config := Config{SessionTTL: time.Hour, CookieSecure: true, CookieDomain: "example.com"}
	h := NewHandler(pool, config, profileProbe)
	router := h.Routes()
	if registered := authRequest(router, "POST", "/api/v1/auth/register", registrationBody); registered.Code != http.StatusCreated {
		t.Fatalf("register: status=%d", registered.Code)
	}
	now := time.Now().UTC().Truncate(time.Second)
	h.now = func() time.Time { return now }
	originalExpiry := now.Add(25 * time.Minute)
	store := func(expires time.Time, revokedAt *time.Time) string {
		t.Helper()
		token, digest, err := NewSessionToken()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(t.Context(), `INSERT INTO sessions (user_id, token_hash, expires_at, revoked_at)
			SELECT id,$1,$2,$3 FROM users WHERE email='learner@example.com'`, digest, expires, revokedAt); err != nil {
			t.Fatal(err)
		}
		return token
	}

	token := store(originalExpiry, nil)
	legacy := sessionCookie(token, config, 1500)
	legacy.Path = "/api/v1"
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	bootstrap := &url.URL{Scheme: "https", Host: "example.com", Path: "/api/v1/auth/me"}
	birdie := &url.URL{Scheme: "https", Host: "example.com", Path: "/api/birdie/availability"}
	jar.SetCookies(bootstrap, []*http.Cookie{legacy})
	if len(jar.Cookies(birdie)) != 0 {
		t.Fatal("legacy cookie should not reach Birdie before session bootstrap")
	}
	res := authRequest(router, http.MethodGet, bootstrap.Path, "", jar.Cookies(bootstrap)...)
	if res.Code != http.StatusOK || res.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatalf("legacy session bootstrap: status=%d cache=%q", res.Code, res.Header().Get("Cache-Control"))
	}
	set := res.Result().Cookies()
	if len(set) != 2 {
		t.Fatalf("bootstrap issued %d cookies, want two", len(set))
	}
	current, deleted := set[0], set[1]
	if current.Name != sessionCookieName || current.Value != token || current.Path != "/api" ||
		current.Domain != config.CookieDomain || !current.HttpOnly || !current.Secure || current.SameSite != http.SameSiteLaxMode ||
		current.MaxAge != 0 || !current.Expires.Equal(originalExpiry) {
		t.Fatal("bootstrap must keep the verified token, original expiry and secure cookie attributes")
	}
	if deleted.Name != sessionCookieName || deleted.Path != "/api/v1" || deleted.MaxAge != -1 {
		t.Fatal("bootstrap must expire the legacy cookie")
	}
	jar.SetCookies(bootstrap, set)
	cookies := jar.Cookies(birdie)
	if len(cookies) != 1 || cookies[0].Value != token || len(jar.Cookies(bootstrap)) != 1 {
		t.Fatal("bootstrap must leave one session valid for both API paths")
	}
	middleware := Authenticate(pool, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	if got := authRequest(middleware, http.MethodGet, birdie.Path, "", cookies...).Code; got != http.StatusNoContent {
		t.Fatalf("Birdie middleware rejected the migrated session: %d", got)
	}
	for _, tc := range []struct {
		name, token string
	}{
		{"malformed", "invalid-token"},
		{"expired", store(now.Add(-time.Second), nil)},
		{"revoked", store(originalExpiry, &now)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := authRequest(router, http.MethodGet, bootstrap.Path, "", sessionCookie(tc.token, config, 1500))
			if res.Code != http.StatusUnauthorized || res.Header().Get("Cache-Control") != "private, no-store" || len(res.Result().Cookies()) != 0 {
				t.Fatalf("invalid bootstrap: status=%d cache=%q cookies=%d", res.Code, res.Header().Get("Cache-Control"), len(res.Result().Cookies()))
			}
		})
	}
}

func TestRegistrationRollsBackWhenProfileFails(t *testing.T) {
	pool := authDatabase(t)
	h := NewHandler(pool, Config{}, func(ctx context.Context, tx pgx.Tx, id, name string) error {
		if err := profileProbe(ctx, tx, id, name); err != nil {
			return err
		}
		return errors.New("profile initializer failed")
	})
	if res := authRequest(h.Routes(), "POST", "/api/v1/auth/register", registrationBody); res.Code != 500 {
		t.Fatalf("profile failure: %d", res.Code)
	}
	var rows int
	if err := pool.QueryRow(context.Background(), `SELECT (SELECT count(*) FROM users)+(SELECT count(*) FROM profile_probe)`).Scan(&rows); err != nil || rows != 0 {
		t.Fatalf("registration left %d orphan rows; err=%v", rows, err)
	}
}

func TestLoginUsesSameErrorForUnknownWrongAndDisabledCredentials(t *testing.T) {
	pool := authDatabase(t)
	router := NewHandler(pool, Config{SessionTTL: time.Hour, RequestsPerWindow: 100}, profileProbe).Routes()
	if res := authRequest(router, "POST", "/api/v1/auth/register", registrationBody); res.Code != 201 {
		t.Fatal(res.Body.String())
	}
	wrong := authRequest(router, "POST", "/api/v1/auth/login", `{"email":"learner@example.com","password":"incorrect password"}`)
	unknown := authRequest(router, "POST", "/api/v1/auth/login", `{"email":"unknown@example.com","password":"correct horse battery staple"}`)
	if _, err := pool.Exec(context.Background(), `UPDATE users SET status='disabled'`); err != nil {
		t.Fatal(err)
	}
	disabled := authRequest(router, "POST", "/api/v1/auth/login", loginBody)
	for _, res := range []*httptest.ResponseRecorder{wrong, unknown, disabled} {
		if res.Code != 401 || res.Body.String() != wrong.Body.String() || len(res.Result().Cookies()) != 0 {
			t.Fatalf("credential error differs: %d %s", res.Code, res.Body.String())
		}
	}
}

func TestInactiveSessionsAndRoleGuards(t *testing.T) {
	pool := authDatabase(t)
	h := NewHandler(pool, Config{SessionTTL: time.Hour, RequestsPerWindow: 100}, profileProbe)
	router := h.Routes()
	if res := authRequest(router, "POST", "/api/v1/auth/register", registrationBody); res.Code != 201 {
		t.Fatal(res.Body.String())
	}
	login := authRequest(router, "POST", "/api/v1/auth/login", loginBody)
	if login.Code != 200 {
		t.Fatal(login.Body.String())
	}
	cookie := login.Result().Cookies()[0]
	adminRoute := Authenticate(pool, authorization.RequireRole("admin", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(204)
	})))
	for _, tc := range []struct {
		name, sql         string
		wantMe, wantAdmin int
	}{
		{"learner", "", 200, 403},
		{"admin", `UPDATE users SET role='admin'`, 200, 204},
		{"disabled", `UPDATE users SET status='disabled'`, 401, 401},
		{"expired", `UPDATE users SET status='active'; UPDATE sessions SET expires_at=now()-interval '1 second'`, 401, 401},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.sql != "" {
				if _, err := pool.Exec(context.Background(), tc.sql); err != nil {
					t.Fatal(err)
				}
			}
			if res := authRequest(router, "GET", "/api/v1/auth/me", "", cookie); res.Code != tc.wantMe {
				t.Fatalf("me=%d want=%d", res.Code, tc.wantMe)
			}
			if res := authRequest(adminRoute, "GET", "/admin", "", cookie); res.Code != tc.wantAdmin {
				t.Fatalf("admin=%d want=%d", res.Code, tc.wantAdmin)
			}
		})
	}
}

func TestLogoutDoesNotReportSuccessWhenRevocationFails(t *testing.T) {
	pool := authDatabase(t)
	h := NewHandler(pool, Config{SessionTTL: time.Hour}, profileProbe)
	router := h.Routes()
	if res := authRequest(router, "POST", "/api/v1/auth/register", registrationBody); res.Code != 201 {
		t.Fatal(res.Body.String())
	}
	login := authRequest(router, "POST", "/api/v1/auth/login", loginBody)
	if login.Code != 200 {
		t.Fatal(login.Body.String())
	}
	_, err := pool.Exec(context.Background(), `CREATE FUNCTION fail_revoke() RETURNS trigger LANGUAGE plpgsql AS $$
	BEGIN RAISE EXCEPTION 'revocation unavailable'; END $$;
	CREATE TRIGGER fail_revoke BEFORE UPDATE ON sessions FOR EACH ROW EXECUTE FUNCTION fail_revoke()`)
	if err != nil {
		t.Fatal(err)
	}
	res := authRequest(router, "POST", "/api/v1/auth/logout", "", login.Result().Cookies()[0])
	if res.Code != 503 || len(res.Result().Cookies()) != 0 {
		t.Fatal(fmt.Sprintf("failed revocation reported success: status=%d cookies=%v", res.Code, res.Result().Cookies()))
	}
}
