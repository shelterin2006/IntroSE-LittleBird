package questdev

import (
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/server/modules/lessons/attempts"
	lessonpersistence "littlebird/server/modules/lessons/persistence"
	"littlebird/server/modules/lessons/testsupport"
)

const (
	testLearner1 = "f7000000-0000-4000-8000-000000000001"
	testLearner2 = "f7000000-0000-4000-8000-000000000002"
	testAdmin    = "f7000000-0000-4000-8000-000000000003"
)

func newQuestFixture(t *testing.T) *Service {
	t.Helper()
	pool := newTestDatabase(t)
	migrateDev(t, pool)
	ctx := t.Context()
	if _, err := pool.Exec(ctx, `INSERT INTO users (id, email, password_hash, role)
		VALUES ($1, 'one@fg07.test', '!x', 'learner'), ($2, 'two@fg07.test', '!x', 'learner'),
			($3, 'admin@fg07.test', '!x', 'admin')`, testLearner1, testLearner2, testAdmin); err != nil {
		t.Fatal(err)
	}
	for number, id := range []string{seedLesson1, seedLesson2} {
		insertTestLesson(t, pool, id, number+1)
	}
	if err := Seed(ctx, pool, []string{"one@fg07.test"}); err != nil {
		t.Fatal(err)
	}
	return New(pool)
}

func insertTestLesson(t *testing.T, pool *pgxpool.Pool, id string, number int) {
	t.Helper()
	ctx := t.Context()
	lesson := testsupport.DiagnosticBaseline()[1]
	lesson.ID = id
	group := &lesson.Groups[0]
	testID := func(kind, index int) string {
		return fmt.Sprintf("f7%02x0000-0000-4000-8000-%06x%06x", kind, number, index)
	}
	group.ID = testID(1, 1)
	for i := range group.Resources {
		group.Resources[i].ID = testID(2, i+1)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO lessons (id, slug, title, toeic_part, skill, status, version, created_by, published_at)
		VALUES ($1, $2, $3, 7, 'reading', 'published', 1, $4, now())`, id,
		fmt.Sprintf("fg07-test-%d", number), lesson.Title, testAdmin); err != nil {
		t.Fatal(err)
	}
	for i := range group.Questions {
		question := &group.Questions[i]
		question.ID = testID(3, i+1)
		question.GroupID = group.ID
		for j := range question.ResourceRefs {
			question.ResourceRefs[j].ID = group.Resources[j].ID
		}
		if _, err := pool.Exec(ctx, `INSERT INTO questions (id, lesson_id, prompt, position, explanation)
			VALUES ($1, $2, $3, $4, $5)`, question.ID, id, question.Prompt, i+1, question.Explanation); err != nil {
			t.Fatal(err)
		}
		for j := range question.Options {
			option := &question.Options[j]
			option.ID = testID(4, (i+1)*10+j+1)
			if _, err := pool.Exec(ctx, `INSERT INTO question_options (id, question_id, label, text)
				VALUES ($1, $2, $3, $4)`, option.ID, question.ID, option.Label, option.Text); err != nil {
				t.Fatal(err)
			}
		}
		question.CorrectOptionID = question.Options[0].ID
	}
	payload, err := lessonpersistence.EncodeLesson(lesson)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO fg04_lesson_manifests (lesson_id, content_version, payload) VALUES ($1, 1, $2)`, id, payload); err != nil {
		t.Fatal(err)
	}
}

func readSnapshot(t *testing.T, service *Service, owner string, selected scope) Snapshot {
	t.Helper()
	snapshot, err := service.read(t.Context(), owner, selected)
	if err != nil {
		t.Fatal(err)
	}
	return snapshot
}

func TestReadOrdersAssignedCheckpointsWithoutWriting(t *testing.T) {
	service := newQuestFixture(t)
	empty := readSnapshot(t, service, testLearner2, scope{})
	if empty.Revision != 0 || len(empty.Quests) != 0 || empty.Quests == nil {
		t.Fatalf("expected valid empty snapshot: %+v", empty)
	}
	assigned := readSnapshot(t, service, testLearner1, scope{})
	checkpoints := assigned.Quests[0].Checkpoints
	if assigned.Revision != 1 || checkpoints[0].ID != seedCheckpoint1 || checkpoints[1].ID != seedCheckpoint2 ||
		checkpoints[0].LessonID != seedLesson1 || !reflect.DeepEqual(checkpoints[0].AllowedActions, []string{"start"}) ||
		checkpoints[1].LockReason != "Complete First briefing first." || len(checkpoints[1].AllowedActions) != 0 ||
		len(assigned.Grants) != 0 || len(assigned.PendingRewards) != 0 || len(assigned.Zones) != 1 || assigned.Zones[0].UnlockPending {
		t.Fatalf("unexpected assigned snapshot: %+v", assigned)
	}
	before := recordCounts(t, service)
	for range 2 {
		if snapshot := readSnapshot(t, service, testLearner1, scope{}); !reflect.DeepEqual(snapshot, assigned) {
			t.Fatal("GET altered or observed inconsistent state")
		}
	}
	if _, err := service.read(t.Context(), testLearner2, scope{questID: seedQuestID}); !errors.Is(err, attempts.ErrNotFound) {
		t.Fatalf("unassigned quest: %v", err)
	}
	if err := Seed(t.Context(), service.pool, []string{"ONE@fg07.test"}); err != nil {
		t.Fatal(err)
	}
	if after := recordCounts(t, service); before != after {
		t.Fatalf("reads, denials or repeated seed wrote records: before=%v after=%v", before, after)
	}
}

func recordCounts(t *testing.T, service *Service) (counts [8]int64) {
	t.Helper()
	err := service.pool.QueryRow(t.Context(), `SELECT
		(SELECT count(*) FROM public.lesson_attempts),
		(SELECT count(*) FROM public.attempt_results),
		(SELECT count(*) FROM fg07_dev.bindings),
		(SELECT count(*) FROM fg07_dev.launch_operations),
		(SELECT count(*) FROM fg07_dev.intents),
		(SELECT count(*) FROM fg07_dev.evaluations),
		(SELECT count(*) FROM fg07_dev.outcomes),
		(SELECT COALESCE(sum(revision), 0) FROM fg07_dev.learner_revisions)`).
		Scan(&counts[0], &counts[1], &counts[2], &counts[3], &counts[4], &counts[5], &counts[6], &counts[7])
	if err != nil {
		t.Fatal(err)
	}
	return counts
}
