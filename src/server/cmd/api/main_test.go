package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/database"
	"littlebird/server/app"
	sessionauth "littlebird/server/modules/auth"
	"littlebird/server/modules/content"
	lessonattempts "littlebird/server/modules/lessons/attempts"
	lessonpersistence "littlebird/server/modules/lessons/persistence"
	"littlebird/server/shared/db"
)

func apiDatabase(t *testing.T) *pgxpool.Pool {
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
	schema := "api_test_" + hex.EncodeToString(suffix[:])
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
	return pool
}

func apiRequest(handler http.Handler, method, path, body, origin string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	return res
}

func registerAndLogin(t *testing.T, handler http.Handler, email, displayName string) *http.Cookie {
	t.Helper()
	password := "correct horse battery staple"
	registered := apiRequest(handler, http.MethodPost, "/api/v1/auth/register",
		`{"email":"`+email+`","password":"`+password+`","displayName":"`+displayName+`"}`,
		"http://example.com")
	if registered.Code != http.StatusCreated {
		t.Fatalf("register %s: %d %s", email, registered.Code, registered.Body.String())
	}
	login := apiRequest(handler, http.MethodPost, "/api/v1/auth/login",
		`{"email":"`+email+`","password":"`+password+`"}`, "http://example.com")
	if login.Code != http.StatusOK || len(login.Result().Cookies()) != 1 {
		t.Fatalf("login %s: %d %s", email, login.Code, login.Body.String())
	}
	return login.Result().Cookies()[0]
}

func TestProductionRouterUsesRealSessionRoleOwnershipAndOriginGuards(t *testing.T) {
	pool := apiDatabase(t)
	audio, err := content.NewAudioPolicy("")
	if err != nil {
		t.Fatal(err)
	}
	passThrough := func(next http.Handler) http.Handler { return next }
	handler := newAPIHandler(pool, app.Config{Auth: authConfigForTest()}, passThrough, nil, audio, nil, nil, nil)

	if res := apiRequest(handler, http.MethodGet, "/api/v1/lessons", "", ""); res.Code != http.StatusUnauthorized {
		t.Fatalf("missing session: %d %s", res.Code, res.Body.String())
	}
	spoofed := httptest.NewRequest(http.MethodGet, "/api/v1/lessons", nil)
	spoofed.Header.Set("X-User-ID", "00000000-0000-4000-8000-0000000000b1")
	spoofed.Header.Set("X-Role", "learner")
	spoofedRes := httptest.NewRecorder()
	handler.ServeHTTP(spoofedRes, spoofed)
	if spoofedRes.Code != http.StatusUnauthorized {
		t.Fatalf("identity headers changed principal: %d %s", spoofedRes.Code, spoofedRes.Body.String())
	}
	if res := apiRequest(handler, http.MethodPost, "/api/v1/lessons/10000000-0000-4000-8000-000000000001/attempts",
		`{"userId":"00000000-0000-4000-8000-0000000000b1","role":"learner"}`, "http://example.com"); res.Code != http.StatusUnauthorized {
		t.Fatalf("identity body changed principal: %d %s", res.Code, res.Body.String())
	}

	learnerA := registerAndLogin(t, handler, "learner-a@example.com", "Learner A")
	learnerB := registerAndLogin(t, handler, "learner-b@example.com", "Learner B")
	onboardingBody := `{"dailyStudyMinutes":45,"learningMotivation":"job_application","targetScore":750,"assessmentSkipped":false}`
	if res := apiRequest(handler, http.MethodPut, "/api/v1/onboarding/me", onboardingBody, "http://example.com", learnerA); res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `"targetScore":750`) {
		t.Fatalf("save onboarding: %d %s", res.Code, res.Body.String())
	}
	if res := apiRequest(handler, http.MethodGet, "/api/v1/onboarding/me", "", "", learnerA); res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `"dailyStudyMinutes":45`) || strings.Contains(res.Body.String(), "diagnosticCorrect") {
		t.Fatalf("read onboarding: %d %s", res.Code, res.Body.String())
	}
	forgedOnboarding := strings.TrimSuffix(onboardingBody, "}") + `,"assessmentResult":{"correctCount":99}}`
	if res := apiRequest(handler, http.MethodPut, "/api/v1/onboarding/me", forgedOnboarding, "http://example.com", learnerA); res.Code != http.StatusUnprocessableEntity {
		t.Fatalf("forged diagnostic accepted: %d %s", res.Code, res.Body.String())
	}
	if res := apiRequest(handler, http.MethodGet, "/api/v1/onboarding/me", "", "", learnerB); res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `"data":null`) {
		t.Fatalf("foreign onboarding leaked: %d %s", res.Code, res.Body.String())
	}
	invalidOnboarding := strings.Replace(onboardingBody, `"targetScore":750`, `"targetScore":751`, 1)
	if res := apiRequest(handler, http.MethodPut, "/api/v1/onboarding/me", invalidOnboarding, "http://example.com", learnerA); res.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid onboarding: %d %s", res.Code, res.Body.String())
	}
	if res := apiRequest(handler, http.MethodGet, "/api/v1/onboarding/me", "", "", learnerA); !strings.Contains(res.Body.String(), `"targetScore":750`) {
		t.Fatalf("invalid save changed onboarding: %d %s", res.Code, res.Body.String())
	}
	if res := apiRequest(handler, http.MethodGet, "/api/v1/lessons", "", "", learnerA); res.Code != http.StatusOK {
		t.Fatalf("learner list: %d %s", res.Code, res.Body.String())
	}
	if res := apiRequest(handler, http.MethodGet, "/api/v1/character-assets", "", "", learnerA); res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `"data":[]`) {
		t.Fatalf("character catalog: %d %s", res.Code, res.Body.String())
	}

	var learnerAID, learnerBID string
	if err := pool.QueryRow(context.Background(), `SELECT id::text FROM users WHERE email='learner-a@example.com'`).Scan(&learnerAID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(context.Background(), `SELECT id::text FROM users WHERE email='learner-b@example.com'`).Scan(&learnerBID); err != nil {
		t.Fatal(err)
	}
	manifest, err := lessonpersistence.EncodeManifest(lessonattempts.Manifest{
		Kind: lessonattempts.AttemptLesson, Target: lessonattempts.VersionRef{ID: "10000000-0000-4000-8000-000000000001", Version: 1},
		PlaybackPolicy: lessonattempts.PlaybackUnlimited, Groups: []lessonattempts.Group{},
	})
	if err != nil {
		t.Fatal(err)
	}
	attemptID := "20000000-0000-4000-8000-000000000001"
	if _, err := pool.Exec(context.Background(), `INSERT INTO lesson_attempts
		(id,owner_id,kind,target_id,content_version,status,manifest,started_at)
		VALUES ($1,$2,'lesson',$3,1,'in_progress',$4,now())`, attemptID, learnerAID,
		"10000000-0000-4000-8000-000000000001", manifest); err != nil {
		t.Fatal(err)
	}
	if res := apiRequest(handler, http.MethodGet, "/api/v1/attempts/"+attemptID, "", "", learnerB); res.Code != http.StatusNotFound {
		t.Fatalf("foreign attempt disclosure: %d %s", res.Code, res.Body.String())
	}
	if res := apiRequest(handler, http.MethodGet, "/api/v1/attempts/"+attemptID, "", "", learnerA); res.Code != http.StatusOK {
		t.Fatalf("owned attempt: %d %s", res.Code, res.Body.String())
	}
	for _, tc := range []struct {
		path   string
		cookie *http.Cookie
		status int
	}{
		{"/api/v1/attempts/" + attemptID + "/reward", learnerA, http.StatusConflict},
		{"/api/v1/attempts/" + attemptID + "/reward", learnerB, http.StatusNotFound},
		{"/api/v1/attempts/" + attemptID + "/reward", nil, http.StatusUnauthorized},
		{"/api/v1/progress/me/recommendations", learnerA, http.StatusOK},
		{"/api/v1/progress/me/recommendations", nil, http.StatusUnauthorized},
	} {
		var cookies []*http.Cookie
		if tc.cookie != nil {
			cookies = append(cookies, tc.cookie)
		}
		res := apiRequest(handler, http.MethodGet, tc.path, "", "", cookies...)
		if res.Code != tc.status || res.Header().Get("Cache-Control") != "private, no-store" {
			t.Fatalf("%s: %d %v %s", tc.path, res.Code, res.Header(), res.Body.String())
		}
	}
	if res := apiRequest(handler, http.MethodGet, "/api/v1/progress/me", "", "", learnerA); res.Code != http.StatusOK ||
		!strings.Contains(res.Body.String(), `"submittedCount":0`) || !strings.Contains(res.Body.String(), `"totalExp":0`) {
		t.Fatalf("in-progress summary: %d %s", res.Code, res.Body.String())
	}
	if res := apiRequest(handler, http.MethodGet, "/api/v1/progress/me/history", "", "", learnerA); res.Code != http.StatusOK ||
		!strings.Contains(res.Body.String(), `"items":[]`) {
		t.Fatalf("in-progress history: %d %s", res.Code, res.Body.String())
	}

	denied := apiRequest(handler, http.MethodPost, "/api/v1/lessons/10000000-0000-4000-8000-000000000001/attempts", "{}", "https://evil.example", learnerA)
	if denied.Code != http.StatusForbidden || !strings.Contains(denied.Body.String(), `"code":"ORIGIN_DENIED"`) {
		t.Fatalf("cross-origin mutation: %d %s", denied.Code, denied.Body.String())
	}

	if _, err := pool.Exec(context.Background(), `UPDATE users SET role='admin' WHERE id=$1`, learnerBID); err != nil {
		t.Fatal(err)
	}
	if res := apiRequest(handler, http.MethodGet, "/api/v1/lessons", "", "", learnerB); res.Code != http.StatusForbidden {
		t.Fatalf("admin used learner route: %d %s", res.Code, res.Body.String())
	}
	if res := apiRequest(handler, http.MethodGet, "/api/v1/progress/me/history", "", "", learnerB); res.Code != http.StatusForbidden {
		t.Fatalf("admin used learner history: %d %s", res.Code, res.Body.String())
	}
	if res := apiRequest(handler, http.MethodGet, "/api/v1/character-assets", "", "", learnerB); res.Code != http.StatusForbidden {
		t.Fatalf("admin used learner character route: %d %s", res.Code, res.Body.String())
	}
	if res := apiRequest(handler, http.MethodGet, "/api/v1/admin/lessons", "", "", learnerB); res.Code != http.StatusOK {
		t.Fatalf("admin content route: %d %s", res.Code, res.Body.String())
	}
	practicePath := "/api/v1/admin/map-locations/10000000-0000-4000-8000-000000000001/practice-sets"
	draftBody := `{"targetLevel":2,"setKey":"grammar"}`
	if res := apiRequest(handler, http.MethodPost, practicePath, draftBody, "https://evil.example", learnerB); res.Code != http.StatusForbidden ||
		!strings.Contains(res.Body.String(), `"code":"ORIGIN_DENIED"`) {
		t.Fatalf("cross-origin practice draft: %d %s", res.Code, res.Body.String())
	}

	if _, err := pool.Exec(context.Background(), `UPDATE sessions SET expires_at=now()-interval '1 second' WHERE user_id=$1`, learnerAID); err != nil {
		t.Fatal(err)
	}
	if res := apiRequest(handler, http.MethodGet, "/api/v1/lessons", "", "", learnerA); res.Code != http.StatusUnauthorized {
		t.Fatalf("expired session: %d %s", res.Code, res.Body.String())
	}
	if res := apiRequest(handler, http.MethodGet, "/api/v1/progress/me/history", "", "", learnerA); res.Code != http.StatusUnauthorized {
		t.Fatalf("expired learner history session: %d %s", res.Code, res.Body.String())
	}
	if _, err := pool.Exec(context.Background(), `UPDATE sessions SET expires_at=now()+interval '1 hour',revoked_at=now() WHERE user_id=$1`, learnerAID); err != nil {
		t.Fatal(err)
	}
	if res := apiRequest(handler, http.MethodGet, "/api/v1/lessons", "", "", learnerA); res.Code != http.StatusUnauthorized {
		t.Fatalf("revoked session: %d %s", res.Code, res.Body.String())
	}
	if _, err := pool.Exec(context.Background(), `UPDATE users SET status='disabled' WHERE id=$1`, learnerBID); err != nil {
		t.Fatal(err)
	}
	if res := apiRequest(handler, http.MethodGet, "/api/v1/admin/lessons", "", "", learnerB); res.Code != http.StatusUnauthorized {
		t.Fatalf("disabled account: %d %s", res.Code, res.Body.String())
	}
}

func authConfigForTest() sessionauth.Config {
	return sessionauth.Config{SessionTTL: time.Hour, RequestsPerWindow: 100, RateLimitWindow: time.Minute}
}
