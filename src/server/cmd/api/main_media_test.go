package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"littlebird/server/app"
	"littlebird/server/modules/content"
	"littlebird/server/modules/lessons/attempts"
	lessonpersistence "littlebird/server/modules/lessons/persistence"
)

func TestProductionRouterReadsPinnedMediaFromConfiguredOrigin(t *testing.T) {
	pool := apiDatabase(t)
	media := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/lesson/audio.mp3" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "audio/mpeg")
		_, _ = w.Write([]byte("verified audio bytes"))
	}))
	defer media.Close()
	t.Setenv("R2_PUBLIC_URL", media.URL)
	audio, err := content.NewAudioPolicy("")
	if err != nil {
		t.Fatal(err)
	}
	handler := newAPIHandler(pool, app.Config{Auth: authConfigForTest()}, func(next http.Handler) http.Handler { return next }, nil, audio, nil, media.Client(), nil)
	owner := registerAndLogin(t, handler, "media-owner@example.com", "Media Owner")
	other := registerAndLogin(t, handler, "media-other@example.com", "Media Other")
	var ownerID string
	if err := pool.QueryRow(context.Background(), `SELECT id::text FROM users WHERE email='media-owner@example.com'`).Scan(&ownerID); err != nil {
		t.Fatal(err)
	}
	const attemptID = "71000000-0000-4000-8000-000000000001"
	const lessonID = "71000000-0000-4000-8000-000000000002"
	const groupID = "71000000-0000-4000-8000-000000000003"
	const resourceID = "71000000-0000-4000-8000-000000000004"
	manifest, err := lessonpersistence.EncodeManifest(attempts.Manifest{
		Kind: attempts.AttemptLesson, Target: attempts.VersionRef{ID: lessonID, Version: 1},
		PlaybackPolicy: attempts.PlaybackRestricted,
		Groups: []attempts.Group{{VersionRef: attempts.VersionRef{ID: groupID, Version: 1},
			Resources: []attempts.Resource{{VersionRef: attempts.VersionRef{ID: resourceID, Version: 2},
				Kind: attempts.ResourceAudio, Available: true, Body: media.URL + "/lesson/audio.mp3"}}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(context.Background(), `INSERT INTO lesson_attempts
		(id,owner_id,kind,target_id,content_version,status,manifest,started_at)
		VALUES ($1,$2,'lesson',$3,1,'in_progress',$4,now())`, attemptID, ownerID, lessonID, manifest); err != nil {
		t.Fatal(err)
	}
	path := "/api/v1/attempts/" + attemptID + "/resources/" + resourceID + "/bytes?version=2"
	metadata := apiRequest(handler, http.MethodGet, strings.Replace(path, "/bytes?", "?", 1), "", "", owner)
	var envelope struct{ Data struct{ Content string } }
	if err := json.Unmarshal(metadata.Body.Bytes(), &envelope); err != nil || metadata.Code != http.StatusOK || envelope.Data.Content != path {
		t.Fatalf("reopened attempt media: %d %s %v", metadata.Code, metadata.Body.String(), err)
	}
	if res := apiRequest(handler, http.MethodGet, path, "", "", other); res.Code != http.StatusNotFound {
		t.Fatalf("foreign resource: %d", res.Code)
	}
	if res := apiRequest(handler, http.MethodGet, strings.Replace(path, "version=2", "version=3", 1), "", "", owner); res.Code != http.StatusNotFound {
		t.Fatalf("wrong version: %d", res.Code)
	}
	if res := apiRequest(handler, http.MethodGet, envelope.Data.Content, "", "", owner); res.Code != http.StatusOK || res.Body.String() != "verified audio bytes" || res.Header().Get("Content-Type") != "audio/mpeg" {
		t.Fatalf("pinned bytes: %d %s", res.Code, res.Body.String())
	}
}
