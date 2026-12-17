package database_test

import (
	"context"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/database"
	"littlebird/server/shared/db"
)

// Unified database v6 (migrations 0010-0015). Fixtures reuse adminID/lessonID/question*/option* from
// schema_test.go.
const (
	mapID        = "40000000-0000-4000-8000-00000000aaa1"
	trainingID   = "41000000-0000-4000-8000-00000000aaa1"
	towerID      = "41000000-0000-4000-8000-00000000aaa2"
	teachingID   = "50000000-0000-4000-8000-00000000aaa1"
	wordID       = "60000000-0000-4000-8000-00000000aaa1"
	contextID    = "61000000-0000-4000-8000-00000000aaa1"
	reviewID     = "62000000-0000-4000-8000-00000000aaa1"
	formID       = "70000000-0000-4000-8000-00000000aaa1"
	testAttempt  = "80000000-0000-4000-8000-00000000aaa1"
	diagAttempt  = "80000000-0000-4000-8000-00000000aaa2"
	firstNewMigr = "0010"
)

func mustExec(t *testing.T, pool *pgxpool.Pool, stmts ...string) {
	t.Helper()
	for _, s := range stmts {
		if _, err := pool.Exec(context.Background(), s); err != nil {
			t.Fatalf("exec: %v\n%s", err, s)
		}
	}
}

func expectState(t *testing.T, pool *pgxpool.Pool, want, sql string) {
	t.Helper()
	_, err := pool.Exec(context.Background(), sql)
	if got := sqlState(err); got != want {
		t.Fatalf("SQLSTATE = %q (err %v), want %s\n%s", got, err, want, sql)
	}
}

func count(t *testing.T, pool *pgxpool.Pool, sql string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), sql).Scan(&n); err != nil {
		t.Fatalf("count: %v\n%s", err, sql)
	}
	return n
}

func worldFixture(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	mustExec(t, pool,
		`INSERT INTO game_maps (id, slug, title, asset_key) VALUES ('`+mapID+`', 'schema-world', 'Schema World', 'maps/schema-world')`,
		`INSERT INTO map_locations (id, map_id, slug, title, kind, toeic_part, x, y, position) VALUES
			('`+trainingID+`', '`+mapID+`', 'net-cafe', 'Net Café', 'training', 5, 17, 9, 1),
			('`+towerID+`', '`+mapID+`', 'nexus-tower', 'NEXUS Tower', 'tower', NULL, 10, 1, 2)`)
}

func TestWorldPlacementConstraints(t *testing.T) {
	pool := newSchema(t)
	fixture(t, pool)
	worldFixture(t, pool)
	mustExec(t, pool, `INSERT INTO lesson_placements (location_id, lesson_id, position) VALUES ('`+trainingID+`', '`+lessonID+`', 1)`)

	cases := []struct{ name, state, sql string }{
		{"training building without a Part", "23514",
			`INSERT INTO map_locations (map_id, slug, title, kind, x, y, position) VALUES ('` + mapID + `', 'x', 'X', 'training', 1, 1, 3)`},
		{"Part 8 building", "23514",
			`INSERT INTO map_locations (map_id, slug, title, kind, toeic_part, x, y, position) VALUES ('` + mapID + `', 'x', 'X', 'training', 8, 1, 1, 3)`},
		{"NaN coordinate", "23514",
			`INSERT INTO map_locations (map_id, slug, title, kind, x, y, position) VALUES ('` + mapID + `', 'x', 'X', 'portal', 'NaN', 1, 3)`},
		{"infinite coordinate", "23514",
			`INSERT INTO map_locations (map_id, slug, title, kind, x, y, position) VALUES ('` + mapID + `', 'x', 'X', 'portal', 1, 'Infinity', 3)`},
		{"unknown location kind", "23514",
			`INSERT INTO map_locations (map_id, slug, title, kind, x, y, position) VALUES ('` + mapID + `', 'x', 'X', 'shop', 1, 1, 3)`},
		{"duplicate slug on one map", "23505",
			`INSERT INTO map_locations (map_id, slug, title, kind, x, y, position) VALUES ('` + mapID + `', 'net-cafe', 'X', 'portal', 1, 1, 3)`},
		{"same lesson placed twice in one building", "23505",
			`INSERT INTO lesson_placements (location_id, lesson_id, position) VALUES ('` + trainingID + `', '` + lessonID + `', 2)`},
		{"level 11 placement", "23514",
			`UPDATE lesson_placements SET required_level = 11`},
		{"deleting a placed lesson", "23001", `DELETE FROM lessons WHERE id = '` + lessonID + `'`},
		{"deleting a map that has locations", "23001", `DELETE FROM game_maps WHERE id = '` + mapID + `'`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { expectState(t, pool, tc.state, tc.sql) })
	}

	// The same lesson may be placed in another building (no content duplication).
	mustExec(t, pool, `INSERT INTO lesson_placements (location_id, lesson_id, position) VALUES ('`+towerID+`', '`+lessonID+`', 1)`)
	// Explicit placement cleanup then lets an eligible draft lesson go.
	mustExec(t, pool, `DELETE FROM lesson_placements`, `DELETE FROM lessons WHERE id = '`+lessonID+`'`)
}

// TestDeletingDraftLessonKeepsVocabularyAndMemory covers ADR-02: teaching and its word links cascade
// with the lesson, while canonical words, source contexts (with snapshots) and learner cards survive.
func TestDeletingDraftLessonKeepsVocabularyAndMemory(t *testing.T) {
	pool := newSchema(t)
	fixture(t, pool)
	mustExec(t, pool,
		`INSERT INTO teachings (id, lesson_id, kind, title, body_md, position) VALUES ('`+teachingID+`', '`+lessonID+`', 'vocabulary', 'Office words', '**deadline**', 1)`,
		`INSERT INTO vocabulary_entries (id, lemma, normalized_lemma, part_of_speech, meaning_vi, status) VALUES ('`+wordID+`', 'Deadline', 'deadline', 'noun', 'hạn chót', 'published')`,
		`INSERT INTO teaching_vocabulary (teaching_id, vocabulary_id, position) VALUES ('`+teachingID+`', '`+wordID+`', 1)`,
		`INSERT INTO vocabulary_contexts (id, vocabulary_id, lesson_id, question_id, teaching_id, source_type, context_text, source_title_snapshot, source_part_snapshot)
			VALUES ('`+contextID+`', '`+wordID+`', '`+lessonID+`', '`+question1+`', '`+teachingID+`', 'teaching', 'The deadline is Friday.', 'Part 5', 5)`,
		`INSERT INTO learner_vocabulary (user_id, vocabulary_id) VALUES ('`+adminID+`', '`+wordID+`')`,
		`INSERT INTO vocabulary_review_events (id, user_id, vocabulary_id, rating, previous_due_at, next_due_at, previous_interval_days, next_interval_days, scheduler_version)
			VALUES ('`+reviewID+`', '`+adminID+`', '`+wordID+`', 'good', now(), now() + interval '1 day', 0, 1, 'srs-test')`)

	// Existing FG02 question INSERT contract (no Part/skill columns) still works next to teachings.
	mustExec(t, pool, `INSERT INTO questions (lesson_id, prompt, type, position, explanation) VALUES ('`+lessonID+`', 'Q3', 'single_choice', 3, 'E3')`)

	var part int
	var skill string
	if err := pool.QueryRow(context.Background(),
		`SELECT toeic_part, skill FROM teaching_classification WHERE teaching_id = $1`, teachingID).Scan(&part, &skill); err != nil || part != 5 || skill != "reading" {
		t.Fatalf("teaching classification = %d/%q (err %v), want 5/reading from the lesson", part, skill, err)
	}
	if n := count(t, pool, `SELECT count(*) FROM question_classification WHERE toeic_part = 5 AND skill = 'reading'`); n != 3 {
		t.Fatalf("question_classification rows = %d, want 3", n)
	}

	mustExec(t, pool, `DELETE FROM lessons WHERE id = '`+lessonID+`'`)

	if n := count(t, pool, `SELECT (SELECT count(*) FROM teachings) + (SELECT count(*) FROM teaching_vocabulary) + (SELECT count(*) FROM questions)`); n != 0 {
		t.Fatalf("%d lesson-owned rows left after delete", n)
	}
	var lesson, question, teaching *string
	var title string
	if err := pool.QueryRow(context.Background(), `SELECT lesson_id::text, question_id::text, teaching_id::text, source_title_snapshot
		FROM vocabulary_contexts WHERE id = $1`, contextID).Scan(&lesson, &question, &teaching, &title); err != nil {
		t.Fatalf("context row lost: %v", err)
	}
	if lesson != nil || question != nil || teaching != nil || title != "Part 5" {
		t.Fatalf("context sources = %v/%v/%v snapshot %q, want all NULL and snapshot kept", lesson, question, teaching, title)
	}
	if n := count(t, pool, `SELECT (SELECT count(*) FROM vocabulary_entries) + (SELECT count(*) FROM learner_vocabulary) + (SELECT count(*) FROM vocabulary_review_events)`); n != 3 {
		t.Fatalf("vocabulary/memory rows = %d, want 3 (word, card, review)", n)
	}
}

func TestTeachingAndVocabularyConstraints(t *testing.T) {
	pool := newSchema(t)
	fixture(t, pool)
	mustExec(t, pool,
		`INSERT INTO teachings (id, lesson_id, kind, title, position) VALUES ('`+teachingID+`', '`+lessonID+`', 'grammar', 'Verb forms', 1)`,
		`INSERT INTO vocabulary_entries (id, lemma, normalized_lemma, part_of_speech) VALUES ('`+wordID+`', 'Deadline', 'deadline', 'noun')`,
		`INSERT INTO learner_vocabulary (user_id, vocabulary_id) VALUES ('`+adminID+`', '`+wordID+`')`,
		`INSERT INTO vocabulary_review_events (id, user_id, vocabulary_id, rating, previous_due_at, next_due_at, previous_interval_days, next_interval_days, scheduler_version)
			VALUES ('`+reviewID+`', '`+adminID+`', '`+wordID+`', 'good', now(), now(), 0, 1, 'srs-test')`)

	review := `INSERT INTO vocabulary_review_events (id, user_id, vocabulary_id, rating, previous_due_at, next_due_at, previous_interval_days, next_interval_days, scheduler_version) VALUES `
	cases := []struct{ name, state, sql string }{
		{"unknown teaching kind", "23514",
			`INSERT INTO teachings (lesson_id, kind, title, position) VALUES ('` + lessonID + `', 'quiz', 'T', 2)`},
		{"unknown display phase", "23514",
			`INSERT INTO teachings (lesson_id, kind, title, display_phase, position) VALUES ('` + lessonID + `', 'strategy', 'T', 'during', 2)`},
		{"duplicate teaching position", "23505",
			`INSERT INTO teachings (lesson_id, kind, title, position) VALUES ('` + lessonID + `', 'examples', 'T', 1)`},
		{"blank teaching title", "23514",
			`INSERT INTO teachings (lesson_id, kind, title, position) VALUES ('` + lessonID + `', 'examples', ' ', 2)`},
		{"teaching for a missing lesson", "23503",
			`INSERT INTO teachings (lesson_id, kind, title, position) VALUES ('10000000-0000-4000-8000-000000000000', 'examples', 'T', 1)`},
		{"same word sense twice", "23505",
			`INSERT INTO vocabulary_entries (lemma, normalized_lemma, part_of_speech) VALUES ('deadline', 'deadline', 'noun')`},
		{"normalized lemma not lower-case", "23514",
			`INSERT INTO vocabulary_entries (lemma, normalized_lemma, part_of_speech) VALUES ('Due', 'Due', 'adjective')`},
		{"published word without a meaning", "23514",
			`UPDATE vocabulary_entries SET status = 'published' WHERE id = '` + wordID + `'`},
		{"second card for the same word", "23505",
			`INSERT INTO learner_vocabulary (user_id, vocabulary_id) VALUES ('` + adminID + `', '` + wordID + `')`},
		{"retried review event", "23505",
			review + `('` + reviewID + `', '` + adminID + `', '` + wordID + `', 'good', now(), now(), 0, 1, 'srs-test')`},
		{"review of a word never saved", "23503",
			review + `(gen_random_uuid(), '` + adminID + `', '00000000-0000-4000-8000-000000000000', 'good', now(), now(), 0, 1, 'srs-test')`},
		{"unknown rating", "23514",
			review + `(gen_random_uuid(), '` + adminID + `', '` + wordID + `', 'perfect', now(), now(), 0, 1, 'srs-test')`},
		{"context with unknown source type", "23514",
			`INSERT INTO vocabulary_contexts (vocabulary_id, source_type, context_text, source_title_snapshot, source_part_snapshot) VALUES ('` + wordID + `', 'dictionary', 'x', 'x', 5)`},
		{"deleting a word saved by a learner", "23001", `DELETE FROM vocabulary_entries WHERE id = '` + wordID + `'`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { expectState(t, pool, tc.state, tc.sql) })
	}
}

func publishedForm(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	mustExec(t, pool,
		`INSERT INTO assessment_forms (id, slug, title, version, kind, status, created_by, published_at)
			VALUES ('`+formID+`', 'nexus-part5', 'NEXUS Part 5', 1, 'nexus_checkpoint', 'published', '`+adminID+`', now())`,
		`INSERT INTO assessment_manifests (form_id, schema_version, payload, content_hash) VALUES ('`+formID+`', 1, '{}', 'sha256:test')`,
		`INSERT INTO assessment_question_refs (form_id, question_id) VALUES ('`+formID+`', '`+question1+`')`)
}

func TestAssessmentFormConstraints(t *testing.T) {
	pool := newSchema(t)
	fixture(t, pool)
	worldFixture(t, pool)
	publishedForm(t, pool)
	draft := "71000000-0000-4000-8000-00000000aaa1"
	mustExec(t, pool,
		`INSERT INTO assessment_forms (id, slug, title, version, kind, created_by, draft_definition)
			VALUES ('`+draft+`', 'nexus-part5', 'NEXUS Part 5', 2, 'nexus_checkpoint', '`+adminID+`', '{"selections": []}')`,
		`INSERT INTO assessment_question_refs (form_id, question_id) VALUES ('`+draft+`', '`+question2+`')`,
		`INSERT INTO assessment_placements (location_id, form_id, position) VALUES ('`+towerID+`', '`+formID+`', 1)`)

	form := `INSERT INTO assessment_forms (slug, title, version, kind, status, created_by, draft_definition, published_at) VALUES `
	cases := []struct{ name, state, sql string }{
		{"same slug and version", "23505", form + `('nexus-part5', 'T', 1, 'mock_full', 'draft', '` + adminID + `', '{}', NULL)`},
		{"draft without a definition", "23514", form + `('f1', 'T', 1, 'mock_full', 'draft', '` + adminID + `', NULL, NULL)`},
		{"published without a publish time", "23514", form + `('f2', 'T', 1, 'mock_full', 'published', '` + adminID + `', NULL, NULL)`},
		{"published keeping an editable definition", "23514", form + `('f3', 'T', 1, 'mock_full', 'published', '` + adminID + `', '{}', now())`},
		{"unknown form kind", "23514", form + `('f4', 'T', 1, 'placement', 'draft', '` + adminID + `', '{}', NULL)`},
		{"non-object definition", "23514", form + `('f5', 'T', 1, 'mock_full', 'draft', '` + adminID + `', '[]', NULL)`},
		{"deleting a question used by a form", "23001", `DELETE FROM questions WHERE id = '` + question1 + `'`},
		{"deleting a lesson whose question is in a draft form", "23001", `DELETE FROM lessons WHERE id = '` + lessonID + `'`},
		{"deleting a placed form", "23001", `DELETE FROM assessment_forms WHERE id = '` + formID + `'`},
		{"same form placed twice at one location", "23505",
			`INSERT INTO assessment_placements (location_id, form_id, position) VALUES ('` + towerID + `', '` + formID + `', 2)`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { expectState(t, pool, tc.state, tc.sql) })
	}

	// Deleting an eligible draft form removes only its derived references.
	mustExec(t, pool, `DELETE FROM assessment_forms WHERE id = '`+draft+`'`)
	if n := count(t, pool, `SELECT count(*) FROM assessment_question_refs`); n != 1 {
		t.Fatalf("question refs after draft delete = %d, want 1 (published form's)", n)
	}
}

func insertAttempt(id, kind, target string) string {
	return `INSERT INTO lesson_attempts (id, owner_id, kind, target_id, content_version, status, manifest, started_at)
		VALUES ('` + id + `', '` + adminID + `', '` + kind + `', '` + target + `', 1, 'in_progress', '{}', now())`
}

func TestTestAttemptDetails(t *testing.T) {
	pool := newSchema(t)
	fixture(t, pool)
	publishedForm(t, pool)
	mustExec(t, pool, insertAttempt(testAttempt, "test", formID), insertAttempt(diagAttempt, "diagnostic", lessonID),
		`INSERT INTO assessment_attempt_details (attempt_id, form_id, time_policy_snapshot) VALUES ('`+testAttempt+`', '`+formID+`', '{"limitSeconds": 600}')`)

	draft := "71000000-0000-4000-8000-00000000aaa2"
	mustExec(t, pool, `INSERT INTO assessment_forms (id, slug, title, version, kind, created_by, draft_definition)
		VALUES ('`+draft+`', 'draft-only', 'Draft', 1, 'mock_partial', '`+adminID+`', '{}')`)

	details := `INSERT INTO assessment_attempt_details (attempt_id, form_id, time_policy_snapshot) VALUES `
	cases := []struct{ name, state, sql string }{
		{"unknown attempt kind", "23514", insertAttempt("80000000-0000-4000-8000-00000000aaa3", "quiz", formID)},
		{"test details on a diagnostic attempt", "23503", details + `('` + diagAttempt + `', '` + formID + `', '{}')`},
		{"test pinned to an unpublished form", "23503",
			insertAttempt("80000000-0000-4000-8000-00000000aaa4", "test", draft) + `;` + details + `('80000000-0000-4000-8000-00000000aaa4', '` + draft + `', '{}')`},
		{"turning a test attempt into a lesson attempt", "23503", `UPDATE lesson_attempts SET kind = 'lesson' WHERE id = '` + testAttempt + `'`},
		{"deleting a test attempt", "23001", `DELETE FROM lesson_attempts WHERE id = '` + testAttempt + `'`},
		{"deleting a published form", "23001", `DELETE FROM assessment_forms WHERE id = '` + formID + `'`},
		{"deleting a manifest pinned by an attempt", "23001", `DELETE FROM assessment_manifests WHERE form_id = '` + formID + `'`},
		{"score summary without a graded result", "23503",
			`INSERT INTO assessment_score_summaries (attempt_id, estimate_status, scoring_policy_version) VALUES ('` + testAttempt + `', 'unavailable', 'p1')`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { expectState(t, pool, tc.state, tc.sql) })
	}

	mustExec(t, pool, `UPDATE lesson_attempts SET status = 'submitted', submitted_at = now() WHERE id = '`+testAttempt+`'`,
		`INSERT INTO attempt_results (attempt_id, schema_version, total_count, correct_count, incorrect_answered_count, unanswered_count, payload)
			VALUES ('`+testAttempt+`', 1, 1, 1, 0, 0, '{}')`)
	summary := `INSERT INTO assessment_score_summaries (attempt_id, estimate_status, estimated_score, scoring_policy_version, qualifies_full_mock) VALUES ('` + testAttempt + `', `
	expectState(t, pool, "23514", summary+`'available', NULL, 'p1', false)`)
	expectState(t, pool, "23514", summary+`'unavailable', 500, 'p1', false)`)
	expectState(t, pool, "23514", summary+`'unavailable', NULL, 'p1', true)`)
	expectState(t, pool, "23514", summary+`'available', 1000, 'p1', false)`)
	mustExec(t, pool, summary+`'unavailable', NULL, 'p1', false)`)
}

// migrationsBefore returns the embedded migrations older than version, simulating a database that
// was deployed before v6.
func migrationsBefore(t *testing.T, version string) fs.FS {
	t.Helper()
	out := fstest.MapFS{}
	names, err := fs.Glob(database.Migrations, "migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		if path.Base(name) < version {
			body, err := fs.ReadFile(database.Migrations, name)
			if err != nil {
				t.Fatal(err)
			}
			out[name] = &fstest.MapFile{Data: body}
		}
	}
	return out
}

func TestNightCityUpgradePreservesExistingLocationsAndOpensSevenParts(t *testing.T) {
	pool := emptySchema(t)
	ctx := context.Background()
	if _, err := db.ApplyMigrations(ctx, pool, migrationsBefore(t, "0021"), "migrations"); err != nil {
		t.Fatal(err)
	}
	mustExec(t, pool,
		`INSERT INTO game_maps (id,slug,title,asset_key,status,required_level)
		 VALUES ('72000000-0000-4000-8000-000000000099','night-city','Night City','night-city','published',3)`,
		`INSERT INTO map_locations (id,map_id,slug,title,kind,toeic_part,x,y,position,status)
		 VALUES ('72000000-0000-4000-8000-000000000098',
		 '72000000-0000-4000-8000-000000000099','old-portal','Old Portal','portal',NULL,1,1,7,'published')`,
	)
	if _, err := db.ApplyMigrations(ctx, pool, database.Migrations, "migrations"); err != nil {
		t.Fatal(err)
	}
	var level, parts, total int
	if err := pool.QueryRow(ctx, `SELECT required_level FROM game_maps WHERE slug='night-city'`).Scan(&level); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(DISTINCT toeic_part),count(*)
		FROM map_locations loc JOIN game_maps m ON m.id=loc.map_id
		WHERE m.slug='night-city' AND loc.kind='training' AND loc.status='published'`).Scan(&parts, &total); err != nil {
		t.Fatal(err)
	}
	if level != 1 || parts != 7 || total != 7 {
		t.Fatalf("upgraded Night City level=%d, published training parts=%d, training zones=%d; want 1/7/7",
			level, parts, total)
	}
	if n := count(t, pool, `SELECT count(*) FROM map_locations WHERE
		id='72000000-0000-4000-8000-000000000098'
		AND slug='old-portal' AND position=7 AND status='published'`); n != 1 {
		t.Fatalf("pre-existing portal changed: count=%d", n)
	}
}

func TestNightCityUpgradeKeepsAnExtraPublishedZone(t *testing.T) {
	pool := emptySchema(t)
	ctx := context.Background()
	prior, err := db.ApplyMigrations(ctx, pool, migrationsBefore(t, "0021"), "migrations")
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, pool,
		`INSERT INTO game_maps(id,slug,title,asset_key,status,required_level)
		 VALUES ('72000000-0000-4000-8000-000000000099','night-city','Night City','night-city','published',3)`,
		`INSERT INTO map_locations(map_id,slug,title,kind,toeic_part,x,y,position,status)
		 SELECT '72000000-0000-4000-8000-000000000099', 'legacy-' || part, 'Legacy zone ' || part,
		        'training', part, 1, 1, part, 'published' FROM generate_series(1, 7) part`,
		`INSERT INTO map_locations(id,map_id,slug,title,kind,toeic_part,x,y,position,status)
		 VALUES ('72000000-0000-4000-8000-000000000098','72000000-0000-4000-8000-000000000099',
		         'net-cafe-annex','Net Café Annex','training',5,1,1,8,'published')`,
	)
	throughWorldUpgrade := migrationsBefore(t, "0022")
	applied, err := db.ApplyMigrations(ctx, pool, throughWorldUpgrade, "migrations")
	if err != nil || len(applied) != 1 || applied[0] != "0021_world_map_unlocks" {
		t.Fatalf("upgrade applied %v, err=%v; want just 0021_world_map_unlocks", applied, err)
	}
	if n := count(t, pool, `SELECT count(*) FROM map_locations WHERE
		map_id='72000000-0000-4000-8000-000000000099' AND kind='training' AND status='published'`); n != 8 {
		t.Fatalf("published training zones=%d, want 8", n)
	}
	if n := count(t, pool, `SELECT count(*) FROM map_locations WHERE id='72000000-0000-4000-8000-000000000098'
		AND slug='net-cafe-annex' AND toeic_part=5 AND position=8 AND status='published'`); n != 1 {
		t.Fatalf("extra Part 5 zone changed: count=%d", n)
	}
	if n := count(t, pool, `SELECT count(*) FROM schema_migrations`); n != len(prior)+1 {
		t.Fatalf("migration ledger has %d entries, want %d", n, len(prior)+1)
	}
	if repeat, err := db.ApplyMigrations(ctx, pool, throughWorldUpgrade, "migrations"); err != nil || len(repeat) != 0 {
		t.Fatalf("migration retry applied %v, err=%v; want no changes", repeat, err)
	}
}

func TestNightCityUpgradeRejectsConflictingCanonicalZone(t *testing.T) {
	pool := emptySchema(t)
	ctx := context.Background()
	if _, err := db.ApplyMigrations(ctx, pool, migrationsBefore(t, "0021"), "migrations"); err != nil {
		t.Fatal(err)
	}
	mustExec(t, pool,
		`INSERT INTO game_maps(id,slug,title,asset_key,status)
		 VALUES ('72000000-0000-4000-8000-000000000099','night-city','Night City','night-city','published')`,
		`INSERT INTO map_locations(id,map_id,slug,title,kind,x,y,position,status)
		 VALUES ('72000000-0000-4000-8000-000000000098',
		 '72000000-0000-4000-8000-000000000099','media-tower','Unrelated portal','portal',1,1,7,'published')`,
	)
	if _, err := db.ApplyMigrations(ctx, pool, database.Migrations, "migrations"); err == nil {
		t.Fatal("migration silently left a required Night City training Part missing")
	}
	if n := count(t, pool, `SELECT count(*) FROM map_locations WHERE id='72000000-0000-4000-8000-000000000098'
		AND kind='portal' AND title='Unrelated portal'`); n != 1 {
		t.Fatalf("upgrade changed an existing unrelated location: count=%d", n)
	}
}

func TestWorldUnlockRollbackPreservesPriorCatalogue(t *testing.T) {
	pool := emptySchema(t)
	ctx := context.Background()
	if _, err := db.ApplyMigrations(ctx, pool, migrationsBefore(t, "0021"), "migrations"); err != nil {
		t.Fatal(err)
	}
	mustExec(t, pool,
		`INSERT INTO game_maps(id,slug,title,asset_key,status)
		 VALUES ('72000000-0000-4000-8000-000000000001','night-city','Night City','night-city','published')`,
		`INSERT INTO map_locations(id,map_id,slug,title,kind,x,y,position,status)
		 VALUES ('72000000-0000-4000-8000-000000000098',
		 '72000000-0000-4000-8000-000000000001','old-portal','Old Portal','portal',1,1,8,'published')`,
	)
	if _, err := db.ApplyMigrations(ctx, pool, database.Migrations, "migrations"); err != nil {
		t.Fatal(err)
	}
	down, err := fs.ReadFile(database.Migrations, "migrations/0021_world_map_unlocks.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, string(down)); err != nil {
		t.Fatalf("rollback must not destroy pre-existing map: %v", err)
	}
	if n := count(t, pool, `SELECT count(*) FROM game_maps WHERE id='72000000-0000-4000-8000-000000000001'`); n != 1 {
		t.Fatalf("pre-existing Night City deleted: count=%d", n)
	}
	if n := count(t, pool, `SELECT count(*) FROM map_locations WHERE id='72000000-0000-4000-8000-000000000098'`); n != 1 {
		t.Fatalf("pre-existing portal deleted: count=%d", n)
	}
}

func TestPracticeListeningApprovalUpgradeAndRollback(t *testing.T) {
	const migration = "0019_practice_listening_completeness"
	pool := emptySchema(t)
	ctx := context.Background()
	if _, err := db.ApplyMigrations(ctx, pool, migrationsBefore(t, migration), "migrations"); err != nil {
		t.Fatal(err)
	}
	fixture(t, pool)
	worldFixture(t, pool)
	mustExec(t, pool,
		`INSERT INTO practice_bank_groups (lesson_id, content_version, group_id, group_version, review_ref, rights_basis)
		 VALUES ('`+lessonID+`', 1, 'legacy', 1, 'legacy review', 'original')`,
		`INSERT INTO practice_map_policies (map_id,version,alpha_hundredths,active) VALUES ('`+mapID+`',1,12000,true)`,
		`INSERT INTO practice_set_blueprints (location_id,target_level,set_key,version,title,knowledge_tags,min_items,max_items,active)
			VALUES ('`+trainingID+`',2,'legacy',1,'Legacy',ARRAY['grammar'],1,1,true)`,
		`INSERT INTO practice_set_series (location_id,target_level,set_key) VALUES ('`+trainingID+`',2,'legacy')`,
		`INSERT INTO practice_set_revisions (series_id,revision,created_by,blueprint_id,map_id,policy_version,alpha_hundredths,item_count,difficulty_hundredths,groups)
			SELECT s.id,1,'`+adminID+`',b.id,'`+mapID+`',1,12000,1,24000,'[{"id":"legacy"}]'
			FROM practice_set_series s JOIN practice_set_blueprints b USING (location_id,target_level,set_key)`)
	if _, err := db.ApplyMigrations(ctx, pool, database.Migrations, "migrations"); err != nil {
		t.Fatal(err)
	}
	if n := count(t, pool, `SELECT count(*) FROM practice_bank_groups
		WHERE group_id='legacy' AND listening_completeness_ref IS NULL AND listening_descriptor_digest IS NULL`); n != 1 {
		t.Fatalf("legacy unverified approval count = %d, want 1", n)
	}
	if n := count(t, pool, `SELECT count(*) FROM practice_set_revisions
		WHERE status='draft' AND reviewed_by IS NULL AND source_digests='{}' AND groups->0->>'id'='legacy'`); n != 1 {
		t.Fatalf("legacy unpublished and unreviewed draft count = %d, want 1", n)
	}
	for _, setting := range []string{
		`listening_completeness_ref = 'review'`,
		`listening_descriptor_digest = decode(repeat('11', 32), 'hex')`,
		`listening_completeness_ref = ' ', listening_descriptor_digest = decode(repeat('11', 32), 'hex')`,
		`listening_completeness_ref = 'review', listening_descriptor_digest = decode('11', 'hex')`,
	} {
		expectState(t, pool, "23514", `UPDATE practice_bank_groups SET `+setting)
	}
	mustExec(t, pool, `UPDATE practice_bank_groups SET listening_completeness_ref = 'source review',
		listening_descriptor_digest = decode(repeat('11', 32), 'hex') WHERE group_id='legacy'`)
	down, err := fs.ReadFile(database.Migrations, "migrations/"+migration+".down.sql")
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, pool, string(down))
	if n := count(t, pool, `SELECT count(*) FROM practice_bank_groups WHERE group_id='legacy' AND review_ref='legacy review'`); n != 1 {
		t.Fatalf("original approval after rollback count = %d, want 1", n)
	}
	if n := count(t, pool, `SELECT count(*) FROM practice_set_revisions WHERE status='draft' AND difficulty_hundredths=24000`); n != 1 {
		t.Fatalf("original draft after rollback count = %d, want 1", n)
	}
}

// TestV6MigrationsUpgradeAndRollBackPopulatedDatabase applies 0010+ on top of existing content and
// attempts, checks nothing existing changes, then runs the down files and re-applies the up files.
func TestV6MigrationsUpgradeAndRollBackPopulatedDatabase(t *testing.T) {
	pool := emptySchema(t)
	ctx := context.Background()
	if _, err := db.ApplyMigrations(ctx, pool, migrationsBefore(t, firstNewMigr), "migrations"); err != nil {
		t.Fatalf("migrate pre-v6: %v", err)
	}
	fixture(t, pool)
	mustExec(t, pool, insertAttempt(diagAttempt, "diagnostic", lessonID))
	before := count(t, pool, `SELECT (SELECT count(*) FROM lessons) + (SELECT count(*) FROM questions) + (SELECT count(*) FROM lesson_attempts)`)

	applied, err := db.ApplyMigrations(ctx, pool, database.Migrations, "migrations")
	if err != nil {
		t.Fatalf("migrate v6 on populated schema: %v", err)
	}
	if len(applied) == 0 || applied[0] < firstNewMigr {
		t.Fatalf("applied %v, want only %s and later", applied, firstNewMigr)
	}
	if after := count(t, pool, `SELECT (SELECT count(*) FROM lessons) + (SELECT count(*) FROM questions) + (SELECT count(*) FROM lesson_attempts)`); after != before {
		t.Fatalf("existing rows %d -> %d after upgrade", before, after)
	}
	mustExec(t, pool, `INSERT INTO questions (lesson_id, prompt, position, explanation) VALUES ('`+lessonID+`', 'Q3', 3, 'E3')`)

	// Roll back every v6 migration, newest first.
	sort.Sort(sort.Reverse(sort.StringSlice(applied)))
	for _, version := range applied {
		body, err := fs.ReadFile(database.Migrations, "migrations/"+version+".down.sql")
		if err != nil {
			t.Fatalf("missing down migration for %s: %v", version, err)
		}
		mustExec(t, pool, string(body), `DELETE FROM schema_migrations WHERE version = '`+version+`'`)
	}
	if n := count(t, pool, `SELECT count(*) FROM pg_tables WHERE schemaname = current_schema() AND tablename IN
		('game_maps','map_locations','lesson_placements','teachings','vocabulary_entries','teaching_vocabulary','vocabulary_contexts',
		 'learner_vocabulary','vocabulary_review_events','assessment_forms','assessment_manifests','assessment_question_refs',
		 'assessment_placements','assessment_attempt_details','assessment_score_summaries','question_difficulty_levels',
		 'media_assets','question_media')`); n != 0 {
		t.Fatalf("%d v6 tables left after rollback", n)
	}
	if n := count(t, pool, `SELECT count(*) FROM information_schema.columns WHERE table_schema = current_schema()
		AND table_name = 'questions' AND column_name IN ('source_number','difficulty_level','difficulty_status')`); n != 0 {
		t.Fatalf("%d v6 question columns left after rollback", n)
	}
	expectState(t, pool, "23514", insertAttempt(testAttempt, "test", lessonID))

	reapplied, err := db.ApplyMigrations(ctx, pool, database.Migrations, "migrations")
	if err != nil || strings.Join(reapplied, ",") != strings.Join(sortedAsc(applied), ",") {
		t.Fatalf("re-apply = %v (err %v), want %v", reapplied, err, sortedAsc(applied))
	}
}

// TestQuestionDifficultyAndSourceNumber covers 0016, which fits the FullTest-Grade exports: an
// optional 1-6 difficulty with its review status and the exam question number used by Part 6 blanks.
func TestQuestionDifficultyAndSourceNumber(t *testing.T) {
	pool := newSchema(t)
	fixture(t, pool) // existing INSERT contract without the new columns
	mustExec(t, pool, `UPDATE questions SET source_number = 131, difficulty_level = 4, difficulty_status = 'automatic_estimate' WHERE id = '`+question1+`'`)

	cases := []struct{ name, state, sql string }{
		{"difficulty 7", "23503", `UPDATE questions SET difficulty_level = 7, difficulty_status = 'reviewed' WHERE id = '` + question2 + `'`},
		{"level without status", "23514", `UPDATE questions SET difficulty_level = 3 WHERE id = '` + question2 + `'`},
		{"status without level", "23514", `UPDATE questions SET difficulty_status = 'reviewed' WHERE id = '` + question2 + `'`},
		{"unknown status", "23514", `UPDATE questions SET difficulty_level = 3, difficulty_status = 'guess' WHERE id = '` + question2 + `'`},
		{"same exam number twice in a lesson", "23505", `UPDATE questions SET source_number = 131 WHERE id = '` + question2 + `'`},
		{"exam number 201", "23514", `UPDATE questions SET source_number = 201 WHERE id = '` + question2 + `'`},
		{"deleting a scale level in use", "23001", `DELETE FROM question_difficulty_levels WHERE level = 4`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { expectState(t, pool, tc.state, tc.sql) })
	}

	var label string
	var level int
	if err := pool.QueryRow(context.Background(), `SELECT qc.difficulty_level, d.label_vi FROM question_classification qc
		JOIN question_difficulty_levels d ON d.level = qc.difficulty_level WHERE qc.question_id = $1`, question1).Scan(&level, &label); err != nil || level != 4 || label != "Khá khó" {
		t.Fatalf("classification difficulty = %d %q (err %v), want 4 Khá khó", level, label, err)
	}
}

// TestMediaAssetsAndQuestionLinks covers 0017: the registry of files in R2 or local storage and the
// links from questions. Deleting a draft lesson removes links but never the file records.
func TestMediaAssetsAndQuestionLinks(t *testing.T) {
	pool := newSchema(t)
	fixture(t, pool)
	const audioID, pageID = "90000000-0000-4000-8000-00000000aaa1", "90000000-0000-4000-8000-00000000aaa2"
	sha := strings.Repeat("ab", 32)
	asset := `INSERT INTO media_assets (id, storage, bucket, object_key, public_url, kind, mime_type, byte_size, sha256, duration_ms, width, height) VALUES `
	mustExec(t, pool,
		asset+`('`+audioID+`', 'r2', 'littlebird-staging', 'ets2024/t01/audio/a.mp3', 'https://m.test/ets2024/t01/audio/a.mp3', 'audio', 'audio/mpeg', 10, '`+sha+`', 25400, NULL, NULL)`,
		asset+`('`+pageID+`', 'r2', 'littlebird-staging', 'ets2024/t01/picture/p.png', 'https://m.test/ets2024/t01/picture/p.png', 'image', 'image/png', 20, '`+sha+`', NULL, 800, 600)`,
		// One shared audio for two questions, as in Parts 3 and 4.
		`INSERT INTO question_media (question_id, media_asset_id, role, position) VALUES
			('`+question1+`', '`+audioID+`', 'audio', 1), ('`+question2+`', '`+audioID+`', 'audio', 1), ('`+question2+`', '`+pageID+`', 'page', 2)`)

	row := func(key, kind, mime, extra string) string {
		return asset + `(gen_random_uuid(), 'r2', 'littlebird-staging', '` + key + `', 'https://m.test/x', '` + kind + `', '` + mime + `', 1, '` + sha + `', ` + extra + `)`
	}
	cases := []struct{ name, state, sql string }{
		{"same object twice in a bucket", "23505", row("ets2024/t01/audio/a.mp3", "audio", "audio/mpeg", "NULL, NULL, NULL")},
		{"key starting with a slash", "23514", row("/x.mp3", "audio", "audio/mpeg", "NULL, NULL, NULL")},
		{"image MIME on an audio file", "23514", row("k1", "audio", "image/png", "NULL, NULL, NULL")},
		{"duration on an image", "23514", row("k2", "image", "image/png", "100, 1, 1")},
		{"width without height", "23514", row("k3", "image", "image/png", "NULL, 5, NULL")},
		{"uppercase or short sha256", "23514", asset + `(gen_random_uuid(), 'r2', 'b', 'k4', 'u', 'audio', 'audio/mpeg', 1, 'ABC', NULL, NULL, NULL)`},
		{"unknown storage", "23514", asset + `(gen_random_uuid(), 's3', 'b', 'k5', 'u', 'audio', 'audio/mpeg', 1, '` + sha + `', NULL, NULL, NULL)`},
		{"two files at one position", "23505", `INSERT INTO question_media VALUES ('` + question1 + `', '` + pageID + `', 'page', 1)`},
		{"unknown role", "23514", `INSERT INTO question_media VALUES ('` + question1 + `', '` + pageID + `', 'video', 2)`},
		{"deleting a file still linked", "23001", `DELETE FROM media_assets WHERE id = '` + audioID + `'`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { expectState(t, pool, tc.state, tc.sql) })
	}

	mustExec(t, pool, `DELETE FROM lessons WHERE id = '`+lessonID+`'`)
	if links, files := count(t, pool, `SELECT count(*) FROM question_media`), count(t, pool, `SELECT count(*) FROM media_assets`); links != 0 || files != 2 {
		t.Fatalf("after lesson delete: links=%d files=%d, want 0 links and both files kept", links, files)
	}
}

func sortedAsc(in []string) []string {
	out := append([]string(nil), in...)
	sort.Strings(out)
	return out
}

func TestBirdieQuotaMigrationPreservesLegacyReservationsAndCooldown(t *testing.T) {
	pool := emptySchema(t)
	ctx := t.Context()
	if _, err := db.ApplyMigrations(ctx, pool, migrationsBefore(t, "0022"), "migrations"); err != nil {
		t.Fatal(err)
	}
	// Simulate an earlier FG08 build that installed the tables before staging assigned 0022.
	legacy, err := fs.ReadFile(database.Migrations, "migrations/0022_birdie_quota.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, pool, strings.ReplaceAll(string(legacy), " IF NOT EXISTS", ""),
		`INSERT INTO schema_migrations (version) VALUES ('0018_birdie_quota')`,
		`INSERT INTO birdie_quota_state VALUES ('provider', '2026-12-04 00:01:00+00')`,
		`INSERT INTO birdie_quota_reservations (learner_id,model,reserved_at,tokens,settled)
		 VALUES ('00000000-0000-4000-8000-000000000001','fixture','2026-12-04 00:00:00+00',50,true)`,
	)
	applied, err := db.ApplyMigrations(ctx, pool, migrationsBefore(t, "0023"), "migrations")
	if err != nil || len(applied) != 1 || applied[0] != "0022_birdie_quota" {
		t.Fatalf("apply Birdie after staging: %v (%v)", applied, err)
	}
	if n := count(t, pool, `SELECT count(*) FROM birdie_quota_reservations WHERE tokens=50 AND settled`); n != 1 {
		t.Fatalf("legacy reservations changed: count=%d", n)
	}
	if n := count(t, pool, `SELECT count(*) FROM birdie_quota_state
		WHERE scope='provider' AND blocked_until='2026-12-04 00:01:00+00'::timestamptz`); n != 1 {
		t.Fatalf("legacy cooldown changed: count=%d", n)
	}
}

func TestETSLessonsSpreadOverMapLevelsByDifficulty(t *testing.T) {
	pool := emptySchema(t)
	ctx := context.Background()
	if _, err := db.ApplyMigrations(ctx, pool, migrationsBefore(t, "0024"), "migrations"); err != nil {
		t.Fatal(err)
	}
	// Ten unplaced ETS Part 5 lessons whose difficulty order differs from their slug order, one ETS
	// lesson an admin already placed in Night City, and a team lesson that is not ETS content.
	// Lesson tNN gets questions of difficulty (a, b): averages 1, 1.5 … 5.5 rank them.
	pairs := map[string][2]int{"01": {5, 6}, "02": {1, 1}, "03": {3, 3}, "04": {1, 2}, "05": {4, 5},
		"06": {2, 2}, "07": {5, 5}, "08": {2, 3}, "09": {4, 4}, "10": {3, 4}}
	mustExec(t, pool, `INSERT INTO users (id, email, password_hash, role) VALUES ('`+adminID+`', 'admin@db.test', '!x', 'admin')`)
	for test, pair := range pairs {
		mustExec(t, pool, `INSERT INTO lessons (slug, title, toeic_part, skill, status, created_by)
			VALUES ('ets2024-t`+test+`-part-5', 'T`+test+`', 5, 'reading', 'published', '`+adminID+`')`,
			fmt.Sprintf(`INSERT INTO questions (lesson_id, prompt, position, explanation, difficulty_status, difficulty_level)
			SELECT id, 'Q', n, 'E', 'automatic_estimate', CASE n WHEN 1 THEN %d ELSE %d END
			FROM lessons, generate_series(1, 2) n WHERE slug = 'ets2024-t%s-part-5'`, pair[0], pair[1], test))
	}
	mustExec(t, pool,
		`INSERT INTO lessons (slug, title, toeic_part, skill, status, created_by) VALUES
			('ets2024-t11-part-5', 'T11', 5, 'reading', 'published', '`+adminID+`'),
			('team-part-5', 'Team', 5, 'reading', 'published', '`+adminID+`')`,
		`INSERT INTO lesson_placements (location_id, lesson_id, position, status)
			SELECT '72000000-0000-4000-8000-000000000015', id, 1, 'published' FROM lessons WHERE slug = 'ets2024-t11-part-5'`,
	)
	up, err := fs.ReadFile(database.Migrations, "migrations/0024_ets_lessons_by_map_level.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	placements := func() string {
		t.Helper()
		rows, err := pool.Query(ctx, `SELECT substring(l.slug from 9 for 3) || '@' || m.required_level || ':' || loc.toeic_part || '#' || p.position
			FROM lesson_placements p JOIN lessons l ON l.id = p.lesson_id
			JOIN map_locations loc ON loc.id = p.location_id JOIN game_maps m ON m.id = loc.map_id
			ORDER BY m.required_level, l.slug`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var out []string
		for rows.Next() {
			var row string
			if err := rows.Scan(&row); err != nil {
				t.Fatal(err)
			}
			out = append(out, row)
		}
		return strings.Join(out, " ")
	}
	// Easiest (t02) in Night City after the admin's t11; hardest (t01) in the Lv 10 NEXUS Citadel.
	const want = "t02@1:5#2 t11@1:5#1 t04@2:5#1 t06@3:5#1 t08@4:5#1 t03@5:5#1 t10@6:5#1 " +
		"t09@7:5#1 t05@8:5#1 t07@9:5#1 t01@10:5#1"
	for run := 0; run < 2; run++ {
		if _, err := pool.Exec(ctx, string(up)); err != nil {
			t.Fatalf("run %d: %v", run, err)
		}
		if got := placements(); got != want {
			t.Fatalf("run %d placements:\n got %s\nwant %s", run, got, want)
		}
	}

	down, err := fs.ReadFile(database.Migrations, "migrations/0024_ets_lessons_by_map_level.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, string(down)); err != nil {
		t.Fatal(err)
	}
	if got := placements(); got != "" {
		t.Fatalf("rollback kept ETS placements: %s", got)
	}
	if n := count(t, pool, `SELECT count(*) FROM lessons`); n != 12 {
		t.Fatalf("rollback changed lessons: %d", n)
	}
}

func TestMigration0023SeedsTenMapsAndSeventyTrainingZones(t *testing.T) {
	pool := newSchema(t)
	ctx := context.Background()

	wantMaps := []struct {
		id    string
		slug  string
		title string
		level int
	}{
		{"72000000-0000-4000-8000-000000000001", "night-city", "Night City", 1},
		{"72000000-0000-4000-8000-000000000002", "neon-docks", "Neon Docks", 2},
		{"72000000-0000-4000-8000-000000000003", "iron-foundry", "Iron Foundry", 3},
		{"72000000-0000-4000-8000-000000000004", "subway-undercity", "Subway Undercity", 4},
		{"72000000-0000-4000-8000-000000000005", "holo-bazaar", "Holo Bazaar", 5},
		{"72000000-0000-4000-8000-000000000006", "data-vaults", "Data Vaults", 6},
		{"72000000-0000-4000-8000-000000000007", "skyway-district", "Skyway District", 7},
		{"72000000-0000-4000-8000-000000000008", "corpo-spire", "Corpo Spire", 8},
		{"72000000-0000-4000-8000-000000000009", "orbital-elevator", "Orbital Elevator", 9},
		{"72000000-0000-4000-8000-000000000010", "nexus-citadel", "NEXUS Citadel", 10},
	}

	rows, err := pool.Query(ctx, `
		SELECT id::text, slug, title, asset_key, required_level
		FROM game_maps
		WHERE status = 'published'
		ORDER BY required_level, slug`)
	if err != nil {
		t.Fatalf("query game_maps: %v", err)
	}
	defer rows.Close()

	var gotCount int
	for rows.Next() {
		var id, slug, title, assetKey string
		var level int
		if err := rows.Scan(&id, &slug, &title, &assetKey, &level); err != nil {
			t.Fatalf("scan game_maps: %v", err)
		}
		if gotCount >= len(wantMaps) {
			t.Fatalf("unexpected extra published map %d: %s (%s)", gotCount+1, slug, id)
		}
		want := wantMaps[gotCount]
		if id != want.id || slug != want.slug || title != want.title || assetKey != want.slug || level != want.level {
			t.Fatalf("map[%d] = (%s, %s, %s, %s, %d), want (%s, %s, %s, %s, %d)",
				gotCount, id, slug, title, assetKey, level, want.id, want.slug, want.title, want.slug, want.level)
		}
		gotCount++
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate game_maps: %v", err)
	}
	if gotCount != len(wantMaps) {
		t.Fatalf("published game_maps count = %d, want %d", gotCount, len(wantMaps))
	}

	if n := count(t, pool, `SELECT count(*) FROM map_locations WHERE kind = 'tower'`); n != 0 {
		t.Fatalf("tower rows = %d, want 0", n)
	}
	if n := count(t, pool, `SELECT count(*) FROM map_locations WHERE kind = 'training' AND status = 'published' AND required_level = 1`); n != 70 {
		t.Fatalf("published training zones = %d, want 70", n)
	}
	if n := count(t, pool, `
		SELECT count(*) FROM (
			SELECT m.id
			FROM game_maps m
			JOIN map_locations loc ON loc.map_id = m.id
			WHERE m.status = 'published' AND loc.kind = 'training' AND loc.status = 'published'
			GROUP BY m.id
			HAVING count(DISTINCT loc.toeic_part) = 7 AND count(*) = 7
		) covered`); n != 10 {
		t.Fatalf("maps covering all 7 training parts = %d, want 10", n)
	}
	if n := count(t, pool, `
		SELECT count(*) FROM map_locations
		WHERE kind = 'training' AND (x < 1 OR x > 23 OR y < 2 OR y > 12)`); n != 0 {
		t.Fatalf("training zones outside 1..23 x 2..12 = %d, want 0", n)
	}
	if n := count(t, pool, `SELECT count(DISTINCT slug) FROM map_locations WHERE kind = 'training'`); n != 70 {
		t.Fatalf("distinct training zone slugs = %d, want 70", n)
	}
	if n := count(t, pool, `
		SELECT count(*) FROM map_locations loc
		JOIN game_maps m ON m.id = loc.map_id
		WHERE m.required_level BETWEEN 2 AND 10
		  AND loc.kind = 'training'
		  AND loc.id::text = '72000000-0000-4000-8000-0000000000' || to_hex(m.required_level::int) || loc.toeic_part::text`); n != 63 {
		t.Fatalf("deterministic zone UUID matches = %d, want 63", n)
	}

	wantNightCityZones := []string{
		"night-market", "pixel-alley", "dispatch-hub", "data-archive", "net-cafe", "corpo-plaza", "media-tower",
	}
	for i, slug := range wantNightCityZones {
		part := i + 1
		if n := count(t, pool, `
			SELECT count(*) FROM map_locations loc
			JOIN game_maps m ON m.id = loc.map_id
			WHERE m.id = '72000000-0000-4000-8000-000000000001'
			  AND loc.slug = '`+slug+`'
			  AND loc.toeic_part = `+string(rune('0'+part))+`
			  AND loc.kind = 'training'
			  AND loc.status = 'published'`); n != 1 {
			t.Fatalf("night-city part %d slug %q count = %d, want 1", part, slug, n)
		}
	}

	// Re-running 0023 up SQL must be idempotent.
	up, err := fs.ReadFile(database.Migrations, "migrations/0023_world_ten_maps.up.sql")
	if err != nil {
		t.Fatalf("read 0023 up: %v", err)
	}
	mustExec(t, pool, string(up))
	if n := count(t, pool, `SELECT count(*) FROM game_maps`); n != 10 {
		t.Fatalf("game_maps after re-run = %d, want 10", n)
	}
	if n := count(t, pool, `SELECT count(*) FROM map_locations WHERE kind = 'training'`); n != 70 {
		t.Fatalf("training zones after re-run = %d, want 70", n)
	}

	// Running 0023 down removes only maps 2..10 and leaves night-city and its 7 zones intact.
	down, err := fs.ReadFile(database.Migrations, "migrations/0023_world_ten_maps.down.sql")
	if err != nil {
		t.Fatalf("read 0023 down: %v", err)
	}
	mustExec(t, pool, string(down))
	if n := count(t, pool, `SELECT count(*) FROM game_maps`); n != 1 {
		t.Fatalf("game_maps after 0023 down = %d, want 1", n)
	}
	if n := count(t, pool, `SELECT count(*) FROM game_maps WHERE id = '72000000-0000-4000-8000-000000000001' AND slug = 'night-city'`); n != 1 {
		t.Fatalf("night-city missing after 0023 down: count=%d", n)
	}
	if n := count(t, pool, `SELECT count(*) FROM map_locations WHERE map_id = '72000000-0000-4000-8000-000000000001' AND kind = 'training'`); n != 7 {
		t.Fatalf("night-city zones after 0023 down = %d, want 7", n)
	}
}
