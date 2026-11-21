package media

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestFixtureHandler(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "fixtures")
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(p, body string) {
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(dir, "q1.wav"), "RIFF-audio")
	write(filepath.Join(dir, "sub", "q2.mp3"), "ID3-audio")
	write(filepath.Join(dir, "notes.html"), "<script>alert(1)</script>")
	write(filepath.Join(dir, "photo.png"), "PNG-image")
	write(filepath.Join(dir, "logo.svg"), "<svg onload=alert(1)/>")
	write(filepath.Join(dir, ".env.wav.txt"), "x")
	write(filepath.Join(parent, "secret.wav"), "outside")
	if err := os.Mkdir(filepath.Join(dir, "folder.wav"), 0o755); err != nil {
		t.Fatal(err)
	}

	h, err := FixtureHandler(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = h.Close() })
	server := httptest.NewServer(http.StripPrefix("/media/fixtures/", h))
	defer server.Close()

	cases := []struct {
		path        string
		status      int
		contentType string
	}{
		{"/media/fixtures/q1.wav", http.StatusOK, "audio/wav"},
		{"/media/fixtures/sub/q2.mp3", http.StatusOK, "audio/mpeg"},
		{"/media/fixtures/", http.StatusNotFound, ""},
		{"/media/fixtures/sub/", http.StatusNotFound, ""},
		{"/media/fixtures/notes.html", http.StatusNotFound, ""},
		{"/media/fixtures/photo.png", http.StatusOK, "image/png"},
		{"/media/fixtures/logo.svg", http.StatusNotFound, ""},
		{"/media/fixtures/.env.wav.txt", http.StatusNotFound, ""},
		{"/media/fixtures/folder.wav", http.StatusNotFound, ""},
		{"/media/fixtures/missing.wav", http.StatusNotFound, ""},
		{"/media/fixtures/../secret.wav", http.StatusNotFound, ""},
		{"/media/fixtures/..%2fsecret.wav", http.StatusNotFound, ""},
		{"/media/fixtures/sub/..%2f..%2fsecret.wav", http.StatusNotFound, ""},
	}
	for _, tc := range cases {
		req, err := http.NewRequest(http.MethodGet, server.URL+tc.path, nil)
		if err != nil {
			t.Fatal(err)
		}
		// Keep the raw path so the client does not clean ".." before sending.
		req.URL.Opaque = tc.path
		resp, err := server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != tc.status {
			t.Errorf("%s: status %d, want %d", tc.path, resp.StatusCode, tc.status)
		}
		if tc.contentType != "" {
			if got := resp.Header.Get("Content-Type"); got != tc.contentType {
				t.Errorf("%s: content type %q, want %q", tc.path, got, tc.contentType)
			}
			if resp.Header.Get("X-Content-Type-Options") != "nosniff" {
				t.Errorf("%s: missing nosniff", tc.path)
			}
		}
	}
}

func TestFixtureHandlerRequiresExistingDir(t *testing.T) {
	if _, err := FixtureHandler(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("expected an error for a missing directory")
	}
}
