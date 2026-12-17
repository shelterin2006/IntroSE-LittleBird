package questdev

import (
	"fmt"
	"testing"
)

func TestQuestActivationRequiresAQualifiedStoredLessonResult(t *testing.T) {
	service := newQuestFixture(t)
	ctx := t.Context()
	const prerequisite = "f7000000-0000-4000-8000-000000000021"
	insertTestLesson(t, service.pool, prerequisite, 3)
	rule := ActivationRule{PrerequisiteLessonID: prerequisite, MinimumCorrectPercent: 75}
	lessons := [2]string{seedLesson1, seedLesson2}
	if err := SeedAutomaticQuest(ctx, service.pool, lessons, rule); err != nil {
		t.Fatal(err)
	}
	count := 0
	addAttempt := func(owner, lesson, status string, correct int) {
		t.Helper()
		count++
		id := fmt.Sprintf("f7000000-0000-4000-8000-%012d", 30+count)
		if _, err := service.pool.Exec(ctx, `INSERT INTO public.lesson_attempts
			(id, owner_id, kind, target_id, content_version, status, manifest, started_at, submitted_at)
			VALUES ($1, $2, 'lesson', $3, 1, $4, '{}', now(), CASE WHEN $4 = 'submitted' THEN now() END)`, id, owner, lesson, status); err != nil {
			t.Fatal(err)
		}
		if correct >= 0 {
			if _, err := service.pool.Exec(ctx, `INSERT INTO public.attempt_results
				(attempt_id, schema_version, total_count, correct_count, incorrect_answered_count, unanswered_count, payload)
				VALUES ($1, 1, 4, $2, 4 - $2, 0, '{}')`, id, correct); err != nil {
				t.Fatal(err)
			}
		}
	}
	addAttempt(testLearner2, prerequisite, "in_progress", -1)
	addAttempt(testLearner2, seedLesson1, "submitted", 4)
	addAttempt(testLearner2, prerequisite, "submitted", 2)
	addAttempt(testLearner2, prerequisite, "submitted", -1)
	addAttempt(testAdmin, prerequisite, "submitted", 4)
	if err := service.reconcileActivations(ctx); err != nil {
		t.Fatal(err)
	}
	if got := readSnapshot(t, service, testLearner2, scope{}); len(got.Quests) != 0 || got.Revision != 0 {
		t.Fatalf("unqualified learner received a quest: %+v", got)
	}
	if got := readSnapshot(t, service, testAdmin, scope{}); len(got.Quests) != 0 {
		t.Fatalf("admin received a learner quest: %+v", got)
	}
	addAttempt(testLearner2, prerequisite, "submitted", 3)
	if got := readSnapshot(t, service, testLearner2, scope{}); len(got.Quests) != 0 {
		t.Fatal("a read activated Quest")
	}
	if err := service.reconcileActivations(ctx); err != nil {
		t.Fatal(err)
	}
	got := readSnapshot(t, service, testLearner2, scope{})
	if len(got.Quests) != 1 || len(got.Quests[0].Checkpoints) != 2 || got.Quests[0].Status != "available" || got.Revision != 1 {
		t.Fatalf("qualified learner did not receive an available Quest: %+v", got)
	}
	rule.MinimumCorrectPercent = 100
	if err := SeedAutomaticQuest(ctx, service.pool, lessons, rule); err != nil {
		t.Fatal(err)
	}
	var storedMinimum int
	if err := service.pool.QueryRow(ctx, `SELECT minimum_correct_percent FROM fg07_dev.activation_rules
		WHERE quest_id = $1`, seedQuestID).Scan(&storedMinimum); err != nil || storedMinimum != 100 {
		t.Fatalf("updated threshold = %d, error = %v", storedMinimum, err)
	}
	restarted := New(service.pool)
	if err := restarted.reconcileActivations(ctx); err != nil {
		t.Fatal(err)
	}
	if after := readSnapshot(t, restarted, testLearner2, scope{}); len(after.Quests) != 1 || after.Revision != got.Revision {
		t.Fatalf("rule update or retry changed the existing assignment: %+v", after)
	}
}

func TestAssignQuestOnlyWritesVisibilityAndRevisionOnFirstAssignment(t *testing.T) {
	for _, tc := range []struct {
		name string
		tag  string
		want []statement
	}{
		{name: "first assignment", tag: "INSERT 0 1", want: []statement{
			{sql: "INSERT INTO fg07_dev.activity_visibility", args: []any{unitOwner, unitQuest}, tag: "INSERT 0 2"},
			revisionWrite(),
		}},
		{name: "already assigned", tag: "INSERT 0 0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			steps := []statement{
				{sql: "INSERT INTO fg07_dev.learner_revisions", args: []any{unitOwner}, tag: "INSERT 0 0"},
				ownerLock(1),
				{sql: "INSERT INTO fg07_dev.assignments", args: []any{unitOwner, unitQuest}, tag: tc.tag},
			}
			store := newScriptedStore(t, append(steps, tc.want...)...)
			if err := assignQuest(t.Context(), store, unitOwner, unitQuest); err != nil {
				t.Fatal(err)
			}
		})
	}
}
