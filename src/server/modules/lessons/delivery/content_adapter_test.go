package delivery_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/database"
	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/delivery"
	lessonpersistence "littlebird/server/modules/lessons/persistence"
	"littlebird/server/modules/lessons/testsupport"
	"littlebird/server/shared/db"
)

func sqlContentPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping SQL content adapter test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	random := make([]byte, 6)
	if _, err := rand.Read(random); err != nil {
		t.Fatal(err)
	}
	schema := "fg04_delivery_" + hex.EncodeToString(random)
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
		cleanup, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()
		if conn, connectErr := pgx.Connect(cleanup, url); connectErr == nil {
			_, _ = conn.Exec(cleanup, "DROP SCHEMA "+schema+" CASCADE")
			_ = conn.Close(cleanup)
		}
	})
	if _, err := db.ApplyMigrations(ctx, pool, database.Migrations, "migrations"); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return pool
}

func seedSQLContent(t *testing.T, pool *pgxpool.Pool) []attempts.Lesson {
	t.Helper()
	ctx := context.Background()
	adminID := "00000000-0000-4000-8000-0000000000d1"
	if _, err := pool.Exec(ctx, `INSERT INTO users (id,email,password_hash,role)
		VALUES ($1,'delivery@fg04.test','!x','admin') ON CONFLICT (id) DO NOTHING`, adminID); err != nil {
		t.Fatal(err)
	}
	expanded := testsupport.ExpandedLesson()
	lessons := make([]attempts.Lesson, 0, len(expanded.Groups))
	for index, group := range expanded.Groups {
		lessonID := fmt.Sprintf("d0000000-0000-4000-8000-%012x", index+1)
		lesson := attempts.Lesson{
			VersionRef: attempts.VersionRef{ID: lessonID, Version: 1},
			Title:      fmt.Sprintf("SQL format %d", index+1), Description: "Adapter fixture",
			Published: true, CreatedAt: expanded.CreatedAt.Add(time.Duration(index) * time.Second),
			Groups: []attempts.Group{group},
		}
		payload, err := lessonpersistence.EncodeLesson(lesson)
		if err != nil {
			t.Fatal(err)
		}
		skill := "reading"
		if group.ToeicPart <= 4 {
			skill = "listening"
		}
		if _, err := pool.Exec(ctx, `INSERT INTO lessons
			(id,slug,title,description,toeic_part,skill,status,version,created_by,published_at,created_at,updated_at)
			VALUES ($1,$2,$3,$4,$5,$6,'published',1,$7,now(),$8,$8)
			ON CONFLICT (id) DO UPDATE SET title=EXCLUDED.title`, lessonID,
			fmt.Sprintf("fg04-sql-format-%d", index+1), lesson.Title, lesson.Description,
			group.ToeicPart, skill, adminID, lesson.CreatedAt); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO fg04_lesson_manifests (lesson_id,content_version,payload)
			VALUES ($1,1,$2) ON CONFLICT (lesson_id) DO UPDATE SET payload=EXCLUDED.payload`, lessonID, payload); err != nil {
			t.Fatal(err)
		}
		lessons = append(lessons, lesson)
	}
	return lessons
}

type withdrawMapBeforeManifest struct {
	pool  *pgxpool.Pool
	moved bool
	err   error
}

func (tracer *withdrawMapBeforeManifest) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	if !tracer.moved && strings.Contains(data.SQL, "FROM lessons l") &&
		strings.Contains(data.SQL, "fg04_lesson_manifests") {
		tracer.moved = true
		_, tracer.err = tracer.pool.Exec(ctx, `UPDATE game_maps SET status='draft' WHERE slug='night-city'`)
	}
	return ctx
}

func (*withdrawMapBeforeManifest) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

type withdrawMapBeforeZoneBinding struct {
	pool  *pgxpool.Pool
	moved bool
	err   error
}

func (tracer *withdrawMapBeforeZoneBinding) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	if !tracer.moved && strings.Contains(data.SQL, "FROM map_locations loc") &&
		strings.Contains(data.SQL, "map.slug") {
		tracer.moved = true
		_, tracer.err = tracer.pool.Exec(ctx, `UPDATE game_maps SET status='draft' WHERE slug='night-city'`)
	}
	return ctx
}

func (*withdrawMapBeforeZoneBinding) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {
}

func TestTrainingResolverDoesNotMixMapAndZoneBindingSnapshots(t *testing.T) {
	pool := sqlContentPool(t)
	ctx := context.Background()
	const learner = "00000000-0000-4000-8000-0000000000d2"
	if _, err := pool.Exec(ctx, `INSERT INTO users(id,email,password_hash,role)
		VALUES ($1,'resolver-race@fg04.test','!x','learner')`, learner); err != nil {
		t.Fatal(err)
	}
	var schema string
	if err := pool.QueryRow(ctx, `SELECT current_schema()`).Scan(&schema); err != nil {
		t.Fatal(err)
	}
	cfg, err := pgxpool.ParseConfig(os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	tracer := &withdrawMapBeforeZoneBinding{pool: pool}
	cfg.ConnConfig.Tracer = tracer
	readerPool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(readerPool.Close)
	_, err = delivery.NewSQLContentReader(readerPool).TrainingZone(ctx, learner, "night-city", 7)
	if tracer.err != nil || !tracer.moved || err != attempts.ErrNotFound {
		t.Fatalf("catalogue changed before resolver read: edit=%v observed=%v error=%v, want not found", tracer.err, tracer.moved, err)
	}
}

func TestLessonDetailDoesNotAuthorizeOldMapThenReadNewManifest(t *testing.T) {
	pool := sqlContentPool(t)
	lessons := seedSQLContent(t, pool)
	ctx := context.Background()
	const learner = "00000000-0000-4000-8000-0000000000d2"
	if _, err := pool.Exec(ctx, `INSERT INTO users(id,email,password_hash,role)
		VALUES ($1,'catalogue-race@fg04.test','!x','learner')`, learner); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO lesson_placements(location_id,lesson_id,position,status)
		SELECT loc.id,$1,1,'published' FROM map_locations loc
		JOIN game_maps m ON m.id=loc.map_id WHERE m.slug='night-city' AND loc.toeic_part=7`, lessons[0].ID); err != nil {
		t.Fatal(err)
	}
	var schema string
	if err := pool.QueryRow(ctx, `SELECT current_schema()`).Scan(&schema); err != nil {
		t.Fatal(err)
	}
	cfg, err := pgxpool.ParseConfig(os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	tracer := &withdrawMapBeforeManifest{pool: pool}
	cfg.ConnConfig.Tracer = tracer
	readerPool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(readerPool.Close)
	_, err = delivery.NewService(delivery.NewSQLContentReader(readerPool)).Detail(ctx, learner, lessons[0].ID)
	if tracer.err != nil || !tracer.moved || err != attempts.ErrNotFound {
		t.Fatalf("catalogue changed before manifest: edit=%v observed=%v detail error=%v, want not found", tracer.err, tracer.moved, err)
	}
}

func TestSQLContentReaderRetainsVersionsAndProtectedFieldsPrivately(t *testing.T) {
	pool := sqlContentPool(t)
	want := seedSQLContent(t, pool)
	seedSQLContent(t, pool) // idempotent rerun must not duplicate rows.
	reader := delivery.NewSQLContentReader(pool)
	const learner = "00000000-0000-4000-8000-0000000000d2"
	if _, err := pool.Exec(context.Background(), `INSERT INTO users(id,email,password_hash,role)
		VALUES ($1,'delivery-learner@fg04.test','!x','learner')`, learner); err != nil {
		t.Fatal(err)
	}

	page, err := reader.ListPublished(context.Background(), learner, delivery.ListFilter{Page: 1, PageSize: 100})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != len(want) || len(page.Lessons) != len(want) {
		t.Fatalf("total=%d lessons=%d want=%d", page.Total, len(page.Lessons), len(want))
	}
	formats := map[attempts.Format]bool{}
	for _, lesson := range page.Lessons {
		if lesson.Version != 1 || len(lesson.Groups) != 1 {
			t.Fatalf("invalid versioned lesson: %+v", lesson.VersionRef)
		}
		group := lesson.Groups[0]
		formats[group.Format] = true
		for _, question := range group.Questions {
			if question.CorrectOptionID == "" || question.Explanation == "" {
				t.Fatalf("privileged descriptor lost protected fields for %s", question.ID)
			}
			if question.ToeicPart <= 2 && question.SpokenPrompt == "" {
				t.Fatalf("spoken prompt missing for %s", question.ID)
			}
		}
		for _, resource := range group.Resources {
			if resource.Body == "" || resource.Review.Source == "" || resource.AccessRef == "" {
				t.Fatalf("resource metadata/body missing for %s", resource.ID)
			}
		}
	}
	if len(formats) != 9 {
		t.Fatalf("formats=%d want=9", len(formats))
	}

	got, err := reader.PublishedLesson(context.Background(), want[0].ID)
	if err != nil || got.ID != want[0].ID || got.Groups[0].ID != want[0].Groups[0].ID {
		t.Fatalf("detail=%+v err=%v", got.VersionRef, err)
	}
	if _, err := reader.PublishedLesson(context.Background(), "00000000-0000-4000-8000-000000000000"); err != attempts.ErrNotFound {
		t.Fatalf("missing err=%v", err)
	}
}

func TestListPublishedExcludesLinkedGigTutorials(t *testing.T) {
	pool := sqlContentPool(t)
	ctx := context.Background()
	lessons := seedSQLContent(t, pool)
	if len(lessons) < 2 {
		t.Fatalf("expected at least 2 seeded lessons, got %d", len(lessons))
	}
	const learner = "00000000-0000-4000-8000-0000000000d9"
	if _, err := pool.Exec(ctx, `INSERT INTO users(id,email,password_hash,role)
		VALUES ($1,'tutorial-filter@fg04.test','!x','learner')`, learner); err != nil {
		t.Fatal(err)
	}
	gigID, tutorialID := lessons[0].ID, lessons[1].ID
	if _, err := pool.Exec(ctx, `INSERT INTO lesson_tutorials(lesson_id,tutorial_lesson_id) VALUES ($1,$2)`, gigID, tutorialID); err != nil {
		t.Fatal(err)
	}
	page, err := delivery.NewSQLContentReader(pool).ListPublishedReadOnly(ctx, learner, delivery.ListFilter{Page: 1, PageSize: 100})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != len(lessons)-1 || len(page.Lessons) != len(lessons)-1 {
		t.Fatalf("total=%d len=%d want=%d (linked tutorial must be excluded)", page.Total, len(page.Lessons), len(lessons)-1)
	}
	for _, lesson := range page.Lessons {
		if lesson.ID == tutorialID {
			t.Fatalf("linked tutorial %s leaked into ListPublishedReadOnly", tutorialID)
		}
	}
}
