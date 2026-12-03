package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"littlebird/server/app"
	"littlebird/server/modules/content"
	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/persistence"
	"littlebird/server/modules/lessons/testsupport"
)

func TestWorldRouteExposesEveryNightCityZoneAtStartingLevel(t *testing.T) {
	pool := apiDatabase(t)
	audio, err := content.NewAudioPolicy("")
	if err != nil {
		t.Fatal(err)
	}
	handler := newAPIHandler(pool, app.Config{Auth: authConfigForTest()},
		func(next http.Handler) http.Handler { return next }, nil, audio, nil, nil, nil)
	learner := registerAndLogin(t, handler, "world-learner@example.com", "World Learner")
	anon := apiRequest(handler, "GET", "/api/v1/world/maps", "", "")
	if anon.Code != 401 {
		t.Fatalf("anonymous world status=%d", anon.Code)
	}
	res := apiRequest(handler, "GET", "/api/v1/world/maps", "", "", learner)
	if res.Code != 200 || !strings.Contains(res.Body.String(), `"level":1`) ||
		!strings.Contains(res.Body.String(), `"id":"media-tower","locationId":"72000000-0000-4000-8000-000000000017"`) {
		t.Fatalf("world status=%d body=%s", res.Code, res.Body.String())
	}
}

func TestLockedMapHidesPlacedLessonFromAuthenticatedListDetailAndStart(t *testing.T) {
	pool := apiDatabase(t)
	audio, err := content.NewAudioPolicy("")
	if err != nil {
		t.Fatal(err)
	}
	handler := newAPIHandler(pool, app.Config{Auth: authConfigForTest()},
		func(next http.Handler) http.Handler { return next }, nil, audio, nil, nil, nil)
	learner := registerAndLogin(t, handler, "locked-learner@world.test", "Locked Learner")
	other := registerAndLogin(t, handler, "other-learner@world.test", "Other Learner")
	author := registerAndLogin(t, handler, "world-author@world.test", "World Author")
	_ = author
	ctx := context.Background()
	const (
		mapID    = "82000000-0000-4000-8000-000000000001"
		zoneID   = "82000000-0000-4000-8000-000000000002"
		lessonID = "82000000-0000-4000-8000-000000000003"
	)
	if _, err := pool.Exec(ctx, `
		UPDATE users SET role='admin' WHERE email='world-author@world.test';
		INSERT INTO game_maps(id,slug,title,asset_key,status,required_level)
		  VALUES ('`+mapID+`','locked-world','Locked World','test','published',2);
		INSERT INTO map_locations(id,map_id,slug,title,kind,toeic_part,x,y,position,status)
		  VALUES ('`+zoneID+`','`+mapID+`','test-zone','Test Zone','training',7,1,1,1,'published');
		INSERT INTO lessons(id,slug,title,toeic_part,skill,status,version,created_by,published_at,completion_exp)
		  SELECT '`+lessonID+`','placed-locked-lesson','Hidden map lesson',7,'reading','published',1,id,now(),30
		  FROM users WHERE email='world-author@world.test';
		INSERT INTO lesson_placements(location_id,lesson_id,position,status)
		  VALUES ('`+zoneID+`','`+lessonID+`',1,'published');
		INSERT INTO lesson_attempts(id,owner_id,kind,target_id,content_version,status,manifest,started_at,submitted_at)
		  SELECT '82000000-0000-4000-8000-000000000004',id,'lesson',
		  '82000000-0000-4000-8000-000000000005',1,'submitted','{}',now(),now()
		  FROM users WHERE email='locked-learner@world.test';
		INSERT INTO attempt_results(attempt_id,schema_version,total_count,correct_count,incorrect_answered_count,unanswered_count,payload)
		  VALUES ('82000000-0000-4000-8000-000000000004',1,1,0,0,1,'{}');
		INSERT INTO lesson_exp_awards(owner_id,lesson_id,attempt_id,amount,policy_version)
		  SELECT owner_id,target_id,id,199,'fixture' FROM lesson_attempts
		  WHERE id='82000000-0000-4000-8000-000000000004';`); err != nil {
		t.Fatal(err)
	}
	group := testsupport.PracticeGroup(7)
	group.ID = "82000000-0000-4000-8000-000000000008"
	for i := range group.Resources {
		group.Resources[i].ID = fmt.Sprintf("82000000-0000-4000-8000-%012d", 40+i)
	}
	for i := range group.Questions {
		group.Questions[i].ID = fmt.Sprintf("82000000-0000-4000-8000-%012d", 10+i)
		group.Questions[i].GroupID = group.ID
		for j := range group.Questions[i].ResourceRefs {
			group.Questions[i].ResourceRefs[j].ID = group.Resources[j].ID
		}
	}
	payload, err := persistence.EncodeLesson(attempts.Lesson{
		VersionRef: attempts.VersionRef{ID: lessonID, Version: 1},
		Title:      "Hidden map lesson", Published: true, Groups: []attempts.Group{group},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO fg04_lesson_manifests(lesson_id,content_version,payload) VALUES($1,1,$2)`, lessonID, payload); err != nil {
		t.Fatal(err)
	}
	for i, question := range group.Questions {
		if _, err := pool.Exec(ctx, `INSERT INTO questions(id,lesson_id,prompt,position,explanation)
			VALUES ($1,$2,'Fixture question',$3,'Fixture explanation')`, question.ID, lessonID, i+1); err != nil {
			t.Fatal(err)
		}
	}
	check := func(cookie *http.Cookie, method, url, body string, status int) string {
		t.Helper()
		response := apiRequest(handler, method, url, body, "", cookie)
		if response.Code != status {
			t.Fatalf("%s %s status=%d body=%s, want %d", method, url, response.Code, response.Body.String(), status)
		}
		return response.Body.String()
	}
	if got := check(learner, "GET", "/api/v1/world/maps/locked-world/zones/test-zone", "", 403); !strings.Contains(got, "MAP_LOCKED") {
		t.Fatalf("locked zone response=%s", got)
	}
	if got := check(learner, "GET", "/api/v1/lessons?toeicPart=7", "", 200); strings.Contains(got, lessonID) || strings.Contains(got, "Hidden map lesson") {
		t.Fatalf("locked lesson leaked from list: %s", got)
	}
	preparedPath := "/api/v1/lessons/" + lessonID + "/prepared-attempts"
	preparedBody := fmt.Sprintf(`{"targetId":%q,"version":1}`, lessonID)
	for _, cookie := range []*http.Cookie{learner, other} {
		check(cookie, "GET", "/api/v1/lessons/"+lessonID, "", 403)
		check(cookie, "POST", "/api/v1/lessons/"+lessonID+"/attempts", "{}", 403)
		check(cookie, "POST", preparedPath, preparedBody, 403)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM lesson_attempts a
		WHERE a.target_id=$1`, lessonID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("locked lesson attempts=%d err=%v", count, err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO lesson_attempts(id,owner_id,kind,target_id,content_version,status,manifest,started_at,submitted_at)
		  SELECT '82000000-0000-4000-8000-000000000006',id,'lesson',
		  '82000000-0000-4000-8000-000000000007',1,'submitted','{}',now(),now()
		  FROM users WHERE email='locked-learner@world.test';
		INSERT INTO attempt_results(attempt_id,schema_version,total_count,correct_count,incorrect_answered_count,unanswered_count,payload)
		  VALUES ('82000000-0000-4000-8000-000000000006',1,1,0,0,1,'{}');
		INSERT INTO lesson_exp_awards(owner_id,lesson_id,attempt_id,amount,policy_version)
		  SELECT owner_id,target_id,id,1,'fixture' FROM lesson_attempts
		  WHERE id='82000000-0000-4000-8000-000000000006';`); err != nil {
		t.Fatal(err)
	}
	if got := check(learner, "GET", "/api/v1/world/maps/locked-world/zones/test-zone", "", 200); !strings.Contains(got, `"toeicPart":7`) {
		t.Fatalf("earned zone response=%s", got)
	}
	if got := check(learner, "GET", "/api/v1/lessons?toeicPart=7", "", 200); !strings.Contains(got, lessonID) {
		t.Fatalf("earned lesson missing from list: %s", got)
	}
	if got := check(learner, "POST", "/api/v1/lessons/"+lessonID+"/attempts", "{}", 201); !strings.Contains(got, `"id"`) {
		t.Fatalf("earned lesson did not start: %s", got)
	}
	prepared := check(learner, "POST", preparedPath, preparedBody, 201)
	var reply struct {
		Data struct{ ID string } `json:"data"`
	}
	if err := json.Unmarshal([]byte(prepared), &reply); err != nil || reply.Data.ID == "" {
		t.Fatalf("prepared attempt response=%s err=%v", prepared, err)
	}
	attemptPath := "/api/v1/attempts/" + reply.Data.ID
	check(learner, "POST", attemptPath+"/submit", "{}", 200)
	if got := check(learner, "GET", attemptPath+"/reward", "", 200); !strings.Contains(got, `"expAwarded":30`) {
		t.Fatalf("prepared attempt must award the configured 30 EXP: %s", got)
	}
	if got := check(other, "GET", "/api/v1/lessons?toeicPart=7", "", 200); strings.Contains(got, lessonID) {
		t.Fatalf("another learner inherited visibility: %s", got)
	}
	logout := apiRequest(handler, "POST", "/api/v1/auth/logout", "", "http://example.com", learner)
	if logout.Code != 204 {
		t.Fatalf("logout status=%d body=%s", logout.Code, logout.Body.String())
	}
	if stale := apiRequest(handler, "GET", "/api/v1/world/maps", "", "", learner); stale.Code != 401 {
		t.Fatalf("revoked session read world: %d %s", stale.Code, stale.Body.String())
	}
	login := apiRequest(handler, "POST", "/api/v1/auth/login",
		`{"email":"locked-learner@world.test","password":"correct horse battery staple"}`, "http://example.com")
	if login.Code != http.StatusOK {
		t.Fatalf("new session login status=%d body=%s", login.Code, login.Body.String())
	}
	var newSession *http.Cookie
	for _, cookie := range login.Result().Cookies() {
		if cookie.Name == "littlebird_session" && cookie.Path == "/api" && cookie.Value != "" && cookie.MaxAge > 0 {
			newSession = cookie
			break
		}
	}
	if newSession == nil {
		t.Fatal("login did not issue an active /api session cookie")
	}
	if got := check(newSession, "GET", "/api/v1/world/maps", "", 200); !strings.Contains(got, `"id":"locked-world","name":"Locked World","requiredLevel":2,"unlocked":true`) {
		t.Fatalf("new session lost earned map: %s", got)
	}
	if got := check(newSession, "GET", "/api/v1/world/maps/locked-world/zones/test-zone", "", 200); !strings.Contains(got, `"toeicPart":7`) {
		t.Fatalf("new session lost earned zone: %s", got)
	}
	check(other, "GET", "/api/v1/world/maps/locked-world/zones/test-zone", "", 403)
	if _, err := pool.Exec(ctx, `UPDATE game_maps SET required_level=1 WHERE id=$1`, mapID); err != nil {
		t.Fatal(err)
	}
	if got := check(other, "POST", "/api/v1/lessons/"+lessonID+"/attempts", "{}", 201); !strings.Contains(got, `"id"`) {
		t.Fatalf("Part 7 lesson on an open Lv1 map did not start: %s", got)
	}
}
