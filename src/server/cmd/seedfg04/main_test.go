package main

import (
	"fmt"
	"strings"
	"testing"

	"littlebird/server/modules/lessons/attempts"
	lessoncontent "littlebird/server/modules/lessons/content"
)

func TestSeedLessonsUseLearnerFacingTitles(t *testing.T) {
	for _, lesson := range seedLessons() {
		if strings.Contains(lesson.Title, "FG04") || strings.Contains(lesson.Title, "_") {
			t.Fatalf("seeded lesson shows implementation labels: %q", lesson.Title)
		}
		if lesson.Groups[0].Format == attempts.FormatSentenceCompletion && lesson.Title != "Sentence completion" {
			t.Fatalf("sentence completion title = %q", lesson.Title)
		}
	}
}

func TestSeedLessonsCoverAllFormatsWithValidUUIDs(t *testing.T) {
	lessons := seedLessons()
	if len(lessons) != 10 {
		t.Fatalf("lessons=%d want=10", len(lessons))
	}
	questions := 0
	formats := map[string]bool{}
	for _, lesson := range lessons {
		if err := lessoncontent.ValidateLesson(lesson); err != nil {
			t.Fatalf("lesson %s invalid: %v", lesson.ID, err)
		}
		formats[string(lesson.Groups[0].Format)] = true
		questions += len(lesson.Groups[0].Questions)
	}
	if len(formats) != 9 || questions != 22 {
		t.Fatalf("formats=%d questions=%d", len(formats), questions)
	}
}

func TestSeedLessonSlugsAreUniqueForRepeatedFormats(t *testing.T) {
	seen := map[string]bool{}
	for _, lesson := range seedLessons() {
		group := lesson.Groups[0]
		stableSuffix := strings.ReplaceAll(lesson.ID, "-", "")
		stableSuffix = stableSuffix[len(stableSuffix)-8:]
		slug := strings.ToLower(strings.ReplaceAll(fmt.Sprintf("fg04-p%d-%s-%s", group.ToeicPart, group.Format, stableSuffix), "_", "-"))
		if seen[slug] {
			t.Fatalf("duplicate slug %q", slug)
		}
		seen[slug] = true
	}
}

func TestFixtureUUIDIsStable(t *testing.T) {
	if got := fixtureUUID(0x50, 1); got != "50000000-0000-4000-8000-000000000001" {
		t.Fatalf("uuid=%q", got)
	}
}

func TestRunRefusesProductionBeforeOpeningDatabase(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("DATABASE_URL", "postgres://must-not-connect.invalid/littlebird")
	err := run()
	if err == nil || err.Error() != `seedfg04 refuses APP_ENV="production"; use development or test` {
		t.Fatalf("err=%v", err)
	}
}
