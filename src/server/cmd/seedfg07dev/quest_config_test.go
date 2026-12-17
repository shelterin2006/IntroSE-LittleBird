package main

import (
	"strings"
	"testing"
)

func TestDecodeQuestConfigRequiresAnExplicitActivationRule(t *testing.T) {
	valid := `{"checkpointLessonIds":["first","second"],"activation":{"lessonId":"prerequisite","minimumCorrectPercent":0}}`
	cfg, err := decodeQuestConfig(strings.NewReader(valid))
	if err != nil || cfg.Activation.LessonID != "prerequisite" || *cfg.Activation.MinimumCorrectPercent != 0 {
		t.Fatalf("got %+v, %v", cfg, err)
	}
	for _, input := range []string{
		`{"checkpointLessonIds":["first","second"],"activation":{"lessonId":"prerequisite"}}`,
		strings.Replace(valid, "Percent\":0", "Percent\":101", 1),
		strings.Replace(valid, "lessonId", "lesson", 1),
		valid + "{}",
	} {
		if _, err := decodeQuestConfig(strings.NewReader(input)); err == nil {
			t.Errorf("accepted invalid config: %s", input)
		}
	}
}

func TestDecodeQuestConfigSupportsAddingOnlyTheNewSamples(t *testing.T) {
	const definition = `{"checkpointLessonIds":["first","second"],"activation":{"lessonId":"prerequisite","minimumCorrectPercent":75}}`
	config, err := decodeQuestConfig(strings.NewReader(`{"signalCheck":` + definition + `,"routePatrol":` + definition + `}`))
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := config.automaticQuests()
	if err != nil || len(catalog) != 2 || catalog[0].Sample != "signal-check" || catalog[1].Sample != "route-patrol" {
		t.Fatalf("catalog=%+v error=%v", catalog, err)
	}
}
