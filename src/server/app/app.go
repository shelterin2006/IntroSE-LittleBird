// Package app composes the HTTP API and its deployment configuration.
package app

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/server/internal/fg07devconfig"
	"littlebird/server/modules/auth"
	"littlebird/server/modules/profile"
)

type Config struct {
	Address      string
	Auth         auth.Config
	QuestCatalog bool
	QuestPaused  bool
}

// ConfigFromEnv defaults to production-safe cookies; plaintext cookies require explicit development mode.
func ConfigFromEnv() (Config, error) {
	appEnv := os.Getenv("APP_ENV")
	cfg := Config{
		Address: ":8080",
		Auth: auth.Config{
			CookieSecure: true, SessionTTL: 8 * time.Hour, RequestsPerWindow: 10, RateLimitWindow: time.Minute,
		},
		QuestCatalog: fg07devconfig.Deployed(appEnv),
	}
	if port := os.Getenv("PORT"); port != "" {
		value, err := strconv.Atoi(port)
		if err != nil || value < 1 || value > 65535 {
			return Config{}, fmt.Errorf("PORT must be between 1 and 65535")
		}
		cfg.Address = ":" + port
	}
	if secure := os.Getenv("AUTH_COOKIE_SECURE"); secure != "" {
		value, err := strconv.ParseBool(secure)
		if err != nil {
			return Config{}, fmt.Errorf("AUTH_COOKIE_SECURE must be a boolean")
		}
		if !value && appEnv != "development" {
			return Config{}, fmt.Errorf("insecure cookies require APP_ENV=development")
		}
		cfg.Auth.CookieSecure = value
	}
	if ttl := os.Getenv("AUTH_SESSION_TTL"); ttl != "" {
		value, err := time.ParseDuration(ttl)
		if err != nil || value < time.Second || value > 24*time.Hour {
			return Config{}, fmt.Errorf("AUTH_SESSION_TTL must be between 1s and 24h")
		}
		cfg.Auth.SessionTTL = value
	}
	if limit := os.Getenv("AUTH_RATE_LIMIT_REQUESTS"); limit != "" {
		value, err := strconv.Atoi(limit)
		if err != nil || value < 1 || value > 1000 {
			return Config{}, fmt.Errorf("AUTH_RATE_LIMIT_REQUESTS must be between 1 and 1000")
		}
		cfg.Auth.RequestsPerWindow = value
	}
	if window := os.Getenv("AUTH_RATE_LIMIT_WINDOW"); window != "" {
		value, err := time.ParseDuration(window)
		if err != nil || value < time.Second || value > time.Hour {
			return Config{}, fmt.Errorf("AUTH_RATE_LIMIT_WINDOW must be between 1s and 1h")
		}
		cfg.Auth.RateLimitWindow = value
	}
	cfg.Auth.CookieDomain = os.Getenv("AUTH_COOKIE_DOMAIN")
	return cfg, nil
}

// NewRouter composes chi middleware and the auth module without automatically modifying the database.
func NewRouter(pool *pgxpool.Pool, cfg Config) http.Handler {
	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.Recoverer)
	router.Use(middleware.NoCache)
	router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Request-Id", middleware.GetReqID(r.Context()))
			next.ServeHTTP(w, r)
		})
	})
	router.Mount("/", auth.NewHandler(pool, cfg.Auth, profile.Initialize).Routes())
	return router
}
