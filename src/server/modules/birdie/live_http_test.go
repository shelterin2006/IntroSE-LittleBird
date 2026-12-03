package birdie

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"littlebird/server/shared/auth"
)

// TestBirdieLiveHTTP exercises real HTTP, quota persistence and the real Groq
// gateway with synthetic text. It deliberately does not log conversation data.
func TestBirdieLiveHTTP(t *testing.T) {
	if os.Getenv("BIRDIE_LIVE_SMOKE") != "1" || os.Getenv("BIRDIE_FREE_TIER_VERIFIED") != "true" {
		t.Skip("opt-in Free Tier HTTP smoke")
	}
	url, key := os.Getenv("TEST_DATABASE_URL"), os.Getenv("GROQ_API_KEY")
	if url == "" || key == "" {
		t.Fatal("database and backend key required")
	}
	ctx := t.Context()
	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	schema := fmt.Sprintf("birdie_e2e_%d", time.Now().UnixNano())
	if _, err = admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer admin.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	migration, err := os.ReadFile("../../../database/migrations/0018_birdie_quota.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = pool.Exec(ctx, string(migration)); err != nil {
		t.Fatal(err)
	}
	quota, err := newPostgresQuota(ctx, pool, time.Now, 10, 100, testBudgets(200000), true)
	if err != nil {
		t.Fatal(err)
	}
	policy := AssessmentPolicy{EnabledModes: []AssessmentMode{Lesson}, Readers: map[AssessmentMode]StateReader{Lesson: func(context.Context, string) (bool, error) { return false, nil }}}
	service := &Service{Policy: policy, Generator: NewGroqClient(key, nil), Quota: quota}
	router := chi.NewRouter()
	router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(auth.WithPrincipal(r.Context(), auth.Principal{UserID: "00000000-0000-4000-8000-000000000001", Role: auth.RoleLearner})))
		})
	})
	Register(router, service)
	server := httptest.NewServer(router)
	defer server.Close()
	response, err := http.Post(server.URL+"/api/birdie/chat", "application/json", strings.NewReader(`{"action":"EXPLAIN_CONTENT","context":{"type":"FREE_CHAT"},"message":"Give one short example using since."}`))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	io.Copy(io.Discard, response.Body)
	if response.StatusCode != 200 {
		t.Fatalf("live HTTP status=%d", response.StatusCode)
	}
	if response.Header.Get("Cache-Control") != "no-store" {
		t.Fatal("missing no-store")
	}
	restarted, err := newPostgresQuota(ctx, pool, time.Now, 10, 100, testBudgets(200000), false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = restarted.reserve(ctx, "00000000-0000-4000-8000-000000000001", PrimaryModel, 1); err != nil {
		t.Fatalf("restart denied: %v", err)
	}
	var count int
	if err = pool.QueryRow(ctx, "SELECT count(*) FROM birdie_quota_reservations").Scan(&count); err != nil || count != 2 {
		t.Fatalf("reservation count=%d err=%v", count, err)
	}
	t.Log("HTTP 200; no-store; durable usage retained; reconstructed service permits next reservation")
}
