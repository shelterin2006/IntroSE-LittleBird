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
	"littlebird/server/modules/lessons/persistence"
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

// teachingPackage is one embedded lesson package. TutorialFor names the slug of the gig lesson a
// tutorial belongs to; it is empty for standalone teaching lessons.
type teachingPackage struct {
	content.DraftImport
	TutorialFor string `json:"tutorialFor,omitempty"`
}

func loadEmbeddedTeachingLessons() ([]teachingPackage, error) {
	entries, err := fs.Glob(database.TeachingLessons, "seeds/teaching_lessons/*.json")
	if err != nil {
		return nil, err
	}
	sort.Strings(entries)
	out := make([]teachingPackage, 0, len(entries))
	for _, path := range entries {
		raw, err := fs.ReadFile(database.TeachingLessons, path)
		if err != nil {
			return nil, err
		}
		var pkg teachingPackage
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
		lesson, created, err := svc.ImportDraft(ctx, pkg.DraftImport, ownerID)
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
	return seeded, linkTutorials(ctx, pool, packages)
}

// linkTutorials attaches each published tutorial to its gig lesson. Gig lessons that are not in
// this database yet (for example ETS content on a fresh development database) are skipped and
// linked by a later run.
func linkTutorials(ctx context.Context, pool *pgxpool.Pool, packages []teachingPackage) error {
	gigSlugs := make([]string, 0, len(packages))
	tutorialSlugs := make([]string, 0, len(packages))
	for _, pkg := range packages {
		if pkg.TutorialFor == "" {
			continue
		}
		gigSlugs = append(gigSlugs, pkg.TutorialFor)
		tutorialSlugs = append(tutorialSlugs, pkg.Lesson.Slug)
	}
	if len(gigSlugs) == 0 {
		return nil
	}
	_, err := pool.Exec(ctx, `
		INSERT INTO lesson_tutorials (lesson_id, tutorial_lesson_id)
		SELECT gig.id, tutorial.id
		FROM unnest($1::text[], $2::text[]) AS pairs(gig_slug, tutorial_slug)
		JOIN lessons gig ON gig.slug = pairs.gig_slug
		JOIN lessons tutorial ON tutorial.slug = pairs.tutorial_slug AND tutorial.status = 'published'
		ON CONFLICT (lesson_id) DO UPDATE SET tutorial_lesson_id = EXCLUDED.tutorial_lesson_id`,
		gigSlugs, tutorialSlugs)
	return err
}

type translationSeed struct {
	Slug   string `json:"slug"`
	Lesson struct {
		EN struct {
			Title       string `json:"title"`
			Description string `json:"description"`
		} `json:"en"`
		VI struct {
			Title       string `json:"title"`
			Description string `json:"description"`
		} `json:"vi"`
	} `json:"lesson"`
	Teachings []struct {
		Position int `json:"position"`
		EN       struct {
			Title string `json:"title"`
			Body  string `json:"body"`
		} `json:"en"`
		VI struct {
			Title string `json:"title"`
			Body  string `json:"body"`
		} `json:"vi"`
	} `json:"teachings"`
	Questions []struct {
		Position int `json:"position"`
		EN       struct {
			Explanation string `json:"explanation"`
		} `json:"en"`
		VI struct {
			Explanation string `json:"explanation"`
		} `json:"vi"`
	} `json:"questions"`
}

func seedContentTranslations(ctx context.Context, pool *pgxpool.Pool) (int, error) {
	if len(database.ContentTranslations) == 0 {
		return 0, nil
	}
	var entries []translationSeed
	if err := json.Unmarshal(database.ContentTranslations, &entries); err != nil {
		return 0, err
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	const upsert = `
		INSERT INTO content_translations (entity_type, entity_id, lang, title, body, updated_at)
		VALUES ($1, $2::uuid, $3, NULLIF($4, ''), NULLIF($5, ''), now())
		ON CONFLICT (entity_type, entity_id, lang)
		DO UPDATE SET title = EXCLUDED.title, body = EXCLUDED.body, updated_at = now()`

	upserted := 0
	for _, entry := range entries {
		var lessonID string
		err := tx.QueryRow(ctx, `SELECT id::text FROM lessons WHERE slug = $1`, entry.Slug).Scan(&lessonID)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return upserted, err
		}
		for _, pair := range []struct{ lang, title, body string }{
			{"en", entry.Lesson.EN.Title, entry.Lesson.EN.Description},
			{"vi", entry.Lesson.VI.Title, entry.Lesson.VI.Description},
		} {
			if _, err := tx.Exec(ctx, upsert, "lesson", lessonID, pair.lang, pair.title, pair.body); err != nil {
				return upserted, err
			}
			upserted++
		}
		for _, t := range entry.Teachings {
			var teachingID string
			err := tx.QueryRow(ctx, `SELECT id::text FROM teachings WHERE lesson_id = $1::uuid AND position = $2`, lessonID, t.Position).Scan(&teachingID)
			if errors.Is(err, pgx.ErrNoRows) {
				continue
			}
			if err != nil {
				return upserted, err
			}
			for _, pair := range []struct{ lang, title, body string }{
				{"en", t.EN.Title, t.EN.Body},
				{"vi", t.VI.Title, t.VI.Body},
			} {
				if _, err := tx.Exec(ctx, upsert, "teaching", teachingID, pair.lang, pair.title, pair.body); err != nil {
					return upserted, err
				}
				upserted++
			}
		}
		for _, q := range entry.Questions {
			var questionID string
			err := tx.QueryRow(ctx, `SELECT id::text FROM questions WHERE lesson_id = $1::uuid AND position = $2`, lessonID, q.Position).Scan(&questionID)
			if errors.Is(err, pgx.ErrNoRows) {
				continue
			}
			if err != nil {
				return upserted, err
			}
			for _, pair := range []struct{ lang, body string }{
				{"en", q.EN.Explanation},
				{"vi", q.VI.Explanation},
			} {
				if _, err := tx.Exec(ctx, upsert, "question", questionID, pair.lang, "", pair.body); err != nil {
					return upserted, err
				}
				upserted++
			}
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return upserted, err
	}
	return upserted, nil
}

func repairNonUUIDManifests(ctx context.Context, pool *pgxpool.Pool) (int, error) {
	rows, err := pool.Query(ctx, `
		SELECT lesson_id::text, payload
		FROM fg04_lesson_manifests
		WHERE payload::text LIKE '%-group-1%' OR payload::text LIKE '%-passage-1%'`)
	if err != nil {
		return 0, err
	}
	type pending struct {
		lessonID string
		raw      []byte
	}
	var items []pending
	for rows.Next() {
		var item pending
		if err := rows.Scan(&item.lessonID, &item.raw); err != nil {
			rows.Close()
			return 0, err
		}
		items = append(items, item)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	repaired := 0
	for _, item := range items {
		lesson, err := persistence.DecodeLesson(item.raw)
		if err != nil {
			return repaired, err
		}
		groupID := content.DeterministicUUID("littlebird-group-1", item.lessonID)
		resID := content.DeterministicUUID("littlebird-passage-1", item.lessonID)
		changed := false
		for gi := range lesson.Groups {
			g := &lesson.Groups[gi]
			if g.ID == item.lessonID+"-group-1" {
				g.ID = groupID
				changed = true
			}
			for ri := range g.Resources {
				if g.Resources[ri].ID == item.lessonID+"-passage-1" {
					g.Resources[ri].ID = resID
					g.Resources[ri].AccessRef = "/api/v1/attempts/{attemptId}/resources/" + resID
					changed = true
				}
			}
			for qi := range g.Questions {
				if g.Questions[qi].GroupID == item.lessonID+"-group-1" {
					g.Questions[qi].GroupID = groupID
					changed = true
				}
				for refi := range g.Questions[qi].ResourceRefs {
					if g.Questions[qi].ResourceRefs[refi].ID == item.lessonID+"-passage-1" {
						g.Questions[qi].ResourceRefs[refi].ID = resID
						changed = true
					}
				}
				for refi := range g.Questions[qi].ReviewResourceRefs {
					if g.Questions[qi].ReviewResourceRefs[refi].ID == item.lessonID+"-passage-1" {
						g.Questions[qi].ReviewResourceRefs[refi].ID = resID
						changed = true
					}
				}
			}
		}
		if !changed {
			continue
		}
		encoded, err := persistence.EncodeLesson(lesson)
		if err != nil {
			return repaired, err
		}
		if _, err := pool.Exec(ctx, `UPDATE fg04_lesson_manifests SET payload = $1 WHERE lesson_id = $2::uuid`, encoded, item.lessonID); err != nil {
			return repaired, err
		}
		repaired++
	}
	return repaired, nil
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

	repaired, err := repairNonUUIDManifests(ctx, pool)
	if err != nil {
		log.Fatal(err)
	}
	if repaired > 0 {
		log.Printf("repaired %d legacy non-UUID lesson manifests", repaired)
	}

	translated, err := seedContentTranslations(ctx, pool)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("content translations verified (%d rows upserted)", translated)
}
