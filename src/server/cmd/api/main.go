// Command api serves the Little Bird JSON API: FG01 authentication, FG02 content management and
// the protected feature modules composed by this branch.
//
// Configuration (environment): DATABASE_URL, APP_ENV, PORT (default 8080), the FG01 AUTH_* settings
// (see app.ConfigFromEnv), AUDIO_ALLOWED_ORIGINS, MEDIA_FIXTURES_DIR (optional, serves
// /media/fixtures/) and development-only DEV_PRINCIPAL or FG07_DEV_ENABLED.
// Run `go run ./server/cmd/migrate` before starting the API.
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

	"littlebird/database/dev/fg07"
	"littlebird/server/app"
	"littlebird/server/internal/fg07devconfig"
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
	questdev "littlebird/server/modules/quests/dev"
	"littlebird/server/modules/vocabulary"
	"littlebird/server/modules/world"
	"littlebird/server/shared/auth"
	"littlebird/server/shared/contentlang"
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
	principalSetting := os.Getenv("DEV_PRINCIPAL")
	questEnabled, err := fg07devconfig.Enabled(appEnv, os.Getenv("FG07_DEV_ENABLED"), principalSetting)
	if err != nil {
		return err
	}
	cfg.QuestQA, err = fg07devconfig.QAEnabled(appEnv, os.Getenv("FG07_STAGING_QA_ENABLED"), principalSetting)
	if err != nil {
		return err
	}
	devPrincipal, fixture, err := auth.DevPrincipal(appEnv, principalSetting)
	if err != nil {
		return err
	}
	audio, err := content.NewAudioPolicy(os.Getenv("AUDIO_ALLOWED_ORIGINS"))
	if err != nil {
		return err
	}

	openCtx, cancelOpen := context.WithTimeout(ctx, 10*time.Second)
	defer cancelOpen()
	databaseURL := os.Getenv("DATABASE_URL")
	var pool *pgxpool.Pool
	if questEnabled {
		var local *pgxpool.Config
		local, err = fg07devconfig.LocalDatabaseConfig(databaseURL)
		if err != nil {
			return err
		}
		pool, err = fg07devconfig.OpenLocalDatabase(openCtx, local)
		cfg.Address = "127.0.0.1" + cfg.Address
	} else {
		pool, err = db.Open(openCtx, databaseURL)
	}
	if err != nil {
		return err
	}
	defer pool.Close()

	if cfg.QuestQA {
		if _, err := db.ApplyMigrations(openCtx, pool, fg07.Migrations, "migrations"); err != nil {
			return fmt.Errorf("prepare FG07 staging QA schema: %w", err)
		}
	}
	questActive := questEnabled || cfg.QuestQA
	quest, err := configureQuestDevelopment(openCtx, pool, questActive)
	if err != nil {
		return err
	}
	cfg.QuestPaused = quest != nil && !questActive
	cancelOpen()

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

	go expireMockAttempts(ctx, lessonattempts.NewService(lessonpostgres.NewStore(pool), lessonpostgres.UUIDGenerator{}, lessonpostgres.Clock{},
		lessonattempts.WithGrader(grading.Grade), lessonattempts.WithMockEstimator(grading.EstimateMock)))
	server := &http.Server{
		Addr: cfg.Address, Handler: newAPIHandler(pool, cfg, devPrincipal, fixture, audio, fixtureMedia, nil, quest), MaxHeaderBytes: 16 * 1024,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: time.Minute,
	}
	if quest != nil && questActive {
		workerCtx, stopWorker := context.WithCancel(ctx)
		workerDone := make(chan struct{})
		go func() {
			defer close(workerDone)
			quest.Run(workerCtx)
		}()
		defer func() {
			stopWorker()
			<-workerDone
		}()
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

func configureQuestDevelopment(ctx context.Context, pool *pgxpool.Pool, enabled bool) (*questdev.Service, error) {
	if enabled {
		if err := questdev.CheckSchema(ctx, pool); err != nil {
			return nil, fmt.Errorf("prepare FG07 development schema with seedfg07dev: %w", err)
		}
		return questdev.New(pool), nil
	}
	switch name := pool.Config().ConnConfig.Database; name {
	case fg07devconfig.DatabaseName, fg07devconfig.QADatabaseName:
		// The dedicated database may contain Quest-bound attempts, or be
		// bootstrapped while this process is running. Their FG04 routes
		// always require the Quest access guard.
		return nil, fmt.Errorf("the dedicated %s database requires its FG07 mode", name)
	}
	// Disabling the routes must not turn a previously bound Quest attempt
	// into a standalone lesson with access to the generic submit endpoint.
	exists, err := questdev.HasBindingsTable(ctx, pool)
	if err != nil {
		return nil, err
	}
	if exists {
		return questdev.New(pool), nil
	}
	return nil, nil
}

// newAPIHandler composes the feature routers behind the staging authentication boundary. Keeping
// composition separate from process startup lets integration tests exercise the same middleware
// and route tree that production serves.
func newAPIHandler(pool *pgxpool.Pool, cfg app.Config, devPrincipal func(http.Handler) http.Handler,
	fixture *auth.Principal, audio content.AudioPolicy, fixtureMedia http.Handler, mediaClient *http.Client, quest *questdev.Service) http.Handler {
	router := chi.NewRouter()
	router.NotFound(httpx.NotFound)
	router.MethodNotAllowed(httpx.MethodNotAllowed)
	// FG01 keeps its own request middleware and rate limits. The outer protection applies the same
	// origin policy to every mutation, including FG02 and FG04 routes.
	router.Handle("/api/v1/auth/*", app.NewRouter(pool, cfg))
	router.Group(func(r chi.Router) {
		r.Use(httpx.RequestID, httpx.Recover, devPrincipal)
		r.Get("/api/v1/health", func(w http.ResponseWriter, _ *http.Request) {
			status := map[string]string{"status": "ok"}
			if cfg.QuestQA && !cfg.QuestPaused && quest != nil && fixture == nil {
				status["questContract"] = questdev.ContractVersion
			}
			w.Header().Set("Cache-Control", "no-store")
			httpx.WriteData(w, http.StatusOK, status)
		})
		adminGuard := auth.RequireAdmin
		if fixture == nil {
			adminGuard = func(next http.Handler) http.Handler {
				return sessionauth.Authenticate(pool, auth.RequireAdmin(next))
			}
		}
		if cfg.QuestQA && !cfg.QuestPaused && quest != nil && fixture == nil {
			quest.RegisterActivationAdmin(r.With(adminGuard), sessionauth.RecheckAdminSession)
		}
		contentService := content.NewService(pool, audio).WithMediaStorage(content.NewMediaStorageFromEnv(os.Getenv("APP_ENV"), os.Getenv))
		content.Register(r, contentService, adminGuard)
		registerWorldAdmin(r, pool, contentService, adminGuard, sessionauth.RecheckAdminSession)
		nexus.RegisterAdmin(r, nexus.NewFormStore(pool), adminGuard, sessionauth.RecheckAdminSession)
		sessionauth.RegisterAdminAccounts(r, pool, profile.Initialize, adminGuard, func(context.Context, pgx.Tx, string) (bool, error) {
			return true, nil
		})

		lessonStore := lessonpostgres.NewStore(pool)
		lessonOptions := []lessonattempts.ServiceOption{
			lessonattempts.WithMockEstimator(grading.EstimateMock),
			lessonattempts.WithGrader(grading.Grade),
			lessonattempts.WithDiagnosticExtension(lessonattempts.NewFoundationDiagnosticAdapter()),
		}
		if quest != nil {
			guard := quest.GuardAttempt
			if cfg.QuestPaused {
				guard = quest.GuardPausedAttempt
			}
			lessonOptions = append(lessonOptions, lessonattempts.WithAccessGuard(guard))
		}
		lessonService := lessonattempts.NewService(lessonStore, lessonpostgres.UUIDGenerator{}, lessonpostgres.Clock{}, lessonOptions...)
		mediaOrigin := os.Getenv("R2_PUBLIC_URL")
		mediaReader := lessonattempts.NewPublicMediaReader(mediaOrigin, mediaClient)
		r.Route("/api/v1", func(api chi.Router) {
			withSession := func(router chi.Router) {
				if fixture == nil {
					router.Use(func(next http.Handler) http.Handler { return sessionauth.Authenticate(pool, next) })
				}
			}
			api.Group(func(learner chi.Router) {
				withSession(learner)
				translations := contentlang.NewStore(pool)
				lessondelivery.NewHandler(lessondelivery.NewService(lessondelivery.NewSQLContentReader(pool)).WithPreparedMedia(mediaOrigin, mediaReader)).WithTranslations(translations).Register(learner)
				attemptHandler := lessonattempts.NewHandler(lessonService).WithPinnedMedia(mediaReader).WithTranslations(translations)
				attemptHandler.Register(learner)
				attemptHandler.RegisterMocks(learner)
				lessonprogress.NewHandler(lessonStore).Register(learner)
				profile.NewHandler(pool).Register(learner)
				characters.NewHandler(pool).Register(learner)
				worldStore := world.NewStore(pool)
				world.NewHandler(worldStore).WithTower(worldStore, lessonService).WithTranslations(translations).Register(learner)
				world.RegisterLearner(learner, pool)
				registerNexusPreflight(learner, pool, mediaOrigin, mediaReader)
				vocabulary.NewHandler(pool).Register(learner)
				if quest != nil && fixture == nil && !cfg.QuestPaused {
					if cfg.QuestQA {
						quest.RegisterStaging(learner)
					} else {
						quest.Register(learner)
					}
				}
			})
			api.Group(func(private chi.Router) {
				// Apply the cache policy even if session middleware rejects the request.
				private.Use(func(next http.Handler) http.Handler {
					return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						w.Header().Set("Cache-Control", "private, no-store")
						next.ServeHTTP(w, r)
					})
				})
				withSession(private)
				lessonattempts.RegisterReward(private, lessonStore)
				lessonprogress.RegisterRecommendations(private, lessonStore)
			})
		})
		birdieRuntime, birdieErr := birdie.NewRuntime(pool,
			lessonattempts.NewPublicMediaReader(os.Getenv("R2_PUBLIC_URL"), mediaClient), nil, quest != nil)
		if birdieErr != nil {
			slog.Warn("FG08 Birdie disabled", "reason", birdieErr.Error())
		} else if birdieRuntime == nil {
			slog.Info("FG08 Birdie disabled", "reason", "BIRDIE_ENABLED is unset or false")
		}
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
		if fixtureMedia != nil {
			r.Handle("/media/fixtures/*", fixtureMedia)
		}
	})
	protection := http.NewCrossOriginProtection()
	protection.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteError(w, r, httpx.NewError(http.StatusForbidden, "ORIGIN_DENIED", "Request origin is not allowed.", nil))
	}))
	protected := protection.Handler(router)
	adminQuestPath := "/api/v1" + questdev.AdminQuestPath
	questPath := "/api/v1" + questdev.RoutePrefix
	if cfg.QuestQA {
		questPath = "/api/v1" + questdev.StagingRoutePrefix
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/birdie" || strings.HasPrefix(r.URL.Path, "/api/birdie/") {
			w.Header().Set("Cache-Control", "no-store")
		}
		if quest != nil && (r.URL.Path == questPath || strings.HasPrefix(r.URL.Path, questPath+"/") ||
			(cfg.QuestQA && (r.URL.Path == adminQuestPath || strings.HasPrefix(r.URL.Path, adminQuestPath+"/")))) {
			w = privateQuestResponse{w}
		}
		protected.ServeHTTP(w, r)
	})
}

type privateQuestResponse struct{ http.ResponseWriter }

func (w privateQuestResponse) WriteHeader(status int) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.ResponseWriter.WriteHeader(status)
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

func expireMockAttempts(ctx context.Context, service *lessonattempts.Service) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		batch, cancel := context.WithTimeout(ctx, 5*time.Second)
		err := service.ExpireMocks(batch)
		cancel()
		if err != nil && ctx.Err() == nil {
			slog.Error("mock expiry batch failed", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
