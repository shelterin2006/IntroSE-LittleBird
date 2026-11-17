// Package auth defines the authenticated principal contract between FG01 and protected modules.
//
// FG01 session middleware is responsible for verifying the session and calling WithPrincipal.
// Protected modules only depend on FromContext and the role guards in this package.
package auth

import (
	"context"
	"net/http"

	"littlebird/server/shared/httpx"
)

// Roles stored in users.role.
const (
	RoleAdmin   = "admin"
	RoleLearner = "learner"
)

// Principal is the verified identity of the caller.
type Principal struct {
	UserID string
	Role   string
}

type principalKey struct{}

// WithPrincipal returns a context carrying the verified principal.
func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}

// FromContext returns the verified principal, if any.
func FromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(Principal)
	return p, ok && p.UserID != ""
}

// RequireAdmin rejects guests with 401 and non-administrators with 403.
func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, ok := FromContext(r.Context())
		if !ok {
			httpx.WriteError(w, r, httpx.NewError(http.StatusUnauthorized, "UNAUTHENTICATED",
				"Please sign in to continue.", nil))
			return
		}
		if p.Role != RoleAdmin {
			httpx.WriteError(w, r, httpx.NewError(http.StatusForbidden, "FORBIDDEN",
				"Only administrators can manage learning content.", nil))
			return
		}
		next.ServeHTTP(w, r)
	})
}
