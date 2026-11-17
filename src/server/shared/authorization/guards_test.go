package authorization

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequireAdminUsesVerifiedPrincipal(t *testing.T) {
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	})
	handler := RequireRole("admin", next)

	guest := httptest.NewRecorder()
	handler.ServeHTTP(guest, httptest.NewRequest(http.MethodGet, "/admin", nil))
	if guest.Code != http.StatusUnauthorized || called {
		t.Fatalf("guest: status=%d called=%v, want 401 and not called", guest.Code, called)
	}

	learner := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/admin", nil)
	request = request.WithContext(WithPrincipal(request.Context(), Principal{UserID: "u1", Role: "learner"}))
	handler.ServeHTTP(learner, request)
	if learner.Code != http.StatusForbidden || called {
		t.Fatalf("learner: status=%d called=%v, want 403 and not called", learner.Code, called)
	}

	admin := httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodGet, "/admin", nil)
	request = request.WithContext(WithPrincipal(request.Context(), Principal{UserID: "u2", Role: "admin"}))
	handler.ServeHTTP(admin, request)
	if admin.Code != http.StatusNoContent || !called {
		t.Fatalf("admin: status=%d called=%v, want 204 and called", admin.Code, called)
	}
}

func TestRequireOwnerHidesOtherUsersResource(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	guard := RequireOwnerOrAdmin(func(*http.Request) string { return "owner-2" }, next)
	request := httptest.NewRequest(http.MethodGet, "/private", nil)
	request = request.WithContext(WithPrincipal(request.Context(), Principal{UserID: "owner-1", Role: "learner"}))
	response := httptest.NewRecorder()
	guard.ServeHTTP(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("non-owner status=%d, want 404", response.Code)
	}
}
