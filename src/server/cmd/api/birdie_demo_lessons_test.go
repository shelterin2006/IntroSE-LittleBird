package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/server/modules/lessons/attempts"
	lessoncontent "littlebird/server/modules/lessons/content"
	"littlebird/server/modules/lessons/persistence"
	lessonpostgres "littlebird/server/modules/lessons/persistence/postgres"
)

type birdieDemoLesson struct {
	Part               int
	Title, Description string
	Teaching           *struct{ Title, Body string }
	Audio              string
	Script             []struct{ Text string }
	Questions          []struct {
		Prompt, Explanation string
		Options             []string
		Correct             int
	}
}

func loadBirdieDemoLessons(t *testing.T) []attempts.Lesson {
	t.Helper()
	raw, err := os.ReadFile("testdata/birdie-lessons.json")
	if err != nil {
		t.Fatal(err)
	}
	var data []birdieDemoLesson
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	ids := lessonpostgres.UUIDGenerator{}
	newRef := func() attempts.VersionRef { return attempts.VersionRef{ID: ids.NewID(), Version: 1} }
	lessons := make([]attempts.Lesson, 0, len(data))
	for _, item := range data {
		skill := attempts.SkillReading
		if item.Part <= 4 {
			skill = attempts.SkillListening
		}
		lesson := attempts.Lesson{
			VersionRef: attempts.VersionRef{ID: fmt.Sprintf("b3100000-0000-4000-8000-%012d", item.Part), Version: 1},
			ToeicPart:  item.Part, Skill: skill, Title: item.Title, Description: item.Description, Published: true,
		}
		if item.Teaching != nil {
			lesson.Kind = "teaching"
			lesson.Teachings = []attempts.Teaching{{ID: ids.NewID(), Kind: "strategy", Title: item.Teaching.Title, Body: item.Teaching.Body, Position: 1, DisplayPhase: "before"}}
			lessons = append(lessons, lesson)
			continue
		}
		format := attempts.FormatSentenceCompletion
		if item.Part == 3 {
			format = attempts.FormatConversation
		} else if item.Part == 4 {
			format = attempts.FormatShortTalk
		}
		group := attempts.Group{VersionRef: newRef(), ToeicPart: item.Part, Format: format, Position: 1, Convention: attempts.ConventionStandard}
		if item.Part == 3 {
			group.SpeakerCount = 2
		}
		var transcript []string
		for _, line := range item.Script {
			transcript = append(transcript, line.Text)
		}
		if item.Audio != "" {
			mediaURL := "/media/fixtures/" + item.Audio
			group.Instructions = "Listen and choose the best answer."
			group.Resources = []attempts.Resource{{VersionRef: newRef(), Kind: attempts.ResourceAudio, Role: "audio", Position: 1, Available: true, AccessRef: mediaURL, Body: mediaURL,
				Review: attempts.ReviewRecord{Source: "Birdie demo script", RightsBasis: "Project-authored text and synthetic narration", EducationalRef: "Local TOEIC demo"}}}
		}
		for i, input := range item.Questions {
			if input.Correct < 0 || input.Correct >= len(input.Options) {
				t.Fatalf("invalid answer index on Part %d question %d", item.Part, i+1)
			}
			if item.Part == 5 {
				group = attempts.Group{VersionRef: newRef(), ToeicPart: item.Part, Format: format, Position: i + 1, Convention: attempts.ConventionStandard, Instructions: "Choose the best word or phrase to complete the sentence."}
			}
			question := attempts.Question{
				VersionRef: newRef(), GroupID: group.ID, Position: len(group.Questions) + 1, Skill: skill, ToeicPart: item.Part, Format: format,
				AnswerType: attempts.AnswerSingleChoice, Level: attempts.LevelNewArrival, Topic: item.Title,
				SkillTags: []string{"detail"}, Prompt: input.Prompt, Explanation: input.Explanation, Transcript: strings.Join(transcript, "\n"),
			}
			if item.Part == 5 {
				question.BlankRef = fmt.Sprintf("birdie-blank-%d", i+1)
				question.SkillTags = []string{"grammar"}
			}
			for _, resource := range group.Resources {
				question.ResourceRefs = append(question.ResourceRefs, resource.VersionRef)
			}
			for oi, text := range input.Options {
				question.Options = append(question.Options, attempts.Option{ID: ids.NewID(), Label: string(rune('A' + oi)), Text: text})
			}
			question.CorrectOptionID = question.Options[input.Correct].ID
			group.Questions = append(group.Questions, question)
			if item.Part == 5 {
				lesson.Groups = append(lesson.Groups, group)
			}
		}
		if item.Part != 5 {
			lesson.Groups = append(lesson.Groups, group)
		}
		if err := lessoncontent.ValidateLesson(lesson); err != nil {
			t.Fatalf("Part %d: %+v", item.Part, err.(*lessoncontent.ValidationError).Issues)
		}
		lessons = append(lessons, lesson)
	}
	return lessons
}

func seedBirdieDemoLessons(t *testing.T, pool *pgxpool.Pool, lessons []attempts.Lesson) {
	t.Helper()
	ctx := t.Context()
	for _, lesson := range lessons {
		if _, err := pool.Exec(ctx, `INSERT INTO lessons (id,slug,title,description,toeic_part,skill,status,created_by,published_at)
			VALUES ($1,$2,$3,$4,$5,$6,'published',(SELECT id FROM users WHERE email='quest-admin@example.test'),now())`,
			lesson.ID, fmt.Sprintf("birdie-demo-part-%d", lesson.ToeicPart), lesson.Title, lesson.Description, lesson.ToeicPart, lesson.Skill); err != nil {
			t.Fatal(err)
		}
		for _, teaching := range lesson.Teachings {
			if _, err := pool.Exec(ctx, `INSERT INTO teachings (id,lesson_id,kind,title,body_md,position,display_phase)
				VALUES ($1,$2,$3,$4,$5,$6,$7)`, teaching.ID, lesson.ID, teaching.Kind, teaching.Title, teaching.Body, teaching.Position, teaching.DisplayPhase); err != nil {
				t.Fatal(err)
			}
		}
		position := 0
		for _, group := range lesson.Groups {
			for _, question := range group.Questions {
				position++
				if _, err := pool.Exec(ctx, `INSERT INTO questions (id,lesson_id,prompt,position,explanation) VALUES ($1,$2,$3,$4,$5)`,
					question.ID, lesson.ID, question.Prompt, position, question.Explanation); err != nil {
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
		payload, err := persistence.EncodeLesson(lesson)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO fg04_lesson_manifests (lesson_id,content_version,payload) VALUES ($1,$2,$3)`, lesson.ID, lesson.Version, payload); err != nil {
			t.Fatal(err)
		}
	}
}

func TestBirdieDemoLessonContent(t *testing.T) {
	lessons := loadBirdieDemoLessons(t)
	if len(lessons) != 6 {
		t.Fatalf("expected six demo lessons, got %d", len(lessons))
	}
	for i, lesson := range lessons {
		part := i + 1
		if lesson.ToeicPart != part || lesson.IsTeachingOnly() != (part == 1 || part == 2 || part == 6) {
			t.Fatalf("unexpected lesson in Part %d: %s", part, lesson.Title)
		}
		questions := 0
		for _, group := range lesson.Groups {
			questions += len(group.Questions)
		}
		if !lesson.IsTeachingOnly() && questions != 3 {
			t.Fatalf("Part %d needs three questions, got %d", part, questions)
		}
	}
}
