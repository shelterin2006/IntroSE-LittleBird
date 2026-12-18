package content

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func makeValidPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 16, 12))
	img.Set(0, 0, color.RGBA{R: 10, G: 20, B: 30, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func makeValidWAV() []byte {
	// Minimal valid RIFF/WAVE header.
	return []byte{'R', 'I', 'F', 'F', 36, 0, 0, 0, 'W', 'A', 'V', 'E', 'f', 'm', 't', ' '}
}

func TestValidateUploadedMediaAcceptsValidFormatsAndExtractsDimensions(t *testing.T) {
	pngBytes := makeValidPNG(t)
	got, err := ValidateUploadedMedia(pngBytes, "photo", 1, "Office desk photo")
	if err != nil {
		t.Fatalf("expected valid Part 1 PNG, got err: %v", err)
	}
	if got.Kind != "image" || got.MimeType != "image/png" || got.Extension != ".png" {
		t.Fatalf("unexpected detection: %+v", got)
	}
	if got.Width == nil || *got.Width != 16 || got.Height == nil || *got.Height != 12 {
		t.Fatalf("unexpected dimensions: w=%v h=%v", got.Width, got.Height)
	}
	if len(got.SHA256) != 64 {
		t.Fatalf("expected 64-char sha256, got %q", got.SHA256)
	}

	wavBytes := makeValidWAV()
	audio, err := ValidateUploadedMedia(wavBytes, "audio", 1, "Part 1 track")
	if err != nil {
		t.Fatalf("expected valid Part 1 WAV, got err: %v", err)
	}
	if audio.Kind != "audio" || audio.MimeType != "audio/wav" || audio.Width != nil || audio.Height != nil {
		t.Fatalf("unexpected audio metadata: %+v", audio)
	}
}

func TestValidateUploadedMediaRejectsDisallowedFilesAndRoles(t *testing.T) {
	pngBytes := makeValidPNG(t)
	wavBytes := makeValidWAV()
	cases := []struct {
		name  string
		data  []byte
		role  string
		part  int
		desc  string
		field string
	}{
		{"empty file", nil, "photo", 1, "", "file"},
		{"svg script payload", []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`), "photo", 1, "", "file"},
		{"html disguised as png", []byte(`<html><body>evil</body></html>`), "photo", 1, "", "file"},
		{"plain text", []byte("not an image"), "photo", 1, "", "file"},
		{"wrong role for png in part 1", pngBytes, "audio", 1, "", "role"},
		{"image disallowed in part 2", pngBytes, "photo", 2, "", "role"},
		{"part 1 rejects graphic role", pngBytes, "graphic", 1, "", "role"},
		{"part 3 rejects photo role", pngBytes, "photo", 3, "", "role"},
		{"reading part 5 rejects upload", wavBytes, "audio", 5, "", "role"},
		{"description too long", pngBytes, "photo", 1, strings.Repeat("a", maxMediaDescription+1), "description"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ValidateUploadedMedia(tc.data, tc.role, tc.part, tc.desc)
			verr, ok := err.(*ValidationError)
			if !ok {
				t.Fatalf("expected ValidationError, got %T (%v)", err, err)
			}
			if _, hasField := verr.Fields[tc.field]; !hasField {
				t.Fatalf("expected field error %q, got %v", tc.field, verr.Fields)
			}
		})
	}
}

func TestLocalFixtureStorageWritesAndRejectsTraversal(t *testing.T) {
	dir := t.TempDir()
	store, err := NewLocalFixtureStorage(dir)
	if err != nil {
		t.Fatalf("NewLocalFixtureStorage: %v", err)
	}
	pngBytes := makeValidPNG(t)
	obj, err := store.PutObject(context.Background(), "abc123.png", "image/png", "deadbeef", pngBytes)
	if err != nil {
		t.Fatalf("PutObject failed: %v", err)
	}
	if obj.Storage != "local" || obj.PublicURL != "/media/fixtures/abc123.png" {
		t.Fatalf("unexpected object: %+v", obj)
	}
	written, err := os.ReadFile(filepath.Join(dir, "abc123.png"))
	if err != nil || !bytes.Equal(written, pngBytes) {
		t.Fatalf("written bytes mismatch: err=%v", err)
	}
	if _, err := store.PutObject(context.Background(), "../escape.png", "image/png", "deadbeef", pngBytes); err != ErrMediaUnavailable {
		t.Fatalf("expected ErrMediaUnavailable on traversal, got %v", err)
	}
}

func TestR2MediaStorageSignsPutRequestAndFailsClosedOnError(t *testing.T) {
	var gotAuth, gotHash, gotCT, gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotHash = r.Header.Get("X-Amz-Content-Sha256")
		gotCT = r.Header.Get("Content-Type")
		gotPath = r.URL.Path
		if strings.Contains(r.URL.Path, "fail") {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	store, err := NewR2MediaStorage(srv.URL, "littlebird-staging", "https://media-staging.shel.id.vn", "AKIA_TEST", "SECRET_TEST", srv.Client())
	if err != nil {
		t.Fatalf("NewR2MediaStorage: %v", err)
	}
	pngBytes := makeValidPNG(t)
	obj, err := store.PutObject(context.Background(), "item1.png", "image/png", "0123456789abcdef", pngBytes)
	if err != nil {
		t.Fatalf("R2 PutObject failed: %v", err)
	}
	if !strings.HasPrefix(gotAuth, "AWS4-HMAC-SHA256 Credential=AKIA_TEST/") || gotHash != "0123456789abcdef" || gotCT != "image/png" {
		t.Fatalf("missing SigV4 headers: auth=%q hash=%q ct=%q", gotAuth, gotHash, gotCT)
	}
	if gotPath != "/littlebird-staging/admin-uploads/item1.png" || obj.PublicURL != "https://media-staging.shel.id.vn/admin-uploads/item1.png" {
		t.Fatalf("unexpected R2 path/url: path=%q obj=%+v", gotPath, obj)
	}

	_, err = store.PutObject(context.Background(), "fail.png", "image/png", "0123456789abcdef", pngBytes)
	if err != ErrMediaUnavailable {
		t.Fatalf("expected ErrMediaUnavailable on 403, got %v", err)
	}
}
