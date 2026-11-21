// Command migrate applies pending SQL migrations to DATABASE_URL.
//
// Back up any database that holds real data (pg_dump) before running it.
package main

import (
	"context"
	"log"
	"os"
	"time"

	"littlebird/database"
	"littlebird/server/shared/db"
)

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
		return
	}
	for _, version := range applied {
		log.Printf("applied %s", version)
	}
}
