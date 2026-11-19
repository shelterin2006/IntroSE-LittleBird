package attempts_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/database"
	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/grading"
	lessonpersistence "littlebird/server/modules/lessons/persistence"
	lessonpostgres "littlebird/server/modules/lessons/persistence/postgres"
	"littlebird/server/shared/db"
)

const (
	journeyAdmin   = "70000000-0000-4000-8000-0000000000ad"
	journeyLearner = "70000000-0000-4000-8000-0000000000a1"
	journeyOther   = "70000000-0000-4000-8000-0000000000b2"
	journeyLesson  = "71000000-0000-4000-8000-000000000001"
	journeyAttempt = "76000000-0000-4000-8000-000000000001"
)

type journeyIDs struct{}

func (journeyIDs) NewID() string { return journeyAttempt }

type journeyClock struct{ value time.Time }

func (clock journeyClock) Now() time.Time { return clock.value }

func TestPostgresAllFormatJourneySurvivesReloadArchiveAndReplay(t *testing.T) {
	pool := journeyDatabase(t)
	lesson := allFormatJourneyFixture()
	seedJourney(t, pool, lesson)
	clock := journeyClock{value: time.Date(2026, 11, 19, 8, 0, 0, 0, time.UTC)}
	service := attempts.NewService(lessonpostgres.NewStore(pool), journeyIDs{}, clock,
		attempts.WithGrader(grading.Grade),
		attempts.WithDiagnosticExtension(attempts.NewFoundationDiagnosticAdapter()))

	started, err := service.StartLesson(context.Background(), journeyLearner, journeyLesson)
	if err != nil {
		t.Fatal(err)
	}
	formats := map[attempts.Format]bool{}
	questionCount := 0
	for _, group := range started.Manifest.Groups {
		formats[group.Format] = true
		for _, question := range group.Questions {
			questionCount++
			if _, err := service.SaveAnswer(context.Background(), journeyLearner, started.ID, question.ID, question.CorrectOptionID); err != nil {
				t.Fatalf("save %s: %v", question.ID, err)
			}
		}
	}
	if len(formats) != 9 || questionCount != 9 || started.Manifest.PlaybackPolicy != attempts.PlaybackUnlimited {
		t.Fatalf("formats=%d questions=%d policy=%s", len(formats), questionCount, started.Manifest.PlaybackPolicy)
	}
	if _, err := service.Read(context.Background(), journeyOther, started.ID); err != attempts.ErrNotFound {
		t.Fatalf("foreign read err=%v", err)
	}

	reloaded := attempts.NewService(lessonpostgres.NewStore(pool), journeyIDs{}, journeyClock{value: clock.value.Add(time.Minute)},
		attempts.WithGrader(grading.Grade))
	resumed, err := reloaded.Read(context.Background(), journeyLearner, started.ID)
	if err != nil || len(resumed.Answers) != questionCount {
		t.Fatalf("resumed answers=%d err=%v", len(resumed.Answers), err)
	}
	result, err := reloaded.Submit(context.Background(), journeyLearner, started.ID)
	if err != nil {
		t.Fatal(err)
	}
	if result.TotalCount != questionCount || result.CorrectCount != questionCount || len(result.Feedback) != questionCount {
		t.Fatalf("result=%+v", result)
	}
	if _, err := pool.Exec(context.Background(), `UPDATE lessons SET status='archived' WHERE id=$1`, journeyLesson); err != nil {
		t.Fatal(err)
	}
	if _, err := reloaded.StartLesson(context.Background(), journeyLearner, journeyLesson); err != attempts.ErrNotFound {
		t.Fatalf("archived start err=%v", err)
	}
	read, err := reloaded.Read(context.Background(), journeyLearner, started.ID)
	if err != nil || read.Result == nil || read.Result.CorrectCount != questionCount || len(read.Manifest.Groups) != 9 {
		t.Fatalf("archived read=%+v err=%v", read, err)
	}
	replayed, err := reloaded.Submit(context.Background(), journeyLearner, started.ID)
	if err != nil || replayed.CorrectCount != result.CorrectCount || replayed.AttemptID != result.AttemptID {
		t.Fatalf("replayed=%+v err=%v", replayed, err)
	}
}

func journeyDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping SQL-backed all-format journey")
	}
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	var suffix [6]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		t.Fatal(err)
	}
	schema := "fg04_journey_" + hex.EncodeToString(suffix[:])
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	_ = admin.Close(ctx)
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	config.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		if connection, connectErr := pgx.Connect(context.Background(), url); connectErr == nil {
			_, _ = connection.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
			_ = connection.Close(context.Background())
		}
	})
	if _, err := db.ApplyMigrations(ctx, pool, database.Migrations, "migrations"); err != nil {
		t.Fatal(err)
	}
	return pool
}

func allFormatJourneyFixture() attempts.Lesson {
	definitions := []struct {
		part   int
		format attempts.Format
		skill  attempts.Skill
	}{
		{1, attempts.FormatPhotoDescription, attempts.SkillListening},
		{2, attempts.FormatQuestionResponse, attempts.SkillListening},
		{3, attempts.FormatConversation, attempts.SkillListening},
		{4, attempts.FormatShortTalk, attempts.SkillListening},
		{5, attempts.FormatSentenceCompletion, attempts.SkillReading},
		{6, attempts.FormatTextCompletion, attempts.SkillReading},
		{7, attempts.FormatSinglePassage, attempts.SkillReading},
		{7, attempts.FormatDoublePassage, attempts.SkillReading},
		{7, attempts.FormatTriplePassage, attempts.SkillReading},
	}
	lesson := attempts.Lesson{VersionRef: attempts.VersionRef{ID: journeyLesson, Version: 1}, Title: "All-format SQL journey", Description: "Project-authored integration fixture", Published: true, CreatedAt: time.Date(2026, 11, 19, 8, 0, 0, 0, time.UTC)}
	for index, definition := range definitions {
		groupID := fmt.Sprintf("72000000-0000-4000-8000-%012x", index+1)
		questionID := fmt.Sprintf("73000000-0000-4000-8000-%012x", index+1)
		optionCount := 4
		if definition.part == 2 {
			optionCount = 3
		}
		options := make([]attempts.Option, 0, optionCount)
		for optionIndex := 0; optionIndex < optionCount; optionIndex++ {
			options = append(options, attempts.Option{ID: fmt.Sprintf("74000000-0000-4000-%04x-%012x", index+1, optionIndex+1), Label: string(rune('A' + optionIndex)), Text: fmt.Sprintf("Choice %d", optionIndex+1)})
		}
		resources := journeyResources(index, definition.format)
		refs := make([]attempts.VersionRef, 0, len(resources))
		for _, resource := range resources {
			refs = append(refs, resource.VersionRef)
		}
		question := attempts.Question{VersionRef: attempts.VersionRef{ID: questionID, Version: 1}, GroupID: groupID, Position: 1, Skill: definition.skill, ToeicPart: definition.part, Format: definition.format, AnswerType: attempts.AnswerSingleChoice, Level: attempts.LevelAfterlifeRegular, Topic: "workplace", SkillTags: []string{"detail"}, Prompt: "Choose the best answer.", Options: options, CorrectOptionID: options[0].ID, Explanation: "The first option is correct in this project-authored fixture.", ResourceRefs: refs}
		lesson.Groups = append(lesson.Groups, attempts.Group{VersionRef: attempts.VersionRef{ID: groupID, Version: 1}, ToeicPart: definition.part, Format: definition.format, Convention: attempts.ConventionStandard, Position: index + 1, Resources: resources, Questions: []attempts.Question{question}})
	}
	return lesson
}

func journeyResources(groupIndex int, format attempts.Format) []attempts.Resource {
	kinds := []attempts.ResourceKind{}
	switch format {
	case attempts.FormatPhotoDescription:
		kinds = []attempts.ResourceKind{attempts.ResourcePhoto, attempts.ResourceAudio}
	case attempts.FormatQuestionResponse, attempts.FormatConversation, attempts.FormatShortTalk:
		kinds = []attempts.ResourceKind{attempts.ResourceAudio}
	case attempts.FormatTextCompletion:
		kinds = []attempts.ResourceKind{attempts.ResourcePassage}
	case attempts.FormatSinglePassage:
		kinds = []attempts.ResourceKind{attempts.ResourceDocument}
	case attempts.FormatDoublePassage:
		kinds = []attempts.ResourceKind{attempts.ResourceDocument, attempts.ResourceDocument}
	case attempts.FormatTriplePassage:
		kinds = []attempts.ResourceKind{attempts.ResourceDocument, attempts.ResourceDocument, attempts.ResourceDocument}
	}
	resources := make([]attempts.Resource, 0, len(kinds))
	for index, kind := range kinds {
		resources = append(resources, attempts.Resource{VersionRef: attempts.VersionRef{ID: fmt.Sprintf("75000000-0000-4%03x-8000-%012x", groupIndex+1, index+1), Version: 1}, Kind: kind, Role: string(kind), Position: index + 1, AccessRef: "/api/v1/fixtures/resource", Available: true, Review: attempts.ReviewRecord{Source: "project", RightsBasis: "project-authored", EducationalRef: "integration-review"}, Body: "Original resource body"})
	}
	return resources
}

func seedJourney(t *testing.T, pool *pgxpool.Pool, lesson attempts.Lesson) {
	t.Helper()
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `INSERT INTO users (id,email,password_hash,role) VALUES
		($1,'journey-admin@fg04.test','!x','admin'),($2,'journey-a@fg04.test','!x','learner'),($3,'journey-b@fg04.test','!x','learner')`, journeyAdmin, journeyLearner, journeyOther); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO lessons (id,slug,title,description,toeic_part,skill,status,version,created_by,published_at)
		VALUES ($1,'fg04-all-format-journey',$2,$3,1,'listening','published',1,$4,now())`, lesson.ID, lesson.Title, lesson.Description, journeyAdmin); err != nil {
		t.Fatal(err)
	}
	for _, group := range lesson.Groups {
		for _, question := range group.Questions {
			if _, err := pool.Exec(ctx, `INSERT INTO questions (id,lesson_id,prompt,position,explanation) VALUES ($1,$2,$3,$4,$5)`, question.ID, lesson.ID, question.Prompt, group.Position, question.Explanation); err != nil {
				t.Fatal(err)
			}
			for _, option := range question.Options {
				if _, err := pool.Exec(ctx, `INSERT INTO question_options (id,question_id,label,text) VALUES ($1,$2,$3,$4)`, option.ID, question.ID, option.Label, option.Text); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := pool.Exec(ctx, `INSERT INTO answer_keys (question_id,correct_option_id) VALUES ($1,$2)`, question.ID, question.CorrectOptionID); err != nil {
				t.Fatal(err)
			}
		}
	}
	payload, err := lessonpersistence.EncodeLesson(lesson)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO fg04_lesson_manifests (lesson_id,content_version,payload) VALUES ($1,1,$2)`, lesson.ID, payload); err != nil {
		t.Fatal(err)
	}
}
