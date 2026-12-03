package content

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"testing"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/persistence"
)

const (
	practiceTestMap      = "00000000-0000-4000-8000-000000000041"
	practiceTestLocation = "00000000-0000-4000-8000-000000000042"
	practiceTestPath     = "/api/v1/admin/map-locations/" + practiceTestLocation + "/practice-sets"
)

func TestPracticeSetGenerationHTTPRespectsBankApprovalAndWritesDraftOnly(t *testing.T) {
	e := newTestEnv(t)
	body := `{"targetLevel":2,"setKey":"grammar"}`
	e.expect(e.call("learner", http.MethodPost, practiceTestPath, body), http.StatusForbidden, "", nil)
	e.expect(e.admin(http.MethodPost, practiceTestPath, `{"targetLevel":2,"setKey":"grammar","alpha":99}`), http.StatusBadRequest, "", nil)
	e.expect(e.admin(http.MethodPost, practiceTestPath, body), http.StatusNotFound, "", nil)

	seedPracticePolicy(t, e)
	lessonID, group, questionID := seedPracticeBank(t, e)
	e.expect(e.admin(http.MethodPost, practiceTestPath, body), http.StatusUnprocessableEntity, "NO_MATCHING_SET", nil)
	var draftCount, seriesCount int
	if err := e.pool.QueryRow(context.Background(), `SELECT
		(SELECT count(*) FROM practice_set_revisions), (SELECT count(*) FROM practice_set_series)`).Scan(&draftCount, &seriesCount); err != nil {
		t.Fatal(err)
	}
	if draftCount != 0 || seriesCount != 0 {
		t.Fatalf("no-match wrote %d drafts and %d series", draftCount, seriesCount)
	}

	practiceExec(t, e, `INSERT INTO practice_bank_groups (lesson_id, content_version, group_id, group_version, review_ref, rights_basis)
		VALUES ($1, 1, $2, 1, 'fg04-curriculum-review', 'project-authored')`, lessonID, group.ID)
	response := e.admin(http.MethodPost, practiceTestPath, body)
	var draft struct {
		RevisionID           string `json:"revisionId"`
		Status               string `json:"status"`
		ItemCount            int    `json:"itemCount"`
		DifficultyHundredths int    `json:"difficultyHundredths"`
	}
	e.expect(response, http.StatusCreated, "", &draft)
	if draft.RevisionID == "" || draft.Status != "draft" || draft.ItemCount != 1 || draft.DifficultyHundredths != 24000 {
		t.Fatalf("draft = %+v; want a 240.00 unpublished one-item set", draft)
	}
	if bytes.Contains(response.Raw, []byte("correctOptionId")) || bytes.Contains(response.Raw, []byte(group.Questions[0].CorrectOptionID)) {
		t.Fatalf("response disclosed answer key: %s", response.Raw)
	}
	practiceExec(t, e, `UPDATE questions SET difficulty_level = 3 WHERE id = $1`, questionID)
	var weight int
	var lessonLinked bool
	if err := e.pool.QueryRow(context.Background(), `SELECT m.difficulty_level, s.lesson_id IS NOT NULL
		FROM practice_set_members m JOIN practice_set_revisions r ON r.id = m.revision_id
		JOIN practice_set_series s ON s.id = r.series_id WHERE m.revision_id = $1 AND m.question_id = $2`,
		draft.RevisionID, questionID).Scan(&weight, &lessonLinked); err != nil {
		t.Fatal(err)
	}
	if weight != 2 || lessonLinked {
		t.Fatalf("draft lost original rating or created a lesson: rating=%d linked=%v", weight, lessonLinked)
	}
	for _, target := range []struct{ query, id string }{
		{`DELETE FROM practice_set_blueprints WHERE location_id = $1`, practiceTestLocation},
		{`DELETE FROM questions WHERE id = $1`, questionID},
	} {
		_, err := e.pool.Exec(context.Background(), target.query, target.id)
		if !errors.Is(mapDeleteError(err), ErrReferenced) {
			t.Fatalf("removing a pinned dependency must fail: %s: %v", target.query, err)
		}
	}
}

func TestPracticeSetGenerationRetriesSameDraftAfterBankChange(t *testing.T) {
	e := newTestEnv(t)
	seedPracticePolicy(t, e)
	lessonID, group, questionID := seedPracticeBank(t, e)
	practiceExec(t, e, `INSERT INTO practice_bank_groups (lesson_id, content_version, group_id, group_version, review_ref, rights_basis)
		VALUES ($1, 1, $2, 1, 'review', 'project-authored')`, lessonID, group.ID)
	ctx := context.Background()
	request := practiceDraftRequest{TargetLevel: 2, SetKey: "grammar"}
	first, replay, err := e.svc.generatePracticeDraft(ctx, testAdminID, practiceTestLocation, "draft-request", request)
	if err != nil || replay || first.RevisionID == "" {
		t.Fatalf("first draft = %+v, replay=%t, err=%v", first, replay, err)
	}
	practiceExec(t, e, `UPDATE questions SET difficulty_level = NULL, difficulty_status = NULL WHERE id = $1`, questionID)
	again, replay, err := e.svc.generatePracticeDraft(ctx, testAdminID, practiceTestLocation, "draft-request", request)
	if err != nil || !replay || again.RevisionID != first.RevisionID || again.DifficultyHundredths != 24000 {
		t.Fatalf("retried draft = %+v, replay=%t, err=%v; want original", again, replay, err)
	}
	request.SetKey = "other"
	if _, _, err := e.svc.generatePracticeDraft(ctx, testAdminID, practiceTestLocation, "draft-request", request); !errors.Is(err, errPracticeIdempotencyConflict) {
		t.Fatalf("same key with different request = %v, want conflict", err)
	}
}

func TestPracticeSetGenerationConcurrentRetriesCommitOneDraft(t *testing.T) {
	e := newTestEnv(t)
	seedPracticePolicy(t, e)
	lessonID, group, _ := seedPracticeBank(t, e)
	practiceExec(t, e, `INSERT INTO practice_bank_groups (lesson_id, content_version, group_id, group_version, review_ref, rights_basis)
		VALUES ($1, 1, $2, 1, 'review', 'project-authored')`, lessonID, group.ID)

	type result struct {
		id     string
		replay bool
		err    error
	}
	start := make(chan struct{})
	results := make(chan result, 2)
	for range 2 {
		go func() {
			<-start
			draft, replay, err := e.svc.generatePracticeDraft(context.Background(), testAdminID, practiceTestLocation,
				"concurrent-draft", practiceDraftRequest{TargetLevel: 2, SetKey: "grammar"})
			results <- result{id: draft.RevisionID, replay: replay, err: err}
		}()
	}
	close(start)
	first, second := <-results, <-results
	if first.err != nil || second.err != nil || first.id == "" || first.id != second.id || first.replay == second.replay {
		t.Fatalf("concurrent drafts = %+v and %+v, want one creation and one replay", first, second)
	}
}

func TestPracticeSetGenerationDistinguishesUnavailableBankAndRollsBackWriteFailure(t *testing.T) {
	e := newTestEnv(t)
	seedPracticePolicy(t, e)
	lessonID, group, _ := seedPracticeBank(t, e)
	practiceExec(t, e, `INSERT INTO practice_bank_groups (lesson_id,content_version,group_id,group_version,review_ref,rights_basis)
		VALUES ($1,1,$2,1,'review','project-authored')`, lessonID, group.ID)
	body := `{"targetLevel":2,"setKey":"grammar"}`
	practiceExec(t, e, `ALTER TABLE practice_bank_groups RENAME TO temporarily_missing_practice_bank`)
	e.expect(e.admin(http.MethodPost, practiceTestPath, body), 503, "PRACTICE_SET_UNAVAILABLE", nil)
	practiceExec(t, e, `ALTER TABLE temporarily_missing_practice_bank RENAME TO practice_bank_groups`)
	practiceExec(t, e, `ALTER TABLE practice_set_members ADD CONSTRAINT test_abort_member_write CHECK (difficulty_level <> 2)`)
	e.expect(e.admin(http.MethodPost, practiceTestPath, body), 500, "", nil)
	var count int
	if err := e.pool.QueryRow(context.Background(), `SELECT (SELECT count(*) FROM practice_set_series)
		+ (SELECT count(*) FROM practice_set_revisions) + (SELECT count(*) FROM lesson_placements)`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("failed draft wrote %d rows, query error %v", count, err)
	}
}

func seedPracticePolicy(t *testing.T, e *testEnv) {
	t.Helper()
	practiceExec(t, e, `INSERT INTO game_maps (id, slug, title, asset_key) VALUES ($1, 'practice', 'Practice', 'practice')`, practiceTestMap)
	practiceExec(t, e, `INSERT INTO map_locations (id, map_id, slug, title, kind, toeic_part, x, y, position)
		VALUES ($1, $2, 'grammar', 'Grammar', 'training', 5, 0, 0, 1)`, practiceTestLocation, practiceTestMap)
	practiceExec(t, e, `INSERT INTO practice_map_policies (map_id, version, alpha_hundredths, active)
		VALUES ($1, 1, 12000, true)`, practiceTestMap)
	practiceExec(t, e, `INSERT INTO practice_set_blueprints (location_id, target_level, set_key, version, title, knowledge_tags, min_items, max_items, active)
		VALUES ($1, 2, 'grammar', 1, 'Grammar practice', ARRAY['grammar'], 1, 1, true)`, practiceTestLocation)
}

func seedPracticeBank(t *testing.T, e *testEnv) (string, attempts.Group, string) {
	t.Helper()
	lesson, questions := e.publishedReadingLesson("practice-bank")
	group := practiceQuestionGroup("00000000-0000-4000-8000-000000000043", 2).group
	q := &group.Questions[0]
	q.ID = questions[0].ID
	q.CorrectOptionID = questions[0].CorrectOptionID
	for i := range questions[0].Options {
		q.Options[i].ID = questions[0].Options[i].ID
	}
	if err := e.pool.QueryRow(context.Background(), `INSERT INTO question_options (question_id,label,text)
		VALUES ($1,'D','Fourth fixture option') RETURNING id::text`, q.ID).Scan(&q.Options[3].ID); err != nil {
		t.Fatal(err)
	}
	payload, err := persistence.EncodeLesson(attempts.Lesson{
		VersionRef: attempts.VersionRef{ID: lesson.ID, Version: lesson.Version},
		Title:      lesson.Title, Published: true, Groups: []attempts.Group{group},
	})
	if err != nil {
		t.Fatal(err)
	}
	practiceExec(t, e, `INSERT INTO fg04_lesson_manifests (lesson_id, content_version, payload)
		VALUES ($1, $2, $3)
		ON CONFLICT (lesson_id) DO UPDATE
		SET content_version=EXCLUDED.content_version, payload=EXCLUDED.payload`, lesson.ID, lesson.Version, payload)
	practiceExec(t, e, `UPDATE questions SET difficulty_level = 2, difficulty_status = 'reviewed' WHERE id = $1`, q.ID)
	return lesson.ID, group, q.ID
}

func practiceExec(t *testing.T, e *testEnv, sql string, args ...any) {
	t.Helper()
	if _, err := e.pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatal(err)
	}
}
