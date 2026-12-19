package main

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"littlebird/server/internal/fg07devtest"
	"littlebird/server/modules/lessons/attempts"
	lessonpersistence "littlebird/server/modules/lessons/persistence"
	questdev "littlebird/server/modules/quests/dev"
	"littlebird/server/shared/auth"
)

func TestParseLearnerEmails(t *testing.T) {
	want := []string{"one@example.test", "two@example.test"}
	got, err := parseSeedOptions([]string{"--learner-email", " one@example.test ", "--learner-email=two@example.test"})
	if err != nil || got.configPath != "" || !reflect.DeepEqual(got.learnerEmails, want) {
		t.Fatalf("learner emails=%v, error=%v", got, err)
	}
	for _, arguments := range [][]string{{"one@example.test"}, {"--learner-email= "}} {
		if _, err := parseSeedOptions(arguments); err == nil {
			t.Fatalf("unexpected arguments accepted: %v", arguments)
		}
	}
}

func TestParseAutomaticQuestOptions(t *testing.T) {
	options, err := parseSeedOptions([]string{"--quest-config=staging-quest.json"})
	if err != nil || options.configPath != "staging-quest.json" || len(options.learnerEmails) != 0 {
		t.Fatalf("automatic quest options=%+v, error=%v", options, err)
	}
}

func TestBootstrapRejectsUnsafeConfiguration(t *testing.T) {
	for _, tc := range []struct{ env, flag, principal, dsn, errorText string }{
		{env: "staging", principal: "learner", errorText: "empty DEV_PRINCIPAL"},
		{env: "production", flag: "true", errorText: "requires APP_ENV=development"},
		{env: "development", flag: "false", errorText: "requires FG07_DEV_ENABLED=true"},
		{env: "development", flag: "true", principal: "learner", errorText: "empty DEV_PRINCIPAL"},
		{env: "development", flag: "true", dsn: "host=localhost dbname=shared sslmode=disable", errorText: "disposable littlebird_fg07_dev"},
		{env: "development", flag: "true", dsn: "host=example.test dbname=littlebird_fg07_dev sslmode=disable", errorText: "loopback PostgreSQL"},
	} {
		t.Run(tc.errorText, func(t *testing.T) {
			t.Setenv("APP_ENV", tc.env)
			t.Setenv("FG07_DEV_ENABLED", tc.flag)
			t.Setenv("DEV_PRINCIPAL", tc.principal)
			t.Setenv("DATABASE_URL", tc.dsn)
			if err := run(seedOptions{}); err == nil || !strings.Contains(err.Error(), tc.errorText) {
				t.Fatalf("unexpected configuration result: %v", err)
			}
		})
	}
}

func TestSampleCatalogCannotBeSeededInProduction(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("DEV_PRINCIPAL", "")
	if err := run(seedOptions{configPath: "staging-quest.json"}); err == nil || !strings.Contains(err.Error(), "requires APP_ENV=staging") {
		t.Fatalf("production sample catalog seed = %v", err)
	}
}

func TestBootstrapRequiresPublishedLessonsAndKeepsExistingProgress(t *testing.T) {
	pool := fg07devtest.OpenDatabase(t)
	ctx := t.Context()
	const learner = "f6000000-0000-4000-8000-000000000001"
	const admin = "f6000000-0000-4000-8000-000000000002"
	const otherLearner = "f6000000-0000-4000-8000-000000000003"
	const firstLesson = "50000000-0000-4000-8000-000000000001"
	const secondLesson = "50000000-0000-4000-8000-000000000002"
	if _, err := pool.Exec(ctx, `INSERT INTO users (id, email, password_hash, role)
		VALUES ($1, 'one@example.test', '!x', 'learner'), ($2, 'admin@example.test', '!x', 'admin'),
		       ($3, 'two@example.test', '!x', 'learner')`, learner, admin, otherLearner); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{firstLesson, secondLesson} {
		lesson := attempts.Lesson{
			VersionRef: attempts.VersionRef{ID: id, Version: 1},
			Title:      "Bootstrap test lesson", Groups: []attempts.Group{}, Published: true,
		}
		if _, err := pool.Exec(ctx, `INSERT INTO lessons (id, slug, title, toeic_part, skill, status, created_by)
			VALUES ($1, $2, $3, 5, 'reading', 'draft', $4)`, id, "seed-test-"+id, lesson.Title, admin); err != nil {
			t.Fatal(err)
		}
		payload, err := lessonpersistence.EncodeLesson(lesson)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, "INSERT INTO fg04_lesson_manifests (lesson_id, content_version, payload) VALUES ($1, 1, $2)", id, payload); err != nil {
			t.Fatal(err)
		}
	}
	if err := bootstrap(ctx, pool, nil); err == nil || !strings.Contains(err.Error(), firstLesson) {
		t.Fatalf("unpublished activity was accepted: %v", err)
	}
	if _, err := pool.Exec(ctx, "UPDATE lessons SET status = 'published'"); err != nil {
		t.Fatal(err)
	}
	if err := bootstrap(ctx, pool, nil); err != nil {
		t.Fatal(err)
	}
	if err := bootstrap(ctx, pool, []string{"two@example.test", "missing@example.test"}); err == nil {
		t.Fatal("bootstrap accepted an unknown learner")
	}
	if err := bootstrap(ctx, pool, []string{"admin@example.test"}); err == nil {
		t.Fatal("bootstrap assigned a learner quest to an administrator")
	}
	options, err := parseSeedOptions([]string{"--learner-email", "ONE@example.test"})
	if err != nil {
		t.Fatal(err)
	}
	if err := bootstrap(ctx, pool, options.learnerEmails); err != nil {
		t.Fatal(err)
	}
	var assignmentCount int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM fg07_dev.assignments").Scan(&assignmentCount); err != nil || assignmentCount != 1 {
		t.Fatalf("invalid assignment was persisted: count=%d err=%v", assignmentCount, err)
	}

	router := chi.NewRouter()
	questdev.New(pool).Register(router)
	request := httptest.NewRequest(http.MethodPost, questdev.RoutePrefix+"/quests/dev-starter/checkpoints/dev-first-briefing/launch",
		strings.NewReader(`{"action":"start","operationId":"seed-test-start"}`))
	request.Header.Set("Content-Type", "application/json")
	request = request.WithContext(auth.WithPrincipal(request.Context(), auth.Principal{UserID: learner, Role: auth.RoleLearner}))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("could not start the assigned checkpoint: %d %s", response.Code, response.Body)
	}
	recordProgress := func() (string, int64) {
		t.Helper()
		var attempt string
		var revision int64
		err := pool.QueryRow(ctx, `SELECT b.attempt_id::text, r.revision FROM fg07_dev.bindings b
			JOIN fg07_dev.learner_revisions r USING (owner_id) WHERE b.owner_id = $1`, learner).Scan(&attempt, &revision)
		if err != nil {
			t.Fatal(err)
		}
		return attempt, revision
	}
	attemptBefore, revisionBefore := recordProgress()
	if err := bootstrap(ctx, pool, options.learnerEmails); err != nil {
		t.Fatal(err)
	}
	if err := questdev.SeedForLessons(ctx, pool, options.learnerEmails, [2]string{secondLesson, firstLesson}); err == nil {
		t.Fatal("bootstrap remapped the existing catalog")
	}
	attemptAfter, revisionAfter := recordProgress()
	if attemptAfter != attemptBefore || revisionAfter != revisionBefore {
		t.Fatalf("rerunning bootstrap changed the learner attempt or revision")
	}
}
