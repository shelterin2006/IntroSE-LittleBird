package world_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"littlebird/server/modules/lessons/testsupport"
	"littlebird/server/modules/world"
)

type worldReader struct{}

type failingWorldReader struct{}

func (failingWorldReader) Maps(context.Context, string) (world.State, error) {
	return world.State{}, errors.New("database credentials must never be exposed")
}

func (failingWorldReader) Zone(context.Context, string, string, string) (world.Zone, error) {
	return world.Zone{}, errors.New("private zone query must never be exposed")
}

func (worldReader) Maps(_ context.Context, _ string) (world.State, error) {
	return world.State{Level: 1, Maps: []world.Map{{ID: "night-city", Name: "Night City", RequiredLevel: 1, Unlocked: true,
		Zones: []world.Zone{{ID: "media-tower", Name: "Media Tower", ToeicPart: 7, Available: true}}}}}, nil
}

func (worldReader) Zone(_ context.Context, _ string, mapID, zoneID string) (world.Zone, error) {
	if mapID != "night-city" || zoneID != "media-tower" {
		return world.Zone{}, world.ErrNotFound
	}
	return world.Zone{MapID: mapID, ID: zoneID, Name: "Media Tower", ToeicPart: 7, Available: true}, nil
}

func TestMapAndZoneRoutesAuthorizeLearnerWithoutPartGate(t *testing.T) {
	handler := testsupport.IdentityMiddleware(world.NewHandler(worldReader{}).Routes())
	for _, tc := range []struct {
		persona, path string
		status        int
		want          string
	}{
		{"", "/world/maps", 401, "UNAUTHENTICATED"},
		{"admin", "/world/maps", 403, "FORBIDDEN"},
		{"learnerA", "/world/maps", 200, `"level":1`},
		{"learnerA", "/world/maps/night-city/zones/media-tower", 200, `"toeicPart":7`},
		{"learnerA", "/world/maps/unknown/zones/media-tower", 404, "NOT_FOUND"},
	} {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		if tc.persona != "" {
			req.Header.Set(testsupport.PersonaHeader, tc.persona)
		}
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != tc.status || !strings.Contains(res.Body.String(), tc.want) {
			t.Errorf("%s %s: status=%d body=%s", tc.persona, tc.path, res.Code, res.Body.String())
		}
	}
}

func TestWorldRoutesFailClosedWithoutLeakingStorageErrors(t *testing.T) {
	handler := testsupport.IdentityMiddleware(world.NewHandler(failingWorldReader{}).Routes())
	for _, path := range []string{"/world/maps", "/world/maps/night-city/zones/media-tower"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set(testsupport.PersonaHeader, "learnerA")
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != http.StatusServiceUnavailable || !strings.Contains(res.Body.String(), "WORLD_UNAVAILABLE") ||
			strings.Contains(res.Body.String(), "private") || strings.Contains(res.Body.String(), "credentials") {
			t.Errorf("%s returned unsafe failure: %d %s", path, res.Code, res.Body.String())
		}
		if got := res.Header().Get("Cache-Control"); got != "private, no-store" {
			t.Errorf("%s failure cache policy=%q", path, got)
		}
	}
}

func TestEmptyOpenMapHasAnEmptyZoneArrayWhileLockedMapHasNoZones(t *testing.T) {
	body, err := json.Marshal(world.State{Level: 1, Maps: []world.Map{
		{ID: "empty-open", Name: "Empty Open", RequiredLevel: 1, Unlocked: true, Zones: []world.Zone{}},
		{ID: "locked", Name: "Locked", RequiredLevel: 2, Unlocked: false, Zones: []world.Zone{{ID: "hidden"}}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), `"unlocked":true,"zones":[]`) {
		t.Fatalf("empty open map omitted its zone list: %s", body)
	}
	if strings.Contains(string(body), `"unlocked":false,"zones"`) {
		t.Fatalf("locked map serialized zones: %s", body)
	}
}
