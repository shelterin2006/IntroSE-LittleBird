package auth

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httprate"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const sessionCookieName = "littlebird_session"

var errCredentials = errors.New("invalid email or password")

// ProfileInitializer creates the FG03-owned profile using the same user transaction.
type ProfileInitializer func(context.Context, pgx.Tx, string, string) error

// Config contains deployment-specific session, cookie, and rate-limit settings.
type Config struct {
	SessionTTL        time.Duration
	CookieSecure      bool
	CookieDomain      string
	RequestsPerWindow int
	RateLimitWindow   time.Duration
}

// Handler implements the FG01 HTTP contract.
type Handler struct {
	pool    *pgxpool.Pool
	config  Config
	profile ProfileInitializer
	now     func() time.Time
	limit   func(http.Handler) http.Handler
}

// NewHandler constructs authentication routes. A nil pool is useful only for handler-level tests.
func NewHandler(pool *pgxpool.Pool, config Config, profile ...ProfileInitializer) *Handler {
	h := &Handler{pool: pool, config: config, now: time.Now}
	if config.RequestsPerWindow <= 0 {
		config.RequestsPerWindow = 10
	}
	if config.RateLimitWindow <= 0 {
		config.RateLimitWindow = time.Minute
	}
	h.limit = httprate.LimitBy(config.RequestsPerWindow, config.RateLimitWindow, func(r *http.Request) (string, error) {
		return httprate.CanonicalizeIP(middleware.GetClientIP(r.Context())), nil
	}, httprate.WithLimitHandler(func(w http.ResponseWriter, r *http.Request) {
		writeError(w, r, http.StatusTooManyRequests, "rate_limited", "Too many requests; please retry later")
	}))
	if len(profile) > 0 {
		h.profile = profile[0]
	}
	return h
}

// Routes returns the FG01 endpoints under /api/v1/auth.
func (h *Handler) Routes() http.Handler {
	mux := chi.NewRouter()
	mux.Use(middleware.ClientIPFromRemoteAddr)
	mux.Route("/api/v1/auth", func(r chi.Router) {
		r.With(h.limit).Post("/register", h.register)
		r.With(h.limit).Post("/login", h.login)
		r.Post("/logout", h.logout)
		r.Get("/me", h.me)
	})
	protection := http.NewCrossOriginProtection()
	protection.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeError(w, r, http.StatusForbidden, "origin_denied", "Request origin is not allowed")
	}))
	return protection.Handler(mux)
}

type userResponse struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	var input RegisterInput
	if !decodeJSON(w, r, &input) {
		return
	}
	if err := ValidateRegistration(input); err != nil {
		writeError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Registration details are invalid")
		return
	}
	if h.pool == nil || h.profile == nil {
		writeError(w, r, http.StatusServiceUnavailable, "service_unavailable", "Registration is temporarily unavailable")
		return
	}
	email, _ := NormalizeEmail(input.Email)
	name := strings.TrimSpace(input.DisplayName)
	hash, err := HashPassword(input.Password)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "The request could not be completed")
		return
	}
	tx, err := h.pool.Begin(r.Context())
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "The request could not be completed")
		return
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	var user userResponse
	err = tx.QueryRow(r.Context(), `INSERT INTO users (email,password_hash,role,status)
		VALUES ($1,$2,'learner','active') RETURNING id::text,email,role`, email, hash).
		Scan(&user.ID, &user.Email, &user.Role)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			writeError(w, r, http.StatusConflict, "duplicate_email", "An account with this email already exists")
			return
		}
		writeError(w, r, http.StatusInternalServerError, "internal_error", "The request could not be completed")
		return
	}
	if err = h.profile(r.Context(), tx, user.ID, name); err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "The request could not be completed")
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "The request could not be completed")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"data": map[string]any{"user": user}})
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	email, err := NormalizeEmail(input.Email)
	if err != nil || input.Password == "" {
		writeError(w, r, http.StatusUnauthorized, "invalid_credentials", errCredentials.Error())
		return
	}
	if h.pool == nil || h.config.SessionTTL <= 0 {
		writeError(w, r, http.StatusServiceUnavailable, "service_unavailable", "Authentication is temporarily unavailable")
		return
	}
	var user userResponse
	var hash string
	var status string
	err = h.pool.QueryRow(r.Context(), `SELECT id::text,email,role,password_hash,status FROM users WHERE email=$1`, email).
		Scan(&user.ID, &user.Email, &user.Role, &hash, &status)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && (status != "active" || !VerifyPassword(hash, input.Password))) {
		writeError(w, r, http.StatusUnauthorized, "invalid_credentials", errCredentials.Error())
		return
	}
	if err != nil {
		writeError(w, r, http.StatusServiceUnavailable, "service_unavailable", "Authentication is temporarily unavailable")
		return
	}
	token, digest, err := NewSessionToken()
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "The request could not be completed")
		return
	}
	expires := h.now().Add(h.config.SessionTTL)
	if _, err = h.pool.Exec(r.Context(), `INSERT INTO sessions (user_id,token_hash,expires_at) VALUES ($1,$2,$3)`, user.ID, digest, expires); err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "The request could not be completed")
		return
	}
	http.SetCookie(w, sessionCookie(token, h.config, int(time.Until(expires).Seconds())))
	clearLegacySessionCookie(w, h.config)
	writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"user": user}})
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	if h.pool != nil {
		// During a cookie-path transition the browser can send two valid tokens.
		var digests [][]byte
		for _, cookie := range r.CookiesNamed(sessionCookieName) {
			raw, err := decodeSessionToken(cookie.Value)
			if err == nil {
				digest := sha256.Sum256(raw)
				digests = append(digests, digest[:])
			}
		}
		if len(digests) > 0 {
			if _, err := h.pool.Exec(r.Context(), `UPDATE sessions SET revoked_at=now()
				WHERE token_hash=ANY($1::bytea[]) AND revoked_at IS NULL`, digests); err != nil {
				writeError(w, r, http.StatusServiceUnavailable, "service_unavailable", "Sign out could not be completed; please retry")
				return
			}
		}
	}
	clearLegacySessionCookie(w, h.config)
	http.SetCookie(w, sessionCookie("", h.config, -1))
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil || h.pool == nil {
		writeError(w, r, http.StatusUnauthorized, "unauthorized", "Sign in is required")
		return
	}
	raw, err := decodeSessionToken(cookie.Value)
	if err != nil {
		writeError(w, r, http.StatusUnauthorized, "unauthorized", "Sign in is required")
		return
	}
	digest := sha256.Sum256(raw)
	var user userResponse
	var expires time.Time
	err = h.pool.QueryRow(r.Context(), `SELECT u.id::text,u.email,u.role,s.expires_at FROM sessions s
		JOIN users u ON u.id=s.user_id WHERE s.token_hash=$1 AND s.revoked_at IS NULL
		AND s.expires_at>$2 AND u.status='active'`, digest[:], h.now()).Scan(&user.ID, &user.Email, &user.Role, &expires)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, r, http.StatusUnauthorized, "unauthorized", "Sign in is required")
		return
	}
	if err != nil {
		writeError(w, r, http.StatusServiceUnavailable, "service_unavailable", "Authentication is temporarily unavailable")
		return
	}
	// Cookie request headers omit the path. Reissue the verified token with its original expiry
	// so session bootstrap can upgrade browsers that still send only the legacy cookie.
	current := sessionCookie(cookie.Value, h.config, 0)
	current.Expires = expires.UTC()
	http.SetCookie(w, current)
	clearLegacySessionCookie(w, h.config)
	writeJSON(w, http.StatusOK, map[string]any{"data": user})
}

func sessionCookie(token string, config Config, maxAge int) *http.Cookie {
	return &http.Cookie{Name: sessionCookieName, Value: token, Path: "/api", Domain: config.CookieDomain,
		HttpOnly: true, Secure: config.CookieSecure, SameSite: http.SameSiteLaxMode, MaxAge: maxAge}
}

func decodeSessionToken(token string) ([]byte, error) {
	if len(token) != 43 {
		return nil, errors.New("invalid session token")
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(token)
	if err != nil || len(raw) != 32 {
		return nil, errors.New("invalid session token")
	}
	return raw, nil
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "Request body is invalid")
		return false
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "Request body must contain one JSON value")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	requestID := ""
	if r != nil {
		requestID = middleware.GetReqID(r.Context())
	}
	writeJSON(w, status, map[string]any{"error": map[string]any{
		"code": code, "message": message, "requestId": requestID,
	}})
}

// Remove the previous narrow cookie to avoid duplicate session cookies on /api/v1.
func clearLegacySessionCookie(w http.ResponseWriter, config Config) {
	cookie := sessionCookie("", config, -1)
	cookie.Path = "/api/v1"
	http.SetCookie(w, cookie)
}
