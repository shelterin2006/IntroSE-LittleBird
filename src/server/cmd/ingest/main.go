// Command ingest accepts one private FG02 draft unit on stdin. It never applies migrations.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"littlebird/server/modules/content"
	"littlebird/server/shared/db"
)

func approvedTarget(dsn, environment, approved string) error {
	if environment != "development" && environment != "test" {
		return errors.New("development/test environment required")
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil || dsn == "" {
		return errors.New("invalid database configuration")
	}
	if cfg.ConnConfig.Host != "127.0.0.1" && cfg.ConnConfig.Host != "localhost" && cfg.ConnConfig.Host != "::1" {
		return errors.New("only loopback development/test targets allowed")
	}
	for _, fallback := range cfg.ConnConfig.Fallbacks {
		if fallback.Host != "127.0.0.1" && fallback.Host != "localhost" && fallback.Host != "::1" {
			return errors.New("remote fallback targets are forbidden")
		}
	}
	if approved == "" || cfg.ConnConfig.Database != approved || (approved != "littlebird_ingestion_test" && approved != "littlebird_ingestion_dev") {
		return errors.New("explicit isolated ingestion database required")
	}
	return nil
}

func run() error {
	environment := flag.String("environment", "", "development or test")
	approved := flag.String("approved-database", "", "explicit isolated database name")
	admin := flag.String("admin-id", "", "existing active admin UUID")
	publish := flag.Bool("publish", false, "publish imported draft after manual review")
	flag.Parse()
	dsn := os.Getenv("DATABASE_URL")
	if err := approvedTarget(dsn, *environment, *approved); err != nil {
		return err
	}
	var in content.DraftImport
	decoder := json.NewDecoder(io.LimitReader(os.Stdin, 8<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&in); err != nil {
		return errors.New("invalid import JSON")
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return errors.New("trailing import data")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := db.Open(ctx, dsn)
	if err != nil {
		return errors.New("development database unavailable")
	}
	defer pool.Close()
	audio, _ := content.NewAudioPolicy("")
	svc := content.NewService(pool, audio)
	lesson, created, err := svc.ImportDraft(ctx, in, *admin)
	if err != nil {
		return errors.New("import rejected; verify unit, admin, schema and immutable-content conflicts")
	}
	if *publish && lesson.Status == content.StatusDraft {
		lesson, err = svc.Publish(ctx, lesson.ID)
		if err != nil {
			return errors.New("publish rejected; verify lesson questions and teachings")
		}
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]any{"lessonId": lesson.ID, "slug": lesson.Slug, "status": lesson.Status, "created": created, "questionCount": len(in.Questions), "teachingCount": len(in.Teachings)})
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
