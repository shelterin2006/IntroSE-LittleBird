// Command fg04dev runs the database-free FG04 fixture harness on loopback only.
// It is for local development and tests; it is not imported by the production API.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/delivery"
	"littlebird/server/modules/lessons/grading"
	"littlebird/server/modules/lessons/testsupport"
	"littlebird/server/shared/httpx"
)

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now().UTC() }

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	port := 8081
	if raw := os.Getenv("FG04DEV_PORT"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > 65535 {
			return fmt.Errorf("FG04DEV_PORT must be between 1 and 65535")
		}
		port = value
	}
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	ids := &testsupport.SequenceIDs{Prefix: "fg04-attempt"}
	clock := systemClock{}
	store := testsupport.NewMemory(append([]attempts.Lesson{testsupport.ExpandedLesson()}, testsupport.DiagnosticBaseline()...), ids, clock)
	attemptService := attempts.NewService(store, ids, clock,
		attempts.WithGrader(grading.Grade),
		attempts.WithDiagnosticExtension(attempts.NewFoundationDiagnosticAdapter()))

	api := chi.NewRouter()
	delivery.NewHandler(delivery.NewService(store)).Register(api)
	attempts.NewHandler(attemptService).Register(api)
	router := chi.NewRouter()
	router.Use(httpx.RequestID, httpx.Recover, testsupport.IdentityMiddleware)
	router.Mount("/api/v1", api)

	server := &http.Server{Addr: addr, Handler: router, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	errCh := make(chan error, 1)
	go func() {
		log.Printf("FG04 development harness listening on http://%s", addr)
		errCh <- server.ListenAndServe()
	}()
	select {
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			return err
		}
		return nil
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return server.Shutdown(shutdown)
	}
}
