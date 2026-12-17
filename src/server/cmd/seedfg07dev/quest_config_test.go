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
