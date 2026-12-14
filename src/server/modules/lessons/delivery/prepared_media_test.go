package delivery

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/shared/httpx"
)

type preparationReaderFunc func(context.Context, attempts.Resource) ([]byte, string, error)

func (f preparationReaderFunc) ReadPinnedMedia(ctx context.Context, resource attempts.Resource) ([]byte, string, error) {
	return f(ctx, resource)
}

func TestPreparedMediaPreservesScopeAndServesOnlyAdvertisedPublicBytes(t *testing.T) {
	public := attempts.Resource{VersionRef: attempts.VersionRef{ID: "photo", Version: 2}, Kind: attempts.ResourcePhoto, Available: true, Body: "https://media.example/a.png"}
	hidden := attempts.Resource{VersionRef: attempts.VersionRef{ID: "hidden", Version: 2}, Kind: attempts.ResourceAudio, Available: true, Protected: true, Body: "https://media.example/hidden.mp3"}
	local := attempts.Resource{VersionRef: attempts.VersionRef{ID: "local", Version: 1}, Kind: attempts.ResourcePhoto, Available: true, Body: "/media/fixtures/a.png"}
	groups := []attempts.Group{{Resources: []attempts.Resource{public, hidden, local}}}
	prep, err := DescribePreparation(PreparedTarget{attempts.VersionRef{ID: "target", Version: 3}, "lesson"}, "question", "question", groups, "https://media.example")
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	mime := "image/png"
	reader := preparationReaderFunc(func(_ context.Context, resource attempts.Resource) ([]byte, string, error) {
		calls++
		if resource != public {
			t.Fatalf("fetched unexpected resource %+v", resource)
		}
		return []byte("image bytes"), mime, nil
	})
	router := chi.NewRouter()
	write := httpx.HandlerFunc(func(w http.ResponseWriter, r *http.Request) error {
		out := prep
		out.Resources = append([]PreparedResource(nil), prep.Resources...)
		return WritePreparation(w, r, out, groups, reader)
	})
	const preflight = "/api/v1/lessons/lesson/preflight"
	router.Get(preflight, write.ServeHTTP)
	router.Get(preflight+"/media/{resourceID}", write.ServeHTTP)
	request := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		return w
	}
	w := request(preflight + "?placementId=placed&url=https://arbitrary.example/")
	var body struct{ Data Preparation }
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || w.Code != 200 || len(body.Data.Resources) != 2 || calls != 0 {
		t.Fatalf("preflight: %d %s %v", w.Code, w.Body.String(), err)
	}
	media := body.Data.Resources[0].URL
	u, err := url.Parse(media)
	if err != nil || u.Host != "" || u.Path != preflight+"/media/photo" || u.Query().Get("placementId") != "placed" ||
		u.Query().Get("url") != "" || body.Data.Resources[1].URL != local.Body {
		t.Fatalf("unexpected media paths: %+v", body.Data.Resources)
	}
	for _, tc := range []struct {
		path string
		want int
	}{
		{strings.Replace(media, "/photo?", "/hidden?", 1), 404},
		{strings.Replace(media, "/photo?", "/local?", 1), 404},
		{strings.Replace(media, "resourceVersion=2", "resourceVersion=1", 1), 404},
		{strings.Replace(media, "version=3", "version=1", 1), 409},
		{strings.Replace(media, "targetId=target", "targetId=other", 1), 409},
		{preflight + "/media/photo", 422},
	} {
		if got := request(tc.path); got.Code != tc.want || calls != 0 {
			t.Fatalf("%s returned %d, want %d with no upstream request", tc.path, got.Code, tc.want)
		}
	}
	w = request(media)
	if w.Code != 200 || w.Body.String() != "image bytes" || w.Header().Get("Content-Type") != "image/png" ||
		w.Header().Get("Content-Length") != "11" || w.Header().Get("Cache-Control") != "private, no-store" || calls != 1 {
		t.Fatalf("media response: %d %v %s calls=%d", w.Code, w.Header(), w.Body.String(), calls)
	}
	mime = "text/html"
	if w := request(media); w.Code != 503 || strings.Contains(w.Body.String(), "image bytes") {
		t.Fatalf("accepted incompatible upstream response: %d %s", w.Code, w.Body.String())
	}
}
