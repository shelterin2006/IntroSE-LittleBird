package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	"littlebird/server/app"
	"littlebird/server/modules/content"
	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/grading"
	"littlebird/server/modules/lessons/persistence"
	lessonpostgres "littlebird/server/modules/lessons/persistence/postgres"
)

func TestMockExamPostgresLifecycle(t *testing.T) {
	t.Setenv("BIRDIE_ENABLED", "false")
	pool := apiDatabase(t)
	ctx := context.Background()
	audio, err := content.NewAudioPolicy("")
	if err != nil {
		t.Fatal(err)
	}
	h := newAPIHandler(pool, app.Config{Auth: authConfigForTest()}, func(h http.Handler) http.Handler { return h }, nil, audio, nil, nil, nil)
	a := registerAndLogin(t, h, "mock-a@example.test", "Mock Learner A")
	b := registerAndLogin(t, h, "mock-b@example.test", "Mock Learner B")
	insertID := func(query string, args ...any) string {
		t.Helper()
		var id string
		if err := pool.QueryRow(ctx, query, args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	admin := insertID(`INSERT INTO users(email,password_hash,role) VALUES ('mock-admin@example.test','fixture','admin') RETURNING id::text`)
	lesson := insertID(`INSERT INTO lessons(slug,title,toeic_part,skill,created_by) VALUES ('mock-fixture','Fixture',5,'reading',$1) RETURNING id::text`, admin)
	form := insertID(`INSERT INTO assessment_forms(slug,title,version,kind,status,created_by,published_at) VALUES ('mock-partial','A Partial Set',1,'mock_partial','published',$1,now()) RETURNING id::text`, admin)
	exec(`INSERT INTO assessment_forms(slug,title,version,kind,status,created_by,published_at) VALUES ('not-mock','PLACEMENT CONTROL',1,'nexus_checkpoint','published',$1,now())`, admin)
	group := attempts.Group{VersionRef: attempts.VersionRef{ID: "452f6296-f8b3-402d-a725-3ce5d7b01001", Version: 1}, Position: 1, ToeicPart: 5, Format: attempts.FormatSentenceCompletion}
	for i := 1; i <= 2; i++ {
		question := insertID(`INSERT INTO questions(lesson_id,prompt,position,explanation) VALUES ($1,'Prompt',$2,'Stored static hint') RETURNING id::text`, lesson, i)
		key := insertID(`INSERT INTO question_options(question_id,label,text) VALUES ($1,'A','One') RETURNING id::text`, question)
		other := insertID(`INSERT INTO question_options(question_id,label,text) VALUES ($1,'B','Two') RETURNING id::text`, question)
		group.Questions = append(group.Questions, attempts.Question{VersionRef: attempts.VersionRef{ID: question, Version: 1}, GroupID: group.ID, Position: i, Skill: attempts.SkillReading, ToeicPart: 5, Prompt: "Prompt", CorrectOptionID: key, Explanation: "Stored static hint", Options: []attempts.Option{{ID: key, Label: "A", Text: "One"}, {ID: other, Label: "B", Text: "Two"}}})
	}
	raw, err := persistence.EncodeManifest(attempts.Manifest{Kind: attempts.AttemptTest, Target: attempts.VersionRef{ID: form, Version: 1}, Groups: []attempts.Group{group}})
	if err != nil {
		t.Fatal(err)
	}
	exec(`INSERT INTO assessment_manifests(form_id,schema_version,payload,content_hash) VALUES ($1,1,$2::jsonb || '{"timePolicy":{"limitSeconds":180}}'::jsonb,'test')`, form, string(raw))
	fullID := insertID(`INSERT INTO assessment_forms(slug,title,version,kind,status,created_by,published_at) VALUES ('mock-full','A Full Set',1,'mock_full','published',$1,now()) RETURNING id::text`, admin)
	full := attempts.Manifest{Kind: attempts.AttemptTest, Target: attempts.VersionRef{ID: fullID, Version: 1}}
	for part, count := range []int{6, 25, 39, 30, 30, 16, 54} {
		skill := attempts.SkillListening
		if part >= 4 {
			skill = attempts.SkillReading
		}
		g := attempts.Group{VersionRef: attempts.VersionRef{ID: fmt.Sprintf("452f6296-f8b3-402d-a725-0000000000%02d", part+1), Version: 1}, Position: part + 1, ToeicPart: part + 1}
		for i := 1; i <= count; i++ {
			question := insertID(`INSERT INTO questions(lesson_id,prompt,position,explanation) VALUES ($1,'Prompt',$2,'Static review') RETURNING id::text`, lesson, (part+1)*100+i)
			key := insertID(`INSERT INTO question_options(question_id,label,text) VALUES ($1,'A','One') RETURNING id::text`, question)
			g.Questions = append(g.Questions, attempts.Question{VersionRef: attempts.VersionRef{ID: question, Version: 1}, Position: i, GroupID: g.ID, Skill: skill, ToeicPart: part + 1, CorrectOptionID: key, Options: []attempts.Option{{ID: key, Label: "A", Text: "One"}}})
		}
		full.Groups = append(full.Groups, g)
	}
	fullRaw, err := persistence.EncodeManifest(full)
	if err != nil {
		t.Fatal(err)
	}
	table := make([]int, 101)
	for i := range table {
		table[i] = 5
	}
	policy := map[string]any{"timePolicy": attempts.MockPolicy{LimitSeconds: 7200, ScoringVersion: "fixture-v1", Scores: map[attempts.Skill][]int{attempts.SkillListening: table, attempts.SkillReading: table}}}
	exec(`INSERT INTO assessment_manifests(form_id,schema_version,payload,content_hash) VALUES ($1,1,$2::jsonb || $3::jsonb,'test-full')`, fullID, string(fullRaw), policy)

	const base = "/api/v1/mock-exams"
	call := func(method, path, body string, cookie *http.Cookie, status int) string {
		t.Helper()
		res := apiRequest(h, method, path, body, "", cookie)
		if res.Code != status {
			t.Fatalf("%s %s: expected %d; got %d %s", method, path, status, res.Code, res.Body.String())
		}
		return res.Body.String()
	}
	lobby := call("GET", base, "", a, 200)
	if !strings.Contains(lobby, `"questionCount":2`) || !strings.Contains(lobby, `"questionCount":200`) || strings.Contains(lobby, "PLACEMENT CONTROL") || !strings.Contains(lobby, `"unlocked":false`) {
		t.Fatal(lobby)
	}
	locked := call("POST", base+"/"+form+"/attempts", "", a, 403)
	if !strings.Contains(locked, `"MOCK_LOCKED"`) {
		t.Fatal(locked)
	}
	grantLevel10 := func(email, attemptID string) {
		t.Helper()
		exec(`INSERT INTO lesson_attempts (id,owner_id,kind,target_id,content_version,status,manifest,started_at,submitted_at)
			SELECT $1,id,'lesson',$2,1,'submitted','{}',now(),now() FROM users WHERE email=$3`, attemptID, lesson, email)
		exec(`INSERT INTO attempt_results (attempt_id,schema_version,total_count,correct_count,incorrect_answered_count,unanswered_count,payload)
			VALUES ($1,1,1,1,0,0,'{}')`, attemptID)
		exec(`INSERT INTO lesson_exp_awards (owner_id,lesson_id,attempt_id,amount,policy_version)
			SELECT owner_id,target_id,id,$2,'test' FROM lesson_attempts WHERE id=$1`, attemptID, attempts.ExperienceToNightCityLegend)
	}
	grantLevel10("mock-a@example.test", "85000000-0000-4000-8000-000000000001")
	grantLevel10("mock-b@example.test", "85000000-0000-4000-8000-000000000002")
	unlockedLobby := call("GET", base, "", a, 200)
	if !strings.Contains(unlockedLobby, `"unlocked":true`) {
		t.Fatal(unlockedLobby)
	}
	start := call("POST", base+"/"+form+"/attempts", "", a, 201)
	for _, secret := range []string{"correctOptionId", "Stored static hint", "questionSecrets"} {
		if strings.Contains(start, secret) {
			t.Fatal("leak: " + secret)
		}
	}
	var envelope struct {
		Data struct{ ID, DeadlineAt string }
	}
	if err := json.Unmarshal([]byte(start), &envelope); err != nil {
		t.Fatal(err)
	}
	id := envelope.Data.ID
	path := base + "/attempts/" + id
	resumed := call("POST", base+"/"+form+"/attempts", "", a, 200)
	if !strings.Contains(resumed, id) || !strings.Contains(resumed, envelope.Data.DeadlineAt) {
		t.Fatal(resumed)
	}
	call("GET", path+"/result", "", a, 409)
	call("GET", path, "", b, 404)
	call("GET", path+"/result", "", b, 404)
	call("POST", path+"/birdie", fmt.Sprintf(`{"questionId":%q}`, group.Questions[0].ID), a, 409)
	call("POST", "/api/v1/attempts/"+id+"/submit", "", a, 404)
	call("PATCH", path+"/answers", `{"position":1}`, b, 404)
	q := group.Questions[0]
	answer := fmt.Sprintf(`{"answer":{"questionId":%q,"selectedOptionId":%q},"position":1}`, q.ID, q.CorrectOptionID)
	call("PATCH", path+"/answers", answer, a, 200)
	restored := call("GET", path, "", a, 200)
	if !strings.Contains(restored, `"position":1`) || !strings.Contains(restored, q.CorrectOptionID) {
		t.Fatal(restored)
	}
	call("POST", path+"/submit", `{"unanswered":[1,2]}`, a, 409)
	exec(`UPDATE assessment_forms SET status='archived' WHERE id=$1`, form)
	exec(`UPDATE assessment_attempt_details SET deadline_at=clock_timestamp()-interval '1 second' WHERE attempt_id=$1`, id)
	if err := attempts.NewService(lessonpostgres.NewStore(pool), lessonpostgres.UUIDGenerator{}, lessonpostgres.Clock{}, attempts.WithGrader(grading.Grade), attempts.WithMockEstimator(grading.EstimateMock)).ExpireMocks(ctx); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Go(func() {
			res := apiRequest(h, "POST", path+"/submit", `{"expiry":true}`, "", a)
			if res.Code != 200 {
				t.Errorf("retry: %d %s", res.Code, res.Body.String())
			}
		})
	}
	wg.Wait()
	result := call("GET", path+"/result", "", a, 200)
	for _, want := range []string{`"correctCount":1`, `"unansweredCount":1`, `"accuracy":50`, `"status":"unavailable"`, "Stored static hint"} {
		if !strings.Contains(result, want) {
			t.Fatalf("missing %s in %s", want, result)
		}
	}
	call("POST", path+"/birdie", fmt.Sprintf(`{"questionId":%q}`, q.ID), a, 503)
	call("PATCH", path+"/answers", strings.Replace(answer, q.CorrectOptionID, q.Options[1].ID, 1), a, 200)
	var summaries int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM assessment_score_summaries WHERE attempt_id=$1`, id).Scan(&summaries); err != nil || summaries != 1 {
		t.Fatalf("summaries=%d err=%v", summaries, err)
	}
	if after := call("GET", path+"/result", "", a, 200); after != result {
		t.Fatal("late answer changed result")
	}

	// Verify wired Birdie runtime: post-submission mock Birdie works (200) while active mocks block /api/birdie/*.
	providerCalls := configureBirdieTestProvider(t)
	wired := newAPIHandler(pool, app.Config{Auth: authConfigForTest()}, func(h http.Handler) http.Handler { return h }, nil, audio, nil, nil, nil)
	wiredRes := apiRequest(wired, "POST", path+"/birdie", fmt.Sprintf(`{"questionId":%q}`, q.ID), "", a)
	if wiredRes.Code != 200 || !strings.Contains(wiredRes.Body.String(), `"explanation":"Fixture answer"`) {
		t.Fatalf("wired mock birdie: expected 200 with Fixture answer, got %d %s", wiredRes.Code, wiredRes.Body.String())
	}
	if providerCalls.Load() != 1 {
		t.Fatalf("expected 1 provider call for wired mock explanation, got %d", providerCalls.Load())
	}

	fullStart := call("POST", base+"/"+fullID+"/attempts", "", b, 201)
	if err := json.Unmarshal([]byte(fullStart), &envelope); err != nil {
		t.Fatal(err)
	}
	// While learner b has an active in_progress mock, general Birdie endpoints must return 403 ASSESSMENT_ACTIVE.
	callsBeforeBlock := providerCalls.Load()
	blockedAvail := apiRequest(wired, "GET", "/api/birdie/availability", "", "", b)
	if blockedAvail.Code != 403 || !strings.Contains(blockedAvail.Body.String(), `"ASSESSMENT_ACTIVE"`) {
		t.Fatalf("availability during active mock: got %d %s", blockedAvail.Code, blockedAvail.Body.String())
	}
	blockedChat := apiRequest(wired, "POST", "/api/birdie/chat", `{"action":"EXPLAIN_WITH_SOURCES","context":{"type":"WORLD_MAP"},"message":"Explain however"}`, "http://example.com", b)
	if blockedChat.Code != 403 || !strings.Contains(blockedChat.Body.String(), `"ASSESSMENT_ACTIVE"`) {
		t.Fatalf("chat during active mock: got %d %s", blockedChat.Code, blockedChat.Body.String())
	}
	if providerCalls.Load() != callsBeforeBlock {
		t.Fatalf("active mock allowed provider calls: before=%d after=%d", callsBeforeBlock, providerCalls.Load())
	}

	fullPath := base + "/attempts/" + envelope.Data.ID
	allMissing := make([]int, 200)
	for i := range allMissing {
		allMissing[i] = i + 1
	}
	body, err := json.Marshal(map[string][]int{"unanswered": allMissing})
	if err != nil {
		t.Fatal(err)
	}
	call("POST", fullPath+"/submit", string(body), b, 200)
	afterSubmitAvail := apiRequest(wired, "GET", "/api/birdie/availability", "", "", b)
	if afterSubmitAvail.Code != 200 || !strings.Contains(afterSubmitAvail.Body.String(), `"available":true`) {
		t.Fatalf("availability after mock submit: got %d %s", afterSubmitAvail.Code, afterSubmitAvail.Body.String())
	}
	scored := call("GET", fullPath+"/result", "", b, 200)
	for _, want := range []string{`"status":"available"`, `"listening":5`, `"reading":5`, `"total":10`, `"qualifiesFullMock":true`} {
		if !strings.Contains(scored, want) {
			t.Errorf("missing %s in the full mock score", want)
		}
	}

}
