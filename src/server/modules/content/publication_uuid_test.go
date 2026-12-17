package content

import (
	"testing"
	"time"

	"littlebird/server/modules/lessons/persistence"
)

func TestCompileDraftPublicationPart6And7UsesValidUUIDsAndAttemptResourceRef(t *testing.T) {
	passage := "Notice: The office pantry [1] close at 4 PM today for [2]. Please [3] your items before [4]."
	for _, part := range []int{6, 7} {
		draft := Lesson{
			ID:        "1b95eaba-a032-4b1d-ba5b-60287d0f0c05",
			Slug:      "s5-test-reading-uuid",
			Title:     "Part reading practice",
			ToeicPart: part,
			Skill:     "reading",
			Status:    StatusDraft,
			Version:   1,
			CreatedAt: time.Now().UTC(),
		}
		count := 4
		if part == 7 {
			count = 2
		}
		questions := make([]Question, 0, count)
		for i := 1; i <= count; i++ {
			qID := "2b95eaba-a032-4b1d-ba5b-60287d0f0c0" + string(rune('0'+i))
			optPrefix := "3b95eaba-a032-4b1d-ba5b-60287d0f0c" + string(rune('0'+i))
			questions = append(questions, Question{
				ID:       qID,
				LessonID: draft.ID,
				Position: i,
				Type:     "single_choice",
				Prompt:   "Choose the best answer.",
				Passage:  &passage,
				Options: []Option{
					{ID: optPrefix + "1", Label: "A", Text: "Option A"},
					{ID: optPrefix + "2", Label: "B", Text: "Option B"},
					{ID: optPrefix + "3", Label: "C", Text: "Option C"},
					{ID: optPrefix + "4", Label: "D", Text: "Option D"},
				},
				CorrectOptionID: optPrefix + "1",
				Explanation:     "Option A fits the context.",
			})
		}

		raw, err := CompileDraftPublicationWithTeachings(draft, questions, nil, nil)
		if err != nil {
			t.Fatalf("part %d compile error: %v", part, err)
		}
		lesson, err := persistence.DecodeLesson(raw)
		if err != nil {
			t.Fatalf("part %d decode error: %v", part, err)
		}
		if len(lesson.Groups) != 1 || len(lesson.Groups[0].Resources) != 1 {
			t.Fatalf("part %d expected 1 group & 1 resource, got %+v", part, lesson.Groups)
		}
		group := lesson.Groups[0]
		res := group.Resources[0]
		if !validID(group.ID) {
			t.Errorf("part %d group.ID = %q is not a valid UUID", part, group.ID)
		}
		if !validID(res.ID) {
			t.Errorf("part %d resource.ID = %q is not a valid UUID", part, res.ID)
		}
		wantRef := "/api/v1/attempts/{attemptId}/resources/" + res.ID
		if res.AccessRef != wantRef {
			t.Errorf("part %d resource.AccessRef = %q, want %q", part, res.AccessRef, wantRef)
		}
	}
}
