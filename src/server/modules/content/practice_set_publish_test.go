package content

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/grading"
	"littlebird/server/modules/lessons/persistence"
	lessonpostgres "littlebird/server/modules/lessons/persistence/postgres"
)

func TestReviewedPracticePublicationKeepsStableBinding(t *testing.T) {
	e := newTestEnv(t)
	seedPracticePolicy(t, e)
	practiceExec(t, e, `UPDATE game_maps SET status='published' WHERE id=$1`, practiceTestMap)
	practiceExec(t, e, `UPDATE map_locations SET status='published' WHERE id=$1`, practiceTestLocation)
	lessonID, group, questionID := seedPracticeBank(t, e)
	practiceExec(t, e, `INSERT INTO practice_bank_groups (lesson_id,content_version,group_id,group_version,review_ref,rights_basis)
		VALUES ($1,1,$2,1,'review','project-authored')`, lessonID, group.ID)
	route := func(revisionID, action string) string {
		return "/api/v1/admin/practice-sets/" + revisionID + "/" + action
	}
	generate := func() practiceDraft {
		t.Helper()
		var draft practiceDraft
		e.expect(e.admin(http.MethodPost, practiceTestPath, `{"targetLevel":2,"setKey":"grammar"}`), 201, "", &draft)
		return draft
	}
	type binding struct{ LessonID, PlacementID string }
	first := generate()
	e.expect(e.call("learner", http.MethodPost, route(first.RevisionID, "review"), "{}"), 403, "", nil)
	e.expect(e.admin(http.MethodPost, route(first.RevisionID, "publish"), "{}"), 409, "PRACTICE_SET_REVIEW_REQUIRED", nil)
	e.expect(e.admin(http.MethodPost, route(first.RevisionID, "review"), "{}"), 200, "", nil)
	practiceExec(t, e, `UPDATE map_locations SET required_level=3 WHERE id=$1`, practiceTestLocation)
	e.expect(e.admin(http.MethodPost, route(first.RevisionID, "publish"), "{}"), 409, "PRACTICE_SET_STALE", nil)
	practiceExec(t, e, `UPDATE map_locations SET required_level=1 WHERE id=$1`, practiceTestLocation)
	var originalManifest []byte
	if err := e.pool.QueryRow(context.Background(), `SELECT payload FROM fg04_lesson_manifests WHERE lesson_id=$1`, lessonID).Scan(&originalManifest); err != nil {
		t.Fatal(err)
	}
	changed, err := persistence.DecodeLesson(originalManifest)
	if err != nil {
		t.Fatal(err)
	}
	changed.Groups[0].Questions[0].Prompt = "Changed under the same source version."
	changedManifest, err := persistence.EncodeLesson(changed)
	if err != nil {
		t.Fatal(err)
	}
	practiceExec(t, e, `UPDATE fg04_lesson_manifests SET payload=$2 WHERE lesson_id=$1`, lessonID, changedManifest)
	e.expect(e.admin(http.MethodPost, route(first.RevisionID, "publish"), "{}"), 409, "PRACTICE_SET_STALE", nil)
	practiceExec(t, e, `UPDATE fg04_lesson_manifests SET payload=$2 WHERE lesson_id=$1`, lessonID, originalManifest)
	practiceExec(t, e, `DELETE FROM question_options WHERE question_id=$1 AND label='D'`, questionID)
	e.expect(e.admin(http.MethodPost, route(first.RevisionID, "publish"), "{}"), 409, "PRACTICE_SET_STALE", nil)
	var active bool
	if err := e.pool.QueryRow(context.Background(), `SELECT EXISTS (SELECT 1 FROM lesson_placements)
		OR EXISTS (SELECT 1 FROM practice_set_series WHERE lesson_id IS NOT NULL)`).Scan(&active); err != nil || active {
		t.Fatalf("failed publication left an active binding: %t (%v)", active, err)
	}
	practiceExec(t, e, `INSERT INTO question_options (id,question_id,label,text) VALUES ($1,$2,'D','Fourth fixture option')`,
		group.Questions[0].Options[3].ID, questionID)
	var published binding
	e.expect(e.admin(http.MethodPost, route(first.RevisionID, "publish"), "{}"), 200, "", &published)
	if published.LessonID == "" || published.LessonID == lessonID || published.PlacementID == "" {
		t.Fatalf("invalid generated lesson binding: %+v", published)
	}
	ctx := context.Background()
	seedPracticeLearnerEXP(t, e, 200)
	service := attempts.NewService(lessonpostgres.NewStore(e.pool), lessonpostgres.UUIDGenerator{}, lessonpostgres.Clock{}, attempts.WithGrader(grading.Grade))
	oldAttempt, err := service.StartPractice(ctx, testLearnerID, practiceTestLocation, published.PlacementID)
	if err != nil || oldAttempt.Manifest.Target.Version != first.Revision {
		t.Fatalf("old attempt = %+v, %v", oldAttempt.Manifest.Target, err)
	}
	e.expect(e.admin(http.MethodPost, "/api/v1/admin/lessons/"+published.LessonID+"/archive", "{}"), 409, "", nil)
	second := generate()
	e.expect(e.admin(http.MethodPost, route(second.RevisionID, "review"), "{}"), 200, "", nil)
	practiceExec(t, e, `UPDATE questions SET difficulty_level=3 WHERE id=$1`, questionID)
	e.expect(e.admin(http.MethodPost, route(second.RevisionID, "publish"), "{}"), 409, "PRACTICE_SET_STALE", nil)
	practiceExec(t, e, `UPDATE questions SET difficulty_level=2 WHERE id=$1`, questionID)
	var replayed binding
	type result struct {
		binding practiceBinding
		err     error
	}
	start := make(chan struct{})
	results := make(chan result, 2)
	for range 2 {
		go func() {
			<-start
			binding, err := e.svc.publishPracticeDraft(ctx, second.RevisionID)
			results <- result{binding, err}
		}()
	}
	close(start)
	for range 2 {
		got := <-results
		if got.err != nil || got.binding.LessonID != published.LessonID || got.binding.PlacementID != published.PlacementID {
			t.Fatalf("concurrent publication changed binding: %+v", got)
		}
	}
	e.expect(e.admin(http.MethodPost, route(first.RevisionID, "publish"), "{}"), 200, "", &replayed)
	if replayed != published {
		t.Fatalf("series binding changed: published=%+v replay=%+v", published, replayed)
	}
	newAttempt, err := service.StartPractice(ctx, testLearnerID, practiceTestLocation, published.PlacementID)
	if err != nil || newAttempt.Manifest.Target.Version != second.Revision {
		t.Fatalf("new attempt = %+v, %v", newAttempt.Manifest.Target, err)
	}
	practiceExec(t, e, `UPDATE lesson_exp_awards SET amount=500 WHERE owner_id=$1`, testLearnerID)
	if _, err := service.StartPractice(ctx, testLearnerID, practiceTestLocation, published.PlacementID); !errors.Is(err, attempts.ErrNotFound) {
		t.Fatalf("higher level started a lower-level placement: %v", err)
	}
	owned, err := service.Read(ctx, testLearnerID, oldAttempt.ID)
	if err != nil || owned.Manifest.Target.Version != first.Revision {
		t.Fatalf("old owned attempt no longer resumes: %+v, %v", owned.Manifest.Target, err)
	}
	for _, attempt := range []attempts.Attempt{oldAttempt, newAttempt} {
		if _, err := service.SaveAnswer(ctx, testLearnerID, attempt.ID, questionID, group.Questions[0].CorrectOptionID); err != nil {
			t.Fatal(err)
		}
		grade, err := service.Submit(ctx, testLearnerID, attempt.ID)
		if err != nil || grade.CorrectCount != 1 || grade.TotalCount != 1 {
			t.Fatalf("grade = %+v, %v", grade, err)
		}
	}
	var version, history int
	err = e.pool.QueryRow(ctx, `SELECT version, (
		SELECT count(*) FROM practice_set_revisions WHERE published_payload IS NOT NULL
	) FROM lessons WHERE id=$1`, published.LessonID).Scan(&version, &history)
	if err != nil || version != second.Revision || history != 2 {
		t.Fatalf("version=%d history=%d err=%v", version, history, err)
	}
	var exp int
	if err := e.pool.QueryRow(ctx, `SELECT coalesce(sum(amount),0) FROM lesson_exp_awards WHERE owner_id=$1 AND lesson_id=$2`,
		testLearnerID, published.LessonID).Scan(&exp); err != nil || exp != 10 {
		t.Fatalf("completion XP = %d, %v; want a single 10 XP award", exp, err)
	}
}

func seedPracticeLearnerEXP(t *testing.T, e *testEnv, exp int) {
	t.Helper()
	practiceExec(t, e, `WITH attempt AS (
		INSERT INTO lesson_attempts (id,owner_id,kind,target_id,content_version,status,manifest,started_at,submitted_at)
		VALUES (gen_random_uuid(),$1,'lesson',gen_random_uuid(),1,'submitted','{}',now(),now()) RETURNING id,owner_id,target_id
	), result AS (
		INSERT INTO attempt_results (attempt_id,schema_version,total_count,correct_count,incorrect_answered_count,unanswered_count,payload)
		SELECT id,1,1,1,0,0,'{}' FROM attempt RETURNING attempt_id
	)
	INSERT INTO lesson_exp_awards (owner_id,lesson_id,attempt_id,amount,policy_version)
	SELECT owner_id,target_id,id,$2,'test' FROM attempt JOIN result ON id=attempt_id`, testLearnerID, exp)
}
