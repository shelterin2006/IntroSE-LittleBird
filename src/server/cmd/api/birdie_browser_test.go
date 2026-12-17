package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"littlebird/server/app"
	"littlebird/server/modules/content"
	"littlebird/server/modules/lessons/attempts"
	lessonpostgres "littlebird/server/modules/lessons/persistence/postgres"
	"littlebird/server/shared/media"
)

func TestBirdiePageAccessBrowser(t *testing.T) {
	mode := os.Getenv("BIRDIE_E2E_MODE")
	if mode == "" {
		t.Skip("set BIRDIE_E2E_MODE=browser or manual to run the local fixture")
	}
	if mode != "browser" && mode != "manual" {
		t.Fatal("BIRDIE_E2E_MODE must be browser or manual")
	}
	dist := filepath.Join("..", "..", "..", "client", "dist")
	index := filepath.Join(dist, "index.html")
	if _, err := os.Stat(index); err != nil {
		t.Fatal("build the learner client with npm run build before running the fixture:", err)
	}
	pool := apiDatabase(t)
	audio, err := content.NewAudioPolicy("")
	if err != nil {
		t.Fatal(err)
	}
	configureBirdieTestProvider(t)
	t.Setenv("BIRDIE_RAG_ENABLED", "true")
	config := app.Config{Auth: authConfigForTest()}
	passThrough := func(next http.Handler) http.Handler { return next }
	api := newAPIHandler(pool, config, passThrough, nil, audio, nil, nil, nil)
	registerAndLogin(t, api, "quest-admin@example.test", "Fixture author")
	lesson := seedQuestRouterLessons(t, pool)
	seedBirdieReviewText(t, pool, &lesson)
	question := lesson.Groups[0].Questions[0]
	approvedQuestions := []string{fmt.Sprintf("%s@%d", question.ID, question.Version)}
	const teachingLessonID = "50000000-0000-4000-8000-000000000002"
	teachingLesson := attempts.Lesson{
		VersionRef: attempts.VersionRef{ID: teachingLessonID, Version: 1},
		Title:      "Grammar", Published: true, Kind: "teaching", ToeicPart: 5, Skill: attempts.SkillReading,
		Teachings: []attempts.Teaching{{ID: ragTeachingID, Kind: "grammar", Title: "Since and for",
			Body: "Use since and for to describe time.", Position: 1, DisplayPhase: "before"}},
	}
	writeBirdieLessonFixture(t, pool, teachingLesson)
	approvedLessons := []string{teachingLessonID + "@1"}
	var demoLessons []attempts.Lesson
	var fixtureMedia http.Handler
	if mode == "manual" {
		demoLessons = loadBirdieDemoLessons(t)
		seedBirdieDemoLessons(t, pool, demoLessons)
		for _, demo := range demoLessons {
			approvedLessons = append(approvedLessons, fmt.Sprintf("%s@%d", demo.ID, demo.Version))
			for _, group := range demo.Groups {
				for _, demoQuestion := range group.Questions {
					approvedQuestions = append(approvedQuestions, fmt.Sprintf("%s@%d", demoQuestion.ID, demoQuestion.Version))
				}
			}
		}
		fixtures, err := media.FixtureHandler(filepath.Join("..", "..", "..", "database", "seeds", "media"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = fixtures.Close() })
		fixtureMedia = http.StripPrefix("/media/fixtures/", fixtures)
	}
	t.Setenv("BIRDIE_APPROVED_LESSONS", strings.Join(approvedLessons, ","))
	t.Setenv("BIRDIE_APPROVED_QUESTIONS", strings.Join(approvedQuestions, ","))
	api = newAPIHandler(pool, config, passThrough, nil, audio, fixtureMedia, nil, nil)

	const email = "birdie-page-access@example.test"
	const origin = "http://example.com"
	password := (lessonpostgres.UUIDGenerator{}).NewID()
	credentials := fmt.Sprintf(`{"email":%q,"password":%q}`, email, password)
	registration := fmt.Sprintf(`{"email":%q,"password":%q,"displayName":"Birdie Demo Learner"}`, email, password)
	requireStatus(t, apiRequest(api, http.MethodPost, "/api/v1/auth/register", registration, origin), http.StatusCreated)
	login := apiRequest(api, http.MethodPost, "/api/v1/auth/login", credentials, origin)
	requireStatus(t, login, http.StatusOK)
	cookies := login.Result().Cookies()
	start := func() string {
		t.Helper()
		response := apiRequest(api, http.MethodPost, "/api/v1/lessons/"+lesson.ID+"/attempts", "", origin, cookies...)
		requireStatus(t, response, http.StatusCreated)
		var body struct{ Data attempts.Attempt }
		if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil || body.Data.ID == "" {
			t.Fatalf("read fixture attempt ID: %v", err)
		}
		return body.Data.ID
	}
	submitted := start()
	answer := fmt.Sprintf(`{"selectedOptionId":%q}`, question.Options[1].ID)
	requireStatus(t, apiRequest(api, http.MethodPut, "/api/v1/attempts/"+submitted+"/answers/"+question.ID, answer, origin, cookies...), http.StatusOK)
	requireStatus(t, apiRequest(api, http.MethodPost, "/api/v1/attempts/"+submitted+"/submit", "", origin, cookies...), http.StatusOK)
	placement := start()
	requireStatus(t, apiRequest(api, http.MethodPost, "/api/v1/attempts/"+placement+"/submit", "", origin, cookies...), http.StatusOK)
	if _, err := pool.Exec(t.Context(), `UPDATE lesson_attempts SET kind='diagnostic',
		manifest=jsonb_set(manifest,'{manifest,kind}','"diagnostic"') WHERE id=$1`, placement); err != nil {
		t.Fatal(err)
	}
	unfinished := start()
	if unfinished == submitted {
		t.Fatal("fixture must have separate submitted and unfinished attempts")
	}

	assets := http.FileServer(http.Dir(dist))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/api/"), strings.HasPrefix(r.URL.Path, "/media/fixtures/"):
			api.ServeHTTP(w, r)
		case r.URL.Path == "/login", strings.HasPrefix(r.URL.Path, "/learn/"):
			http.ServeFile(w, r, index)
		default:
			assets.ServeHTTP(w, r)
		}
	}))
	defer server.Close()
	if mode == "manual" {
		fmt.Printf("Mock Birdie login: %s/login\nEmail: %s\nTemporary password: %s\nMap: %s/learn/map\nLesson Prepare: %s/learn/lessons/%s\nSubmitted review: %s/learn/attempts/%s\nUnfinished attempt: %s/learn/attempts/%s\n",
			server.URL, email, password, server.URL, server.URL, lesson.ID, server.URL, submitted, server.URL, unfinished)
		fmt.Printf("Teaching lesson: %s/learn/lessons/%s\n", server.URL, teachingLessonID)
		for _, demo := range demoLessons {
			fmt.Printf("%s: %s/learn/lessons/%s\n", demo.Title, server.URL, demo.ID)
		}
		// Leave the isolated fixture open for a manual browser session.
		select {
		case <-time.After(30 * time.Minute):
		case <-t.Context().Done():
		}
		return
	}
	cmd := exec.CommandContext(t.Context(), "node", filepath.Join("..", "..", "..", "client", "e2e", "birdie-page-access.cjs"))
	cmd.Env = append(os.Environ(),
		"BIRDIE_BASE_URL="+server.URL,
		"BIRDIE_TEST_EMAIL="+email,
		"BIRDIE_PREPARE_LESSON="+lesson.ID,
		"BIRDIE_TEACHING_LESSON="+teachingLessonID,
		"BIRDIE_SUBMITTED_ATTEMPT="+submitted,
		"BIRDIE_PLACEMENT_ATTEMPT="+placement,
		"BIRDIE_UNFINISHED_ATTEMPT="+unfinished,
		"BIRDIE_TEST_PASSWORD="+password,
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("browser E2E failed: %v\n%s", err, output)
	}
	t.Logf("%s", output)
}
