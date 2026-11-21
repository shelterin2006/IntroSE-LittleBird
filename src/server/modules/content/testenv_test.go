package content

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/database"
	"littlebird/server/shared/auth"
	"littlebird/server/shared/db"
	"littlebird/server/shared/httpx"
)

const (
	testAdminID   = "00000000-0000-4000-8000-00000000aaa1"
	testLearnerID = "00000000-0000-4000-8000-00000000bbb1"
	// testRoleHeader is read only by the test server below, never by production middleware.
	testRoleHeader = "X-Test-Role"
)

type testEnv struct {
	t      *testing.T
	pool   *pgxpool.Pool
	svc    *Service
	server *httptest.Server
}

// newTestEnv migrates an isolated schema in TEST_DATABASE_URL and serves the content routes.
// Tests are skipped when TEST_DATABASE_URL is unset.
func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping PostgreSQL integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	buf := make([]byte, 6)
	_, _ = rand.Read(buf)
	schema := "fg02_test_" + hex.EncodeToString(buf)

	admin, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatalf("create schema: %v", err)
	}
	_ = admin.Close(ctx)

	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		cctx, ccancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer ccancel()
		if conn, err := pgx.Connect(cctx, url); err == nil {
			_, _ = conn.Exec(cctx, "DROP SCHEMA "+schema+" CASCADE")
			_ = conn.Close(cctx)
		}
	})

	if _, err := db.ApplyMigrations(ctx, pool, database.Migrations, "migrations"); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO users (id, email, password_hash, role) VALUES
		($1, 'admin@fg02.test', '!test', 'admin'), ($2, 'learner@fg02.test', '!test', 'learner')`,
		testAdminID, testLearnerID); err != nil {
		t.Fatalf("seed users: %v", err)
	}

	audio, err := NewAudioPolicy("https://media.example.test")
	if err != nil {
		t.Fatal(err)
	}
	svc := NewService(pool, audio)
	router := chi.NewRouter()
	router.Use(httpx.RequestID, testPrincipal)
	router.NotFound(httpx.NotFound)
	router.MethodNotAllowed(httpx.MethodNotAllowed)
	Register(router, svc, auth.RequireAdmin)
	server := httptest.NewServer(router)
	t.Cleanup(server.Close)

	return &testEnv{t: t, pool: pool, svc: svc, server: server}
}

func testPrincipal(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Header.Get(testRoleHeader) {
		case auth.RoleAdmin:
			r = r.WithContext(auth.WithPrincipal(r.Context(), auth.Principal{UserID: testAdminID, Role: auth.RoleAdmin}))
		case auth.RoleLearner:
			r = r.WithContext(auth.WithPrincipal(r.Context(), auth.Principal{UserID: testLearnerID, Role: auth.RoleLearner}))
		}
		next.ServeHTTP(w, r)
	})
}

type apiResponse struct {
	Status int
	Raw    []byte
	Body   struct {
		Data  json.RawMessage `json:"data"`
		Meta  *httpx.Meta     `json:"meta"`
		Error *struct {
			Code      string            `json:"code"`
			Message   string            `json:"message"`
			Fields    map[string]string `json:"fields"`
			RequestID string            `json:"requestId"`
		} `json:"error"`
	}
}

// call sends a JSON request as role ("admin", "learner" or "" for a guest). body may be a string
// (sent verbatim) or a value to marshal.
func (e *testEnv) call(role, method, path string, body any) apiResponse {
	e.t.Helper()
	var reader io.Reader
	switch b := body.(type) {
	case nil:
	case string:
		reader = bytes.NewBufferString(b)
	default:
		raw, err := json.Marshal(b)
		if err != nil {
			e.t.Fatal(err)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, e.server.URL+path, reader)
	if err != nil {
		e.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if role != "" {
		req.Header.Set(testRoleHeader, role)
	}
	resp, err := e.server.Client().Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	out := apiResponse{Status: resp.StatusCode}
	out.Raw, _ = io.ReadAll(resp.Body)
	if len(out.Raw) > 0 {
		if err := json.Unmarshal(out.Raw, &out.Body); err != nil {
			e.t.Fatalf("%s %s: invalid JSON %q: %v", method, path, out.Raw, err)
		}
	}
	return out
}

func (e *testEnv) admin(method, path string, body any) apiResponse {
	e.t.Helper()
	return e.call(auth.RoleAdmin, method, path, body)
}

// expect asserts the status and, for errors, the code; it returns the decoded data into dst if given.
func (e *testEnv) expect(resp apiResponse, status int, code string, dst any) {
	e.t.Helper()
	if resp.Status != status {
		e.t.Fatalf("status = %d, want %d; body %s", resp.Status, status, resp.Raw)
	}
	if code != "" {
		if resp.Body.Error == nil || resp.Body.Error.Code != code {
			e.t.Fatalf("error code = %+v, want %s; body %s", resp.Body.Error, code, resp.Raw)
		}
		if resp.Body.Error.RequestID == "" {
			e.t.Fatalf("error without requestId: %s", resp.Raw)
		}
	}
	if dst != nil {
		if err := json.Unmarshal(resp.Body.Data, dst); err != nil {
			e.t.Fatalf("decode data: %v; body %s", err, resp.Raw)
		}
	}
}

func (e *testEnv) expectField(resp apiResponse, field string) {
	e.t.Helper()
	if resp.Body.Error == nil {
		e.t.Fatalf("expected error with field %q, got %s", field, resp.Raw)
	}
	if _, ok := resp.Body.Error.Fields[field]; !ok {
		e.t.Fatalf("expected field %q in %v", field, resp.Body.Error.Fields)
	}
}

func (e *testEnv) createLesson(slug string, part int, skill string) LessonDTO {
	e.t.Helper()
	var l LessonDTO
	e.expect(e.admin("POST", "/api/v1/admin/lessons", map[string]any{
		"slug": slug, "title": "Lesson " + slug, "description": "Sample", "toeicPart": part, "skill": skill,
	}), http.StatusCreated, "", &l)
	return l
}

func questionBody(position int, audio string) map[string]any {
	body := map[string]any{
		"prompt":   "Pick the option that best completes the sentence.",
		"position": position,
		"options": []map[string]string{
			{"label": "A", "text": "first choice"}, {"label": "B", "text": "second choice"}, {"label": "C", "text": "third choice"},
		},
		"correctOptionLabel": "B",
		"explanation":        "Choice B fits the context.",
	}
	if audio != "" {
		body["audioUrl"] = audio
	}
	return body
}

func (e *testEnv) addQuestion(lessonID string, position int, audio string) AuthoringQuestionDTO {
	e.t.Helper()
	var q AuthoringQuestionDTO
	e.expect(e.admin("POST", "/api/v1/admin/lessons/"+lessonID+"/questions", questionBody(position, audio)),
		http.StatusCreated, "", &q)
	return q
}

// publishedReadingLesson creates and publishes a valid two-question Reading lesson.
func (e *testEnv) publishedReadingLesson(slug string) (LessonDTO, []AuthoringQuestionDTO) {
	e.t.Helper()
	l := e.createLesson(slug, 5, SkillReading)
	q1 := e.addQuestion(l.ID, 1, "")
	q2 := e.addQuestion(l.ID, 2, "")
	var published LessonDTO
	e.expect(e.admin("POST", "/api/v1/admin/lessons/"+l.ID+"/publish", nil), http.StatusOK, "", &published)
	return published, []AuthoringQuestionDTO{q1, q2}
}
