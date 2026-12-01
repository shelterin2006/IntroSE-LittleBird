package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"littlebird/server/modules/lessons/attempts"
)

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
		file := map[string]any{"presentation": "printed", "answer": "C",
			"stem":    "Where is the information found?" + id,
			"choices": []choice{{"A", new("On a door")}, {"B", new("On a receipt")}, {"C", new("In a box")}, {"D", new("On a Web site")}}}
		if id == "demo-q147" {
			file["explanation"] = map[string]any{"text": "Fixture explanation text.", "source": "Demo guide p.1"}
		}
		writeExportFile(t, dir, "text/"+id+".json", file)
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
	if got := part7.Questions[0].Explanation; got != "Fixture explanation text.\n\nNguồn: Demo guide p.1" {
		t.Fatalf("reviewed explanation=%q", got)
	}
	if got := part7.Questions[1].Explanation; !strings.HasPrefix(got, "Correct answer: (C), from the official answer key.") {
		t.Fatalf("placeholder explanation=%q", got)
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
			if _, err := buildLessons(dir, "/m/", false); err == nil || !strings.Contains(err.Error(), tc.want) {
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

func setDifficulty(manifest map[string]any, questionID string, level int) {
	for _, q := range manifest["questions"].([]any) {
		if question := q.(map[string]any); question["id"] == questionID {
			question["difficulty"] = map[string]any{"level": level, "review_status": "automatic_estimate"}
		}
	}
}

func TestBuildLessonsUsesDifficultyAndOrdersTests(t *testing.T) {
	test1, err := buildLessons(smallExport(t), "/m/", false)
	if err != nil {
		t.Fatal(err)
	}
	dir := smallExport(t)
	withManifest(t, dir, func(m map[string]any) {
		m["exam"] = map[string]any{"id": "demo-t03", "title": "Demo Test 3", "test_number": 3}
		setDifficulty(m, "demo-q147", 6)
		setDifficulty(m, "demo-q148", 1)
	})
	test3, err := buildLessons(dir, "/m/", false)
	if err != nil {
		t.Fatal(err)
	}
	if test1[0].Title != "Demo — Test 1 · Part 1" || test3[0].Title != "Demo — Test 3 · Part 1" {
		t.Fatalf("titles %q / %q, want one exam naming style", test1[0].Title, test3[0].Title)
	}
	if !test3[0].CreatedAt.After(test1[1].CreatedAt) {
		t.Fatalf("Test 3 Part 1 (%v) must list after Test 1 Part 7 (%v)", test3[0].CreatedAt, test1[1].CreatedAt)
	}
	part7 := test3[1].Groups[0].Questions
	if part7[0].Level != attempts.LevelEliteMerc || part7[1].Level != attempts.LevelStreetKid {
		t.Fatalf("levels from difficulty 6/1 = %d/%d", part7[0].Level, part7[1].Level)
	}
	if got := test1[1].Groups[0].Questions[0].Level; got != partLevels[7] {
		t.Fatalf("export without difficulty: level %d, want part fallback %d", got, partLevels[7])
	}

	withManifest(t, dir, func(m map[string]any) { setDifficulty(m, "demo-q147", 7) })
	if _, err := buildLessons(dir, "/m/", false); err == nil || !strings.Contains(err.Error(), "outside 1-6") {
		t.Fatalf("difficulty 7 accepted: err=%v", err)
	}
}

func TestRunRefusesMismatchedDatabaseBeforeConnecting(t *testing.T) {
	err := run(options{dir: smallExport(t), mediaBase: "/m/", database: "littlebird", adminEmail: "a@b.c"},
		"postgres://user@must-not-connect.invalid/production")
	if err == nil || !strings.Contains(err.Error(), "does not match") {
		t.Fatalf("err=%v", err)
	}
}
