package database_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"testing"
	"testing/fstest"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/database"
	"littlebird/server/shared/db"
)

// newSchema applies all migrations to an isolated schema in TEST_DATABASE_URL and drops it afterwards.
func newSchema(t *testing.T) *pgxpool.Pool {
	t.Helper()
	return schemaWithMigrations(t, database.Migrations)
}

func schemaWithMigrations(t *testing.T, migrations fs.FS) *pgxpool.Pool {
	t.Helper()
	pool := emptySchema(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if _, err := db.ApplyMigrations(ctx, pool, migrations, "migrations"); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return pool
}

// emptySchema creates an isolated, unmigrated schema in TEST_DATABASE_URL and drops it afterwards.
func emptySchema(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping PostgreSQL schema test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	buf := make([]byte, 6)
	_, _ = rand.Read(buf)
	schema := "db_test_" + hex.EncodeToString(buf)

	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	if _, err := conn.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatalf("create schema: %v", err)
	}
	_ = conn.Close(ctx)

	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		cctx, ccancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer ccancel()
		if c, err := pgx.Connect(cctx, url); err == nil {
			_, _ = c.Exec(cctx, "DROP SCHEMA "+schema+" CASCADE")
			_ = c.Close(cctx)
		}
	})
	return pool
}

func TestPracticeMigrationsFollowStagingMediaVersion(t *testing.T) {
	pool := newSchema(t)
	var count int
	err := pool.QueryRow(context.Background(), `
		SELECT count(*) FROM schema_migrations
		WHERE version IN ('0018_practice_sets', '0019_practice_listening_completeness', '0020_practice_publication')
	`).Scan(&count)
	if err != nil || count != 3 {
		t.Fatalf("expected all three practice migrations after staging media migration, got %d: %v", count, err)
	}
}

func TestFG05BackfillsEarliestCompletionAndDownPreservesResults(t *testing.T) {
	ctx := context.Background()
	prior := fstest.MapFS{}
	names, err := fs.Glob(database.Migrations, "migrations/000[1-8]*.up.sql")
	if err != nil || len(names) != 8 {
		t.Fatalf("pre-FG05 migrations: %v, %v", names, err)
	}
	for _, name := range names {
		body, err := fs.ReadFile(database.Migrations, name)
		if err != nil {
			t.Fatal(err)
		}
		prior[name] = &fstest.MapFile{Data: body}
	}
	pool := schemaWithMigrations(t, prior)
	_, err = pool.Exec(ctx, `
		INSERT INTO users (id,email,password_hash) VALUES
			('00000000-0000-4000-8000-000000000001','fg05a@test.local','!'),
			('00000000-0000-4000-8000-000000000002','fg05b@test.local','!');
		INSERT INTO lesson_attempts (id,owner_id,kind,target_id,content_version,status,manifest,started_at,submitted_at)
		SELECT format('10000000-0000-4000-8000-00000000000%s', n)::uuid,
			format('00000000-0000-4000-8000-00000000000%s', CASE WHEN n=3 THEN 2 ELSE 1 END)::uuid,
			CASE WHEN n=4 THEN 'diagnostic' ELSE 'lesson' END,
			'20000000-0000-4000-8000-000000000001',1,
			CASE WHEN n=5 THEN 'in_progress' ELSE 'submitted' END,'{}',
			'2026-11-20'::timestamptz, CASE WHEN n<>5 THEN '2026-11-21'::timestamptz END
		FROM generate_series(1,5) AS n;
		INSERT INTO attempt_results (attempt_id,schema_version,total_count,correct_count,incorrect_answered_count,unanswered_count,payload)
		SELECT id,1,1,0,0,1,'{}' FROM lesson_attempts WHERE status='submitted';`)
	if err != nil {
		t.Fatal(err)
	}
	fg05 := fstest.MapFS{}
	for _, suffix := range []string{"up", "down"} {
		name := "migrations/0009_fg05_progress." + suffix + ".sql"
		body, readErr := fs.ReadFile(database.Migrations, name)
		if readErr != nil {
			t.Fatal(readErr)
		}
		fg05[name] = &fstest.MapFile{Data: body}
	}
	applied, err := db.ApplyMigrations(ctx, pool, fg05, "migrations")
	if err != nil || len(applied) != 1 || applied[0] != "0009_fg05_progress" {
		t.Fatalf("FG05 migration: applied=%v err=%v", applied, err)
	}
	var count, amount int
	var recipients []string
	err = pool.QueryRow(ctx, `SELECT count(*), sum(amount), array_agg(right(attempt_id::text,1) ORDER BY attempt_id)
		FROM lesson_exp_awards`).Scan(&count, &amount, &recipients)
	if err != nil || count != 2 || amount != 20 || recipients[0] != "1" || recipients[1] != "3" {
		t.Fatalf("backfill: count=%d amount=%d recipients=%v err=%v", count, amount, recipients, err)
	}
	if applied, err := db.ApplyMigrations(ctx, pool, fg05, "migrations"); err != nil || len(applied) != 0 {
		t.Fatalf("repeat migration: %v, %v", applied, err)
	}
	for _, constraint := range []struct{ statement, state string }{
		{`INSERT INTO lessons (slug,title,toeic_part,skill,created_by,completion_exp)
			VALUES ('invalid-reward','Invalid reward',5,'reading','00000000-0000-4000-8000-000000000001',15)`, "23514"},
		{`INSERT INTO lesson_exp_awards (owner_id,lesson_id,attempt_id,amount,policy_version)
			SELECT owner_id,target_id,id,10,'test' FROM lesson_attempts WHERE right(id::text,1)='2'`, "23505"},
	} {
		if _, err := pool.Exec(ctx, constraint.statement); sqlState(err) != constraint.state {
			t.Fatalf("expected SQLSTATE %s, got %v", constraint.state, err)
		}
	}
	down, err := fs.ReadFile(database.Migrations, "migrations/0009_fg05_progress.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, string(down)); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM attempt_results`).Scan(&count); err != nil || count != 4 {
		t.Fatalf("results after down: %d, %v", count, err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM lesson_attempts`).Scan(&count); err != nil || count != 5 {
		t.Fatalf("attempts after down: %d, %v", count, err)
	}
}

func TestMigrationsAreIdempotent(t *testing.T) {
	pool := newSchema(t)
	applied, err := db.ApplyMigrations(context.Background(), pool, database.Migrations, "migrations")
	if err != nil || len(applied) != 0 {
		t.Fatalf("second run applied %v, err %v", applied, err)
	}
}

func TestCharacterAssetConstraints(t *testing.T) {
	pool := newSchema(t)
	ctx := context.Background()
	image := []byte("validated-image-probe")
	digest := randomDigest(t)
	var assetID string
	err := pool.QueryRow(ctx, `INSERT INTO character_assets
		(stable_key,version,display_name,mime_type,width,height,byte_length,sha256,image_data,alt_text,provenance)
		VALUES ('new-arrival-blue',1,'Blue New Arrival','image/png',16,16,$1,$2,$3,
		'Pixel-art learner in a blue jacket','Project-authored schema probe') RETURNING id::text`,
		len(image), digest, image).Scan(&assetID)
	if err != nil {
		t.Fatalf("valid character rejected: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO users (email,password_hash) VALUES ('avatar@db.test','!x')`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO profiles (user_id,display_name,avatar_asset_id)
		SELECT id,'Avatar User',$1 FROM users WHERE email='avatar@db.test'`, assetID); err != nil {
		t.Fatalf("valid profile avatar rejected: %v", err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM character_assets WHERE id=$1`, assetID); sqlState(err) != "23001" {
		t.Fatalf("referenced delete SQLSTATE=%q err=%v, want 23001", sqlState(err), err)
	}

	cases := []struct {
		name, statement, state string
	}{
		{"unsafe key", `INSERT INTO character_assets (stable_key,version,display_name,mime_type,width,height,byte_length,sha256,image_data,alt_text,provenance) VALUES ('../bad',1,'x','image/png',1,1,1,decode(repeat('00',32),'hex'),decode('00','hex'),'x','x')`, "23514"},
		{"unsupported mime", `INSERT INTO character_assets (stable_key,version,display_name,mime_type,width,height,byte_length,sha256,image_data,alt_text,provenance) VALUES ('bad-mime',1,'x','image/svg+xml',1,1,1,decode(repeat('01',32),'hex'),decode('00','hex'),'x','x')`, "23514"},
		{"length mismatch", `INSERT INTO character_assets (stable_key,version,display_name,mime_type,width,height,byte_length,sha256,image_data,alt_text,provenance) VALUES ('bad-length',1,'x','image/png',1,1,2,decode(repeat('02',32),'hex'),decode('00','hex'),'x','x')`, "23514"},
		{"retired without time", `INSERT INTO character_assets (stable_key,version,display_name,mime_type,width,height,byte_length,sha256,image_data,alt_text,provenance,status) VALUES ('bad-retired',1,'x','image/png',1,1,1,decode(repeat('03',32),'hex'),decode('00','hex'),'x','x','retired')`, "23514"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := pool.Exec(ctx, tc.statement)
			if got := sqlState(err); got != tc.state {
				t.Fatalf("SQLSTATE=%q err=%v want=%s", got, err, tc.state)
			}
		})
	}
}

func TestSessionConstraints(t *testing.T) {
	pool := newSchema(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `INSERT INTO users (email,password_hash) VALUES ('session@db.test','hash')`); err != nil {
		t.Fatal(err)
	}
	var userID string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM users WHERE email='session@db.test'`).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	digest := make([]byte, 32)
	if _, err := rand.Read(digest); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO sessions (user_id,token_hash,expires_at) VALUES ($1,$2,now()+interval '1 hour')`, userID, digest); err != nil {
		t.Fatalf("valid session rejected: %v", err)
	}
	for _, tc := range []struct {
		name, sql string
		args      []any
		state     string
	}{
		{"reused digest", `INSERT INTO sessions (user_id,token_hash,expires_at) VALUES ($1,$2,now()+interval '1 hour')`, []any{userID, digest}, "23505"},
		{"wrong digest length", `INSERT INTO sessions (user_id,token_hash,expires_at) VALUES ($1,$2,now()+interval '1 hour')`, []any{userID, []byte("short")}, "23514"},
		{"unknown user", `INSERT INTO sessions (user_id,token_hash,expires_at) VALUES ($1,$2,now()+interval '1 hour')`, []any{"00000000-0000-4000-8000-000000000000", randomDigest(t)}, "23503"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := pool.Exec(ctx, tc.sql, tc.args...)
			if got := sqlState(err); got != tc.state {
				t.Fatalf("SQLSTATE=%q err=%v want=%s", got, err, tc.state)
			}
		})
	}
}

func randomDigest(t *testing.T) []byte {
	t.Helper()
	digest := make([]byte, 32)
	if _, err := rand.Read(digest); err != nil {
		t.Fatal(err)
	}
	return digest
}

const (
	adminID   = "00000000-0000-4000-8000-00000000aaa1"
	lessonID  = "10000000-0000-4000-8000-00000000aaa1"
	question1 = "20000000-0000-4000-8000-00000000aaa1"
	question2 = "20000000-0000-4000-8000-00000000aaa2"
	option1A  = "30000000-0000-4000-8000-00000000a1a1"
	option2A  = "30000000-0000-4000-8000-00000000a2a1"
)

// fixture creates one user, one lesson and two questions with one option each.
func fixture(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	stmts := []string{
		`INSERT INTO users (id, email, password_hash, role) VALUES ('` + adminID + `', 'admin@db.test', '!x', 'admin')`,
		`INSERT INTO lessons (id, slug, title, toeic_part, skill, created_by)
			VALUES ('` + lessonID + `', 'part5-basics', 'Part 5', 5, 'reading', '` + adminID + `')`,
		`INSERT INTO questions (id, lesson_id, prompt, position, explanation) VALUES
			('` + question1 + `', '` + lessonID + `', 'Q1', 1, 'E1'),
			('` + question2 + `', '` + lessonID + `', 'Q2', 2, 'E2')`,
		`INSERT INTO question_options (id, question_id, label, text) VALUES
			('` + option1A + `', '` + question1 + `', 'A', 'a'),
			('` + option2A + `', '` + question2 + `', 'A', 'a')`,
	}
	for _, s := range stmts {
		if _, err := pool.Exec(ctx, s); err != nil {
			t.Fatalf("fixture: %v\n%s", err, s)
		}
	}
}

func sqlState(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code
	}
	return ""
}

// TestContentConstraints proves the schema rejects invalid content on its own, independent of any
// application code. SQLSTATE: 23505 unique, 23514 check, 23503 foreign key, 23502 not null.
func TestContentConstraints(t *testing.T) {
	pool := newSchema(t)
	fixture(t, pool)

	cases := []struct {
		name  string
		sql   string
		state string
	}{
		{"answer key pointing to another question's option",
			`INSERT INTO answer_keys (question_id, correct_option_id) VALUES ('` + question1 + `', '` + option2A + `')`, "23503"},
		{"second answer key for the same question",
			`INSERT INTO answer_keys (question_id, correct_option_id) VALUES
				('` + question1 + `', '` + option1A + `'), ('` + question1 + `', '` + option1A + `')`, "23505"},
		{"duplicate slug",
			`INSERT INTO lessons (slug, title, toeic_part, skill, created_by) VALUES ('part5-basics', 'x', 5, 'reading', '` + adminID + `')`, "23505"},
		{"slug with uppercase and spaces",
			`INSERT INTO lessons (slug, title, toeic_part, skill, created_by) VALUES ('Part 5', 'x', 5, 'reading', '` + adminID + `')`, "23514"},
		{"blank title",
			`INSERT INTO lessons (slug, title, toeic_part, skill, created_by) VALUES ('blank-title', '  ', 5, 'reading', '` + adminID + `')`, "23514"},
		{"TOEIC part 8",
			`INSERT INTO lessons (slug, title, toeic_part, skill, created_by) VALUES ('part8', 'x', 8, 'reading', '` + adminID + `')`, "23514"},
		{"unknown skill",
			`INSERT INTO lessons (slug, title, toeic_part, skill, created_by) VALUES ('writing', 'x', 5, 'writing', '` + adminID + `')`, "23514"},
		{"unknown status",
			`INSERT INTO lessons (slug, title, toeic_part, skill, status, created_by) VALUES ('deleted', 'x', 5, 'reading', 'deleted', '` + adminID + `')`, "23514"},
		{"version zero",
			`INSERT INTO lessons (slug, title, toeic_part, skill, version, created_by) VALUES ('v0', 'x', 5, 'reading', 0, '` + adminID + `')`, "23514"},
		{"creator that does not exist",
			`INSERT INTO lessons (slug, title, toeic_part, skill, created_by) VALUES ('ghost', 'x', 5, 'reading', '00000000-0000-4000-8000-000000000000')`, "23503"},
		{"duplicate question position",
			`INSERT INTO questions (lesson_id, prompt, position, explanation) VALUES ('` + lessonID + `', 'Q', 1, 'E')`, "23505"},
		{"question position zero",
			`INSERT INTO questions (lesson_id, prompt, position, explanation) VALUES ('` + lessonID + `', 'Q', 0, 'E')`, "23514"},
		{"question type other than single_choice",
			`INSERT INTO questions (lesson_id, prompt, type, position, explanation) VALUES ('` + lessonID + `', 'Q', 'multi', 3, 'E')`, "23514"},
		{"missing explanation",
			`INSERT INTO questions (lesson_id, prompt, position) VALUES ('` + lessonID + `', 'Q', 3)`, "23502"},
		{"blank explanation",
			`INSERT INTO questions (lesson_id, prompt, position, explanation) VALUES ('` + lessonID + `', 'Q', 3, ' ')`, "23514"},
		{"duplicate option label",
			`INSERT INTO question_options (question_id, label, text) VALUES ('` + question1 + `', 'A', 'again')`, "23505"},
		{"option label E",
			`INSERT INTO question_options (question_id, label, text) VALUES ('` + question1 + `', 'E', 'e')`, "23514"},
		{"blank option text",
			`INSERT INTO question_options (question_id, label, text) VALUES ('` + question1 + `', 'B', '')`, "23514"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := pool.Exec(context.Background(), tc.sql)
			if got := sqlState(err); got != tc.state {
				t.Fatalf("SQLSTATE = %q (err %v), want %s", got, err, tc.state)
			}
		})
	}

	// A key pointing to an option of the same question is accepted.
	if _, err := pool.Exec(context.Background(),
		`INSERT INTO answer_keys (question_id, correct_option_id) VALUES ($1, $2)`, question1, option1A); err != nil {
		t.Fatalf("valid answer key rejected: %v", err)
	}
}

// TestDeletingContentCascadesWithinContentOnly checks that deleting a lesson removes its own
// questions, options and keys, but is blocked by an ON DELETE RESTRICT reference from another module.
func TestDeletingContentCascadesWithinContentOnly(t *testing.T) {
	pool := newSchema(t)
	fixture(t, pool)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `INSERT INTO answer_keys (question_id, correct_option_id) VALUES ($1, $2)`, question1, option1A); err != nil {
		t.Fatal(err)
	}

	// Simulates attempt_items / diagnostic_questions, which must reference questions with RESTRICT.
	if _, err := pool.Exec(ctx, `CREATE TABLE attempt_items_probe (
		question_id uuid NOT NULL REFERENCES questions (id) ON DELETE RESTRICT)`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO attempt_items_probe VALUES ($1)`, question2); err != nil {
		t.Fatal(err)
	}
	_, err := pool.Exec(ctx, `DELETE FROM lessons WHERE id = $1`, lessonID)
	if got := sqlState(err); got != "23001" {
		t.Fatalf("delete of referenced content: SQLSTATE %q (err %v), want 23001", got, err)
	}

	if _, err := pool.Exec(ctx, `DELETE FROM attempt_items_probe`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM lessons WHERE id = $1`, lessonID); err != nil {
		t.Fatalf("delete unreferenced lesson: %v", err)
	}
	var remaining int
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM questions) + (SELECT count(*) FROM question_options)
		+ (SELECT count(*) FROM answer_keys)`).Scan(&remaining); err != nil {
		t.Fatal(err)
	}
	if remaining != 0 {
		t.Fatalf("%d content rows left after lesson delete", remaining)
	}
}

// TestSeedLoadsAndIsPublishable runs the development seed twice and checks the sample content meets
// the publication rules: 3–4 options, exactly one same-question key, explanations, part/skill match,
// and audio on every Listening question.
func TestSeedLoadsAndIsPublishable(t *testing.T) {
	pool := newSchema(t)
	ctx := context.Background()
	seed, err := os.ReadFile("seeds/content_dev.sql")
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if _, err := pool.Exec(ctx, string(seed)); err != nil {
			t.Fatalf("seed run %d: %v", i+1, err)
		}
	}

	var lessons, questions int
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM lessons), (SELECT count(*) FROM questions)`).
		Scan(&lessons, &questions); err != nil {
		t.Fatal(err)
	}
	if lessons != 2 || questions != 6 {
		t.Fatalf("seed produced %d lessons and %d questions, want 2 and 6", lessons, questions)
	}

	var violations int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM questions q JOIN lessons l ON l.id = q.lesson_id WHERE
		(SELECT count(*) FROM question_options o WHERE o.question_id = q.id) NOT BETWEEN 3 AND 4
		OR NOT EXISTS (SELECT 1 FROM answer_keys k WHERE k.question_id = q.id)
		OR btrim(q.explanation) = ''
		OR (l.toeic_part <= 4 AND (l.skill <> 'listening' OR q.audio_url IS NULL))
		OR (l.toeic_part >= 5 AND l.skill <> 'reading')`).Scan(&violations); err != nil {
		t.Fatal(err)
	}
	if violations != 0 {
		t.Fatalf("%d seeded questions break publication rules", violations)
	}

	for _, name := range []string{"part2-q1.wav", "part2-q2.wav", "part2-q3.wav"} {
		if _, err := os.Stat("seeds/media/" + name); err != nil {
			t.Errorf("seed audio %s missing: %v", name, err)
		}
	}
}
