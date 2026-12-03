package attempts

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPublicMediaReaderRejectsUnpinnedOriginsAndRedirects(t *testing.T) {
	reads := 0
	store := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reads++
		if r.URL.Path == "/redirect.mp3" {
			http.Redirect(w, r, "https://elsewhere.invalid/audio.mp3", http.StatusFound)
			return
		}
		w.Header().Set("Content-Type", "audio/mpeg")
		_, _ = w.Write([]byte("audio bytes"))
	}))
	defer store.Close()
	reader := NewPublicMediaReader(store.URL, store.Client())
	resource := Resource{Kind: ResourceAudio, Body: store.URL + "/audio.mp3"}
	data, mime, err := reader.ReadPinnedMedia(context.Background(), resource)
	if err != nil || string(data) != "audio bytes" || mime != "audio/mpeg" {
		t.Fatalf("valid R2 read: %q %q %v", data, mime, err)
	}
	resource.Body = "https://elsewhere.invalid/audio.mp3"
	if _, _, err := reader.ReadPinnedMedia(context.Background(), resource); err == nil || reads != 1 {
		t.Fatalf("foreign URL reached storage: reads=%d err=%v", reads, err)
	}
	resource.Body = store.URL + "/redirect.mp3"
	if _, _, err := reader.ReadPinnedMedia(context.Background(), resource); err == nil || reads != 2 {
		t.Fatalf("redirect was followed: reads=%d err=%v", reads, err)
	}
}
