package questdev

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/database"
	fg07migrations "littlebird/database/dev/fg07"
	lessonpostgres "littlebird/server/modules/lessons/persistence/postgres"
	"littlebird/server/shared/db"
)

func newTestDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set; FG07 integration requires disposable PostgreSQL")
	}
	ctx := t.Context()
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	admin, err := pgx.ConnectConfig(ctx, config.ConnConfig.Copy())
	if err != nil {
		t.Fatal(err)
	}
	name := "fg07_test_" + lessonpostgres.UUIDGenerator{}.NewID()
	quoted := pgx.Identifier{name}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+quoted); err != nil {
		_ = admin.Close(ctx)
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := admin.Exec(cleanupCtx, "DROP DATABASE "+quoted+" WITH (FORCE)"); err != nil {
			t.Errorf("drop disposable test database: %v", err)
		}
		_ = admin.Close(cleanupCtx)
	})
	config.ConnConfig.Database = name
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := db.ApplyMigrations(ctx, pool, database.Migrations, "migrations"); err != nil {
		t.Fatal(err)
	}
	return pool
}

func migrateDev(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	if _, err := db.ApplyMigrations(t.Context(), pool, fg07migrations.Migrations, "migrations"); err != nil {
		t.Fatal(err)
	}
	if err := CheckSchema(t.Context(), pool); err != nil {
		t.Fatal(err)
	}
}

func TestDevMigrationIsExplicitAndReversible(t *testing.T) {
	pool := newTestDatabase(t)
	if err := CheckSchema(t.Context(), pool); err == nil {
		t.Fatal("ordinary release migrations installed the FG07 dev schema")
	}
	migrateDev(t, pool)
	down, err := fg07migrations.Migrations.ReadFile("migrations/9001_fg07_dev.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), string(down)); err != nil {
		t.Fatal(err)
	}
	if err := CheckSchema(t.Context(), pool); err == nil {
		t.Fatal("explicit down migration left the FG07 dev schema")
	}
}
