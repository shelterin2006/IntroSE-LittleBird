// Command api serves the Little Bird JSON API.
//
// Configuration (environment): DATABASE_URL, APP_ENV, API_ADDR (default 127.0.0.1:8080),
// AUDIO_ALLOWED_ORIGINS, MEDIA_FIXTURES_DIR (optional, serves /media/fixtures/) and, in development
// only, DEV_PRINCIPAL. Run `go run ./server/cmd/migrate`
// before starting the API.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/server/app"
	sessionauth "littlebird/server/modules/auth"
	"littlebird/server/modules/content"
	"littlebird/server/shared/auth"
	"littlebird/server/shared/db"
	"littlebird/server/shared/httpx"
	"littlebird/server/shared/media"
)

func main() {
	if err := run(); err != nil {
		slog.Error("api stopped", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := app.ConfigFromEnv()
	if err != nil {
		return err
	}
	appEnv := os.Getenv("APP_ENV")
	addr := os.Getenv("API_ADDR")
	if addr == "" {
		addr = cfg.Address
	}

	devPrincipal, fixture, err := auth.DevPrincipal(appEnv, os.Getenv("DEV_PRINCIPAL"))
	if err != nil {
		return err
	}
	audio, err := content.NewAudioPolicy(os.Getenv("AUDIO_ALLOWED_ORIGINS"))
	if err != nil {
		return err
	}

	pool, err := db.Open(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer pool.Close()

	if fixture != nil {
		if err := checkFixtureUser(ctx, pool, *fixture); err != nil {
			return err
		}
		slog.Warn("development fixture principal active; replace with FG01 sessions before release",
			"role", fixture.Role)
	}

	router := chi.NewRouter()
	router.Use(httpx.RequestID, httpx.Recover, devPrincipal)
	router.NotFound(httpx.NotFound)
	router.MethodNotAllowed(httpx.MethodNotAllowed)
	router.Get("/api/v1/health", func(w http.ResponseWriter, _ *http.Request) {
		httpx.WriteData(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	guard := auth.RequireAdmin
	if fixture == nil {
		guard = func(next http.Handler) http.Handler { return sessionauth.Authenticate(pool, auth.RequireAdmin(next)) }
	}
	content.Register(router, content.NewService(pool, audio), guard)
	router.Mount("/", app.NewRouter(pool, cfg))

	// Development fixture audio referenced by seeded questions as /media/fixtures/<file>.
	if dir := os.Getenv("MEDIA_FIXTURES_DIR"); dir != "" {
		if appEnv != "development" {
			return fmt.Errorf("MEDIA_FIXTURES_DIR is set but APP_ENV is %q; it is only allowed in development", appEnv)
		}
		fixtures, err := media.FixtureHandler(dir)
		if err != nil {
			return fmt.Errorf("MEDIA_FIXTURES_DIR: %w", err)
		}
		router.Handle("/media/fixtures/*", http.StripPrefix("/media/fixtures/", fixtures))
		slog.Info("serving fixture media", "dir", dir)
	}

	server := &http.Server{
		Addr:              addr,
		Handler:           http.NewCrossOriginProtection().Handler(router),
		MaxHeaderBytes:    16 * 1024,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("api listening", "addr", addr, "env", appEnv)
		errCh <- server.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}

// checkFixtureUser makes sure the development principal exists, so content creation does not fail
// later on the created_by foreign key.
func checkFixtureUser(ctx context.Context, pool *pgxpool.Pool, p auth.Principal) error {
	var role string
	err := pool.QueryRow(ctx, `SELECT role FROM users WHERE id = $1 AND status = 'active'`, p.UserID).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("DEV_PRINCIPAL user %s is missing; load src/database/seeds/content_dev.sql", p.UserID)
	}
	if err != nil {
		return err
	}
	if role != p.Role {
		return fmt.Errorf("DEV_PRINCIPAL user %s has role %q, expected %q", p.UserID, role, p.Role)
	}
	return nil
}
