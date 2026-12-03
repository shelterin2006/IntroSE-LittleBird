// Command seedfg07dev bootstraps the proposed Quest contract in a disposable
// local development database and assigns the catalog to registered learners.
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
)

func main() {
	learnerEmails, err := parseLearnerEmails(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		log.Fatal(err)
	}
	if err := run(learnerEmails); err != nil {
		log.Fatal(err)
	}
}

func parseLearnerEmails(arguments []string) ([]string, error) {
	var learnerEmails []string
	options := flag.NewFlagSet("seedfg07dev", flag.ContinueOnError)
	options.Func("learner-email", "email of an existing local learner (repeatable)", func(value string) error {
		if value = strings.TrimSpace(value); value == "" {
			return fmt.Errorf("learner email is empty")
		}
		learnerEmails = append(learnerEmails, value)
		return nil
	})
	if err := options.Parse(arguments); err != nil {
		return nil, err
	}
	if options.NArg() != 0 {
		return nil, fmt.Errorf("seedfg07dev only accepts --learner-email options")
	}
	return learnerEmails, nil
}

func run(learnerEmails []string) error {
	enabled, err := fg07devconfig.Enabled(os.Getenv("APP_ENV"), os.Getenv("FG07_DEV_ENABLED"), os.Getenv("DEV_PRINCIPAL"))
	if err != nil {
		return err
	}
	if !enabled {
		return fmt.Errorf("seedfg07dev requires FG07_DEV_ENABLED=true")
	}
	cfg, err := fg07devconfig.LocalDatabaseConfig(os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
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
