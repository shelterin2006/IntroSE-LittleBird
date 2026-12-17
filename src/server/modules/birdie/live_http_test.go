package birdie

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/shared/auth"
)

// TestBirdieLiveHTTP exercises real HTTP, quota persistence and the configured live
// gateway with synthetic text. It deliberately does not log conversation data.
func TestBirdieLiveHTTP(t *testing.T) {
	requireLiveProvider(t)
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Fatal("database required")
	}
	experiential, err := loadExperientialConfig(os.Getenv)
	if err != nil {
		t.Fatal(err)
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
	for _, name := range []string{"0022_birdie_quota", "0023_birdie_output_tokens"} {
		migration, err := os.ReadFile("../../../database/migrations/" + name + ".up.sql")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, string(migration)); err != nil {
			t.Fatal(err)
		}
	}
	quota, err := newPostgresQuota(ctx, pool, time.Now, 100, testBudgets(200000), true)
	if err != nil {
		t.Fatal(err)
	}
	const lessonID = "fixture-lesson"
	sources := &lessonSources{
		lesson: func(context.Context, string, string) (attempts.Lesson, error) {
			return attempts.Lesson{
				VersionRef: attempts.VersionRef{ID: lessonID, Version: 1},
				Teachings: []attempts.Teaching{{
					ID: "fixture-teaching", Title: "Time markers", Body: "Use since for a starting point.", DisplayPhase: "before",
				}},
			}, nil
		},
		allowLesson: func(ref attempts.VersionRef) bool { return ref.ID == lessonID && ref.Version == 1 },
	}
	service := &Service{Generator: NewExperientialClient(experiential, nil), Quota: quota, Resolver: ContextResolver{sources: sources}}
	router := chi.NewRouter()
	router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(auth.WithPrincipal(r.Context(), auth.Principal{UserID: "00000000-0000-4000-8000-000000000001", Role: auth.RoleLearner})))
		})
	})
	Register(router, service)
	server := httptest.NewServer(router)
	defer server.Close()
	response, err := http.Post(server.URL+"/api/birdie/chat", "application/json", strings.NewReader(`{"action":"EXPLAIN_WITH_SOURCES","context":{"type":"LESSON_TEACHING","id":"fixture-lesson"},"message":"When do I use since for a starting point?"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()

	if response.StatusCode != 200 {
		t.Fatalf("live HTTP status=%d", response.StatusCode)
	}
	if response.Header.Get("Cache-Control") != "no-store" {
		t.Fatal("missing no-store")
	}
	var reply struct {
		Data ChatResponse `json:"data"`
	}
	if err := json.NewDecoder(response.Body).Decode(&reply); err != nil || !strings.Contains(strings.ToLower(reply.Data.Answer), "since") ||
		len(reply.Data.Sources) != 1 || reply.Data.Sources[0].ID != "teaching:fixture-teaching@1:1" {
		t.Fatal("live response did not explain since using the approved fixture")
	}
	var before, afterRestart, afterNext int
	countReservations := func(count *int) {
		t.Helper()
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM birdie_quota_reservations").Scan(count); err != nil {
			t.Fatal(err)
		}
	}
	countReservations(&before)
	if before < 1 || before > MaxAgentLLMCalls+1 {
		t.Fatalf("chat used %d reservations (expected 1 to %d)", before, MaxAgentLLMCalls+1)
	}
	restarted, err := newPostgresQuota(ctx, pool, time.Now, 100, testBudgets(200000), false)
	if err != nil {
		t.Fatal(err)
	}
	countReservations(&afterRestart)
	if afterRestart != before {
		t.Fatalf("quota restart changed reservation count: %d to %d", before, afterRestart)
	}
	if _, err = restarted.reserve(ctx, "00000000-0000-4000-8000-000000000001", PrimaryModel, 0, 1); err != nil {
		t.Fatalf("restart denied: %v", err)
	}
	countReservations(&afterNext)
	if afterNext != before+1 {
		t.Fatalf("next reservation changed count from %d to %d; want exactly one new row", before, afterNext)
	}
	t.Log("HTTP 200; no-store; durable usage retained; reconstructed service permits next reservation")
}
