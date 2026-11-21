package auth

import (
	"fmt"
	"net/http"
)

// Fixture users created by src/database/seeds/content_dev.sql. They have no usable password.
const (
	DevAdminUserID   = "00000000-0000-4000-8000-0000000000a1"
	DevLearnerUserID = "00000000-0000-4000-8000-0000000000b1"
)

// DevPrincipal returns middleware that attaches a fixed fixture principal to every request. It exists
// only until FG01 session middleware is integrated and is configured by DEV_PRINCIPAL:
//
//	""/"none" → no principal (every protected route answers 401)
//	"admin"   → fixture administrator
//	"learner" → fixture learner
//
// The role never comes from the request. Any non-empty value outside APP_ENV=development is an error,
// so a misconfigured Staging or Production server refuses to start.
func DevPrincipal(appEnv, value string) (func(http.Handler) http.Handler, *Principal, error) {
	passThrough := func(next http.Handler) http.Handler { return next }
	if value == "" {
		return passThrough, nil, nil
	}
	if appEnv != "development" {
		return nil, nil, fmt.Errorf("DEV_PRINCIPAL is set but APP_ENV is %q; it is only allowed in development", appEnv)
	}

	var p Principal
	switch value {
	case "none":
		return passThrough, nil, nil
	case RoleAdmin:
		p = Principal{UserID: DevAdminUserID, Role: RoleAdmin}
	case RoleLearner:
		p = Principal{UserID: DevLearnerUserID, Role: RoleLearner}
	default:
		return nil, nil, fmt.Errorf("DEV_PRINCIPAL must be admin, learner or none, got %q", value)
	}

	middleware := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), p)))
		})
	}
	return middleware, &p, nil
}
