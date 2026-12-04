package delivery_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/delivery"
	"littlebird/server/modules/lessons/persistence"
	"littlebird/server/modules/lessons/testsupport"
	"littlebird/server/shared/auth"
)

type preparedCatalog struct{ lesson attempts.Lesson }

func (c preparedCatalog) ListPublished(context.Context, string, delivery.ListFilter) (delivery.LessonPage, error) {
	return delivery.LessonPage{}, nil
}

func (c preparedCatalog) PublishedLessonForOwner(_ context.Context, owner, id string) (attempts.Lesson, error) {
	if owner != "learner" || c.lesson.ID != id {
		return attempts.Lesson{}, attempts.ErrNotFound
	}
	return c.lesson, nil
}

func (c preparedCatalog) AuthorizePreparedLesson(_ context.Context, owner, id, placement string) error {
	if owner != "learner" || id != c.lesson.ID || placement != "placed" {
		return attempts.ErrNotFound
	}
	return nil
}

func (c preparedCatalog) PracticePlacements(_ context.Context, owner, location, placement string) ([]persistence.PracticePlacement, error) {
	if owner != "learner" || location != "zone" || placement != "placed" {
		return nil, attempts.ErrNotFound
	}
	return []persistence.PracticePlacement{{ID: placement, Lesson: c.lesson}}, nil
}

func (c preparedCatalog) TrainingZone(context.Context, string, string, int) (*string, error) {
	return nil, attempts.ErrNotFound
}

type preparedPhotoReader struct{ calls int }

func (f *preparedPhotoReader) ReadPinnedMedia(context.Context, attempts.Resource) ([]byte, string, error) {
	f.calls++
	return []byte("photo bytes"), "image/png", nil
}

func TestLessonAndPracticeMediaReauthorizePlacement(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	lesson.Groups = lesson.Groups[:1]
	for i := range lesson.Groups[0].Resources {
		res := &lesson.Groups[0].Resources[i]
		switch res.Kind {
		case attempts.ResourcePhoto:
			res.Body = "https://media.example/img.png"
		case attempts.ResourceAudio:
			res.Body = "https://media.example/audio.mp3"
		}
	}
	reader := &preparedPhotoReader{}
	router := chi.NewRouter()
	router.Route("/api/v1", func(r chi.Router) {
		delivery.NewHandler(delivery.NewService(preparedCatalog{lesson}).WithPreparedMedia("https://media.example", reader)).Register(r)
	})
	request := func(path, owner string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, path, nil)
		if owner != "" {
			r = r.WithContext(auth.WithPrincipal(r.Context(), auth.Principal{UserID: owner, Role: "learner"}))
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		return w
	}
	paths := []string{
		"/api/v1/lessons/" + lesson.ID + "/preflight?placementId=placed",
		"/api/v1/map-locations/zone/practice-sets/placed/preflight",
	}
	for _, path := range paths {
		before := reader.calls
		w := request(path, "learner")
		var body struct{ Data delivery.Preparation }
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || w.Code != 200 {
			t.Fatalf("preflight %s: %d %s", path, w.Code, w.Body.String())
		}
		var mediaURL string
		for _, res := range body.Data.Resources {
			if res.Kind == "image" {
				mediaURL = res.URL
			}
		}
		if !strings.HasPrefix(mediaURL, strings.Split(path, "?")[0]+"/media/") {
			t.Fatalf("unexpected image path: %s", mediaURL)
		}
		if w := request(mediaURL, ""); w.Code != 401 {
			t.Fatalf("anonymous media: %d", w.Code)
		}
		if w := request(mediaURL, "other"); w.Code != 404 || reader.calls != before {
			t.Fatalf("foreign media: %d", w.Code)
		}
		if w := request(mediaURL, "learner"); w.Code != 200 || w.Body.String() != "photo bytes" || reader.calls != before+1 {
			t.Fatalf("prepared bytes: %d %s", w.Code, w.Body.String())
		}
	}
}
