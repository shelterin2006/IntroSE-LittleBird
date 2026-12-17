package main

import (
	"context"
	"os"
	"testing"

	"littlebird/database"
	"littlebird/server/shared/db"
)

func TestLoadEmbeddedTeachingLessonsCoversAllSevenParts(t *testing.T) {
	pkgs, err := loadEmbeddedTeachingLessons()
	if err != nil {
		t.Fatalf("load embedded teaching lessons: %v", err)
	}
	if len(pkgs) != 70 {
		t.Fatalf("expected 70 embedded packages, got %d", len(pkgs))
	}
	parts := map[int]int{}
	for _, pkg := range pkgs {
		parts[pkg.Lesson.ToeicPart]++
		if len(pkg.Teachings) < 2 {
			t.Fatalf("lesson %s missing teachings/tips", pkg.Lesson.Slug)
		}
	}
	for p := 1; p <= 7; p++ {
		if parts[p] != 10 {
			t.Fatalf("expected 10 embedded teaching lessons for TOEIC Part %d, got %d", p, parts[p])
		}
	}
}

func TestSeedTeachingLessonsIdempotentOnFreshDatabase(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping PostgreSQL integration test")
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public;`); err != nil {
		t.Fatalf("reset schema: %v", err)
	}
	if _, err := db.ApplyMigrations(ctx, pool, database.Migrations, "migrations"); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	first, err := seedTeachingLessons(ctx, pool)
	if err != nil || first != 70 {
		t.Fatalf("first seed: count=%d err=%v", first, err)
	}
	second, err := seedTeachingLessons(ctx, pool)
	if err != nil || second != 0 {
		t.Fatalf("second seed should be idempotent (0 new): count=%d err=%v", second, err)
	}
}
