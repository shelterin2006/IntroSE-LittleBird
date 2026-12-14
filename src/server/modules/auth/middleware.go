package auth

import (
	"crypto/sha256"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/server/shared/authorization"
)

// Authenticate verifies the opaque cookie and places the authoritative active user/role in context.
// It rechecks session revocation/expiry and account status on every protected request.
func Authenticate(pool *pgxpool.Pool, next http.Handler) http.Handler {
	return AuthenticateWithErrors(pool, next, writeError)
}

// AuthenticateWithErrors keeps session verification shared while allowing a feature-specific error envelope.
func AuthenticateWithErrors(pool *pgxpool.Pool, next http.Handler, onError func(http.ResponseWriter, *http.Request, int, string, string)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(sessionCookieName)
		if err != nil {
			onError(w, r, http.StatusUnauthorized, "unauthorized", "Sign in is required")
			return
		}
		if pool == nil {
			onError(w, r, http.StatusServiceUnavailable, "service_unavailable", "Authentication is temporarily unavailable")
			return
		}
		raw, err := decodeSessionToken(cookie.Value)
		if err != nil {
			onError(w, r, http.StatusUnauthorized, "unauthorized", "Sign in is required")
			return
		}
		digest := sha256.Sum256(raw)
		var principal authorization.Principal
		err = pool.QueryRow(r.Context(), `SELECT u.id::text,u.role FROM sessions s
			JOIN users u ON u.id=s.user_id WHERE s.token_hash=$1 AND s.revoked_at IS NULL
			AND s.expires_at>$2 AND u.status='active'`, digest[:], time.Now()).
			Scan(&principal.UserID, &principal.Role)
		if errors.Is(err, pgx.ErrNoRows) {
			onError(w, r, http.StatusUnauthorized, "unauthorized", "Sign in is required")
			return
		}
		if err != nil {
			onError(w, r, http.StatusServiceUnavailable, "service_unavailable", "Authentication is temporarily unavailable")
			return
		}
		next.ServeHTTP(w, r.WithContext(authorization.WithPrincipal(r.Context(), principal)))
	})
}
