package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"littlebird/database/dev/fg07"
	"littlebird/server/app"
	"littlebird/server/internal/fg07devtest"
	"littlebird/server/modules/content"
	"littlebird/server/modules/lessons/attempts"
	questdev "littlebird/server/modules/quests/dev"
	"littlebird/server/shared/db"
)

func TestStagingQuestManagementLifecycle(t *testing.T) {
	pool := fg07devtest.OpenDatabase(t)
	ctx := t.Context()
	if _, err := db.ApplyMigrations(ctx, pool, fg07.Migrations, "migrations"); err != nil {
		t.Fatal(err)
	}
	audio, err := content.NewAudioPolicy("")
	if err != nil {
		t.Fatal(err)
	}

	const adminPath = "/api/v1/admin/quests"
	const learnerPath = "/api/v1/quests"
	const origin = "http://example.com"
	const first = "50000000-0000-4000-8000-000000000001"
	const second = "50000000-0000-4000-8000-000000000002"
	const prereq = "50000000-0000-4000-8000-000000000003"
	const missing = "50000000-0000-4000-8000-000000000004"
	const questID = "60000000-0000-4000-8000-000000000001"
	const questPath = adminPath + "/" + questID
	const checkpoint1 = learnerPath + "/" + questID + "/checkpoints/checkpoint-1/launch"
	const checkpoint2 = learnerPath + "/" + questID + "/checkpoints/checkpoint-2/launch"
	const launch = `{"action":"start","operationId":"start-first"}`
	const launchSecond = `{"action":"start","operationId":"start-second"}`
	const replay = `{"action":"replay","operationId":"replay-attempt"}`

	passThrough := func(next http.Handler) http.Handler { return next }
	options := app.Config{Auth: authConfigForTest(), QuestCatalog: true}
	handler := newAPIHandler(pool, options, passThrough, nil, audio, nil, nil, questdev.New(pool))
	owner := registerAndLogin(t, handler, "quest-authoring-owner@example.test", "Quest owner")
	other := registerAndLogin(t, handler, "quest-authoring-other@example.test", "Quest other")
	admin := registerAndLogin(t, handler, "quest-admin@example.test", "Quest admin")
	if _, err := pool.Exec(ctx, "UPDATE users SET role = 'admin' WHERE email = 'quest-admin@example.test'"); err != nil {
		t.Fatal(err)
	}

	firstLesson := seedQuestRouterLessons(t, pool, first)
	secondLesson := seedQuestRouterLessons(t, pool, second)
	prerequisite := seedQuestRouterLessons(t, pool, prereq)
	send := func(method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
		if cookie == nil {
			return apiRequest(handler, method, path, body, origin)
		}
		return apiRequest(handler, method, path, body, origin, cookie)
	}
	definition := func(prefix, title, checkpointLesson string) string {
		return fmt.Sprintf(`{%s,"title":%q,"rule":{"lessonId":%q,"minimumCorrectPercent":100},
			"checkpoints":[{"title":"Find the signal","lessonId":%q,"minimumCorrectPercent":100,"replayAllowed":true},
			{"title":"Send the report","lessonId":%q,"minimumCorrectPercent":100,"replayAllowed":false}],
			"rewardTitle":"Field badge"}`, prefix, title, prereq, first, checkpointLesson)
	}
	check := func(response *httptest.ResponseRecorder, fragments ...string) {
		t.Helper()
		for _, fragment := range fragments {
			if !strings.Contains(response.Body.String(), fragment) {
				t.Fatalf("missing %q in %s", fragment, response.Body)
			}
		}
	}
	checkNoRequirement := func(cookie *http.Cookie) {
		t.Helper()
		response := send(http.MethodGet, learnerPath+"/requirements", "", cookie)
		requirePrivateStatus(t, response, http.StatusOK)
		check(response, `"requirements":[]`)
	}
	checkCounts := func(quests, assignments, badges int) {
		t.Helper()
		var actualQuests, actualAssignments, actualBadges int
		err := pool.QueryRow(ctx, `SELECT
			(SELECT count(*) FROM fg07_dev.quests WHERE id = $1),
			(SELECT count(*) FROM fg07_dev.assignments WHERE quest_id = $1),
			(SELECT count(*) FROM fg07_dev.outcomes WHERE kind = 'reward' AND id = $1)`, questID).
			Scan(&actualQuests, &actualAssignments, &actualBadges)
		if err != nil || actualQuests != quests || actualAssignments != assignments || actualBadges != badges {
			t.Fatalf("quest/assignment/badge count = %d/%d/%d, want %d/%d/%d, error %v",
				actualQuests, actualAssignments, actualBadges, quests, assignments, badges, err)
		}
	}

	// Empty catalogs still offer the published lessons needed to create the first quest.
	catalog := send(http.MethodGet, adminPath+"/activation", "", admin)
	requirePrivateStatus(t, catalog, http.StatusOK)
	check(catalog, `"quests":[]`, prereq)
	create := definition(`"questId":"`+questID+`"`, "Local patrol", second)
	requirePrivateStatus(t, send(http.MethodPost, adminPath, create, nil), http.StatusUnauthorized)
	requirePrivateStatus(t, send(http.MethodPost, adminPath, create, owner), http.StatusForbidden)
	requirePrivateStatus(t, apiRequest(handler, http.MethodPost, adminPath, create, "https://other.example", admin), http.StatusForbidden)
	requireStatus(t, send(http.MethodPost, adminPath, definition(`"questId":"`+questID+`"`, "Invalid", missing), admin), http.StatusBadRequest)
	checkCounts(0, 0, 0)

	created := send(http.MethodPost, adminPath, create, admin)
	requirePrivateStatus(t, created, http.StatusCreated)
	check(created, questID, `"status":"draft"`, `"version":1`)
	requireStatus(t, send(http.MethodPost, adminPath, create, admin), http.StatusOK)
	requireStatus(t, send(http.MethodPost, adminPath, strings.Replace(create, "Local patrol", "Conflicting retry", 1), admin), http.StatusConflict)
	requireStatus(t, send(http.MethodPost, questPath+"/archive", `{"version":1}`, admin), http.StatusConflict)
	checkNoRequirement(owner)
	requireStatus(t, send(http.MethodPost, checkpoint1, launch, owner), http.StatusNotFound)
	checkCounts(1, 0, 0)

	// Concurrent editors can each see version one, but only one may commit it.
	var writes = make(chan *httptest.ResponseRecorder, 2)
	for range 2 {
		go func() {
			writes <- send(http.MethodPut, questPath, definition(`"version":1`, "Coastal patrol", second), admin)
		}()
	}
	codes := map[int]int{}
	for range 2 {
		response := <-writes
		codes[response.Code]++
	}
	if codes[http.StatusOK] != 1 || codes[http.StatusConflict] != 1 {
		t.Fatalf("concurrent draft writes: %v", codes)
	}
	catalog = send(http.MethodGet, adminPath+"/activation", "", admin)
	check(catalog, `"questTitle":"Coastal patrol"`, `"version":2`, `"rewardTitle":"Field badge"`)
	if _, err := pool.Exec(ctx, "UPDATE lessons SET status = 'archived' WHERE id = $1", second); err != nil {
		t.Fatal(err)
	}
	requireStatus(t, send(http.MethodPost, questPath+"/publish", `{"version":2}`, admin), http.StatusBadRequest)
	checkNoRequirement(owner)
	if _, err := pool.Exec(ctx, "UPDATE lessons SET status = 'published' WHERE id = $1", second); err != nil {
		t.Fatal(err)
	}
	requireStatus(t, send(http.MethodPost, questPath+"/publish", `{"version":1}`, admin), http.StatusConflict)
	requireStatus(t, send(http.MethodPost, questPath+"/publish", `{"version":2}`, owner), http.StatusForbidden)
	published := send(http.MethodPost, questPath+"/publish", `{"version":2}`, admin)
	requirePrivateStatus(t, published, http.StatusOK)
	check(published, `"status":"published"`, `"version":3`)
	publishedCatalog := send(http.MethodGet, adminPath+"/activation", "", admin)
	requirePrivateStatus(t, publishedCatalog, http.StatusOK)
	check(publishedCatalog, `"lesson":{`, `"title":"Quest router test lesson"`,
		`"slug":"quest-test-`+first+`"`, `"part":5`, `"version":1`)
	requireStatus(t, send(http.MethodPut, questPath, definition(`"version":3`, "Changed", second), admin), http.StatusConflict)
	requireStatus(t, send(http.MethodPost, questPath+"/publish", `{"version":3}`, admin), http.StatusConflict)
	check(send(http.MethodGet, learnerPath+"/requirements", "", owner), `"questTitle":"Coastal patrol"`, `"qualified":false`)

	attemptID := func(response *httptest.ResponseRecorder, status int) string {
		t.Helper()
		requireStatus(t, response, status)
		var payload struct {
			Data struct{ ID, AttemptID string }
		}
		if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
			t.Fatal(err)
		}
		if payload.Data.AttemptID != "" {
			return payload.Data.AttemptID
		}
		if payload.Data.ID == "" {
			t.Fatalf("missing attempt ID: %s", response.Body)
		}
		return payload.Data.ID
	}
	answer := func(cookie *http.Cookie, id string, lesson attempts.Lesson) {
		t.Helper()
		question := lesson.Groups[0].Questions[0]
		path := "/api/v1/attempts/" + id + "/answers/" + question.ID
		requireStatus(t, send(http.MethodPut, path, fmt.Sprintf(`{"selectedOptionId":%q}`, question.CorrectOptionID), cookie), http.StatusOK)
	}
	submitPrerequisite := func(cookie *http.Cookie, correct bool) {
		t.Helper()
		id := attemptID(send(http.MethodPost, "/api/v1/lessons/"+prereq+"/attempts", "", cookie), http.StatusCreated)
		if correct {
			answer(cookie, id, prerequisite)
		}
		requireStatus(t, send(http.MethodPost, "/api/v1/attempts/"+id+"/submit", "", cookie), http.StatusOK)
	}
	submitPrerequisite(owner, false)
	check(send(http.MethodGet, learnerPath+"/requirements", "", owner), `"qualified":false`, `"correctCount":0`)
	checkCounts(1, 0, 0)
	submitPrerequisite(owner, true)

	worker := questdev.New(pool)
	workerCtx, cancelWorker := context.WithCancel(ctx)
	workerDone := make(chan struct{})
	go func() {
		defer close(workerDone)
		worker.Run(workerCtx)
	}()
	t.Cleanup(func() { cancelWorker(); <-workerDone })
	// A fresh handler simulates a restart without losing any catalog state.
	handler = newAPIHandler(pool, options, passThrough, nil, audio, nil, nil, worker)
	eventually := func(cookie *http.Cookie, want func(questdev.Snapshot) bool) questdev.Snapshot {
		t.Helper()
		deadline := time.Now().Add(8 * time.Second)
		for {
			response := send(http.MethodGet, learnerPath, "", cookie)
			requirePrivateStatus(t, response, http.StatusOK)
			var payload struct{ Data questdev.Snapshot }
			if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
				t.Fatal(err)
			}
			if want(payload.Data) {
				return payload.Data
			}
			if time.Now().After(deadline) {
				t.Fatalf("quest did not reach expected state: %s", response.Body)
			}
			time.Sleep(40 * time.Millisecond)
		}
	}

	got := eventually(owner, func(s questdev.Snapshot) bool { return len(s.Quests) == 1 })
	if checkpoints := got.Quests[0].Checkpoints; len(checkpoints) != 2 || checkpoints[0].LessonID != first ||
		checkpoints[1].LessonID != second || checkpoints[1].Status != "locked" {
		t.Fatalf("wrong checkpoint order or initial lock: %+v", checkpoints)
	}
	requireStatus(t, send(http.MethodPost, checkpoint2, launchSecond, owner), http.StatusConflict)
	requireStatus(t, send(http.MethodPost, checkpoint1, launch, other), http.StatusNotFound)
	abandoned := attemptID(send(http.MethodPost, checkpoint1, launch, owner), http.StatusOK)
	answer(owner, abandoned, firstLesson)
	inProgress := eventually(owner, func(s questdev.Snapshot) bool {
		return s.Quests[0].Checkpoints[0].AbandonAttemptID == abandoned
	})
	abandonPath := learnerPath + "/attempts/" + abandoned + "/abandon"
	requirePrivateStatus(t, send(http.MethodPost, abandonPath, "", nil), http.StatusUnauthorized)
	requirePrivateStatus(t, send(http.MethodPost, abandonPath, "", other), http.StatusNotFound)
	requirePrivateStatus(t, send(http.MethodPost, abandonPath, "", owner), http.StatusOK)
	reopened := eventually(owner, func(s questdev.Snapshot) bool {
		checkpoint := s.Quests[0].Checkpoints[0]
		return checkpoint.Status == "available" && checkpoint.AbandonAttemptID == ""
	})
	requirePrivateStatus(t, send(http.MethodPost, abandonPath, "", owner), http.StatusOK)
	afterRetry := eventually(owner, func(questdev.Snapshot) bool { return true })
	if reopened.Revision <= inProgress.Revision || afterRetry.Revision != reopened.Revision {
		t.Fatalf("expected exactly one progress update from abandonment: %d → %d → %d",
			inProgress.Revision, reopened.Revision, afterRetry.Revision)
	}
	attemptPath := "/api/v1/attempts/" + abandoned
	requireStatus(t, send(http.MethodGet, attemptPath, "", owner), http.StatusNotFound)
	question := firstLesson.Groups[0].Questions[0]
	requireStatus(t, send(http.MethodPut, attemptPath+"/answers/"+question.ID,
		fmt.Sprintf(`{"selectedOptionId":%q}`, question.CorrectOptionID), owner), http.StatusNotFound)
	requireStatus(t, send(http.MethodPost, learnerPath+"/attempts/"+abandoned+"/submit", "", owner), http.StatusNotFound)
	requireStatus(t, send(http.MethodPost, checkpoint1, launch, owner), http.StatusConflict)
	const newLaunch = `{"action":"start","operationId":"start-first-again"}`
	bound := attemptID(send(http.MethodPost, checkpoint1, newLaunch, owner), http.StatusOK)
	if bound == abandoned {
		t.Fatal("starting again reused the abandoned attempt")
	}
	check(send(http.MethodGet, "/api/v1/attempts/"+bound, "", owner), `"answers":[]`)
	requireStatus(t, send(http.MethodGet, "/api/v1/attempts/"+bound, "", other), http.StatusNotFound)
	check(send(http.MethodPost, questPath+"/archive", `{"version":3}`, admin), `"status":"archived"`, `"version":4`)
	requireStatus(t, send(http.MethodPost, questPath+"/archive", `{"version":3}`, admin), http.StatusConflict)
	requireStatus(t, send(http.MethodPost, questPath+"/publish", `{"version":4}`, admin), http.StatusConflict)
	checkNoRequirement(other)
	submitPrerequisite(other, true)

	submitBound := func(id string, lesson attempts.Lesson) {
		t.Helper()
		answer(owner, id, lesson)
		path := learnerPath + "/attempts/" + id + "/submit"
		requireStatus(t, send(http.MethodPost, path, "", owner), http.StatusOK)
		requireStatus(t, send(http.MethodPost, path, "", owner), http.StatusOK)
	}
	submitBound(bound, firstLesson)
	requirePrivateStatus(t, send(http.MethodPost, learnerPath+"/attempts/"+bound+"/abandon", "", owner), http.StatusConflict)
	eventually(owner, func(s questdev.Snapshot) bool { return s.Quests[0].Checkpoints[1].Status == "available" })
	secondTry := attemptID(send(http.MethodPost, checkpoint2, launchSecond, owner), http.StatusOK)
	requirePrivateStatus(t, send(http.MethodPost, learnerPath+"/attempts/"+secondTry+"/abandon", "", owner), http.StatusOK)
	got = eventually(owner, func(s questdev.Snapshot) bool {
		checkpoints := s.Quests[0].Checkpoints
		return checkpoints[0].Status == "completed" && checkpoints[1].Status == "available"
	})
	const retrySecond = `{"action":"start","operationId":"retry-second"}`
	bound2 := attemptID(send(http.MethodPost, checkpoint2, retrySecond, owner), http.StatusOK)
	submitBound(bound2, secondLesson)
	got = eventually(owner, func(s questdev.Snapshot) bool { return len(s.Grants) == 1 })
	if got.Quests[0].Status != "completed" || got.Grants[0].Title != "Field badge" {
		t.Fatalf("archival lost quest completion or reward: %+v", got)
	}
	requireStatus(t, send(http.MethodPost, checkpoint2, replay, owner), http.StatusConflict)
	replayID := attemptID(send(http.MethodPost, checkpoint1, replay, owner), http.StatusOK)
	if replayID == bound {
		t.Fatal("replay reused the original attempt")
	}
	submitBound(replayID, firstLesson)
	eventually(owner, func(s questdev.Snapshot) bool {
		return s.Submission != nil && s.Submission.AttemptID == replayID &&
			s.Submission.Status == "confirmed_complete"
	})
	// Submission and abandonment serialize even when separate tabs act at once.
	const raceReplay = `{"action":"replay","operationId":"replay-race"}`
	raceID := attemptID(send(http.MethodPost, checkpoint1, raceReplay, owner), http.StatusOK)
	answer(owner, raceID, firstLesson)
	startRace := make(chan struct{})
	submissions := make(chan *httptest.ResponseRecorder, 1)
	abandonments := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		<-startRace
		submissions <- send(http.MethodPost, learnerPath+"/attempts/"+raceID+"/submit", "", owner)
	}()
	go func() {
		<-startRace
		abandonments <- send(http.MethodPost, learnerPath+"/attempts/"+raceID+"/abandon", "", owner)
	}()
	close(startRace)
	submitted, discarded := <-submissions, <-abandonments
	if submitted.Code == http.StatusOK {
		requirePrivateStatus(t, discarded, http.StatusConflict)
	} else {
		requirePrivateStatus(t, submitted, http.StatusNotFound)
		requirePrivateStatus(t, discarded, http.StatusOK)
	}
	afterRace := eventually(owner, func(s questdev.Snapshot) bool { return s.Quests[0].Status == "completed" })
	if len(afterRace.Grants) != 1 || afterRace.Grants[0].Title != "Field badge" {
		t.Fatalf("concurrent replay actions changed the saved reward: %+v", afterRace.Grants)
	}

	down, err := fg07.Migrations.ReadFile("migrations/9004_fg07_abandon_attempt.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, string(down)); err == nil || !strings.Contains(err.Error(), "would reopen abandoned quest attempts") {
		t.Fatalf("downgrade should guard abandoned attempts; got %v", err)
	}
	if err := questdev.CheckSchema(ctx, pool); err != nil {
		t.Fatal(err)
	}
	checkCounts(1, 1, 1)
	checkNoRequirement(other)
	eventually(other, func(s questdev.Snapshot) bool { return len(s.Quests) == 0 })
}

func TestStagingAdminManagesManuallySeededQuest(t *testing.T) {
	pool := fg07devtest.OpenDatabase(t)
	ctx := t.Context()
	if _, err := db.ApplyMigrations(ctx, pool, fg07.Migrations, "migrations"); err != nil {
		t.Fatal(err)
	}
	audio, err := content.NewAudioPolicy("")
	if err != nil {
		t.Fatal(err)
	}
	handler := newAPIHandler(pool, app.Config{Auth: authConfigForTest(), QuestCatalog: true},
		func(next http.Handler) http.Handler { return next }, nil, audio, nil, nil, questdev.New(pool))
	admin := registerAndLogin(t, handler, "quest-admin@example.test", "Quest admin")
	learner := registerAndLogin(t, handler, "legacy-quest-learner@example.test", "Legacy learner")
	if _, err := pool.Exec(ctx, "UPDATE users SET role = 'admin' WHERE email = 'quest-admin@example.test'"); err != nil {
		t.Fatal(err)
	}
	const prereq = "50000000-0000-4000-8000-000000000003"
	seedQuestRouterLessons(t, pool)
	seedQuestRouterLessons(t, pool, prereq)
	if err := questdev.Seed(ctx, pool, []string{"legacy-quest-learner@example.test"}); err != nil {
		t.Fatal(err)
	}
	const origin = "http://example.com"
	const editor = "/api/v1/admin/quests/activation"
	catalog := apiRequest(handler, http.MethodGet, editor, "", origin, admin)
	requirePrivateStatus(t, catalog, http.StatusOK)
	if !strings.Contains(catalog.Body.String(), `"questId":"dev-starter"`) || !strings.Contains(catalog.Body.String(), `"rule":null`) {
		t.Fatalf("missing manually seeded quest: %s", catalog.Body)
	}
	rule := fmt.Sprintf(`{"questId":"dev-starter","rule":{"lessonId":%q,"minimumCorrectPercent":0},"expected":null,"expectedVersion":1}`, prereq)
	requireStatus(t, apiRequest(handler, http.MethodPut, editor, rule, origin, admin), http.StatusOK)
	requireStatus(t, apiRequest(handler, http.MethodPut, editor, rule, origin, admin), http.StatusConflict)
	requireStatus(t, apiRequest(handler, http.MethodPost, "/api/v1/admin/quests/dev-starter/archive",
		`{"version":2}`, origin, admin), http.StatusOK)
	view := apiRequest(handler, http.MethodGet, "/api/v1/quests", "", origin, learner)
	requireStatus(t, view, http.StatusOK)
	if !strings.Contains(view.Body.String(), `"id":"dev-starter"`) || !strings.Contains(view.Body.String(), `"id":"dev-first-briefing"`) {
		t.Fatalf("legacy learner lost their assignment: %s", view.Body)
	}
}
