package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"littlebird/database"
	fg02content "littlebird/server/modules/content"
	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/persistence"
	"littlebird/server/shared/db"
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
	lessons, err := buildLessons(smallExport(t), localMedia("/media/demo/"), false)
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
			map[string]any{"id": "p1-audio", "kind": "audio", "path": "audio/p1.mp3", "mime_type": "audio/mpeg", "review_status": "asr_cut",
				"source": map[string]any{"start_ms": 1000, "end_ms": 26400}},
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
		file := map[string]any{"presentation": "printed", "answer": "C",
			"stem":    "Where is the information found?" + id,
			"choices": []choice{{"A", new("On a door")}, {"B", new("On a receipt")}, {"C", new("In a box")}, {"D", new("On a Web site")}}}
		if id == "demo-q147" {
			file["explanation"] = map[string]any{"text": "Fixture explanation text.", "source": "Demo guide p.1"}
		}
		writeExportFile(t, dir, "text/"+id+".json", file)
	}
	writeRawFile(t, dir, "picture/p1.png", pngBytes(t, 4, 3))
	writeRawFile(t, dir, "picture/p7-1.png", pngBytes(t, 2, 2))
	writeRawFile(t, dir, "picture/p7-2.png", pngBytes(t, 2, 1))
	writeRawFile(t, dir, "audio/p1.mp3", []byte("ID3 fixture audio"))
	return dir
}

func TestBuildLessonsMapsPartsToValidLessons(t *testing.T) {
	lessons, err := buildLessons(smallExport(t), localMedia("/media/demo/"), false)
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

	again, err := buildLessons(smallExport(t), localMedia("/media/demo/"), false)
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
	if _, err := buildLessons(dir, localMedia("/media/demo/"), false); err == nil || !strings.Contains(err.Error(), "duplicate source") {
		t.Fatalf("duplicate accepted: %v", err)
	}
}

func TestRunRefusesMismatchedDatabaseBeforeConnecting(t *testing.T) {
	err := run(options{dir: smallExport(t), media: localMedia("/m/"), database: "littlebird", adminEmail: "a@b.c"},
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
	lessons, err := buildLessons(dir, localMedia("/media/demo/"), false)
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
	if _, err := buildLessons(dir, localMedia("/media/demo/"), false); err == nil || !strings.Contains(err.Error(), "review_status") {
		t.Fatalf("accepted incomplete metadata: %v", err)
	}
}

func localMedia(base string) mediaConfig {
	return mediaConfig{base: base, storage: "local", bucket: "fixtures"}
}

func writeRawFile(t *testing.T, dir, name string, raw []byte) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

func pngBytes(t *testing.T, width, height int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewGray(image.Rect(0, 0, width, height))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestBuildLessonsRejectsIncompleteOrOversizedExplanations(t *testing.T) {
	cases := map[string]struct {
		explanation map[string]any
		want        string
	}{
		"missing source": {map[string]any{"text": "Fixture explanation text.", "source": " "}, "needs both text and source"},
		"missing text":   {map[string]any{"text": "", "source": "Demo guide p.2"}, "needs both text and source"},
		"too long":       {map[string]any{"text": strings.Repeat("x", 10001), "source": "Demo guide p.2"}, "the limit is 10000"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			dir := smallExport(t)
			writeExportFile(t, dir, "text/demo-q148.json", map[string]any{"presentation": "printed", "answer": "C", "stem": "Where?",
				"choices":     []choice{{"A", new("On a door")}, {"B", new("On a receipt")}, {"C", new("In a box")}, {"D", new("On a Web site")}},
				"explanation": tc.explanation})
			if _, err := buildLessons(dir, localMedia("/m/"), false); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err=%v want %q", err, tc.want)
			}
		})
	}
}

func TestMediaConfigRequiresURLToMatchR2Key(t *testing.T) {
	cases := map[string]struct {
		media mediaConfig
		want  string
	}{
		"r2 url and key agree": {mediaConfig{"https://media.test/ets2024/t02/", "r2", "bucket", "ets2024/t02/"}, ""},
		"r2 url elsewhere":     {mediaConfig{"https://media.test/other/", "r2", "bucket", "ets2024/t02/"}, "must end with /<media-key-prefix>"},
		"prefix without slash": {mediaConfig{"https://media.test/ets2024/", "r2", "bucket", "ets2024"}, "must end with /"},
		"unknown storage":      {mediaConfig{"/m/", "s3", "bucket", ""}, "local or r2"},
		"empty bucket":         {mediaConfig{"/m/", "local", " ", ""}, "-media-bucket"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := tc.media.validate()
			if (tc.want == "") != (err == nil) || err != nil && !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err=%v want %q", err, tc.want)
			}
		})
	}
}

// withManifest rewrites the small export's manifest.json through edit.

func withManifest(t *testing.T, dir string, edit func(map[string]any)) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest map[string]any
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatal(err)
	}
	edit(manifest)
	writeExportFile(t, dir, "manifest.json", manifest)
}

// fullTestExport is the small export shaped like the FullTest-Grade bundle: test number, per-question
// difficulty and Vietnamese Part tips.

func fullTestExport(t *testing.T) string {
	dir := smallExport(t)
	withManifest(t, dir, func(m map[string]any) {
		m["exam"] = map[string]any{"id": "demo-t03", "title": "Demo Test 3", "test_number": 3}
		levels := map[string]int{"demo-q001": 2, "demo-q147": 6, "demo-q148": 1}
		for _, q := range m["questions"].([]any) {
			question := q.(map[string]any)
			question["difficulty"] = map[string]any{"level": levels[question["id"].(string)], "review_status": "automatic_estimate"}
		}
		m["study_guidance"] = map[string]any{"part_tips": []any{
			map[string]any{"part": 1, "tips": []string{"Quan sát người và vật.", "Chú ý giới từ."}}}}
	})
	return dir
}

func TestBuildLessonsRecordsSourceFieldsMediaAndTips(t *testing.T) {
	test1, err := buildLessons(smallExport(t), localMedia("/m/"), false)
	if err != nil {
		t.Fatal(err)
	}
	lessons, err := buildLessons(fullTestExport(t), mediaConfig{"https://media.test/ets2024/demo-t03/", "r2", "littlebird-staging", "ets2024/demo-t03/"}, true)
	if err != nil {
		t.Fatal(err)
	}
	part1, part7 := lessons[0], lessons[1]
	if part1.Title != "Demo — Test 3 · Part 1" || test1[0].Title != "Demo — Test 1 · Part 1" {
		t.Fatalf("titles %q / %q, want one naming style", part1.Title, test1[0].Title)
	}
	if !part1.CreatedAt.After(test1[1].CreatedAt) {
		t.Fatalf("Test 3 Part 1 must list after Test 1 Part 7")
	}

	q1 := part1.Groups[0].Questions[0]
	src := part1.source[q1.ID]
	if src.number != 1 || src.difficultyLevel == nil || *src.difficultyLevel != 2 || *src.difficultyStatus != "automatic_estimate" {
		t.Fatalf("question 1 source fields = %+v", src)
	}
	if q1.Level != partLevels[1] {
		t.Fatalf("learner-facing level %d changed; difficulty belongs in difficulty_level", q1.Level)
	}
	if len(src.media) != 2 || src.media[0] != (mediaLink{"p1-img", "photo"}) || src.media[1] != (mediaLink{"p1-audio", "audio"}) {
		t.Fatalf("question 1 media links = %+v", src.media)
	}
	byRef := map[string]mediaAsset{}
	for _, file := range part1.media {
		byRef[file.sourceRef] = file
	}
	photo, audio := byRef["p1-img"], byRef["p1-audio"]
	if photo.kind != "image" || photo.mimeType != "image/png" || *photo.width != 4 || *photo.height != 3 ||
		photo.objectKey != "ets2024/demo-t03/picture/p1.png" || photo.publicURL != "https://media.test/ets2024/demo-t03/picture/p1.png" {
		t.Fatalf("photo = %+v", photo)
	}
	if audio.kind != "audio" || *audio.durationMS != 25400 || audio.byteSize != int64(len("ID3 fixture audio")) || len(audio.sha256) != 64 {
		t.Fatalf("audio = %+v", audio)
	}
	pages := part7.source[part7.Groups[0].Questions[1].ID].media
	if len(pages) != 2 || pages[0].role != "page" || pages[1].assetID != "p7-img02" {
		t.Fatalf("part 7 question 148 media = %+v", pages)
	}
	if part1.tips == nil || part1.tips.title != "Mẹo Part 1" || part1.tips.body != "- Quan sát người và vật.\n- Chú ý giới từ." || part7.tips != nil {
		t.Fatalf("tips part1=%+v part7=%+v", part1.tips, part7.tips)
	}
}

func TestBuildLessonsRejectsBadDifficultyAndChangedMedia(t *testing.T) {
	dir := fullTestExport(t)
	withManifest(t, dir, func(m map[string]any) {
		m["questions"].([]any)[0].(map[string]any)["difficulty"] = map[string]any{"level": 7, "review_status": "automatic_estimate"}
	})
	if _, err := buildLessons(dir, localMedia("/m/"), false); err == nil || !strings.Contains(err.Error(), "outside 1-6") {
		t.Fatalf("difficulty 7 accepted: err=%v", err)
	}

	dir = fullTestExport(t)
	withManifest(t, dir, func(m map[string]any) {
		m["assets"].([]any)[1].(map[string]any)["sha256"] = strings.Repeat("0", 64)
	})
	if _, err := buildLessons(dir, localMedia("/m/"), false); err == nil || !strings.Contains(err.Error(), "does not match the manifest") {
		t.Fatalf("changed audio file accepted: err=%v", err)
	}
}

// TestImportWritesMediaDifficultyAndTips runs the importer twice against a migrated PostgreSQL
// schema and checks the FG02 rows, media registry, links and tips teaching; a re-run must not
// duplicate anything.

func TestImportWritesMediaDifficultyAndTips(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping PostgreSQL import test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	buf := make([]byte, 6)
	_, _ = rand.Read(buf)
	schema := "import_test_" + hex.EncodeToString(buf)
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = conn.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		_ = conn.Close(context.Background())
	})
	sep := "?"
	if strings.Contains(url, "?") {
		sep = "&"
	}
	dsn := url + sep + "search_path=" + schema
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := db.ApplyMigrations(ctx, pool, database.Migrations, "migrations"); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO users (email,password_hash,role) VALUES ('importer@test.invalid','!x','admin')`); err != nil {
		t.Fatal(err)
	}
	opts := options{dir: fullTestExport(t), database: cfg.ConnConfig.Database, adminEmail: "importer@test.invalid", publish: true,
		media: mediaConfig{"https://media.test/ets2024/demo-t03/", "r2", "littlebird-staging", "ets2024/demo-t03/"}}
	for attempt := range 2 {
		if err := run(opts, dsn); err != nil {
			t.Fatalf("import %d: %v", attempt+1, err)
		}
	}
	var lessons, questions, files, links, tips, rated int
	var key, url1 string
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM lessons), (SELECT count(*) FROM questions),
		(SELECT count(*) FROM media_assets), (SELECT count(*) FROM question_media),
		(SELECT count(*) FROM teachings WHERE kind='tips_tricks'),
		(SELECT count(*) FROM questions WHERE source_number IS NOT NULL AND difficulty_status='automatic_estimate'),
		(SELECT object_key FROM media_assets WHERE source_ref='p1-audio'),
		(SELECT q.audio_url FROM questions q WHERE q.source_number=1)`).Scan(&lessons, &questions, &files, &links, &tips, &rated, &key, &url1); err != nil {
		t.Fatal(err)
	}
	// 3 questions; files: p1 photo + audio, two Part 7 pages; links: q1 2, q147 2, q148 2.
	if lessons != 2 || questions != 3 || files != 4 || links != 6 || tips != 1 || rated != 3 {
		t.Fatalf("lessons=%d questions=%d files=%d links=%d tips=%d rated=%d", lessons, questions, files, links, tips, rated)
	}
	if key != "ets2024/demo-t03/audio/p1.mp3" || url1 != "https://media.test/ets2024/demo-t03/audio/p1.mp3" {
		t.Fatalf("audio key %q url %q", key, url1)
	}
}
