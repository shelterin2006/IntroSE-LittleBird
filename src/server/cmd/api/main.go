// Command api serves the Little Bird JSON API: FG01 authentication, FG02 content management and
// the protected feature modules composed by this branch.
//
// Configuration (environment): DATABASE_URL, APP_ENV, PORT (default 8080), the FG01 AUTH_* settings
// (see app.ConfigFromEnv), AUDIO_ALLOWED_ORIGINS, MEDIA_FIXTURES_DIR (optional, serves
// /media/fixtures/) and, in development only, DEV_PRINCIPAL. Run `go run ./server/cmd/migrate`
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
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/server/app"
	sessionauth "littlebird/server/modules/auth"
	"littlebird/server/modules/birdie"
	"littlebird/server/modules/characters"
	"littlebird/server/modules/content"
	lessonattempts "littlebird/server/modules/lessons/attempts"
	lessondelivery "littlebird/server/modules/lessons/delivery"
	"littlebird/server/modules/lessons/grading"
	lessonpostgres "littlebird/server/modules/lessons/persistence/postgres"
	lessonprogress "littlebird/server/modules/lessons/progress"
	"littlebird/server/modules/profile"
	"littlebird/server/modules/profile/nexus"
	"littlebird/server/modules/world"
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

	appEnv := os.Getenv("APP_ENV")
	if err := media.ValidateConfigFromEnv(); err != nil {
		return err
	}
	cfg, err := app.ConfigFromEnv()
	if err != nil {
		return err
	}
	devPrincipal, fixture, err := auth.DevPrincipal(appEnv, os.Getenv("DEV_PRINCIPAL"))
	if err != nil {
		return err
	}
	audio, err := content.NewAudioPolicy(os.Getenv("AUDIO_ALLOWED_ORIGINS"))
	if err != nil {
		return err
	}

	openCtx, cancelOpen := context.WithTimeout(ctx, 10*time.Second)
	pool, err := db.Open(openCtx, os.Getenv("DATABASE_URL"))
	cancelOpen()
	if err != nil {
		return err
	}
	defer pool.Close()

	if fixture != nil {
		if err := checkFixtureUser(ctx, pool, *fixture); err != nil {
			return err
		}
		slog.Warn("development fixture principal active; replace with FG01 sessions before release", "role", fixture.Role)
	}

	var fixtureMedia http.Handler
	if dir := os.Getenv("MEDIA_FIXTURES_DIR"); dir != "" {
		if appEnv != "development" {
			return fmt.Errorf("MEDIA_FIXTURES_DIR is set but APP_ENV is %q; it is only allowed in development", appEnv)
		}
		fixtures, err := media.FixtureHandler(dir)
		if err != nil {
			return fmt.Errorf("MEDIA_FIXTURES_DIR: %w", err)
		}
		fixtureMedia = http.StripPrefix("/media/fixtures/", fixtures)
		slog.Info("serving fixture media", "dir", dir)
	}

	server := &http.Server{
		Addr: cfg.Address, Handler: newAPIHandler(pool, cfg, devPrincipal, fixture, audio, fixtureMedia, nil), MaxHeaderBytes: 16 * 1024,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: time.Minute,
	}
	errCh := make(chan error, 1)
	go func() {
		slog.Info("api listening", "addr", cfg.Address, "env", appEnv)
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

// newAPIHandler composes the feature routers behind the staging authentication boundary. Keeping
// composition separate from process startup lets integration tests exercise the same middleware
// and route tree that production serves.
func newAPIHandler(pool *pgxpool.Pool, cfg app.Config, devPrincipal func(http.Handler) http.Handler,
	fixture *auth.Principal, audio content.AudioPolicy, fixtureMedia http.Handler, mediaClient *http.Client) http.Handler {
	router := chi.NewRouter()
	router.NotFound(httpx.NotFound)
	router.MethodNotAllowed(httpx.MethodNotAllowed)
	// FG01 keeps its own request middleware and rate limits. The outer protection applies the same
	// origin policy to every mutation, including FG02 and FG04 routes.
	router.Handle("/api/v1/auth/*", app.NewRouter(pool, cfg))
	router.Group(func(r chi.Router) {
		r.Use(httpx.RequestID, httpx.Recover, devPrincipal)
		r.Get("/api/v1/health", func(w http.ResponseWriter, _ *http.Request) {
			httpx.WriteData(w, http.StatusOK, map[string]string{"status": "ok"})
		})
		adminGuard := auth.RequireAdmin
		if fixture == nil {
			adminGuard = func(next http.Handler) http.Handler {
				return sessionauth.Authenticate(pool, auth.RequireAdmin(next))
			}
		}
		contentService := content.NewService(pool, audio)
		content.Register(r, contentService, adminGuard)
		registerWorldAdmin(r, pool, contentService, adminGuard, sessionauth.RecheckAdminSession)
		nexus.RegisterAdmin(r, nexus.NewFormStore(pool), adminGuard, sessionauth.RecheckAdminSession)
		sessionauth.RegisterAdminAccounts(r, pool, profile.Initialize, adminGuard)

		lessonStore := lessonpostgres.NewStore(pool)
		lessonService := lessonattempts.NewService(lessonStore, lessonpostgres.UUIDGenerator{}, lessonpostgres.Clock{},
			lessonattempts.WithGrader(grading.Grade),
			lessonattempts.WithDiagnosticExtension(lessonattempts.NewFoundationDiagnosticAdapter()))
		r.Route("/api/v1", func(api chi.Router) {
			if fixture == nil {
				api.Use(func(next http.Handler) http.Handler { return sessionauth.Authenticate(pool, next) })
			}
			lessondelivery.NewHandler(lessondelivery.NewService(lessondelivery.NewSQLContentReader(pool)).WithMediaOrigin(os.Getenv("R2_PUBLIC_URL"))).Register(api)
			lessonattempts.NewHandler(lessonService).WithPinnedMedia(
				lessonattempts.NewPublicMediaReader(os.Getenv("R2_PUBLIC_URL"), mediaClient)).Register(api)
			lessonprogress.NewHandler(lessonStore).Register(api)
			profile.NewHandler(pool).Register(api)
			world.RegisterLearner(api, pool)
			registerNexusPreflight(api, pool, os.Getenv("R2_PUBLIC_URL"))
			characters.NewHandler(pool).Register(api)
		})
		birdieRuntime, birdieErr := birdie.NewRuntime(pool,
			lessonattempts.NewPublicMediaReader(os.Getenv("R2_PUBLIC_URL"), mediaClient), nil)
		if birdieErr != nil {
			slog.Warn("FG08 Birdie disabled: invalid or unverified runtime configuration")
		}
		if fixture == nil {
			birdie.Register(r.With(func(next http.Handler) http.Handler {
				authenticated := sessionauth.AuthenticateWithErrors(pool, next, func(w http.ResponseWriter, r *http.Request, status int, _, message string) {
					code := "POLICY_UNAVAILABLE"
					if status == http.StatusUnauthorized {
						code = "UNAUTHENTICATED"
					}
					httpx.WriteError(w, r, httpx.NewError(status, code, message, nil))
				})
				return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
					w.Header().Set("Cache-Control", "no-store")
					ctx, cancel := context.WithTimeout(req.Context(), birdie.TotalTimeout)
					defer cancel()
					authenticated.ServeHTTP(w, req.WithContext(ctx))
				})
			}), birdieRuntime)
		} else {
			birdie.Register(r, birdieRuntime)
		}
		if fixtureMedia != nil {
			r.Handle("/media/fixtures/*", fixtureMedia)
		}
	})
	protection := http.NewCrossOriginProtection()
	protection.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteError(w, r, httpx.NewError(http.StatusForbidden, "ORIGIN_DENIED", "Request origin is not allowed.", nil))
	}))
	protected := protection.Handler(router)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/birdie" || strings.HasPrefix(r.URL.Path, "/api/birdie/") {
			w.Header().Set("Cache-Control", "no-store")
		}
		protected.ServeHTTP(w, r)
	})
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
