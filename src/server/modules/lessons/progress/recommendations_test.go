package progress

import (
	"reflect"
	"testing"
)

func TestStudyRankingUsesPracticeThenPlacementWithinAction(t *testing.T) {
	input := StudyInputs{
		DailyMinutes: 30,
		WeakSkills:   []string{"reading"},
		Candidates: []StudyLesson{
			{"p7", "Comprehension", 7}, {"p5", "Sentences", 5}, {"p2", "Reply", 2},
		},
	}
	check := func(ids, reasons []string) {
		t.Helper()
		var actualIDs, actualReasons []string
		for _, item := range RankStudy(input).Items {
			actualIDs = append(actualIDs, item.LessonID)
			actualReasons = append(actualReasons, item.Reason)
		}
		if !reflect.DeepEqual(actualIDs, ids) || !reflect.DeepEqual(actualReasons, reasons) {
			t.Fatalf("got %v %v; want %v %v", actualIDs, actualReasons, ids, reasons)
		}
	}
	check([]string{"p5", "p7", "p2"}, []string{"placement_weak_skill", "placement_weak_skill", "explore_unassessed_part"})
	input.Practice = []PartTotals{{ToeicPart: 2, CorrectCount: 2, TotalCount: 5}, {ToeicPart: 5, CorrectCount: 3, TotalCount: 5}}
	check([]string{"p2", "p7", "p5"}, []string{"weak_practice_part", "placement_weak_skill", "maintain_practice"})
	attempt := "active"
	input.Lessons = []LessonProgress{{LessonID: "p5", ActiveAttemptID: &attempt}, {LessonID: "p2", SubmittedCount: 1}}
	check([]string{"p5", "p7", "p2"}, []string{"maintain_practice", "placement_weak_skill", "weak_practice_part"})
	items := RankStudy(input).Items
	if items[0].Action != "resume" || items[0].AttemptID == nil || *items[0].AttemptID != attempt ||
		items[1].Action != "start" || items[1].AttemptID != nil || items[2].Action != "review" || items[2].AttemptID != nil {
		t.Fatalf("actions: %+v", items)
	}
}

func TestStudyBudgetAndExactRatio(t *testing.T) {
	for _, tc := range []struct{ minutes, limit int }{{0, 1}, {14, 1}, {15, 2}, {29, 2}, {30, 3}} {
		input := StudyInputs{
			DailyMinutes: tc.minutes,
			Candidates:   []StudyLesson{{"b", "B", 2}, {"a", "A", 2}, {"c", "C", 1}},
			Practice: []PartTotals{
				{ToeicPart: 1, CorrectCount: 59999, TotalCount: 100000},
				{ToeicPart: 2, CorrectCount: 59998, TotalCount: 100000},
			},
		}
		page := RankStudy(input)
		if len(page.Items) != tc.limit || page.Items[0].LessonID != "a" || page.PolicyVersion != "study-v1" ||
			!reflect.DeepEqual(page, RankStudy(input)) {
			t.Fatalf("minutes %d: %+v", tc.minutes, page)
		}
	}
	if items := RankStudy(StudyInputs{}).Items; items == nil || len(items) != 0 {
		t.Fatalf("empty items = %#v", items)
	}
}
