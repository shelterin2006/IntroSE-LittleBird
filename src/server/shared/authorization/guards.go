// Package authorization provides request-context principals and server-side access guards.
package authorization

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5/middleware"
)

type principalContextKey struct{}

// Principal is set only by trusted authentication middleware, never decoded from a request body.
type Principal struct {
	UserID string
	Role   string
}

func WithPrincipal(ctx context.Context, principal Principal) context.Context {
	return context.WithValue(ctx, principalContextKey{}, principal)
}

func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	principal, ok := ctx.Value(principalContextKey{}).(Principal)
	return principal, ok && principal.UserID != ""
}

// RequireRole denies guests and principals without the required server-verified role.
func RequireRole(role string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		principal, ok := PrincipalFromContext(r.Context())
		if !ok {
			writeAccessError(w, r, http.StatusUnauthorized, "unauthorized", "Sign in is required")
			return
		}
		if principal.Role != role {
			writeAccessError(w, r, http.StatusForbidden, "forbidden", "You do not have permission to perform this action")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// RequireOwnerOrAdmin checks resource ownership after authentication; callers should use 404
// when the owner does not match to avoid disclosing the existence of private resources.
func RequireOwnerOrAdmin(ownerID func(*http.Request) string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		principal, ok := PrincipalFromContext(r.Context())
		if !ok {
			writeAccessError(w, r, http.StatusUnauthorized, "unauthorized", "Sign in is required")
			return
		}
		if principal.Role != "admin" && principal.UserID != ownerID(r) {
			writeAccessError(w, r, http.StatusNotFound, "not_found", "Resource was not found")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeAccessError(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{
		"code": code, "message": message, "requestId": middleware.GetReqID(r.Context()),
	}})
}
