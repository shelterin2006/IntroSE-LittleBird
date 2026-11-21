package testsupport

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"littlebird/server/shared/auth"
)

func TestSwitchTestIdentityAllowlist(t *testing.T) {
	tests := []struct{ persona, role string }{{"learnerA", auth.RoleLearner}, {"learnerB", auth.RoleLearner}, {"admin", auth.RoleAdmin}}
	for _, tc := range tests {
		principal, err := switchTestIdentity(tc.persona)
		if err != nil || principal.Role != tc.role || principal.UserID == "" {
			t.Fatalf("%s: principal=%#v err=%v", tc.persona, principal, err)
		}
	}
	if _, err := switchTestIdentity("arbitrary-user"); err == nil {
		t.Fatal("unknown persona accepted")
	}
}

func TestIdentityMiddlewareIsRequestScoped(t *testing.T) {
	handler := IdentityMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		principal, ok := auth.FromContext(r.Context())
		if !ok {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = fmt.Fprint(w, principal.UserID+":"+principal.Role)
	}))

	personas := []string{"learnerA", "learnerB", "admin", ""}
	var wg sync.WaitGroup
	for repeat := 0; repeat < 20; repeat++ {
		for _, persona := range personas {
			persona := persona
			wg.Add(1)
			go func() {
				defer wg.Done()
				req := httptest.NewRequest(http.MethodGet, "/", nil)
				if persona != "" {
					req.Header.Set(PersonaHeader, persona)
				}
				res := httptest.NewRecorder()
				handler.ServeHTTP(res, req)
				if persona == "" {
					if res.Code != http.StatusUnauthorized {
						t.Errorf("anonymous status=%d", res.Code)
					}
					return
				}
				expected, _ := switchTestIdentity(persona)
				if got := res.Body.String(); got != expected.UserID+":"+expected.Role {
					t.Errorf("%s got %q", persona, got)
				}
			}()
		}
	}
	wg.Wait()
}

func TestIdentityMiddlewareRejectsUnknownPersona(t *testing.T) {
	handler := IdentityMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Fatal("next called") }))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(PersonaHeader, "owner")
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("status=%d", res.Code)
	}
}
