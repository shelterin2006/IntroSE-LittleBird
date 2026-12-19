package content

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

// TestQA_Than_FG02_17_ReadOnlyTeachingAndCamelCaseJSON verifies FG02-17:
// Teaching JSON response keys must follow camelCase (id, lessonId, kind, title, body, displayPhase, position).
func TestQA_Than_FG02_17_ReadOnlyTeachingAndCamelCaseJSON(t *testing.T) {
	item := Teaching{
		ID:           "00000000-0000-4000-8000-000000000001",
		LessonID:     "00000000-0000-4000-8000-000000000002",
		Kind:         "grammar",
		Title:        "Present Perfect",
		Body:         "Use since for start time and for for duration.",
		DisplayPhase: "before",
		Position:     1,
	}
	raw, err := json.Marshal(item)
	if err != nil {
		t.Fatal(err)
	}
	var keys map[string]any
	if err := json.Unmarshal(raw, &keys); err != nil {
		t.Fatal(err)
	}
	want := []string{"id", "lessonId", "kind", "title", "body", "displayPhase", "position"}
	for _, k := range want {
		if _, ok := keys[k]; !ok {
			t.Errorf("FG02-17 FAIL: missing camelCase key %q in Teaching JSON: %s", k, string(raw))
		}
	}
	for _, forbidden := range []string{"ID", "LessonID", "Kind", "Title", "Body", "DisplayPhase", "Position"} {
		if _, exists := keys[forbidden]; exists {
			t.Errorf("FG02-17 FAIL: found PascalCase key %q in Teaching JSON: %s", forbidden, string(raw))
		}
	}
}

// TestQA_Than_FG02_18_UploadNewPhotoAndAudioToDraft verifies FG02-18:
// Part 1 draft media validation accepts PNG photo & WAV audio and LocalFixtureStorage persists both.
func TestQA_Than_FG02_18_UploadNewPhotoAndAudioToDraft(t *testing.T) {
	var pngBuf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	img.Set(0, 0, color.RGBA{R: 20, G: 120, B: 200, A: 255})
	if err := png.Encode(&pngBuf, img); err != nil {
		t.Fatal(err)
	}
	wavData := append([]byte("RIFF\x24\x00\x00\x00WAVEfmt "), make([]byte, 32)...)

	dir := t.TempDir()
	storage, err := NewLocalFixtureStorage(dir)
	if err != nil {
		t.Fatalf("NewLocalFixtureStorage: %v", err)
	}

	photo, err := ValidateUploadedMedia(pngBuf.Bytes(), "photo", 1, "QA Part 1 photo")
	if err != nil || photo.Kind != "image" || photo.Role != "photo" {
		t.Fatalf("FG02-18 FAIL: Part 1 photo validation failed: %+v err=%v", photo, err)
	}
	storedPhoto, err := storage.PutObject(t.Context(), "qa-photo.png", photo.MimeType, photo.SHA256, photo.Data)
	if err != nil || !strings.HasPrefix(storedPhoto.PublicURL, "/media/fixtures/") {
		t.Fatalf("FG02-18 FAIL: photo PutObject failed: %+v err=%v", storedPhoto, err)
	}

	audio, err := ValidateUploadedMedia(wavData, "audio", 1, "QA Part 1 audio")
	if err != nil || audio.Kind != "audio" || audio.Role != "audio" {
		t.Fatalf("FG02-18 FAIL: Part 1 audio validation failed: %+v err=%v", audio, err)
	}
	storedAudio, err := storage.PutObject(t.Context(), "qa-audio.wav", audio.MimeType, audio.SHA256, audio.Data)
	if err != nil || !strings.HasPrefix(storedAudio.PublicURL, "/media/fixtures/") {
		t.Fatalf("FG02-18 FAIL: audio PutObject failed: %+v err=%v", storedAudio, err)
	}

	// Verify production/staging fails closed if R2 credentials are missing.
	if got := NewMediaStorageFromEnv("staging", func(string) string { return "" }); got != nil {
		t.Fatalf("expected nil storage when staging R2 env is empty, got %T", got)
	}
}

// TestQA_Than_FG02_19_DeleteTeachingRouteRegistered verifies FG02-19:
// DELETE /api/v1/admin/lessons/{id}/teachings/{teachingID} must be registered (not 405 METHOD_NOT_ALLOWED).
func TestQA_Than_FG02_19_DeleteTeachingRouteRegistered(t *testing.T) {
	router := chi.NewRouter()
	svc := NewService(nil, AudioPolicy{})
	Register(router, svc, func(next http.Handler) http.Handler { return next })

	// Using an invalid UUID returns 404 NOT_FOUND before touching DB, proving the DELETE route is mounted (not 405).
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/lessons/not-a-uuid/teachings/not-a-uuid", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code == http.StatusMethodNotAllowed {
		t.Fatalf("FG02-19 FAIL: DELETE teaching returned 405 METHOD_NOT_ALLOWED")
	}
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for malformed ID on registered DELETE route, got %d %s", rec.Code, rec.Body.String())
	}
}
