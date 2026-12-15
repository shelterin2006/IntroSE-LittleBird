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
	if got := check(learner, "GET", "/api/v1/world/maps/locked-world/gigs", "", 403); !strings.Contains(got, "MAP_LOCKED") {
		t.Fatalf("locked gigs response=%s", got)
	}
	if got := check(learner, "GET", "/api/v1/world/sectors/7/activities?locationId="+zoneID, "", 403); !strings.Contains(got, "MAP_LOCKED") {
		t.Fatalf("locked activities response=%s", got)
	}
	if got := check(learner, "GET", "/api/v1/world/maps/missing-map/gigs", "", 404); !strings.Contains(got, "NOT_FOUND") {
		t.Fatalf("missing map gigs response=%s", got)
	}
	if got := check(learner, "GET", "/api/v1/world/sectors/7/activities?locationId=82000000-0000-4000-8000-000000000999", "", 404); !strings.Contains(got, "NOT_FOUND") {
		t.Fatalf("missing zone activities response=%s", got)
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
	if got := check(learner, "GET", "/api/v1/world/maps/locked-world/gigs", "", 200); !strings.Contains(got, lessonID) || !strings.Contains(got, `"kind":"question"`) {
		t.Fatalf("earned map gigs response=%s", got)
	}
	if got := check(learner, "GET", "/api/v1/world/sectors/7/activities?locationId="+zoneID, "", 200); !strings.Contains(got, lessonID) {
		t.Fatalf("earned zone activities response=%s", got)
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
	check(other, "GET", "/api/v1/world/maps/locked-world/gigs", "", 403)
	check(other, "GET", "/api/v1/world/sectors/7/activities?locationId="+zoneID, "", 403)
	if _, err := pool.Exec(ctx, `UPDATE game_maps SET required_level=1 WHERE id=$1`, mapID); err != nil {
		t.Fatal(err)
	}
	if got := check(other, "POST", "/api/v1/lessons/"+lessonID+"/attempts", "{}", 201); !strings.Contains(got, `"id"`) {
		t.Fatalf("Part 7 lesson on an open Lv1 map did not start: %s", got)
	}
}

func TestWorldMapGigsAndSectorActivitiesEnforceSeededLv2Unlocks(t *testing.T) {
	pool := apiDatabase(t)
	audio, err := content.NewAudioPolicy("")
	if err != nil {
		t.Fatal(err)
	}
	handler := newAPIHandler(pool, app.Config{Auth: authConfigForTest()},
		func(next http.Handler) http.Handler { return next }, nil, audio, nil, nil, nil)
	learner := registerAndLogin(t, handler, "lv2-learner@world.test", "Lv2 Learner")
	admin := registerAndLogin(t, handler, "lv2-admin@world.test", "Lv2 Admin")
	_ = admin
	ctx := context.Background()

	const (
		neonDocksID   = "72000000-0000-4000-8000-000000000002"
		customsDeskID = "72000000-0000-4000-8000-000000000025" // Neon Docks Part 5
		shippingID    = "72000000-0000-4000-8000-000000000026" // Neon Docks Part 6
		regLessonID   = "83000000-0000-4000-8000-000000000001"
		regPlaceID    = "83000000-0000-4000-8000-000000000002"
		pracLessonID  = "83000000-0000-4000-8000-000000000003"
		pracPlaceID   = "83000000-0000-4000-8000-000000000004"
		pracSeriesID  = "83000000-0000-4000-8000-000000000005"
		pracBlueID    = "83000000-0000-4000-8000-000000000006"
	)

	encode := func(lessonID, title string, part int) []byte {
		group := testsupport.PracticeGroup(part)
		group.ID = fmt.Sprintf("83000000-0000-4000-8000-%012d", 10+part)
		group.Questions[0].ID = fmt.Sprintf("83000000-0000-4000-8000-%012d", 20+part)
		group.Questions[0].GroupID = group.ID
		raw, encodeErr := persistence.EncodeLesson(attempts.Lesson{
			VersionRef: attempts.VersionRef{ID: lessonID, Version: 1},
			Title:      title, Published: true, Groups: []attempts.Group{group},
		})
		if encodeErr != nil {
			t.Fatal(encodeErr)
		}
		return raw
	}

	for _, stmt := range []struct {
		sql  string
		args []any
	}{
		{`UPDATE users SET role='admin' WHERE email='lv2-admin@world.test'`, nil},
		{`INSERT INTO lessons(id,slug,title,toeic_part,skill,status,version,created_by,published_at)
		  SELECT $1,'nd-regular-p6','Shipping Audit',6,'reading','published',1,id,now()
		  FROM users WHERE email='lv2-admin@world.test'`, []any{regLessonID}},
		{`INSERT INTO questions(id,lesson_id,prompt,position,explanation) VALUES ('83000000-0000-4000-8000-000000000011',$1,'Q1',1,'E1')`, []any{regLessonID}},
		{`INSERT INTO fg04_lesson_manifests(lesson_id,content_version,payload) VALUES ($1,1,$2)`, []any{regLessonID, encode(regLessonID, "Shipping Audit", 6)}},
		{`INSERT INTO lesson_placements(id,location_id,lesson_id,position,status) VALUES ($1,$2,$3,1,'published')`, []any{regPlaceID, shippingID, regLessonID}},
		{`INSERT INTO practice_map_policies(map_id,version,alpha_hundredths,active) VALUES ($1,1,5000,true)`, []any{neonDocksID}},
		{`INSERT INTO lessons(id,slug,title,toeic_part,skill,status,version,created_by,published_at)
		  SELECT $1,'nd-practice-p5','Customs Practice Lv2',5,'reading','published',1,id,now()
		  FROM users WHERE email='lv2-admin@world.test'`, []any{pracLessonID}},
		{`INSERT INTO questions(id,lesson_id,prompt,position,explanation) VALUES ('83000000-0000-4000-8000-000000000012',$1,'Q2',1,'E2')`, []any{pracLessonID}},
		{`INSERT INTO fg04_lesson_manifests(lesson_id,content_version,payload) VALUES ($1,1,$2)`, []any{pracLessonID, encode(pracLessonID, "Customs Practice Lv2", 5)}},
		{`INSERT INTO lesson_placements(id,location_id,lesson_id,position,status) VALUES ($1,$2,$3,1,'published')`, []any{pracPlaceID, customsDeskID, pracLessonID}},
		{`INSERT INTO practice_set_series(id,location_id,target_level,set_key,lesson_id,placement_id)
		  VALUES ($1,$2,2,'customs-lv2',$3,$4)`, []any{pracSeriesID, customsDeskID, pracLessonID, pracPlaceID}},
		{`INSERT INTO practice_set_blueprints(id,location_id,target_level,set_key,version,title,knowledge_tags,min_items,max_items,active)
		  VALUES ($1,$2,2,'customs-lv2',1,'Customs Practice Lv2',ARRAY['grammar'],1,1,true)`, []any{pracBlueID, customsDeskID}},
		{`INSERT INTO practice_set_revisions(series_id,revision,status,created_by,blueprint_id,map_id,policy_version,alpha_hundredths,item_count,difficulty_hundredths,groups)
		  SELECT $1,1,'published',id,$2,$3,1,5000,1,25000,'[{}]'
		  FROM users WHERE email='lv2-admin@world.test'`, []any{pracSeriesID, pracBlueID, neonDocksID}},
	} {
		if _, err := pool.Exec(ctx, stmt.sql, stmt.args...); err != nil {
			t.Fatal(err)
		}
	}

	check := func(method, url string, status int) string {
		t.Helper()
		res := apiRequest(handler, method, url, "", "", learner)
		if res.Code != status {
			t.Fatalf("%s %s = %d %s; want %d", method, url, res.Code, res.Body.String(), status)
		}
		return res.Body.String()
	}

	if body := check("GET", "/api/v1/world/maps/neon-docks/gigs", 403); !strings.Contains(body, "MAP_LOCKED") {
		t.Fatalf("locked neon-docks gigs=%s", body)
	}
	if body := check("GET", "/api/v1/world/sectors/6/activities?locationId="+shippingID, 403); !strings.Contains(body, "MAP_LOCKED") {
		t.Fatalf("locked neon-docks activities=%s", body)
	}
	if body := check("GET", "/api/v1/world/sectors/6/activities", 200); strings.Contains(body, regLessonID) || strings.Contains(body, pracLessonID) {
		t.Fatalf("locked neon-docks lesson leaked into unscoped activities=%s", body)
	}
	if adminRes := apiRequest(handler, "GET", "/api/v1/world/sectors/6/activities", "", "", admin); adminRes.Code != 403 {
		t.Fatalf("admin sector activities status=%d body=%s", adminRes.Code, adminRes.Body.String())
	}

	if _, err := pool.Exec(ctx, `
		INSERT INTO lesson_attempts(id,owner_id,kind,target_id,content_version,status,manifest,started_at,submitted_at)
		  SELECT '83000000-0000-4000-8000-000000000099',id,'lesson','83000000-0000-4000-8000-000000000098',1,'submitted','{}',now(),now()
		  FROM users WHERE email='lv2-learner@world.test';
		INSERT INTO attempt_results(attempt_id,schema_version,total_count,correct_count,incorrect_answered_count,unanswered_count,payload)
		  VALUES ('83000000-0000-4000-8000-000000000099',1,1,1,0,0,'{}');
		INSERT INTO lesson_exp_awards(owner_id,lesson_id,attempt_id,amount,policy_version)
		  SELECT owner_id,target_id,id,200,'fixture' FROM lesson_attempts
		  WHERE id='83000000-0000-4000-8000-000000000099';`); err != nil {
		t.Fatal(err)
	}

	gigsBody := check("GET", "/api/v1/world/maps/neon-docks/gigs", 200)
	var gigsPayload struct {
		Data []struct {
			LocationID  string `json:"locationId"`
			LessonID    string `json:"lessonId"`
			PlacementID string `json:"placementId"`
			Title       string `json:"title"`
			ToeicPart   int    `json:"toeicPart"`
			Kind        string `json:"kind"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(gigsBody), &gigsPayload); err != nil {
		t.Fatalf("decode gigs: %v (%s)", err, gigsBody)
	}
	if len(gigsPayload.Data) != 2 ||
		gigsPayload.Data[0].LocationID != customsDeskID || gigsPayload.Data[0].LessonID != pracLessonID ||
		gigsPayload.Data[0].PlacementID != pracPlaceID || gigsPayload.Data[0].Title != "Customs Practice Lv2" ||
		gigsPayload.Data[0].Kind != "practice" || gigsPayload.Data[0].ToeicPart != 5 ||
		gigsPayload.Data[1].LocationID != shippingID || gigsPayload.Data[1].LessonID != regLessonID ||
		gigsPayload.Data[1].PlacementID != regPlaceID || gigsPayload.Data[1].Title != "Shipping Audit" ||
		gigsPayload.Data[1].Kind != "question" || gigsPayload.Data[1].ToeicPart != 6 {
		t.Fatalf("unexpected neon-docks gigs=%+v", gigsPayload.Data)
	}

	activitiesBody := check("GET", "/api/v1/world/sectors/6/activities?locationId="+shippingID, 200)
	if !strings.Contains(activitiesBody, regLessonID) || strings.Contains(activitiesBody, pracLessonID) {
		t.Fatalf("unexpected neon-docks P6 activities=%s", activitiesBody)
	}
	unscopedBody := check("GET", "/api/v1/world/sectors/6/activities", 200)
	if !strings.Contains(unscopedBody, regLessonID) || strings.Contains(unscopedBody, pracLessonID) {
		t.Fatalf("unexpected unscoped P6 activities=%s", unscopedBody)
	}
}
