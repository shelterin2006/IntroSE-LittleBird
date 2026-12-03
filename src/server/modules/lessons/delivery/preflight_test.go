package delivery

import (
	"encoding/json"
	"strings"
	"testing"

	"littlebird/server/modules/lessons/attempts"
)

func TestDescribePreparationDeduplicatesMediaAndOmitsProtectedBytes(t *testing.T) {
	image := attempts.Resource{VersionRef: attempts.VersionRef{ID: "image", Version: 1}, Kind: attempts.ResourcePhoto, Role: "photograph", Available: true, Body: "/media/fixtures/lesson.png"}
	hidden := attempts.Resource{VersionRef: attempts.VersionRef{ID: "private", Version: 1}, Kind: attempts.ResourceAudio, Protected: true, Available: true, Body: "https://private.example/secret.mp3"}
	groups := []attempts.Group{
		{Resources: []attempts.Resource{image, hidden, image}, Questions: make([]attempts.Question, 3)},
		{Questions: make([]attempts.Question, 4)},
	}
	got, err := DescribePreparation(PreparedTarget{attempts.VersionRef{ID: "lesson", Version: 1}, "lesson"}, "question", "mixed", groups, "https://media.example")
	if err != nil || got.QuestionCount != 7 || len(got.Resources) != 1 || got.Resources[0].MIME != "image/png" || got.Limits.Concurrency != 3 {
		t.Fatalf("preparation: %+v %v", got, err)
	}
	raw, err := json.Marshal(got)
	if err != nil || strings.Contains(string(raw), "private.example") {
		t.Fatal("protected media disclosed")
	}
	for _, bad := range []string{"https://other.example/image.png", "//media.example/image.png", "/media/fixtures/../image.png", "/media/fixtures/wrong.mp3", "https://media.example/image.png?secret=1"} {
		groups[0].Resources[0].Body = bad
		if _, err := DescribePreparation(PreparedTarget{}, "question", "", groups, "https://media.example"); err == nil {
			t.Fatalf("unsafe media accepted: %s", bad)
		}
	}
}
