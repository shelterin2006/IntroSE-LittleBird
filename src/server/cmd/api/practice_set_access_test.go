package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"littlebird/server/app"
	"littlebird/server/modules/content"
	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/persistence"
	"littlebird/server/modules/lessons/testsupport"
)

func TestGeneratedPracticeRequiresAuthorizedZonePlacement(t *testing.T) {
	pool := apiDatabase(t)
	audio, err := content.NewAudioPolicy("")
	if err != nil {
		t.Fatal(err)
	}
	handler := newAPIHandler(pool, app.Config{Auth: authConfigForTest()}, func(next http.Handler) http.Handler { return next }, nil, audio, nil, nil, nil)
	qualified := registerAndLogin(t, handler, "qualified@example.com", "Qualified")
	other := registerAndLogin(t, handler, "other@example.com", "Other")
	admin := registerAndLogin(t, handler, "practice-admin@example.com", "Practice Admin")
	ctx := context.Background()
	const (
		zone      = "84000000-0000-4000-8000-000000000001"
		emptyZone = "84000000-0000-4000-8000-000000000002"
		placement = "84000000-0000-4000-8000-000000000003"
		lessonID  = "84000000-0000-4000-8000-000000000004"
		question  = "84000000-0000-4000-8000-000000000005"
	)
	if _, err := pool.Exec(ctx, `
		UPDATE users SET role='admin' WHERE email='practice-admin@example.com';
		INSERT INTO lesson_attempts (id,owner_id,kind,target_id,content_version,status,manifest,started_at,submitted_at)
		  SELECT '84000000-0000-4000-8000-000000000006',id,'lesson','84000000-0000-4000-8000-000000000007',1,'submitted','{}',now(),now()
		  FROM users WHERE email='qualified@example.com';
		INSERT INTO attempt_results (attempt_id,schema_version,total_count,correct_count,incorrect_answered_count,unanswered_count,payload)
		  VALUES ('84000000-0000-4000-8000-000000000006',1,1,1,0,0,'{}');
		INSERT INTO lesson_exp_awards (owner_id,lesson_id,attempt_id,amount,policy_version)
		  SELECT owner_id,target_id,id,200,'test' FROM lesson_attempts WHERE id='84000000-0000-4000-8000-000000000006';
		INSERT INTO game_maps (id,slug,title,asset_key,status) VALUES ('84000000-0000-4000-8000-000000000008','practice-night-city','Practice Night City','night-city','published');
		INSERT INTO map_locations (id,map_id,slug,title,kind,toeic_part,x,y,position,status) VALUES
		  ('`+zone+`','84000000-0000-4000-8000-000000000008','grammar','Grammar','training',5,0,0,1,'published'),
		  ('`+emptyZone+`','84000000-0000-4000-8000-000000000008','photos','Photos','training',1,0,0,2,'published');
		INSERT INTO lessons (id,slug,title,toeic_part,skill,status,created_by,published_at)
		  SELECT '`+lessonID+`','generated-grammar','Generated Grammar',5,'reading','published',id,now() FROM users WHERE email='practice-admin@example.com';
		INSERT INTO questions (id,lesson_id,prompt,position,explanation) VALUES ('`+question+`','`+lessonID+`','Fixture question',1,'Fixture answer');
		INSERT INTO lesson_placements (id,location_id,lesson_id,position,status) VALUES ('`+placement+`','`+zone+`','`+lessonID+`',1,'published');
		INSERT INTO practice_set_series (id,location_id,target_level,set_key,lesson_id,placement_id)
		  VALUES ('84000000-0000-4000-8000-000000000009','`+zone+`',2,'grammar','`+lessonID+`','`+placement+`');
		INSERT INTO practice_map_policies (map_id,version,alpha_hundredths,active)
		  VALUES ('84000000-0000-4000-8000-000000000008',1,5000,true);
		INSERT INTO practice_set_blueprints (id,location_id,target_level,set_key,version,title,knowledge_tags,min_items,max_items,active)
		  VALUES ('84000000-0000-4000-8000-000000000010','`+zone+`',2,'grammar',1,'Grammar',ARRAY['main-idea'],1,1,true);
		INSERT INTO practice_set_revisions (series_id,revision,status,created_by,blueprint_id,map_id,policy_version,alpha_hundredths,item_count,difficulty_hundredths,groups)
		  SELECT '84000000-0000-4000-8000-000000000009',1,'published',id,'84000000-0000-4000-8000-000000000010',
		  '84000000-0000-4000-8000-000000000008',1,5000,1,25000,'[{}]' FROM users WHERE email='practice-admin@example.com';`); err != nil {
		t.Fatal(err)
	}
	group := testsupport.PracticeGroup(5)
	group.ID = "84000000-0000-4000-8000-000000000011"
	group.Questions[0].ID = question
	group.Questions[0].GroupID = group.ID
	payload, err := persistence.EncodeLesson(attempts.Lesson{VersionRef: attempts.VersionRef{ID: lessonID, Version: 1}, Title: "Generated Grammar", Published: true, Groups: []attempts.Group{group}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO fg04_lesson_manifests (lesson_id,content_version,payload) VALUES ($1,1,$2)`, lessonID, payload); err != nil {
		t.Fatal(err)
	}

	path := func(location string) string { return "/api/v1/map-locations/" + location + "/practice-sets" }
	check := func(method, url, body string, cookie *http.Cookie, status int) string {
		t.Helper()
		var cookies []*http.Cookie
		if cookie != nil {
			cookies = append(cookies, cookie)
		}
		res := apiRequest(handler, method, url, body, "", cookies...)
		if res.Code != status {
			t.Fatalf("%s %s = %d %s; want %d", method, url, res.Code, res.Body.String(), status)
		}
		return res.Body.String()
	}
	if _, err := pool.Exec(ctx, `UPDATE game_maps SET required_level=3 WHERE slug='practice-night-city'`); err != nil {
		t.Fatal(err)
	}
	check("GET", path(zone), "", qualified, 403)
	check("POST", path(zone)+"/"+placement+"/attempts", "{}", qualified, 403)
	check("GET", "/api/v1/maps/practice-night-city/training-zones/5", "", qualified, 403)
	if _, err := pool.Exec(ctx, `UPDATE game_maps SET required_level=1 WHERE slug='practice-night-city'`); err != nil {
		t.Fatal(err)
	}
	check("GET", path(zone), "", nil, 401)
	check("GET", path(zone), "", admin, 403)
	binding := check("GET", "/api/v1/maps/practice-night-city/training-zones/5", "", qualified, 200)
	if !strings.Contains(binding, zone) {
		t.Fatalf("map sector did not resolve its zone: %s", binding)
	}
	list := check("GET", path(zone), "", qualified, 200)
	if !strings.Contains(list, placement) {
		t.Fatalf("eligible placement absent: %s", list)
	}
	for _, url := range []string{path(zone), path(emptyZone)} {
		if got := check("GET", url, "", other, 200); !strings.Contains(got, `"data":[]`) {
			t.Fatalf("unexpected placements: %s", got)
		}
	}
	for _, url := range []string{
		"/api/v1/world/sectors/5/activities",
		"/api/v1/world/sectors/5/activities?locationId=" + zone,
		"/api/v1/world/sectors/5/activities?locationId=" + emptyZone,
	} {
		if got := check("GET", url, "", other, 200); strings.Contains(got, lessonID) {
			t.Fatalf("generated set in regular activity list: %s", got)
		}
	}
	check("GET", "/api/v1/world/sectors/5/activities?locationId=invalid", "", other, 422)
	if got := check("GET", "/api/v1/lessons?toeicPart=5", "", qualified, 200); strings.Contains(got, lessonID) {
		t.Fatalf("generated set in unscoped list: %s", got)
	}
	if got := check("GET", "/api/v1/progress/me/recommendations", "", other, 200); strings.Contains(got, lessonID) {
		t.Fatalf("generated set in unscoped recommendations: %s", got)
	}
	check("GET", "/api/v1/lessons/"+lessonID, "", qualified, 404)
	check("POST", "/api/v1/lessons/"+lessonID+"/attempts", "{}", qualified, 404)
	check("GET", "/api/v1/lessons/"+lessonID+"/preflight", "", qualified, 404)
	check("POST", "/api/v1/lessons/"+lessonID+"/prepared-attempts",
		`{"targetId":"`+lessonID+`","version":1,"placementId":"`+placement+`"}`, qualified, 404)
	check("POST", "/api/v1/diagnostics/sample/attempts", `{"listeningLessonId":"`+lessonID+`","readingLessonId":"`+lessonID+`"}`, qualified, 404)
	check("GET", path(emptyZone)+"/"+placement, "", qualified, 404)
	check("POST", path(zone)+"/"+placement+"/attempts", "{}", other, 404)
	detail := check("GET", path(zone)+"/"+placement, "", qualified, 200)
	preflightPath := path(zone) + "/" + placement + "/preflight"
	startPath := path(zone) + "/" + placement + "/prepared-attempts"
	preparedBody := `{"targetId":"` + lessonID + `","version":1}`
	check("GET", preflightPath, "", nil, 401)
	check("GET", preflightPath, "", admin, 403)
	check("GET", preflightPath, "", other, 404)
	check("GET", path(emptyZone)+"/"+placement+"/preflight", "", qualified, 404)
	check("POST", startPath, preparedBody, other, 404)
	check("POST", path(emptyZone)+"/"+placement+"/prepared-attempts", preparedBody, qualified, 404)
	check("POST", startPath, strings.Replace(preparedBody, `"version":1`, `"version":2`, 1), qualified, 409)
	preflight := check("GET", preflightPath, "", qualified, 200)
	if !strings.Contains(preflight, `"target":{"id":"`+lessonID+`","version":1,"kind":"lesson"}`) {
		t.Fatalf("misbound practice preflight: %s", preflight)
	}
	started := check("POST", startPath, preparedBody, qualified, 201)
	if !strings.Contains(started, `"practicePlacement":{"locationId":"`+zone+`","placementId":"`+placement+`"`) {
		t.Fatalf("scoped attempt did not retain the placement needed for a replay: %s", started)
	}
	for _, response := range []string{list, detail, preflight, started} {
		if strings.Contains(response, "correctOptionId") || strings.Contains(response, "difficultyHundredths") {
			t.Fatalf("protected metadata disclosed: %s", response)
		}
	}
	var result struct{ Data struct{ ID string } }
	if err := json.Unmarshal([]byte(started), &result); err != nil || result.Data.ID == "" {
		t.Fatalf("attempt ID missing: %s (%v)", started, err)
	}
	check("GET", "/api/v1/attempts/"+result.Data.ID, "", other, 404)
	check("GET", "/api/v1/attempts/"+result.Data.ID, "", qualified, 200)
	if _, err := pool.Exec(ctx, `UPDATE lesson_placements SET required_level=3 WHERE id=$1`, placement); err != nil {
		t.Fatal(err)
	}
	check("POST", path(zone)+"/"+placement+"/attempts", "{}", qualified, 404)
	check("GET", preflightPath, "", qualified, 404)
	check("POST", startPath, preparedBody, qualified, 404)
}
