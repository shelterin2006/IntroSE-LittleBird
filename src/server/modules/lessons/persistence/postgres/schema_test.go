package postgres_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/database"
	"littlebird/server/shared/db"
)

func newSchema(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping FG04 PostgreSQL schema test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	buf := make([]byte, 6)
	_, _ = rand.Read(buf)
	schema := "fg04_schema_" + hex.EncodeToString(buf)
	admin, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	_ = admin.Close(ctx)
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
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()
		if conn, connectErr := pgx.Connect(cleanupCtx, url); connectErr == nil {
			_, _ = conn.Exec(cleanupCtx, "DROP SCHEMA "+schema+" CASCADE")
			_ = conn.Close(cleanupCtx)
		}
	})
	if _, err := db.ApplyMigrations(ctx, pool, database.Migrations, "migrations"); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return pool
}

func sqlState(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code
	}
	return ""
}

const (
	adminID   = "00000000-0000-4000-8000-00000000aaa1"
	learnerID = "00000000-0000-4000-8000-00000000bbb1"
	lessonID  = "10000000-0000-4000-8000-00000000aaa1"
	groupID   = "11000000-0000-4000-8000-00000000aaa1"
	question1 = "20000000-0000-4000-8000-00000000aaa1"
	question2 = "20000000-0000-4000-8000-00000000aaa2"
	option1A  = "30000000-0000-4000-8000-00000000a1a1"
	option2A  = "30000000-0000-4000-8000-00000000a2a1"
	attemptID = "40000000-0000-4000-8000-00000000aaa1"
)

func seedAttemptFixture(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	statements := []string{
		`INSERT INTO users (id,email,password_hash,role) VALUES
			('` + adminID + `','admin@fg04.test','!x','admin'),
			('` + learnerID + `','learner@fg04.test','!x','learner')`,
		`INSERT INTO lessons (id,slug,title,toeic_part,skill,status,version,created_by)
			VALUES ('` + lessonID + `','fg04-schema','FG04',5,'reading','published',1,'` + adminID + `')`,
		`INSERT INTO questions (id,lesson_id,prompt,position,explanation) VALUES
			('` + question1 + `','` + lessonID + `','Q1',1,'E1'),
			('` + question2 + `','` + lessonID + `','Q2',2,'E2')`,
		`INSERT INTO question_options (id,question_id,label,text) VALUES
			('` + option1A + `','` + question1 + `','A','A1'),
			('` + option2A + `','` + question2 + `','A','A2')`,
		`INSERT INTO lesson_attempts
			(id,owner_id,kind,target_id,content_version,status,manifest,started_at)
			VALUES ('` + attemptID + `','` + learnerID + `','lesson','` + lessonID + `',1,'in_progress','{}',now())`,
		`INSERT INTO attempt_groups (attempt_id,group_id,group_version,position,payload)
			VALUES ('` + attemptID + `','` + groupID + `',1,1,'{}')`,
		`INSERT INTO attempt_items
			(attempt_id,question_id,question_version,group_id,group_version,position,payload) VALUES
			('` + attemptID + `','` + question1 + `',1,'` + groupID + `',1,1,'{}'),
			('` + attemptID + `','` + question2 + `',1,'` + groupID + `',1,2,'{}')`,
	}
	for _, statement := range statements {
		if _, err := pool.Exec(context.Background(), statement); err != nil {
			t.Fatalf("seed: %v\n%s", err, statement)
		}
	}
}

func TestFG04MigrationAndConstraints(t *testing.T) {
	pool := newSchema(t)
	seedAttemptFixture(t, pool)
	cases := []struct {
		name, statement, state string
	}{
		{"invalid submitted state", `UPDATE lesson_attempts SET status='submitted' WHERE id='` + attemptID + `'`, "23514"},
		{"duplicate group position", `INSERT INTO attempt_groups (attempt_id,group_id,group_version,position,payload) VALUES ('` + attemptID + `','11000000-0000-4000-8000-00000000aaa2',1,1,'{}')`, "23505"},
		{"foreign option", `INSERT INTO attempt_answers (attempt_id,question_id,selected_option_id) VALUES ('` + attemptID + `','` + question1 + `','` + option2A + `')`, "23503"},
		{"duplicate result", `INSERT INTO attempt_results (attempt_id,schema_version,total_count,correct_count,incorrect_answered_count,unanswered_count,payload) VALUES ('` + attemptID + `',1,2,0,0,2,'{}'),('` + attemptID + `',1,2,0,0,2,'{}')`, "23505"},
		{"unreconciled counts", `INSERT INTO attempt_results (attempt_id,schema_version,total_count,correct_count,incorrect_answered_count,unanswered_count,payload) VALUES ('` + attemptID + `',1,2,1,1,1,'{}')`, "23514"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := pool.Exec(context.Background(), tc.statement)
			if got := sqlState(err); got != tc.state {
				t.Fatalf("SQLSTATE=%q err=%v want=%s", got, err, tc.state)
			}
		})
	}
}

func TestFG04MembershipRestrictsQuestionDeletion(t *testing.T) {
	pool := newSchema(t)
	seedAttemptFixture(t, pool)
	_, err := pool.Exec(context.Background(), `DELETE FROM questions WHERE id=$1`, question1)
	if got := sqlState(err); got != "23001" {
		t.Fatalf("SQLSTATE=%q err=%v want=23001", got, err)
	}
}
