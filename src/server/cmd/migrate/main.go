// Command migrate applies pending SQL migrations to DATABASE_URL and idempotently
// seeds reviewed teaching lessons (TASK-79) so Staging/Production always serve them.
//
// Back up any database that holds real data (pg_dump) before running it.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"os"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/database"
	"littlebird/server/modules/content"
	"littlebird/server/shared/db"
)

const systemContentOwnerID = "00000000-0000-4000-8000-0000000000a9"

func resolveContentOwner(ctx context.Context, pool *pgxpool.Pool) (string, error) {
	var id string
	err := pool.QueryRow(ctx, `SELECT id::text FROM users WHERE role='admin' AND status='active' ORDER BY created_at, id LIMIT 1`).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	// Non-loginable system owner used only when bootstrapping an empty database with no admin yet.
	if _, err := pool.Exec(ctx, `
		INSERT INTO users (id, email, password_hash, role, status)
		VALUES ($1, 'system-content@littlebird.invalid', '!system-no-login', 'admin', 'active')
		ON CONFLICT (id) DO NOTHING`, systemContentOwnerID); err != nil {
		return "", err
	}
	return systemContentOwnerID, nil
}

func loadEmbeddedTeachingLessons() ([]content.DraftImport, error) {
	entries, err := fs.Glob(database.TeachingLessons, "seeds/teaching_lessons/*.json")
	if err != nil {
		return nil, err
	}
	sort.Strings(entries)
	out := make([]content.DraftImport, 0, len(entries))
	for _, path := range entries {
		raw, err := fs.ReadFile(database.TeachingLessons, path)
		if err != nil {
			return nil, err
		}
		var pkg content.DraftImport
		if err := json.Unmarshal(raw, &pkg); err != nil {
			return nil, err
		}
		out = append(out, pkg)
	}
	return out, nil
}

func seedTeachingLessons(ctx context.Context, pool *pgxpool.Pool) (int, error) {
	packages, err := loadEmbeddedTeachingLessons()
	if err != nil {
		return 0, err
	}
	ownerID, err := resolveContentOwner(ctx, pool)
	if err != nil {
		return 0, err
	}
	audio, _ := content.NewAudioPolicy("")
	svc := content.NewService(pool, audio)
	seeded := 0
	for _, pkg := range packages {
		lesson, created, err := svc.ImportDraft(ctx, pkg, ownerID)
		if errors.Is(err, content.ErrImmutable) {
			continue
		}
		if err != nil {
			return seeded, err
		}
		if lesson.Status == content.StatusDraft {
			if _, err := svc.Publish(ctx, lesson.ID); err != nil {
				return seeded, err
			}
		}
		if created {
			seeded++
		}
	}
	return seeded, nil
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	pool, err := db.Open(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	applied, err := db.ApplyMigrations(ctx, pool, database.Migrations, "migrations")
	if err != nil {
		log.Fatal(err)
	}
	if len(applied) == 0 {
		log.Print("database is up to date")
	} else {
		for _, version := range applied {
			log.Printf("applied %s", version)
		}
	}

	seeded, err := seedTeachingLessons(ctx, pool)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("teaching lessons verified (%d newly published)", seeded)
}
