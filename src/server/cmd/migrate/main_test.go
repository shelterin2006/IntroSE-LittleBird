package main

import (
	"context"
	"fmt"
	"os"
	"testing"

	"littlebird/database"
	"littlebird/server/shared/db"
)

func TestEmbeddedTutorialsCoverEveryGigInTheSharedFormat(t *testing.T) {
	pkgs, err := loadEmbeddedTeachingLessons()
	if err != nil {
		t.Fatalf("load embedded teaching lessons: %v", err)
	}
	want := []string{"strategy", "", "examples", "tips_tricks", "strategy"}
	gigs := map[string]bool{}
	for _, pkg := range pkgs {
		if pkg.TutorialFor == "" {
			if len(pkg.Questions) == 0 {
				t.Fatalf("standalone package %s has no practice questions", pkg.Lesson.Slug)
			}
			continue
		}
		if pkg.Lesson.Slug != "tutorial-"+pkg.TutorialFor || len(pkg.Questions) != 0 || len(pkg.Teachings) != len(want) {
			t.Fatalf("tutorial %s for %s is not a five-section teaching-only lesson", pkg.Lesson.Slug, pkg.TutorialFor)
		}
		for i, teaching := range pkg.Teachings {
			kind := want[i]
			if kind == "" && (teaching.Kind == "vocabulary" || teaching.Kind == "grammar") {
				kind = teaching.Kind
			}
			if teaching.Kind != kind || teaching.Position != i+1 {
				t.Fatalf("tutorial %s section %d is %s at position %d, want %q", pkg.Lesson.Slug, i+1, teaching.Kind, teaching.Position, want[i])
			}
		}
		gigs[pkg.TutorialFor] = true
	}
	for test := 1; test <= 10; test++ {
		for part := 1; part <= 7; part++ {
			if slug := fmt.Sprintf("ets2024-t%02d-part-%d", test, part); !gigs[slug] {
				t.Fatalf("no tutorial for gig %s", slug)
			}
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
	pkgs, err := loadEmbeddedTeachingLessons()
	if err != nil {
		t.Fatalf("load packages: %v", err)
	}
	first, err := seedTeachingLessons(ctx, pool)
	if err != nil || first != len(pkgs) {
		t.Fatalf("first seed: count=%d of %d err=%v", first, len(pkgs), err)
	}
	var links int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM lesson_tutorials`).Scan(&links); err != nil || links != 0 {
		t.Fatalf("tutorials linked without gig lessons: %d err=%v", links, err)
	}

	// A gig lesson imported after the first run (as ETS content is) gets its tutorial on the next run.
	var ownerID string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM users WHERE role='admin' LIMIT 1`).Scan(&ownerID); err != nil {
		t.Fatalf("content owner: %v", err)
	}
	var gigID string
	if err := pool.QueryRow(ctx, `INSERT INTO lessons (slug,title,toeic_part,skill,status,created_by)
		VALUES ('ets2024-t01-part-5','ETS 2024 — Test 1 · Part 5',5,'reading','published',$1) RETURNING id::text`, ownerID).Scan(&gigID); err != nil {
		t.Fatalf("insert gig lesson: %v", err)
	}
	second, err := seedTeachingLessons(ctx, pool)
	if err != nil || second != 0 {
		t.Fatalf("second seed should be idempotent (0 new): count=%d err=%v", second, err)
	}
	var tutorialSlug string
	if err := pool.QueryRow(ctx, `SELECT t.slug FROM lesson_tutorials lt JOIN lessons t ON t.id=lt.tutorial_lesson_id
		WHERE lt.lesson_id=$1`, gigID).Scan(&tutorialSlug); err != nil || tutorialSlug != "tutorial-ets2024-t01-part-5" {
		t.Fatalf("gig tutorial link: %q err=%v", tutorialSlug, err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM lesson_tutorials`).Scan(&links); err != nil || links != 1 {
		t.Fatalf("expected exactly one tutorial link, got %d err=%v", links, err)
	}
}

