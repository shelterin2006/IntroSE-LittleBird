// Command seedfg07dev assigns the Quest catalog to registered learners.
// Local development uses the disposable database; staging uses published lessons.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/database/dev/fg07"
	"littlebird/server/internal/fg07devconfig"
	questdev "littlebird/server/modules/quests/dev"
	"littlebird/server/shared/db"
	"littlebird/server/shared/media"
)

func main() {
	learnerEmails, lessonIDs, err := parseSeedOptions(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		log.Fatal(err)
	}
	if err := run(learnerEmails, lessonIDs); err != nil {
		log.Fatal(err)
	}
}

func parseSeedOptions(arguments []string) ([]string, []string, error) {
	var learnerEmails, lessonIDs []string
	options := flag.NewFlagSet("seedfg07dev", flag.ContinueOnError)
	options.Func("learner-email", "email of an existing learner (repeatable)", func(value string) error {
		if value = strings.TrimSpace(value); value == "" {
			return fmt.Errorf("learner email is empty")
		}
		learnerEmails = append(learnerEmails, value)
		return nil
	})
	options.Func("lesson-id", "published staging QA lesson UUID (twice, in checkpoint order)", func(value string) error {
		lessonIDs = append(lessonIDs, strings.TrimSpace(value))
		return nil
	})
	if err := options.Parse(arguments); err != nil {
		return nil, nil, err
	}
	if options.NArg() != 0 {
		return nil, nil, fmt.Errorf("seedfg07dev only accepts --learner-email and --lesson-id options")
	}
	return learnerEmails, lessonIDs, nil
}

func run(learnerEmails, lessonIDs []string) error {
	appEnv, devPrincipal := os.Getenv("APP_ENV"), os.Getenv("DEV_PRINCIPAL")
	databaseURL := os.Getenv("DATABASE_URL")
	qa, err := fg07devconfig.QAEnabled(appEnv, os.Getenv("FG07_STAGING_QA_ENABLED"), devPrincipal)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if qa {
		if err := media.ValidateConfigFromEnv(); err != nil {
			return err
		}
		if len(lessonIDs) != 2 {
			return fmt.Errorf("staging QA requires two --lesson-id values")
		}
		pool, err := db.Open(ctx, databaseURL)
		if err != nil {
			return err
		}
		defer pool.Close()
		if err := questdev.CheckSchema(ctx, pool); err != nil {
			return fmt.Errorf("start the staging API with FG07 enabled before assigning quests: %w", err)
		}
		return questdev.SeedForLessons(ctx, pool, learnerEmails, [2]string{lessonIDs[0], lessonIDs[1]})
	}
	if len(lessonIDs) > 0 {
		return fmt.Errorf("--lesson-id requires staging QA mode")
	}
	enabled, err := fg07devconfig.Enabled(appEnv, os.Getenv("FG07_DEV_ENABLED"), devPrincipal)
	if err != nil {
		return err
	}
	if !enabled {
		return fmt.Errorf("seedfg07dev requires FG07_DEV_ENABLED=true")
	}
	cfg, err := fg07devconfig.LocalDatabaseConfig(databaseURL)
	if err != nil {
		return err
	}
	pool, err := fg07devconfig.OpenLocalDatabase(ctx, cfg)
	if err != nil {
		return err
	}
	defer pool.Close()
	return bootstrap(ctx, pool, learnerEmails)
}

func bootstrap(ctx context.Context, pool *pgxpool.Pool, learnerEmails []string) error {
	if _, err := db.ApplyMigrations(ctx, pool, fg07.Migrations, "migrations"); err != nil {
		return err
	}
	if err := questdev.CheckSchema(ctx, pool); err != nil {
		return err
	}
	return questdev.Seed(ctx, pool, learnerEmails)
}
