package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"littlebird/server/shared/authorization"
)

func TestAdminIdentityAndPaginationValidation(t *testing.T) {
	for _, role := range []string{"admin", "learner", ""} {
		t.Run(role, func(t *testing.T) {
			r := chi.NewRouter()
			guard := func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if role != "" {
						r = r.WithContext(authorization.WithPrincipal(r.Context(), authorization.Principal{UserID: "actor", Role: role}))
					}
					authorization.RequireRole("admin", next).ServeHTTP(w, r)
				})
			}
			RegisterAdminAccounts(r, nil, nil, guard)
			res := authRequest(r, http.MethodGet, "/api/v1/admin/users", "")
			want := map[string]int{"admin": 503, "learner": 403, "": 401}[role]
			if res.Code != want {
				t.Fatalf("got %d want %d", res.Code, want)
			}
		})
	}
	if _, ok := accountPage("101", 20, 100); ok {
		t.Fatal("oversized page accepted")
	}
	if n, ok := accountPage("", 20, 100); !ok || n != 20 {
		t.Fatal("default page size missing")
	}
	if validRole(" admin") {
		t.Fatal("padded admin role accepted")
	}
}

func TestAdminAccountLifecycleAndLastAdminRace(t *testing.T) {
	p := authDatabase(t)
	ctx := context.Background()
	r := chi.NewRouter()
	RegisterAdminAccounts(r, p, profileProbe, func(next http.Handler) http.Handler { return Authenticate(p, authorization.RequireRole("admin", next)) })
	makeAccount := func(email, role string) (string, *http.Cookie) {
		t.Helper()
		var id string
		if err := p.QueryRow(ctx, "INSERT INTO users (email,password_hash,role) VALUES ($1,'unused',$2) RETURNING id::text", email, role).Scan(&id); err != nil {
			t.Fatal(err)
		}
		token, hash, err := NewSessionToken()
		if err != nil {
			t.Fatal(err)
		}
		if _, err = p.Exec(ctx, "INSERT INTO sessions (user_id,token_hash,expires_at) VALUES ($1,$2,now()+interval '1 hour')", id, hash); err != nil {
			t.Fatal(err)
		}
		return id, &http.Cookie{Name: sessionCookieName, Value: token}
	}
	a, ca := makeAccount("admin-a@example.test", "admin")
	b, cb := makeAccount("admin-b@example.test", "admin")
	learner, cl := makeAccount("learner@example.test", "learner")
	path := "/api/v1/admin/users"
	if res := authRequest(r, "GET", path+"?pageSize=2", "", ca); res.Code != 200 || strings.Contains(res.Body.String(), "password") {
		t.Fatalf("list status: %d", res.Code)
	}
	if res := authRequest(r, "GET", path, "", cl); res.Code != 403 {
		t.Fatalf("learner list status: %d", res.Code)
	}
	res := authRequest(r, "POST", path, `{"email":"new@example.test","password":"isolated test password","role":"learner"}`, ca)
	var created struct{ Data account }
	if res.Code != 201 || json.Unmarshal(res.Body.Bytes(), &created) != nil || created.Data.ID == "" {
		t.Fatalf("create status: %d", res.Code)
	}
	if res := authRequest(r, "DELETE", path+"/"+learner, "", ca); res.Code != 409 || !strings.Contains(res.Body.String(), "DELETION_RESTRICTED") {
		t.Fatalf("deletion status: %d", res.Code)
	}
	if res := authRequest(r, "POST", path+"/"+learner+"/revoke-sessions", "", ca); res.Code != 204 {
		t.Fatalf("revoke status: %d", res.Code)
	}
	if res := authRequest(r, "GET", path, "", cl); res.Code != 401 {
		t.Fatalf("revoked identity status: %d", res.Code)
	}
	approved := chi.NewRouter()
	RegisterAdminAccounts(approved, p, profileProbe, func(next http.Handler) http.Handler {
		return Authenticate(p, authorization.RequireRole("admin", next))
	}, func(context.Context, pgx.Tx, string) (bool, error) { return true, nil })
	if _, err := p.Exec(ctx, "INSERT INTO profiles(user_id,display_name) VALUES ($1,'Learner with profile')", learner); err != nil {
		t.Fatal(err)
	}
	if res := authRequest(approved, "DELETE", path+"/"+learner, "", ca); res.Code != 204 {
		t.Fatalf("learner with profile deletion: %d %s", res.Code, res.Body.String())
	}
	if res := authRequest(approved, "GET", path, "", cl); res.Code != 401 {
		t.Fatalf("deleted learner session status: %d", res.Code)
	}
	author, _ := makeAccount("author@example.test", "learner")
	if _, err := p.Exec(ctx, `INSERT INTO lessons(slug,title,description,toeic_part,skill,status,created_by) VALUES ('author-owned-lesson','Owned','Desc',5,'reading','draft',$1)`, author); err != nil {
		t.Fatal(err)
	}
	if res := authRequest(approved, "DELETE", path+"/"+author, "", ca); res.Code != 409 {
		t.Fatalf("authored lesson dependency deletion: %d", res.Code)
	}
	disposable, disposableCookie := makeAccount("disposable@example.test", "learner")
	if res := authRequest(approved, "DELETE", path+"/"+disposable, "", ca); res.Code != 204 {
		t.Fatalf("eligible deletion: %d %s", res.Code, res.Body.String())
	}
	if res := authRequest(approved, "GET", path, "", disposableCookie); res.Code != 401 {
		t.Fatalf("disposed session status: %d", res.Code)
	}

	statuses := make(chan int, 2)
	go func() { statuses <- authRequest(r, "PATCH", path+"/"+a, `{"status":"disabled"}`, ca).Code }()
	go func() { statuses <- authRequest(r, "PATCH", path+"/"+b, `{"role":"learner"}`, cb).Code }()
	x, y := <-statuses, <-statuses
	if !((x == 200 && y == 409) || (x == 409 && y == 200)) {
		t.Fatalf("concurrent changes: %d and %d", x, y)
	}
	var active int
	if err := p.QueryRow(ctx, "SELECT count(*) FROM users WHERE role='admin' AND status='active'").Scan(&active); err != nil || active != 1 {
		t.Fatalf("active admins=%d: %v", active, err)
	}
}
