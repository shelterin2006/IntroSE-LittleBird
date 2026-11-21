package postgres_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/server/modules/lessons/attempts"
	lessonpersistence "littlebird/server/modules/lessons/persistence"
	lessonpostgres "littlebird/server/modules/lessons/persistence/postgres"
)

const (
	storeLearnerA = "60000000-0000-4000-8000-0000000000a1"
	storeLearnerB = "60000000-0000-4000-8000-0000000000b2"
	storeAdmin    = "60000000-0000-4000-8000-0000000000ad"
	storeLesson   = "61000000-0000-4000-8000-000000000001"
	storeGroup    = "62000000-0000-4000-8000-000000000001"
	storeQ1       = "63000000-0000-4000-8000-000000000001"
	storeQ2       = "63000000-0000-4000-8000-000000000002"
	storeQ1A      = "64000000-0000-4000-8000-000000000011"
	storeQ1B      = "64000000-0000-4000-8000-000000000012"
	storeQ2A      = "64000000-0000-4000-8000-000000000021"
	storeQ2B      = "64000000-0000-4000-8000-000000000022"
	storeResource = "65000000-0000-4000-8000-000000000001"
	storeAttempt  = "66000000-0000-4000-8000-000000000001"
)

type fixedIDs struct{ id string }

func (f fixedIDs) NewID() string { return f.id }

type fixedClock struct{ value time.Time }

func (f fixedClock) Now() time.Time { return f.value }

func storeLessonFixture(t *testing.T, pool *pgxpool.Pool) attempts.Lesson {
	t.Helper()
	ctx := context.Background()
	created := time.Date(2026, 11, 19, 3, 0, 0, 0, time.UTC)
	lesson := attempts.Lesson{
		VersionRef: attempts.VersionRef{ID: storeLesson, Version: 3},
		Title:      "Part 6 durable fixture", Description: "SQL persistence fixture", Published: true, CreatedAt: created,
		Groups: []attempts.Group{{
			VersionRef: attempts.VersionRef{ID: storeGroup, Version: 2}, ToeicPart: 6,
			Format: attempts.FormatTextCompletion, Convention: attempts.ConventionStandard, Position: 1,
			Resources: []attempts.Resource{{VersionRef: attempts.VersionRef{ID: storeResource, Version: 4},
				Kind: attempts.ResourcePassage, Role: "passage", Position: 1, AccessRef: "/api/v1/resources/fixture",
				Available: true, Review: attempts.ReviewRecord{Source: "project", RightsBasis: "project-authored", EducationalRef: "reviewed"}, Body: "Archived passage body."}},
			Questions: []attempts.Question{
				{VersionRef: attempts.VersionRef{ID: storeQ1, Version: 2}, GroupID: storeGroup, Position: 1,
					Skill: attempts.SkillReading, ToeicPart: 6, Format: attempts.FormatTextCompletion,
					AnswerType: attempts.AnswerSingleChoice, Level: attempts.LevelAfterlifeRegular, Topic: "grammar",
					SkillTags: []string{"grammar"}, Prompt: "The report ___ ready.", BlankRef: "blank-1",
					Options:         []attempts.Option{{ID: storeQ1A, Label: "A", Text: "is"}, {ID: storeQ1B, Label: "B", Text: "are"}},
					CorrectOptionID: storeQ1A, Explanation: "Report is singular.", ResourceRefs: []attempts.VersionRef{{ID: storeResource, Version: 4}}},
				{VersionRef: attempts.VersionRef{ID: storeQ2, Version: 5}, GroupID: storeGroup, Position: 2,
					Skill: attempts.SkillReading, ToeicPart: 6, Format: attempts.FormatTextCompletion,
					AnswerType: attempts.AnswerSingleChoice, Level: attempts.LevelAfterlifeRegular, Topic: "vocabulary",
					SkillTags: []string{"vocabulary"}, Prompt: "It was sent ___.", BlankRef: "blank-2",
					Options:         []attempts.Option{{ID: storeQ2A, Label: "A", Text: "promptly"}, {ID: storeQ2B, Label: "B", Text: "prompt"}},
					CorrectOptionID: storeQ2A, Explanation: "An adverb modifies sent.", ResourceRefs: []attempts.VersionRef{{ID: storeResource, Version: 4}}},
			},
		}},
	}
	payload, err := lessonpersistence.EncodeLesson(lesson)
	if err != nil {
		t.Fatal(err)
	}
	statements := []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO users (id,email,password_hash,role) VALUES
			($1,'store-admin@fg04.test','!x','admin'),($2,'store-a@fg04.test','!x','learner'),($3,'store-b@fg04.test','!x','learner')`, []any{storeAdmin, storeLearnerA, storeLearnerB}},
		{`INSERT INTO lessons (id,slug,title,description,toeic_part,skill,status,version,created_by,published_at,created_at,updated_at)
			VALUES ($1,'fg04-durable-part6',$2,$3,6,'reading','published',3,$4,now(),$5,$5)`, []any{storeLesson, lesson.Title, lesson.Description, storeAdmin, created}},
		{`INSERT INTO questions (id,lesson_id,prompt,position,explanation) VALUES
			($1,$3,'Q1',1,'E1'),($2,$3,'Q2',2,'E2')`, []any{storeQ1, storeQ2, storeLesson}},
		{`INSERT INTO question_options (id,question_id,label,text) VALUES
			($1,$3,'A','is'),($2,$3,'B','are'),($4,$6,'A','promptly'),($5,$6,'B','prompt')`, []any{storeQ1A, storeQ1B, storeQ1, storeQ2A, storeQ2B, storeQ2}},
		{`INSERT INTO answer_keys (question_id,correct_option_id) VALUES ($1,$2),($3,$4)`, []any{storeQ1, storeQ1A, storeQ2, storeQ2A}},
		{`INSERT INTO fg04_lesson_manifests (lesson_id,content_version,payload) VALUES ($1,3,$2)`, []any{storeLesson, payload}},
	}
	for _, statement := range statements {
		if _, err := pool.Exec(ctx, statement.sql, statement.args...); err != nil {
			t.Fatalf("seed store fixture: %v\n%s", err, statement.sql)
		}
	}
	return lesson
}

func TestSQLStoreStartSaveArchiveAndRestart(t *testing.T) {
	pool := newSchema(t)
	wantLesson := storeLessonFixture(t, pool)
	now := time.Date(2026, 11, 19, 4, 0, 0, 0, time.UTC)
	service := attempts.NewService(lessonpostgres.NewStore(pool), fixedIDs{id: storeAttempt}, fixedClock{value: now})

	started, err := service.StartLesson(context.Background(), storeLearnerA, storeLesson)
	if err != nil {
		t.Fatal(err)
	}
	if started.ID != storeAttempt || started.Manifest.Target.Version != 3 || len(started.Manifest.Groups) != 1 {
		t.Fatalf("started=%+v", started)
	}
	if _, err := service.SaveAnswer(context.Background(), storeLearnerA, storeAttempt, storeQ1, storeQ1A); err != nil {
		t.Fatal(err)
	}
	if _, err := service.SaveAnswer(context.Background(), storeLearnerA, storeAttempt, storeQ2, storeQ2B); err != nil {
		t.Fatal(err)
	}
	if _, err := service.SaveAnswer(context.Background(), storeLearnerA, storeAttempt, storeQ1, storeQ1B); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Read(context.Background(), storeLearnerB, storeAttempt); !errors.Is(err, attempts.ErrNotFound) {
		t.Fatalf("foreign read err=%v", err)
	}
	if _, err := pool.Exec(context.Background(), `UPDATE lessons SET status='archived' WHERE id=$1`, storeLesson); err != nil {
		t.Fatal(err)
	}
	if _, err := service.StartLesson(context.Background(), storeLearnerA, storeLesson); !errors.Is(err, attempts.ErrNotFound) {
		t.Fatalf("archived start err=%v", err)
	}

	restartedPool, err := pgxpool.NewWithConfig(context.Background(), pool.Config().Copy())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(restartedPool.Close)
	restarted := attempts.NewService(lessonpostgres.NewStore(restartedPool), fixedIDs{id: "66000000-0000-4000-8000-000000000002"}, fixedClock{value: now.Add(time.Hour)})
	got, err := restarted.Read(context.Background(), storeLearnerA, storeAttempt)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Answers) != 2 || got.Answers[0].SelectedOptionID != storeQ1B || got.Answers[1].SelectedOptionID != storeQ2B {
		t.Fatalf("answers=%+v", got.Answers)
	}
	if got.Manifest.Groups[0].Resources[0].Body != wantLesson.Groups[0].Resources[0].Body ||
		got.Manifest.Groups[0].Questions[0].CorrectOptionID != storeQ1A || got.Manifest.Groups[0].Questions[0].Version != 2 {
		t.Fatalf("manifest was not preserved across restart: %+v", got.Manifest.Groups[0])
	}
}

func TestSQLStoreRollsBackPartialMembership(t *testing.T) {
	pool := newSchema(t)
	lesson := storeLessonFixture(t, pool)
	broken := lesson.Groups[0]
	second := broken.Resources[0]
	second.ID = "65000000-0000-4000-8000-000000000002"
	second.Position = broken.Resources[0].Position
	broken.Resources = append(broken.Resources, second)
	attempt := attempts.Attempt{
		ID: "66000000-0000-4000-8000-000000000099", OwnerID: storeLearnerA,
		Status: attempts.StatusInProgress, StartedAt: time.Now().UTC(),
		Manifest: attempts.Manifest{Kind: attempts.AttemptLesson, Target: lesson.VersionRef, PlaybackPolicy: "unlimited", Groups: []attempts.Group{broken}},
	}
	err := lessonpostgres.NewStore(pool).WithinTransaction(context.Background(), func(tx attempts.Transaction) error {
		return tx.PutAttempt(context.Background(), attempt)
	})
	if !errors.Is(err, attempts.ErrConflict) {
		t.Fatalf("err=%v want conflict", err)
	}
	var attemptsCount, groupsCount, itemsCount, resourcesCount int
	if err := pool.QueryRow(context.Background(), `SELECT
		(SELECT count(*) FROM lesson_attempts WHERE id=$1),
		(SELECT count(*) FROM attempt_groups WHERE attempt_id=$1),
		(SELECT count(*) FROM attempt_items WHERE attempt_id=$1),
		(SELECT count(*) FROM attempt_resources WHERE attempt_id=$1)`, attempt.ID).
		Scan(&attemptsCount, &groupsCount, &itemsCount, &resourcesCount); err != nil {
		t.Fatal(err)
	}
	if attemptsCount+groupsCount+itemsCount+resourcesCount != 0 {
		t.Fatalf("partial rows: attempt=%d groups=%d items=%d resources=%d", attemptsCount, groupsCount, itemsCount, resourcesCount)
	}
}

func TestSQLStoreStartArchiveRaceIsAllOrNothing(t *testing.T) {
	pool := newSchema(t)
	storeLessonFixture(t, pool)
	for iteration := 1; iteration <= 12; iteration++ {
		if _, err := pool.Exec(context.Background(), `UPDATE lessons SET status='published' WHERE id=$1`, storeLesson); err != nil {
			t.Fatal(err)
		}
		attemptID := fmt.Sprintf("66000000-0000-4000-8000-%012x", 0x200+iteration)
		service := attempts.NewService(lessonpostgres.NewStore(pool), fixedIDs{id: attemptID}, fixedClock{value: time.Now().UTC()})
		start := make(chan struct{})
		var wg sync.WaitGroup
		var startErr, archiveErr error
		wg.Add(2)
		go func() {
			defer wg.Done()
			<-start
			_, startErr = service.StartLesson(context.Background(), storeLearnerA, storeLesson)
		}()
		go func() {
			defer wg.Done()
			<-start
			_, archiveErr = pool.Exec(context.Background(), `UPDATE lessons SET status='archived' WHERE id=$1`, storeLesson)
		}()
		close(start)
		wg.Wait()
		if archiveErr != nil {
			t.Fatal(archiveErr)
		}
		if startErr != nil && !errors.Is(startErr, attempts.ErrNotFound) {
			t.Fatalf("iteration %d start err=%v", iteration, startErr)
		}
		var attemptsCount, groupsCount, itemsCount, resourcesCount int
		if err := pool.QueryRow(context.Background(), `SELECT
			(SELECT count(*) FROM lesson_attempts WHERE id=$1),
			(SELECT count(*) FROM attempt_groups WHERE attempt_id=$1),
			(SELECT count(*) FROM attempt_items WHERE attempt_id=$1),
			(SELECT count(*) FROM attempt_resources WHERE attempt_id=$1)`, attemptID).
			Scan(&attemptsCount, &groupsCount, &itemsCount, &resourcesCount); err != nil {
			t.Fatal(err)
		}
		if startErr == nil && (attemptsCount != 1 || groupsCount != 1 || itemsCount != 2 || resourcesCount != 1) {
			t.Fatalf("iteration %d partial start: %d/%d/%d/%d", iteration, attemptsCount, groupsCount, itemsCount, resourcesCount)
		}
		if startErr != nil && attemptsCount+groupsCount+itemsCount+resourcesCount != 0 {
			t.Fatalf("iteration %d rejected start left rows: %d/%d/%d/%d", iteration, attemptsCount, groupsCount, itemsCount, resourcesCount)
		}
		if _, err := pool.Exec(context.Background(), `DELETE FROM lesson_attempts WHERE id=$1`, attemptID); err != nil {
			t.Fatal(err)
		}
	}
}
