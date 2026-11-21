package testsupport

import (
	"fmt"
	"net/http"
	"strings"

	"littlebird/server/shared/auth"
)

const PersonaHeader = "X-FG04-Test-Persona"

var testPersonas = map[string]auth.Principal{
	"learnerA": {UserID: "00000000-0000-0000-0000-0000000000a1", Role: auth.RoleLearner},
	"learnerB": {UserID: "00000000-0000-0000-0000-0000000000b2", Role: auth.RoleLearner},
	"admin":    {UserID: "00000000-0000-0000-0000-0000000000ad", Role: auth.RoleAdmin},
}

func switchTestIdentity(persona string) (auth.Principal, error) {
	principal, ok := testPersonas[persona]
	if !ok {
		return auth.Principal{}, fmt.Errorf("unknown FG04 test persona %q", persona)
	}
	return principal, nil
}

// SwitchTestIdentity is exported only for the isolated fg04dev command. Production startup must
// never import testsupport or read PersonaHeader.
func SwitchTestIdentity(persona string) (auth.Principal, error) { return switchTestIdentity(persona) }

// IdentityMiddleware injects a fixed allowlisted principal per request. Empty headers remain
// anonymous. It stores no mutable global selection, so concurrent requests cannot cross identities.
func IdentityMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		persona := strings.TrimSpace(r.Header.Get(PersonaHeader))
		if persona == "" {
			next.ServeHTTP(w, r)
			return
		}
		principal, err := switchTestIdentity(persona)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		next.ServeHTTP(w, r.WithContext(auth.WithPrincipal(r.Context(), principal)))
	})
}
