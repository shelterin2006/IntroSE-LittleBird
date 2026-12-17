// Command seedfg07dev configures the Quest catalog for local development or
// automatic activation on staging.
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
	options, err := parseSeedOptions(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		log.Fatal(err)
	}
	if err := run(options); err != nil {
		log.Fatal(err)
	}
}

type seedOptions struct {
	learnerEmails []string
	configPath    string
}

func parseSeedOptions(arguments []string) (seedOptions, error) {
	var result seedOptions
	flags := flag.NewFlagSet("seedfg07dev", flag.ContinueOnError)
	flags.Func("learner-email", "existing learner in local development (repeatable)", func(value string) error {
		if value = strings.TrimSpace(value); value == "" {
			return fmt.Errorf("learner email is empty")
		}
		result.learnerEmails = append(result.learnerEmails, value)
		return nil
	})
	flags.StringVar(&result.configPath, "quest-config", "", "JSON file with the staging Quest catalog and activation rule")
	if err := flags.Parse(arguments); err != nil {
		return seedOptions{}, err
	}
	if flags.NArg() != 0 {
		return seedOptions{}, fmt.Errorf("seedfg07dev accepts flags only")
	}
	return result, nil
}

func run(options seedOptions) error {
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
		if len(options.learnerEmails) != 0 {
			return fmt.Errorf("staging Quest uses automatic assignment from its prerequisite")
		}
		config, err := readQuestConfig(options.configPath)
		if err != nil {
			return err
		}
		pool, err := db.Open(ctx, databaseURL)
		if err != nil {
			return err
		}
		defer pool.Close()
		if err := questdev.CheckSchema(ctx, pool); err != nil {
			return fmt.Errorf("start the staging API with FG07 enabled before assigning quests: %w", err)
		}
		return questdev.SeedAutomaticQuest(ctx, pool, [2]string{config.CheckpointLessonIDs[0], config.CheckpointLessonIDs[1]}, questdev.ActivationRule{
			PrerequisiteLessonID:  config.Activation.LessonID,
			MinimumCorrectPercent: *config.Activation.MinimumCorrectPercent,
		})
	}
	if options.configPath != "" {
		return fmt.Errorf("--quest-config requires staging QA mode")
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
	return bootstrap(ctx, pool, options.learnerEmails)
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
