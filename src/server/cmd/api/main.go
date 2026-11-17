// Command api serves the FG01 HTTP API. Apply migrations with cmd/migrate first.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"littlebird/server/app"
	"littlebird/server/shared/db"
)

func main() {
	cfg, err := app.ConfigFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	pool, err := db.Open(ctx, os.Getenv("DATABASE_URL"))
	cancel()
	if err != nil {
		log.Fatal("database connection failed")
	}
	defer pool.Close()
	server := &http.Server{
		Addr: cfg.Address, Handler: app.NewRouter(pool, cfg),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: time.Minute, MaxHeaderBytes: 16 * 1024,
	}
	stopping, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-stopping.Done()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			log.Print("HTTP shutdown failed")
		}
	}()
	log.Printf("API listening on %s", cfg.Address)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
