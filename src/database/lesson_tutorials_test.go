package database_test

import (
	"context"
	"io/fs"
	"testing"

	"littlebird/database"
	"littlebird/server/shared/db"
)

// Migration 0026 retires the Sprint 5 teaching-only guides that the gig tutorials replace and
// leaves lessons with practice questions and admin-authored guides published; its down migration
// restores them.
func TestTutorialMigrationArchivesOnlySprint5TeachingOnlyGuides(t *testing.T) {
	pool := emptySchema(t)
	ctx := context.Background()
	if _, err := db.ApplyMigrations(ctx, pool, migrationsBefore(t, "0026"), "migrations"); err != nil {
		t.Fatal(err)
	}
	mustExec(t, pool,
		`INSERT INTO users (id,email,password_hash,role,status) VALUES ('00000000-0000-4000-8000-0000000000a1','a@x.test','!','admin','active')`,
		`INSERT INTO lessons (id,slug,title,toeic_part,skill,status,created_by) VALUES
			('00000000-0000-4000-8000-0000000000b1','s5-p1-t04-office','Guide',1,'listening','published','00000000-0000-4000-8000-0000000000a1'),
			('00000000-0000-4000-8000-0000000000b2','s5-grammar-part5-x','Mixed',5,'reading','published','00000000-0000-4000-8000-0000000000a1'),
			('00000000-0000-4000-8000-0000000000b3','admin-guide','Admin guide',1,'listening','published','00000000-0000-4000-8000-0000000000a1')`,
		`INSERT INTO questions (lesson_id,position,prompt,explanation)
			VALUES ('00000000-0000-4000-8000-0000000000b2',1,'The ____ arrived.','Noun after article.')`,
	)
	if _, err := db.ApplyMigrations(ctx, pool, database.Migrations, "migrations"); err != nil {
		t.Fatal(err)
	}
	statuses := func() map[string]string {
		rows, err := pool.Query(ctx, `SELECT slug,status FROM lessons`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		out := map[string]string{}
		for rows.Next() {
			var slug, status string
			if err := rows.Scan(&slug, &status); err != nil {
				t.Fatal(err)
			}
			out[slug] = status
		}
		return out
	}
	want := map[string]string{"s5-p1-t04-office": "archived", "s5-grammar-part5-x": "published", "admin-guide": "published"}
	got := statuses()
	for slug, status := range want {
		if got[slug] != status {
			t.Fatalf("after 0026 %s is %q, want %q", slug, got[slug], status)
		}
	}

	mustExec(t, pool,
		`INSERT INTO lessons (id,slug,title,toeic_part,skill,status,created_by) VALUES
			('00000000-0000-4000-8000-0000000000b4','tutorial-ets2024-t01-part-5','Tutorial',5,'reading','published','00000000-0000-4000-8000-0000000000a1')`,
		`INSERT INTO lesson_tutorials (lesson_id,tutorial_lesson_id) VALUES
			('00000000-0000-4000-8000-0000000000b2','00000000-0000-4000-8000-0000000000b4')`,
	)

	down, err := fs.ReadFile(database.Migrations, "migrations/0026_lesson_tutorials.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, pool, string(down))
	afterDown := statuses()
	if got := afterDown["s5-p1-t04-office"]; got != "published" {
		t.Fatalf("after down migration the guide is %q, want published", got)
	}
	if got := afterDown["tutorial-ets2024-t01-part-5"]; got != "archived" {
		t.Fatalf("after down migration the linked tutorial is %q, want archived", got)
	}
}
