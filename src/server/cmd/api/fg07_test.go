package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/database/dev/fg07"
	"littlebird/server/app"
	"littlebird/server/internal/fg07devtest"
	"littlebird/server/modules/content"
	"littlebird/server/modules/lessons/attempts"
	lessonpersistence "littlebird/server/modules/lessons/persistence"
	lessonpostgres "littlebird/server/modules/lessons/persistence/postgres"
	"littlebird/server/modules/lessons/testsupport"
	questdev "littlebird/server/modules/quests/dev"
	"littlebird/server/shared/db"
)

func TestDevelopmentQuestRouterUsesRealSessionAndProtectsBoundAttempts(t *testing.T) {
	pool := fg07devtest.OpenDatabase(t)
	ctx := context.Background()
	options := app.Config{Auth: authConfigForTest()}
	audio, err := content.NewAudioPolicy("")
	if err != nil {
		t.Fatal(err)
	}
	passThrough := func(next http.Handler) http.Handler { return next }
	const collection = "/api/v1/quests"
	const devCollection = "/api/v1/dev/fg07/v0/quests"
	if _, err := configureQuest(ctx, pool, false, true); err == nil {
		t.Fatal("configured Quest development without its schema")
	}
	ordinary := newAPIHandler(pool, options, passThrough, nil, audio, nil, nil, nil)
	owner := registerAndLogin(t, ordinary, "quest-owner@example.test", "Quest owner")
	foreign := registerAndLogin(t, ordinary, "quest-foreign@example.test", "Quest foreign learner")
	admin := registerAndLogin(t, ordinary, "quest-admin@example.test", "Quest admin")
	requireStatus(t, apiRequest(ordinary, http.MethodGet, collection, "", "", owner), http.StatusNotFound)
	if _, err := pool.Exec(ctx, "UPDATE users SET role = 'admin' WHERE email = 'quest-admin@example.test'"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ApplyMigrations(ctx, pool, fg07.Migrations, "migrations"); err != nil {
		t.Fatal(err)
	}
	lesson := seedQuestRouterLessons(t, pool)
	if err := questdev.Seed(ctx, pool, []string{"quest-owner@example.test"}); err != nil {
		t.Fatal(err)
	}
	providerCalls := configureBirdieTestProvider(t)
	t.Setenv("BIRDIE_RAG_ENABLED", "true")
	question := lesson.Groups[0].Questions[0]
	t.Setenv("BIRDIE_APPROVED_QUESTIONS", fmt.Sprintf("%s@%d", question.ID, question.Version))
	quest, err := configureQuest(ctx, pool, false, true)
	if err != nil {
		t.Fatal(err)
	}
	handler := newAPIHandler(pool, options, passThrough, nil, audio, nil, nil, quest)
	requirePrivateStatus(t, apiRequest(handler, http.MethodGet, devCollection, "", "", owner), http.StatusOK)
	requireStatus(t, apiRequest(handler, http.MethodGet, collection, "", "", owner), http.StatusNotFound)
	if strings.Contains(apiRequest(handler, http.MethodGet, "/api/v1/health", "", "").Body.String(), "questContract") {
		t.Fatal("the local dev opt-in advertised the packaged QA route")
	}
	options.QuestCatalog = true
	handler = newAPIHandler(pool, options, passThrough, nil, audio, nil, nil, quest)
	requireStatus(t, apiRequest(handler, http.MethodGet, devCollection, "", "", owner), http.StatusNotFound)
	health := apiRequest(handler, http.MethodGet, "/api/v1/health", "", "")
	requireStatus(t, health, http.StatusOK)
	if health.Header().Get("Cache-Control") != "no-store" ||
		!strings.Contains(health.Body.String(), `"questContract":"fg07-dev/v0"`) {
		t.Fatal("QA runtime did not advertise its active Quest contract")
	}
	requirePrivateStatus(t, apiRequest(handler, http.MethodGet, collection, "", ""), http.StatusUnauthorized)
	requireStatus(t, apiRequest(handler, http.MethodGet, collection, "", "", admin), http.StatusForbidden)
	requirePrivateStatus(t, apiRequest(handler, http.MethodGet, collection, "", "", owner), http.StatusOK)
	const launch = collection + "/dev-starter/checkpoints/dev-first-briefing/launch"
	const launchBody = `{"action":"start","operationId":"router-start"}`
	requirePrivateStatus(t, apiRequest(handler, http.MethodPost, launch, launchBody, "https://other.example", owner), http.StatusForbidden)
	requireStatus(t, apiRequest(handler, http.MethodPost, launch, launchBody, "http://example.com", foreign), http.StatusNotFound)
	bound := apiRequest(handler, http.MethodPost, launch, launchBody, "http://example.com", owner)
	requireStatus(t, bound, http.StatusOK)
	var launched struct {
		Data attempts.QuestContext `json:"data"`
	}
	if err := json.Unmarshal(bound.Body.Bytes(), &launched); err != nil || launched.Data.AttemptID == "" {
		t.Fatalf("bad launch result: %s (%v)", bound.Body, err)
	}
	attemptPath := "/api/v1/attempts/" + launched.Data.AttemptID
	birdieAvailability := apiRequest(handler, http.MethodGet, "/api/birdie/availability", "", "", owner)
	requireStatus(t, birdieAvailability, http.StatusOK)
	if !strings.Contains(birdieAvailability.Body.String(), `"available":true`) {
		t.Fatal("Birdie should remain available outside the active quest page")
	}
	read := apiRequest(handler, http.MethodGet, attemptPath, "", "", owner)
	requireStatus(t, read, http.StatusOK)
	var activity struct {
		Data struct {
			QuestContext *attempts.QuestContext `json:"questContext"`
		} `json:"data"`
	}
	if err := json.Unmarshal(read.Body.Bytes(), &activity); err != nil || activity.Data.QuestContext == nil || *activity.Data.QuestContext != launched.Data {
		t.Fatalf("authoritative activity context missing: %s (%v)", read.Body, err)
	}
	requireStatus(t, apiRequest(handler, http.MethodGet, attemptPath, "", "", foreign), http.StatusNotFound)
	requireStatus(t, apiRequest(handler, http.MethodPost, attemptPath+"/submit", "", "http://example.com", owner), http.StatusNotFound)
	boundSubmit := collection + "/attempts/" + launched.Data.AttemptID + "/submit"
	requireStatus(t, apiRequest(handler, http.MethodPost, boundSubmit, "", "http://example.com", foreign), http.StatusNotFound)
	requireStatus(t, apiRequest(handler, http.MethodGet, collection+"?attemptId="+launched.Data.AttemptID, "", "", foreign), http.StatusNotFound)
	var intents int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM fg07_dev.intents").Scan(&intents); err != nil || intents != 0 {
		t.Fatalf("rejected request changed intents: count=%d err=%v", intents, err)
	}
	answerPath := attemptPath + "/answers/" + question.ID
	answerBody := `{"selectedOptionId":"` + question.CorrectOptionID + `"}`
	requireStatus(t, apiRequest(handler, http.MethodPut, answerPath, answerBody, "http://example.com", foreign), http.StatusNotFound)
	requireStatus(t, apiRequest(handler, http.MethodPut, answerPath, answerBody, "http://example.com", owner), http.StatusOK)
	submit := apiRequest(handler, http.MethodPost, boundSubmit, "", "http://example.com", owner)
	requireStatus(t, submit, http.StatusOK)
	if !strings.Contains(submit.Body.String(), `"status":"submitted"`) {
		t.Fatalf("expected scoped FG04 result: %s", submit.Body)
	}
	requireStatus(t, apiRequest(handler, http.MethodPut, answerPath, answerBody, "http://example.com", owner), http.StatusConflict)
	questReview := fmt.Sprintf(`{"action":"EXPLAIN_WITH_SOURCES","context":{"type":"QUESTION_REVIEW","attemptId":%q,"id":%q},"message":"Please explain the answer."}`, launched.Data.AttemptID, question.ID)
	response := apiRequest(handler, http.MethodPost, "/api/birdie/chat", questReview, "http://example.com", owner)
	requireStatus(t, response, http.StatusNotFound)
	if !strings.Contains(response.Body.String(), "CONTEXT_NOT_FOUND") || providerCalls.Load() != 0 {
		t.Fatal("Birdie consulted the provider about a Quest-bound answer review")
	}

	start := apiRequest(handler, http.MethodPost, "/api/v1/lessons/"+lesson.ID+"/attempts", "", "http://example.com", owner)
	requireStatus(t, start, http.StatusCreated)
	var standalone struct{ Data attempts.Attempt }
	if err := json.Unmarshal(start.Body.Bytes(), &standalone); err != nil || standalone.Data.ID == "" || standalone.Data.QuestContext != nil {
		t.Fatalf("standalone start changed: %s (%v)", start.Body, err)
	}
	requireStatus(t, apiRequest(handler, http.MethodPost, "/api/v1/attempts/"+standalone.Data.ID+"/submit", "", "http://example.com", owner), http.StatusOK)
	paused, err := configureQuest(ctx, pool, false, false)
	if err != nil || paused == nil {
		t.Fatalf("disabling Quest lost the guard for existing bindings: %v", err)
	}
	options.QuestCatalog, options.QuestPaused = false, true
	pausedHandler := newAPIHandler(pool, options, passThrough, nil, audio, nil, nil, paused)
	requireStatus(t, apiRequest(pausedHandler, http.MethodGet, collection, "", "", owner), http.StatusNotFound)
	requireStatus(t, apiRequest(pausedHandler, http.MethodGet, attemptPath, "", "", owner), http.StatusNotFound)
	requireStatus(t, apiRequest(pausedHandler, http.MethodPost, attemptPath+"/submit", "", "http://example.com", owner), http.StatusNotFound)
	requireStatus(t, apiRequest(pausedHandler, http.MethodGet, "/api/v1/attempts/"+standalone.Data.ID, "", "", owner), http.StatusOK)
	if _, err := pool.Exec(ctx, "UPDATE sessions SET expires_at = now() WHERE user_id = (SELECT id FROM users WHERE email = 'quest-owner@example.test')"); err != nil {
		t.Fatal(err)
	}
	requireStatus(t, apiRequest(handler, http.MethodGet, collection, "", "", owner), http.StatusUnauthorized)
}

func requirePrivateStatus(t *testing.T, response *httptest.ResponseRecorder, want int) {
	t.Helper()
	requireStatus(t, response, want)
	if got := response.Header().Get("Cache-Control"); got != "private, no-store" {
		t.Fatalf("private Quest response returned Cache-Control %q", got)
	}
}

func requireStatus(t *testing.T, response *httptest.ResponseRecorder, want int) {
	t.Helper()
	if response.Code != want {
		t.Fatalf("status %d, want %d: %s", response.Code, want, response.Body)
	}
}

func seedQuestRouterLessons(t *testing.T, pool *pgxpool.Pool, lessonIDs ...string) attempts.Lesson {
	t.Helper()
	if len(lessonIDs) == 0 {
		lessonIDs = []string{"50000000-0000-4000-8000-000000000001", "50000000-0000-4000-8000-000000000002"}
	}
	ctx := context.Background()
	ids := lessonpostgres.UUIDGenerator{}
	lessons := make([]attempts.Lesson, 0, len(lessonIDs))
	for _, id := range lessonIDs {
		lesson := testsupport.ExpandedLesson()
		// Part 5 has one project-authored reading question with no media.
		group := lesson.Groups[5]
		group.ID, group.Position = ids.NewID(), 1
		question := &group.Questions[0]
		question.ID, question.GroupID = ids.NewID(), group.ID
		for index := range question.Options {
			question.Options[index].ID = ids.NewID()
		}
		question.CorrectOptionID = question.Options[0].ID
		lesson.ID, lesson.Groups = id, []attempts.Group{group}
		if _, err := pool.Exec(ctx, `INSERT INTO lessons (id, slug, title, toeic_part, skill, status, created_by)
			VALUES ($1, $2, 'Quest router test lesson', 5, 'reading', 'published',
				(SELECT id FROM users WHERE email = 'quest-admin@example.test'))`, id, "quest-test-"+id); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, "INSERT INTO questions (id, lesson_id, prompt, position, explanation) VALUES ($1, $2, $3, $4, $5)", question.ID, id, question.Prompt, question.Position, question.Explanation); err != nil {
			t.Fatal(err)
		}
		for _, option := range question.Options {
			if _, err := pool.Exec(ctx, "INSERT INTO question_options (id, question_id, label, text) VALUES ($1, $2, $3, $4)", option.ID, question.ID, option.Label, option.Text); err != nil {
				t.Fatal(err)
			}
		}
		payload, err := lessonpersistence.EncodeLesson(lesson)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, "INSERT INTO fg04_lesson_manifests (lesson_id, content_version, payload) VALUES ($1, 1, $2)", id, payload); err != nil {
			t.Fatal(err)
		}
		lessons = append(lessons, lesson)
	}
	return lessons[0]
}

func TestStagingQuestActivationEditorAndLearnerRequirements(t *testing.T) {
	pool := fg07devtest.OpenDatabase(t)
	ctx := t.Context()
	const adminPath = "/api/v1/admin/quests/activation"
	const learnerPath = "/api/v1/quests/requirements"
	const origin = "http://example.com"
	const first = "50000000-0000-4000-8000-000000000001"
	const second = "50000000-0000-4000-8000-000000000002"
	const initial = "50000000-0000-4000-8000-000000000003"
	const replacement = "50000000-0000-4000-8000-000000000004"
	audio, err := content.NewAudioPolicy("")
	if err != nil {
		t.Fatal(err)
	}
	options := app.Config{Auth: authConfigForTest(), QuestCatalog: true}
	passThrough := func(next http.Handler) http.Handler { return next }
	if _, err := db.ApplyMigrations(ctx, pool, fg07.Migrations, "migrations"); err != nil {
		t.Fatal(err)
	}
	handler := newAPIHandler(pool, options, passThrough, nil, audio, nil, nil, questdev.New(pool))
	learner := registerAndLogin(t, handler, "quest-rule-owner@example.test", "Quest learner")
	other := registerAndLogin(t, handler, "quest-rule-other@example.test", "Other learner")
	admin := registerAndLogin(t, handler, "quest-admin@example.test", "Quest admin")
	if _, err := pool.Exec(ctx, "UPDATE users SET role = 'admin' WHERE email = 'quest-admin@example.test'"); err != nil {
		t.Fatal(err)
	}
	requirePrivateStatus(t, apiRequest(handler, http.MethodGet, adminPath, "", ""), http.StatusUnauthorized)
	requirePrivateStatus(t, apiRequest(handler, http.MethodGet, adminPath, "", "", learner), http.StatusForbidden)
	requirePrivateStatus(t, apiRequest(handler, http.MethodGet, learnerPath, "", ""), http.StatusUnauthorized)
	requirePrivateStatus(t, apiRequest(handler, http.MethodGet, learnerPath, "", "", admin), http.StatusForbidden)
	checkBody := func(response *httptest.ResponseRecorder, contains, excludes []string) {
		t.Helper()
		requirePrivateStatus(t, response, http.StatusOK)
		for _, fragment := range contains {
			if !strings.Contains(response.Body.String(), fragment) {
				t.Fatalf("expected %q in %s", fragment, response.Body)
			}
		}
		for _, fragment := range excludes {
			if strings.Contains(response.Body.String(), fragment) {
				t.Fatalf("unexpected %q in %s", fragment, response.Body)
			}
		}
	}
	checkBody(apiRequest(handler, http.MethodGet, adminPath, "", "", admin), []string{`"quests":[]`, `"lessons":[]`}, nil)
	checkBody(apiRequest(handler, http.MethodGet, learnerPath, "", "", learner), []string{`"requirements":[]`}, nil)
	replacementLesson := seedQuestRouterLessons(t, pool, replacement, first, second, initial)
	if err := questdev.SeedAutomaticQuest(ctx, pool, [2]string{first, second}, questdev.ActivationRule{
		PrerequisiteLessonID: initial, MinimumCorrectPercent: 100,
	}); err != nil {
		t.Fatal(err)
	}
	checkBody(apiRequest(handler, http.MethodGet, adminPath, "", "", admin),
		[]string{initial, replacement, `"minimumCorrectPercent":100`, `"checkpointLessonIds":["` + first + `","` + second + `"]`}, nil)
	getRequirement := func(cookie *http.Cookie) *httptest.ResponseRecorder {
		t.Helper()
		return apiRequest(handler, http.MethodGet, learnerPath, "", "", cookie)
	}
	checkBody(getRequirement(learner), []string{initial, `"qualified":false`}, []string{"bestScore"})
	saveBody := func(lesson string, minimum int) string {
		return fmt.Sprintf(`{"questId":"dev-starter","rule":{"lessonId":%q,"minimumCorrectPercent":%d},"expected":{"lessonId":%q,"minimumCorrectPercent":100}}`, lesson, minimum, initial)
	}
	requireStatus(t, apiRequest(handler, http.MethodPut, adminPath, saveBody(replacement, 80), origin, learner), http.StatusForbidden)
	requireStatus(t, apiRequest(handler, http.MethodPut, adminPath, saveBody(replacement, 80), "https://other.example", admin), http.StatusForbidden)
	requireStatus(t, apiRequest(handler, http.MethodPut, adminPath, saveBody(first, 80), origin, admin), http.StatusBadRequest)
	requireStatus(t, apiRequest(handler, http.MethodPut, adminPath, saveBody(replacement, 101), origin, admin), http.StatusBadRequest)
	checkBody(apiRequest(handler, http.MethodPut, adminPath, saveBody(replacement, 80), origin, admin),
		[]string{replacement, `"minimumCorrectPercent":80`}, nil)
	requireStatus(t, apiRequest(handler, http.MethodPut, adminPath, saveBody(initial, 90), origin, admin), http.StatusConflict)
	checkBody(getRequirement(learner), []string{replacement, `"minimumCorrectPercent":80`}, []string{initial, "bestScore"})

	submitAttempt := func(correct bool) {
		t.Helper()
		start := apiRequest(handler, http.MethodPost, "/api/v1/lessons/"+replacement+"/attempts", "", origin, learner)
		requireStatus(t, start, http.StatusCreated)
		var launched struct{ Data attempts.Attempt }
		if err := json.Unmarshal(start.Body.Bytes(), &launched); err != nil || launched.Data.ID == "" {
			t.Fatalf("invalid attempt: %s (%v)", start.Body, err)
		}
		path := "/api/v1/attempts/" + launched.Data.ID
		if correct {
			question := replacementLesson.Groups[0].Questions[0]
			requireStatus(t, apiRequest(handler, http.MethodPut, path+"/answers/"+question.ID,
				fmt.Sprintf(`{"selectedOptionId":%q}`, question.CorrectOptionID), origin, learner), http.StatusOK)
		}
		requireStatus(t, apiRequest(handler, http.MethodPost, path+"/submit", "", origin, learner), http.StatusOK)
	}
	submitAttempt(false)
	checkBody(getRequirement(learner), []string{`"bestScore":{"correctCount":0,"totalCount":1}`, `"qualified":false`}, nil)
	submitAttempt(true)
	submitAttempt(false)
	checkBody(getRequirement(learner), []string{`"bestScore":{"correctCount":1,"totalCount":1}`, `"qualified":true`}, nil)
	checkBody(getRequirement(other), []string{`"qualified":false`}, []string{"bestScore"})

	// A later content change can make the lesson inaccessible. The response must not expose its identity.
	if _, err := pool.Exec(ctx, "UPDATE lessons SET status = 'archived' WHERE id = $1", replacement); err != nil {
		t.Fatal(err)
	}
	checkBody(getRequirement(other), []string{`"minimumCorrectPercent":80`}, []string{replacement, `"lesson":`})
	checkBody(apiRequest(handler, http.MethodGet, adminPath, "", "", admin),
		[]string{replacement, initial}, []string{`"id":"` + replacement + `"`})

	if err := questdev.Seed(ctx, pool, []string{"quest-rule-owner@example.test"}); err != nil {
		t.Fatal(err)
	}
	checkBody(getRequirement(learner), []string{`"assignedQuestIds":["dev-starter"]`, `"requirements":[]`}, nil)

	const signalLesson = "50000000-0000-4000-8000-000000000011"
	const routeLesson = "50000000-0000-4000-8000-000000000012"
	seedQuestRouterLessons(t, pool, signalLesson, routeLesson)
	if err := questdev.SeedAutomaticQuests(ctx, pool, []questdev.AutomaticQuest{
		{Sample: questdev.SignalCheck, CheckpointLessonIDs: [2]string{signalLesson, second},
			Activation: questdev.ActivationRule{PrerequisiteLessonID: initial, MinimumCorrectPercent: 75}},
		{Sample: questdev.RoutePatrol, CheckpointLessonIDs: [2]string{routeLesson, second},
			Activation: questdev.ActivationRule{PrerequisiteLessonID: initial, MinimumCorrectPercent: 80}},
	}); err != nil {
		t.Fatal(err)
	}
	checkBody(getRequirement(learner), []string{`"questTitle":"Signal Check"`, `"questTitle":"Route Patrol"`}, []string{`"questId":"dev-starter"`})
	updateSignal := fmt.Sprintf(`{"questId":"signal-check","rule":{"lessonId":%q,"minimumCorrectPercent":85},"expected":{"lessonId":%q,"minimumCorrectPercent":75}}`, initial, initial)
	checkBody(apiRequest(handler, http.MethodPut, adminPath, updateSignal, origin, admin), []string{`"minimumCorrectPercent":85`}, nil)
	checkBody(getRequirement(learner), []string{`"questTitle":"Signal Check","minimumCorrectPercent":85`,
		`"questTitle":"Route Patrol","minimumCorrectPercent":80`}, nil)
	checkpointPath := "/api/v1/quests/checkpoint-lessons/" + first
	checkBody(apiRequest(handler, http.MethodGet, checkpointPath, "", "", learner), []string{`"checkpoint":true`}, nil)
	checkBody(apiRequest(handler, http.MethodGet, checkpointPath, "", "", other), []string{`"checkpoint":false`}, nil)
	requirePrivateStatus(t, apiRequest(handler, http.MethodGet, checkpointPath, "", "", admin), http.StatusForbidden)

	options.QuestCatalog, options.QuestPaused = false, true
	disabled := newAPIHandler(pool, options, passThrough, nil, audio, nil, nil, questdev.New(pool))
	requireStatus(t, apiRequest(disabled, http.MethodGet, learnerPath, "", "", learner), http.StatusNotFound)
	requireStatus(t, apiRequest(disabled, http.MethodGet, adminPath, "", "", admin), http.StatusNotFound)
}

func TestDeployedQuestCatalogStartsWithNoQuestFlags(t *testing.T) {
	for _, environment := range []string{"staging", "production"} {
		t.Run(environment, func(t *testing.T) {
			t.Setenv("APP_ENV", environment)
			t.Setenv("FG07_DEV_ENABLED", "")
			t.Setenv("FG07_STAGING_QA_ENABLED", "")
			t.Setenv("DEV_PRINCIPAL", "")
			options, err := app.ConfigFromEnv()
			if err != nil || !options.QuestCatalog {
				t.Fatalf("catalog should be available in %s: %+v, %v", environment, options, err)
			}

			pool := fg07devtest.OpenDatabase(t)
			ctx := t.Context()
			if exists, err := questdev.HasBindingsTable(ctx, pool); err != nil || exists {
				t.Fatalf("unexpected pre-existing quest schema: %t, %v", exists, err)
			}
			quest, err := configureQuest(ctx, pool, options.QuestCatalog, false)
			if err != nil || quest == nil {
				t.Fatalf("startup did not install the quest schema: %v", err)
			}
			if _, err := configureQuest(ctx, pool, options.QuestCatalog, false); err != nil {
				t.Fatalf("restarting with the migrated schema failed: %v", err)
			}

			audio, err := content.NewAudioPolicy("")
			if err != nil {
				t.Fatal(err)
			}
			passThrough := func(next http.Handler) http.Handler { return next }
			handler := newAPIHandler(pool, options, passThrough, nil, audio, nil, nil, quest)
			health := apiRequest(handler, http.MethodGet, "/api/v1/health", "", "")
			requireStatus(t, health, http.StatusOK)
			if !strings.Contains(health.Body.String(), `"questContract":"`+questdev.ContractVersion+`"`) {
				t.Fatalf("health does not advertise the quest catalog: %s", health.Body)
			}

			const catalog = "/api/v1/admin/quests/activation"
			const collection = "/api/v1/quests"
			learner := registerAndLogin(t, handler, "deploy-learner@example.test", "Quest learner")
			admin := registerAndLogin(t, handler, "deploy-admin@example.test", "Quest administrator")
			if _, err := pool.Exec(ctx, "UPDATE users SET role = 'admin' WHERE email = 'deploy-admin@example.test'"); err != nil {
				t.Fatal(err)
			}

			requirePrivateStatus(t, apiRequest(handler, http.MethodGet, catalog, "", ""), http.StatusUnauthorized)
			requirePrivateStatus(t, apiRequest(handler, http.MethodGet, catalog, "", "", learner), http.StatusForbidden)
			editor := apiRequest(handler, http.MethodGet, catalog, "", "", admin)
			requirePrivateStatus(t, editor, http.StatusOK)
			if !strings.Contains(editor.Body.String(), `"quests":[]`) {
				t.Fatalf("startup seeded a sample quest: %s", editor.Body)
			}
			requirePrivateStatus(t, apiRequest(handler, http.MethodGet, collection, "", "", learner), http.StatusOK)
			requirePrivateStatus(t, apiRequest(handler, http.MethodGet, collection, "", "", admin), http.StatusForbidden)
			requireStatus(t, apiRequest(handler, http.MethodGet, "/api/v1/dev/fg07/v0/quests", "", "", learner), http.StatusNotFound)
		})
	}
}
