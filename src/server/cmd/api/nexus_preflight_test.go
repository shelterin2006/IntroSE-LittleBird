package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/delivery"
	"littlebird/server/modules/lessons/persistence"
	"littlebird/server/shared/auth"
)

type currentNexusFixture struct {
	target  attempts.VersionRef
	payload []byte
}

func (f *currentNexusFixture) QueryRow(context.Context, string, ...any) pgx.Row { return f }

func (f *currentNexusFixture) Scan(dest ...any) error {
	if f.payload == nil {
		return pgx.ErrNoRows
	}
	*dest[0].(*string), *dest[1].(*int), *dest[2].(*[]byte) = f.target.ID, f.target.Version, f.payload
	return nil
}

func TestNexusPreparedMediaUsesSameOriginWithoutUpstreamCORS(t *testing.T) {
	var calls atomic.Int32
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path != "/nexus.mp3" || r.Header.Get("Cookie") != "" || r.Header.Get("Origin") != "" {
			t.Errorf("unexpected upstream request: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "audio/mpeg")
		_, _ = w.Write([]byte("audio bytes without CORS"))
	}))
	defer upstream.Close()
	target := attempts.VersionRef{ID: "71000000-0000-4000-8000-000000000011", Version: 2}
	snapshot := attempts.Manifest{Target: target, Kind: attempts.AttemptDiagnostic, Groups: []attempts.Group{{
		Resources: []attempts.Resource{{VersionRef: attempts.VersionRef{ID: "audio", Version: 1}, Kind: attempts.ResourceAudio, Available: true, Body: upstream.URL + "/nexus.mp3"}},
	}}}
	payload, err := persistence.EncodeManifest(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	forms := &currentNexusFixture{target: target, payload: payload}
	router := chi.NewRouter()
	router.Route("/api/v1", func(r chi.Router) {
		registerNexusPreflight(r, forms, upstream.URL, attempts.NewPublicMediaReader(upstream.URL, upstream.Client()))
	})
	request := func(path, role string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, path, nil)
		r.Header.Set("Cookie", "session=fixture")
		if role != "" {
			r = r.WithContext(auth.WithPrincipal(r.Context(), auth.Principal{UserID: "learner", Role: role}))
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		return w
	}
	const preflight = "/api/v1/diagnostics/nexus/preflight"
	response := request(preflight, "learner")
	var envelope struct{ Data delivery.Preparation }
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil || response.Code != 200 || len(envelope.Data.Resources) != 1 {
		t.Fatalf("NEXUS preflight: %d %s", response.Code, response.Body.String())
	}
	path := envelope.Data.Resources[0].URL
	if !strings.HasPrefix(path, preflight+"/media/audio?") || calls.Load() != 0 {
		t.Fatalf("unexpected preflight media URL: %s", path)
	}
	if w := request(path, ""); w.Code != 401 {
		t.Fatalf("anonymous returned %d", w.Code)
	}
	if w := request(path, "admin"); w.Code != 403 {
		t.Fatalf("admin returned %d", w.Code)
	}
	if w := request(strings.Replace(path, "version=2", "version=1", 1), "learner"); w.Code != 409 || calls.Load() != 0 {
		t.Fatalf("stale form returned %d, upstream calls %d", w.Code, calls.Load())
	}
	if w := request(path, "learner"); w.Code != 200 || w.Body.String() != "audio bytes without CORS" || w.Header().Get("Content-Type") != "audio/mpeg" || calls.Load() != 1 {
		t.Fatalf("NEXUS media: %d %s", w.Code, w.Body.String())
	}
	forms.payload = nil
	if w := request(path, "learner"); w.Code != 404 || calls.Load() != 1 {
		t.Fatalf("form became unavailable: %d", w.Code)
	}
}
