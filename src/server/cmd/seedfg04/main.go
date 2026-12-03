// Command seedfg04 loads idempotent project-authored FG04 fixtures into development/test only.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"littlebird/server/modules/lessons/attempts"
	lessonpersistence "littlebird/server/modules/lessons/persistence"
	"littlebird/server/modules/lessons/testsupport"
	"littlebird/server/shared/db"
)

const fixtureAdminID = "00000000-0000-4000-8000-0000000000a1"

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	env := strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV")))
	if env != "development" && env != "test" {
		return fmt.Errorf("seedfg04 refuses APP_ENV=%q; use development or test", env)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool, err := db.Open(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer pool.Close()
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO users (id,email,password_hash,role)
			VALUES ($1,'dev-admin@littlebird.invalid','!fixture-no-login','admin') ON CONFLICT (id) DO NOTHING`, fixtureAdminID); err != nil {
			return err
		}
		for _, lesson := range seedLessons() {
			if err := insertLesson(ctx, tx, lesson); err != nil {
				return err
			}
		}
		return nil
	})
}

func seedLessons() []attempts.Lesson {
	expanded := testsupport.ExpandedLesson()
	lessons := make([]attempts.Lesson, 0, len(expanded.Groups))
	for i, sourceGroup := range expanded.Groups {
		group := remapGroup(sourceGroup, i+1)
		lessonID := fixtureUUID(0x50, i+1)
		label := strings.ToLower(strings.ReplaceAll(string(group.Format), "_", " "))
		lessons = append(lessons, attempts.Lesson{
			VersionRef:  attempts.VersionRef{ID: lessonID, Version: 1},
			Title:       strings.ToUpper(label[:1]) + label[1:],
			Description: "Project-authored development fixture; human educational review remains pending.",
			Published:   true, CreatedAt: expanded.CreatedAt.Add(time.Duration(i) * time.Second),
			Groups: []attempts.Group{group},
		})
	}
	return lessons
}

func remapGroup(source attempts.Group, index int) attempts.Group {
	group := source
	group.ID = fixtureUUID(0x51, index)
	group.Position = 1
	resourceIDs := map[string]string{}
	group.Resources = append([]attempts.Resource{}, source.Resources...)
	for i := range group.Resources {
		old := group.Resources[i].ID
		group.Resources[i].ID = fixtureUUID(0x53, index*100+i+1)
		group.Resources[i].AccessRef = "/api/v1/attempts/{attemptId}/resources/" + group.Resources[i].ID
		resourceIDs[old] = group.Resources[i].ID
	}
	group.Questions = append([]attempts.Question{}, source.Questions...)
	for qi := range group.Questions {
		question := &group.Questions[qi]
		question.ID = fixtureUUID(0x52, index*100+qi+1)
		question.GroupID = group.ID
		question.Options = append([]attempts.Option{}, source.Questions[qi].Options...)
		for oi := range question.Options {
			question.Options[oi].ID = fixtureUUID(0x54, index*1000+(qi+1)*10+oi+1)
		}
		question.CorrectOptionID = question.Options[0].ID
		question.ResourceRefs = append([]attempts.VersionRef{}, source.Questions[qi].ResourceRefs...)
		for ri := range question.ResourceRefs {
			question.ResourceRefs[ri].ID = resourceIDs[question.ResourceRefs[ri].ID]
		}
	}
	return group
}

func fixtureUUID(namespace, value int) string {
	return fmt.Sprintf("%02x000000-0000-4000-8000-%012x", namespace, value)
}

func insertLesson(ctx context.Context, tx pgx.Tx, lesson attempts.Lesson) error {
	group := lesson.Groups[0]
	skill := attempts.SkillReading
	if group.ToeicPart <= 4 {
		skill = attempts.SkillListening
	}
	stableSuffix := strings.ReplaceAll(lesson.ID, "-", "")
	if len(stableSuffix) > 8 {
		stableSuffix = stableSuffix[len(stableSuffix)-8:]
	}
	slug := strings.ToLower(strings.ReplaceAll(fmt.Sprintf("fg04-p%d-%s-%s", group.ToeicPart, group.Format, stableSuffix), "_", "-"))
	_, err := tx.Exec(ctx, `INSERT INTO lessons
		(id,slug,title,description,toeic_part,skill,status,version,created_by,published_at,created_at,updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,'published',1,$7,now(),$8,$8)
		ON CONFLICT (id) DO UPDATE SET title=EXCLUDED.title,description=EXCLUDED.description,
		status='published',version=EXCLUDED.version,updated_at=now()`, lesson.ID, slug, lesson.Title,
		lesson.Description, group.ToeicPart, skill, fixtureAdminID, lesson.CreatedAt)
	if err != nil {
		return err
	}
	for _, question := range group.Questions {
		prompt := question.Prompt
		if prompt == "" {
			prompt = "Listen and choose the best response."
		}
		var audioURL *string
		if group.ToeicPart <= 4 {
			value := "/media/fixtures/fg04-placeholder.wav"
			audioURL = &value
		}
		_, err := tx.Exec(ctx, `INSERT INTO questions
			(id,lesson_id,prompt,position,audio_url,explanation) VALUES ($1,$2,$3,$4,$5,$6)
			ON CONFLICT (id) DO UPDATE SET prompt=EXCLUDED.prompt,position=EXCLUDED.position,
			audio_url=EXCLUDED.audio_url,explanation=EXCLUDED.explanation`, question.ID, lesson.ID,
			prompt, question.Position, audioURL, question.Explanation)
		if err != nil {
			return err
		}
		for _, option := range question.Options {
			if _, err := tx.Exec(ctx, `INSERT INTO question_options (id,question_id,label,text)
				VALUES ($1,$2,$3,$4) ON CONFLICT (id) DO UPDATE SET label=EXCLUDED.label,text=EXCLUDED.text`,
				option.ID, question.ID, option.Label, option.Text); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `INSERT INTO answer_keys (question_id,correct_option_id)
			VALUES ($1,$2) ON CONFLICT (question_id) DO UPDATE SET correct_option_id=EXCLUDED.correct_option_id`,
			question.ID, question.CorrectOptionID); err != nil {
			return err
		}
	}
	payload, err := lessonpersistence.EncodeLesson(lesson)
	if err != nil {
		return err
	}
	command, err := tx.Exec(ctx, `INSERT INTO fg04_lesson_manifests (lesson_id,content_version,payload)
		VALUES ($1,$2,$3) ON CONFLICT (lesson_id) DO UPDATE SET
		content_version=EXCLUDED.content_version,payload=EXCLUDED.payload,updated_at=now()`,
		lesson.ID, lesson.Version, payload)
	if err != nil {
		return err
	}
	if command.RowsAffected() != 1 {
		return errors.New("FG04 manifest was not written")
	}
	return nil
}
