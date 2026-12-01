package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"littlebird/database"
	fg02content "littlebird/server/modules/content"
	"littlebird/server/modules/lessons/persistence"
	"littlebird/server/shared/db"

	"littlebird/server/modules/lessons/attempts"
)

func TestImporterMixedDraftAndAdminPublishShareStoredCompiler(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping PostgreSQL consumer parity test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	name := make([]byte, 6)
	if _, err := rand.Read(name); err != nil {
		t.Fatal(err)
	}
	schema := "import_parity_" + hex.EncodeToString(name)
	admin, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	_ = admin.Close(ctx)
	t.Cleanup(func() {
		cctx, stop := context.WithTimeout(context.Background(), 10*time.Second)
		defer stop()
		if conn, err := pgx.Connect(cctx, url); err == nil {
			_, _ = conn.Exec(cctx, "DROP SCHEMA "+schema+" CASCADE")
			_ = conn.Close(cctx)
		}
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
	defer pool.Close()
	if _, err := db.ApplyMigrations(ctx, pool, database.Migrations, "migrations"); err != nil {
		t.Fatal(err)
	}
	adminID := "00000000-0000-4000-8000-00000000a001"
	if _, err := pool.Exec(ctx, `INSERT INTO users (id,email,password_hash,role) VALUES ($1,'parity@example.test','!test','admin')`, adminID); err != nil {
		t.Fatal(err)
	}
	lessons, err := buildLessons(smallExport(t), "/media/demo/", false)
	if err != nil {
		t.Fatal(err)
	}
	lesson := lessons[1] // Explicit Part 7 source group and ordered pages.
	lesson.Groups[0].Questions[0].DifficultyLevel = new(5)
	lesson.Groups[0].Questions[0].DifficultyStatus = new("reviewed")
	lesson.Teachings = []attempts.Teaching{{ID: stableUUID("mixed-tip"), Kind: "tips_tricks", Title: "Read first", Body: "Inspect the passage.", Position: 1, DisplayPhase: "before"}}
	if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error { return writeLesson(ctx, tx, lesson, adminID) }); err != nil {
		t.Fatalf("importer consumer: %v", err)
	}
	var importerPayload []byte
	if err := pool.QueryRow(ctx, `SELECT payload FROM fg04_lesson_manifests WHERE lesson_id=$1`, lesson.ID).Scan(&importerPayload); err != nil {
		t.Fatal(err)
	}
	imported, err := persistence.DecodeLesson(importerPayload)
	if err != nil || len(imported.Groups) != 1 || len(imported.Teachings) != 1 || len(imported.Groups[0].Questions) != 2 {
		t.Fatalf("importer mixed manifest: %+v %v", imported, err)
	}
	q := imported.Groups[0].Questions[0]
	if q.DifficultyLevel == nil || *q.DifficultyLevel != 5 || q.DifficultyStatus == nil || *q.DifficultyStatus != "reviewed" {
		t.Fatalf("missing persisted source difficulty: %+v", q)
	}
	invalid := lesson
	invalid.Teachings = append([]attempts.Teaching(nil), lesson.Teachings...)
	invalid.Teachings[0].Body = ""
	if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error { return writeLesson(ctx, tx, invalid, adminID) }); err == nil {
		t.Fatal("importer accepted Mixed teaching with empty body")
	}
	audio, err := fg02content.NewAudioPolicy("https://media.example.test")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE teachings SET body_md='' WHERE lesson_id=$1`, lesson.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := fg02content.NewService(pool, audio).Publish(ctx, lesson.ID); err == nil {
		t.Fatal("Admin accepted the same invalid Mixed teaching")
	}
	if _, err := pool.Exec(ctx, `UPDATE teachings SET body_md=$2 WHERE lesson_id=$1`, lesson.ID, lesson.Teachings[0].Body); err != nil {
		t.Fatal(err)
	}
	if _, err := fg02content.NewService(pool, audio).Publish(ctx, lesson.ID); err != nil {
		t.Fatalf("Admin consumer: %v", err)
	}
	var adminPayload []byte
	if err := pool.QueryRow(ctx, `SELECT payload FROM fg04_lesson_manifests WHERE lesson_id=$1`, lesson.ID).Scan(&adminPayload); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(importerPayload, adminPayload) {
		i := 0
		for i < len(importerPayload) && i < len(adminPayload) && importerPayload[i] == adminPayload[i] {
			i++
		}
		start, end := i-80, i+120
		if start < 0 {
			start = 0
		}
		if end > len(importerPayload) {
			end = len(importerPayload)
		}
		adminEnd := i + 120
		if adminEnd > len(adminPayload) {
			adminEnd = len(adminPayload)
		}
		t.Fatalf("Admin and importer manifests differ at byte %d: importer=%q Admin=%q", i, importerPayload[start:end], adminPayload[start:adminEnd])
	}
	questionOnly := lessons[0]
	teachingOnly := lesson
	teachingOnly.ID, teachingOnly.slug = stableUUID("teaching-only"), "teaching-only"
	teachingOnly.Groups = nil
	teachingOnly.Teachings = append([]attempts.Teaching(nil), lesson.Teachings...)
	teachingOnly.Teachings[0].ID = stableUUID("teaching-only-tip")
	for _, candidate := range []importedLesson{questionOnly, teachingOnly} {
		t.Run(candidate.slug, func(t *testing.T) {
			if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error { return writeLesson(ctx, tx, candidate, adminID) }); err != nil {
				t.Fatal(err)
			}
			read := func() []byte {
				t.Helper()
				var raw []byte
				if err := pool.QueryRow(ctx, "SELECT payload FROM fg04_lesson_manifests WHERE lesson_id=$1", candidate.ID).Scan(&raw); err != nil {
					t.Fatal(err)
				}
				return raw
			}
			before := read()
			if _, err := fg02content.NewService(pool, audio).Publish(ctx, candidate.ID); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(before, read()) {
				t.Fatal("compiler output differs between importer and Admin")
			}
		})
	}

	t.Run("reject foreign question identity", func(t *testing.T) {
		foreign := lessons[0]
		foreign.ID, foreign.slug = stableUUID("foreign-question"), "foreign-question"
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error { return writeLesson(ctx, tx, foreign, adminID) })
		if err == nil || !strings.Contains(err.Error(), "belongs to another lesson") {
			t.Fatalf("unexpected collision result: %v", err)
		}
		var count int
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM lessons WHERE id=$1", foreign.ID).Scan(&count); err != nil || count != 0 {
			t.Fatalf("failed import left a lesson: %d, %v", count, err)
		}
	})

}

func writeExportFile(t *testing.T, dir, name string, value any) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

type choice struct {
	Label string  `json:"label"`
	Text  *string `json:"text"`
}

// smallExport is a two-part export in manifest schema 2.0: one Part 1 photo item whose choices are
// spoken, and one Part 7 group with two source pages.
func smallExport(t *testing.T) string {
	dir := t.TempDir()
	ref := func(id, role string, position int) map[string]any {
		return map[string]any{"asset_id": id, "role": role, "position": position}
	}
	writeExportFile(t, dir, "manifest.json", map[string]any{
		"schema_version": "2.0",
		"exam":           map[string]any{"id": "demo-t01", "title": "Demo — Test 1 (Listening + Reading)"},
		"groups": []any{
			map[string]any{"id": "demo-p7-g001", "part": 7, "first": 147, "last": 148, "asset_refs": []any{
				ref("p7-img01", "stimulus", 0), ref("p7-img02", "stimulus", 1), ref("p7-passage", "passage", 2)}},
			map[string]any{"id": "demo-p1-g001", "part": 1, "first": 1, "last": 1, "asset_refs": []any{
				ref("p1-img", "stimulus", 0), ref("p1-audio", "listening", 1), ref("p1-transcript", "transcript", 2)}},
		},
		"questions": []any{
			map[string]any{"id": "demo-q001", "number": 1, "part": 1, "group_id": "demo-p1-g001"},
			map[string]any{"id": "demo-q148", "number": 148, "part": 7, "group_id": "demo-p7-g001"},
			map[string]any{"id": "demo-q147", "number": 147, "part": 7, "group_id": "demo-p7-g001"},
		},
		"assets": []any{
			map[string]any{"id": "p1-img", "kind": "picture", "path": "picture/p1.png", "review_status": "source_crop"},
			map[string]any{"id": "p1-audio", "kind": "audio", "path": "audio/p1.mp3", "review_status": "asr_cut"},
			map[string]any{"id": "p1-transcript", "kind": "text", "path": "text/p1-transcript.json", "review_status": "machine"},
			map[string]any{"id": "p7-img01", "kind": "picture", "path": "picture/p7-1.png", "review_status": "source_crop"},
			map[string]any{"id": "p7-img02", "kind": "picture", "path": "picture/p7-2.png", "review_status": "source_crop"},
			map[string]any{"id": "p7-passage", "kind": "text", "path": "text/p7-passage.json", "review_status": "ocr"},
		},
	})
	writeExportFile(t, dir, "text/p1-transcript.json", map[string]any{"segments": []any{
		map[string]any{"text": "Number 1. Look at the picture marked Number 1 in your test book."},
		map[string]any{"text": "A. She's eating in a picnic area."},
		map[string]any{"text": "B. She's waiting in line."},
		map[string]any{"text": "D. She's throwing away a plate."},
	}})
	writeExportFile(t, dir, "text/p7-passage.json", map[string]any{"sections": []any{
		map[string]any{"position": 2, "text": "Second page."}, map[string]any{"position": 1, "text": "First page."}}})
	writeExportFile(t, dir, "text/demo-q001.json", map[string]any{"presentation": "audio_only", "answer": "A",
		"choices": []choice{{"A", nil}, {"B", nil}, {"C", nil}, {"D", nil}}})
	for _, id := range []string{"demo-q147", "demo-q148"} {
		writeExportFile(t, dir, "text/"+id+".json", map[string]any{"presentation": "printed", "answer": "C",
			"stem":    "Where is the information found?" + id,
			"choices": []choice{{"A", new("On a door")}, {"B", new("On a receipt")}, {"C", new("In a box")}, {"D", new("On a Web site")}}})
	}
	return dir
}

func TestBuildLessonsMapsPartsToValidLessons(t *testing.T) {
	lessons, err := buildLessons(smallExport(t), "/media/demo/", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(lessons) != 2 || lessons[0].part != 1 || lessons[1].part != 7 || lessons[0].published {
		t.Fatalf("lessons=%+v", lessons)
	}
	if lessons[0].sourceNumbers[lessons[0].Groups[0].Questions[0].ID] != 1 ||
		lessons[1].sourceNumbers[lessons[1].Groups[0].Questions[0].ID] != 147 ||
		lessons[1].sourceNumbers[lessons[1].Groups[0].Questions[1].ID] != 148 {
		t.Fatal("source ordinals differ from the export manifest")
	}
	part1 := lessons[0].Groups[0]
	if len(part1.Resources) != 2 || part1.Resources[0].Kind != attempts.ResourcePhoto || part1.Resources[0].Body != "/media/demo/picture/p1.png" ||
		part1.Resources[1].Kind != attempts.ResourceAudio {
		t.Fatalf("part 1 resources=%+v", part1.Resources)
	}
	q1 := part1.Questions[0]
	if q1.Options[0].Text != "She's eating in a picnic area." || q1.Options[2].Text != "Spoken choice (C)" ||
		q1.CorrectOptionID != q1.Options[0].ID || !strings.Contains(q1.Transcript, "Look at the picture") {
		t.Fatalf("part 1 question=%+v", q1)
	}
	if lessons[0].audioURLs[q1.ID] != "/media/demo/audio/p1.mp3" {
		t.Fatalf("audio url=%q", lessons[0].audioURLs[q1.ID])
	}

	part7 := lessons[1].Groups[0]
	if part7.Format != attempts.FormatSinglePassage || part7.Instructions != "Questions 147–148 refer to the following document(s)." {
		t.Fatalf("part 7 group=%+v", part7)
	}
	if len(part7.Questions) != 2 || !strings.HasSuffix(part7.Questions[0].Prompt, "demo-q147") ||
		part7.Questions[0].Options[2].ID != part7.Questions[0].CorrectOptionID {
		t.Fatalf("part 7 questions out of order or wrong key: %+v", part7.Questions)
	}
	passage := part7.Resources[2]
	if passage.Kind != attempts.ResourcePassage || passage.Body != "First page.\n\nSecond page." {
		t.Fatalf("passage=%+v", passage)
	}

	again, err := buildLessons(smallExport(t), "/media/demo/", false)
	if err != nil || again[1].Groups[0].Questions[1].ID != part7.Questions[1].ID {
		t.Fatalf("re-import changed identities: err=%v", err)
	}
}

func TestBuildLessonsRejectsDuplicateSourceOrdinal(t *testing.T) {
	dir := smallExport(t)
	path := filepath.Join(dir, "manifest.json")
	var manifest map[string]any
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatal(err)
	}
	questions := manifest["questions"].([]any)
	questions[1].(map[string]any)["number"] = float64(1)
	writeExportFile(t, dir, "manifest.json", manifest)
	if _, err := buildLessons(dir, "/media/demo/", false); err == nil || !strings.Contains(err.Error(), "duplicate source") {
		t.Fatalf("duplicate accepted: %v", err)
	}
}

func TestRunRefusesMismatchedDatabaseBeforeConnecting(t *testing.T) {
	err := run(options{dir: smallExport(t), mediaBase: "/m/", database: "littlebird", adminEmail: "a@b.c"},
		"postgres://user@must-not-connect.invalid/production")
	if err == nil || !strings.Contains(err.Error(), "does not match") {
		t.Fatalf("err=%v", err)
	}
}

func TestBuildLessonsPreservesOptionalSourceDifficulty(t *testing.T) {
	dir := smallExport(t)
	path := filepath.Join(dir, "manifest.json")
	var manifest map[string]any
	if err := readJSON(path, &manifest); err != nil {
		t.Fatal(err)
	}
	q := manifest["questions"].([]any)[0].(map[string]any)
	q["difficulty"] = map[string]any{"level": 5, "review_status": "reviewed"}
	writeExportFile(t, dir, "manifest.json", manifest)
	lessons, err := buildLessons(dir, "/media/demo/", false)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, l := range lessons {
		for _, g := range l.Groups {
			for _, item := range g.Questions {
				if l.sourceNumbers[item.ID] == int(q["number"].(float64)) {
					found = true
					if item.DifficultyLevel == nil || *item.DifficultyLevel != 5 || item.DifficultyStatus == nil || *item.DifficultyStatus != "reviewed" {
						t.Fatalf("lost source difficulty: %+v", item)
					}
				} else if item.DifficultyLevel != nil || item.DifficultyStatus != nil {
					t.Fatal("inferred absent difficulty")
				}
			}
		}
	}
	if !found {
		t.Fatal("question missing")
	}
	q["difficulty"] = map[string]any{"level": 5}
	writeExportFile(t, dir, "manifest.json", manifest)
	if _, err := buildLessons(dir, "/media/demo/", false); err == nil || !strings.Contains(err.Error(), "review_status") {
		t.Fatalf("accepted incomplete metadata: %v", err)
	}
}
