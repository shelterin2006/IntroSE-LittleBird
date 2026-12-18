package content

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"littlebird/server/modules/lessons/attempts"
	lessondelivery "littlebird/server/modules/lessons/delivery"
	lessonpersistence "littlebird/server/modules/lessons/persistence"
)

const missingID = "00000000-0000-4000-8000-000000000999"

func TestQuestionEditsRequireMatchingDraftRevisionWhenProvided(t *testing.T) {
	e := newTestEnv(t)
	lesson := e.createLesson("revision-bound-questions", 5, SkillReading)
	lessonRoute := "/api/v1/admin/lessons/" + lesson.ID
	var snapshot LessonDetailDTO
	e.expect(e.admin(http.MethodGet, lessonRoute, nil), http.StatusOK, "", &snapshot)
	if snapshot.DraftRevision < 1 {
		t.Fatalf("draft revision missing: %+v", snapshot)
	}
	stale := snapshot.DraftRevision
	item := QuestionWrite{BaseRevision: &stale, Prompt: "She ___ early.", Position: 1, Type: TypeSingleChoice, Explanation: "Grammar", CorrectOptionLabel: "B", Options: []OptionWrite{{"A", "arrive"}, {"B", "arrives"}, {"C", "arriving"}, {"D", "arrival"}}}
	var question AuthoringQuestionDTO
	e.expect(e.admin(http.MethodPost, lessonRoute+"/questions", item), http.StatusCreated, "", &question)
	questionRoute := "/api/v1/admin/questions/" + question.ID
	item.Prompt = "Changed prompt"
	e.expect(e.admin(http.MethodPatch, questionRoute, item), http.StatusConflict, "STALE_VERSION", nil)
	e.expect(e.admin(http.MethodDelete, questionRoute+"?baseRevision="+strconv.FormatInt(stale, 10), nil), http.StatusConflict, "STALE_VERSION", nil)
	e.expect(e.admin(http.MethodGet, lessonRoute, nil), http.StatusOK, "", &snapshot)
	if len(snapshot.Questions) != 1 || snapshot.Questions[0].Prompt == item.Prompt || snapshot.DraftRevision == stale {
		t.Fatalf("stale edits changed the stored draft: %+v", snapshot)
	}
	item.BaseRevision = &snapshot.DraftRevision
	e.expect(e.admin(http.MethodPatch, questionRoute, item), http.StatusOK, "", &question)
}

func TestAdminPublishCompilesPersistedDraftDefinition(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	lesson := e.createLesson("compiled-admin-draft", 5, SkillReading)
	row, err := e.svc.CreateQuestion(ctx, lesson.ID, QuestionWrite{Prompt: "She ___ early.", Position: 1, Type: TypeSingleChoice, Explanation: "Grammar", CorrectOptionLabel: "B", Options: []OptionWrite{{"A", "arrive"}, {"B", "arrives"}, {"C", "arriving"}, {"D", "arrival"}}})
	if err != nil {
		t.Fatal(err)
	}
	group := attempts.Group{VersionRef: attempts.VersionRef{ID: row.ID, Version: 1}, ToeicPart: 5, Format: attempts.FormatSentenceCompletion, Convention: attempts.ConventionStandard, Position: 1, Questions: []attempts.Question{{VersionRef: attempts.VersionRef{ID: row.ID, Version: 1}, Position: 1, Level: attempts.LevelNewArrival, BlankRef: "__"}}}
	encode := func(groups []attempts.Group) []byte {
		raw, err := lessonpersistence.EncodeDraft(lessonpersistence.DraftDefinition{LessonID: lesson.ID, Revision: lesson.Version, Groups: groups})
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	if _, err := e.pool.Exec(ctx, `INSERT INTO fg04_lesson_manifests (lesson_id,content_version,payload) VALUES ($1,$2,$3)`, lesson.ID, lesson.Version, encode([]attempts.Group{{VersionRef: group.VersionRef, ToeicPart: 5, Format: group.Format, Convention: group.Convention, Position: 1}})); err != nil {
		t.Fatal(err)
	}
	e.expect(e.admin("POST", "/api/v1/admin/lessons/"+lesson.ID+"/publish", nil), http.StatusUnprocessableEntity, "PUBLICATION_INVALID", nil)
	var status string
	if err := e.pool.QueryRow(ctx, `SELECT status FROM lessons WHERE id=$1`, lesson.ID).Scan(&status); err != nil || status != StatusDraft {
		t.Fatalf("invalid draft status=%s err=%v", status, err)
	}
	if _, err := e.pool.Exec(ctx, `UPDATE fg04_lesson_manifests SET payload=$2 WHERE lesson_id=$1`, lesson.ID, encode([]attempts.Group{group})); err != nil {
		t.Fatal(err)
	}
	e.expect(e.admin("POST", "/api/v1/admin/lessons/"+lesson.ID+"/publish", nil), http.StatusOK, "", nil)
	var raw []byte
	if err := e.pool.QueryRow(ctx, `SELECT payload FROM fg04_lesson_manifests WHERE lesson_id=$1`, lesson.ID).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	got, err := lessonpersistence.DecodeLesson(raw)
	if err != nil || got.ID != lesson.ID || got.Groups[0].Questions[0].ID != row.ID || got.Groups[0].Questions[0].CorrectOptionID != row.CorrectOptionID {
		t.Fatalf("compiled admin manifest: %+v %v", got, err)
	}
}

func TestAdminPublishTeachingRowsAndMixed(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	lesson := e.createLesson("teaching-only-draft", 5, SkillReading)
	for _, item := range []struct {
		kind, title, body, phase string
		position                 int
	}{{"strategy", "First", "Read headings.", "before", 1}, {"examples", "Second", "She works.", "after", 2}} {
		if _, err := e.pool.Exec(ctx, `INSERT INTO teachings (lesson_id,kind,title,body_md,display_phase,position) VALUES ($1,$2,$3,$4,$5,$6)`, lesson.ID, item.kind, item.title, item.body, item.phase, item.position); err != nil {
			t.Fatal(err)
		}
	}
	e.expect(e.admin("POST", "/api/v1/admin/lessons/"+lesson.ID+"/publish", nil), http.StatusOK, "", nil)
	var raw []byte
	if err := e.pool.QueryRow(ctx, `SELECT payload FROM fg04_lesson_manifests WHERE lesson_id=$1`, lesson.ID).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	got, err := lessonpersistence.DecodeLesson(raw)
	if err != nil || got.Kind != "teaching" || len(got.Groups) != 0 || len(got.Teachings) != 2 || got.Teachings[0].Position != 1 || got.Teachings[1].DisplayPhase != "after" {
		t.Fatalf("teaching manifest: %+v %v", got, err)
	}
	mixed := e.createLesson("mixed-draft", 5, SkillReading)
	if _, err := e.svc.CreateQuestion(ctx, mixed.ID, QuestionWrite{Prompt: "She ___ early.", Position: 1, Type: TypeSingleChoice, Explanation: "Grammar", CorrectOptionLabel: "B", Options: []OptionWrite{{"A", "arrive"}, {"B", "arrives"}, {"C", "arriving"}, {"D", "arrival"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(ctx, `INSERT INTO teachings (lesson_id,kind,title,body_md,position) VALUES ($1,'grammar','Rule','Use a verb.',1)`, mixed.ID); err != nil {
		t.Fatal(err)
	}
	e.expect(e.admin("POST", "/api/v1/admin/lessons/"+mixed.ID+"/publish", nil), http.StatusOK, "", nil)
	var status string
	if err := e.pool.QueryRow(ctx, `SELECT status FROM lessons WHERE id=$1`, mixed.ID).Scan(&status); err != nil || status != StatusPublished {
		t.Fatalf("mixed draft status=%s err=%v", status, err)
	}
	if err := e.pool.QueryRow(ctx, `SELECT payload FROM fg04_lesson_manifests WHERE lesson_id=$1`, mixed.ID).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	got, err = lessonpersistence.DecodeLesson(raw)
	if err != nil || len(got.Groups) != 1 || len(got.Teachings) != 1 || got.Groups[0].Questions[0].CorrectOptionID == "" {
		t.Fatalf("mixed manifest: %+v %v", got, err)
	}
}

func TestSourceMetadataRoundTripAndDuplicate(t *testing.T) {
	e := newTestEnv(t)
	lesson := e.createLesson("source-metadata", 5, SkillReading)
	number, level, status := 200, 6, "reviewed"
	in := QuestionWrite{Prompt: "Choose the answer.", Position: 1, Type: TypeSingleChoice,
		Options:            []OptionWrite{{"A", "one"}, {"B", "two"}, {"C", "three"}},
		CorrectOptionLabel: "A", Explanation: "Synthetic test item.",
		SourceNumber: &number, DifficultyLevel: &level, DifficultyStatus: &status}
	q, err := e.svc.CreateQuestion(context.Background(), lesson.ID, in)
	if err != nil {
		t.Fatal(err)
	}
	if q.SourceNumber == nil || *q.SourceNumber != 200 || q.DifficultyLevel == nil || *q.DifficultyLevel != 6 ||
		q.DifficultyStatus == nil || *q.DifficultyStatus != "reviewed" {
		t.Fatalf("metadata lost: %+v", q)
	}
	in.Position = 2
	if _, err := e.svc.CreateQuestion(context.Background(), lesson.ID, in); err == nil {
		t.Fatal("duplicate source number accepted")
	}
	in.SourceNumber, in.DifficultyLevel, in.DifficultyStatus = nil, nil, nil
	in.Position = 1
	q, err = e.svc.UpdateQuestion(context.Background(), q.ID, in)
	if err != nil {
		t.Fatal(err)
	}
	if q.SourceNumber == nil || *q.SourceNumber != 200 || q.DifficultyLevel == nil || *q.DifficultyLevel != 6 {
		t.Fatal("legacy update erased recorded metadata")
	}
}

func TestAccessMatrix(t *testing.T) {
	e := newTestEnv(t)
	routes := []struct{ method, path string }{
		{"GET", "/api/v1/admin/lessons"},
		{"GET", "/api/v1/admin/lessons/" + missingID},
		{"POST", "/api/v1/admin/lessons"},
		{"PATCH", "/api/v1/admin/lessons/" + missingID},
		{"DELETE", "/api/v1/admin/lessons/" + missingID},
		{"POST", "/api/v1/admin/lessons/" + missingID + "/questions"},
		{"PATCH", "/api/v1/admin/questions/" + missingID},
		{"DELETE", "/api/v1/admin/questions/" + missingID},
		{"POST", "/api/v1/admin/lessons/" + missingID + "/publish"},
		{"POST", "/api/v1/admin/lessons/" + missingID + "/archive"},
	}
	for _, r := range routes {
		e.expect(e.call("", r.method, r.path, "{}"), http.StatusUnauthorized, "UNAUTHENTICATED", nil)
		e.expect(e.call("learner", r.method, r.path, "{}"), http.StatusForbidden, "FORBIDDEN", nil)
	}
}

func TestRouterErrorsUseEnvelope(t *testing.T) {
	e := newTestEnv(t)
	e.expect(e.admin("PUT", "/api/v1/admin/lessons", "{}"), http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", nil)
	e.expect(e.admin("GET", "/api/v1/admin/unknown", nil), http.StatusNotFound, "NOT_FOUND", nil)
	e.expect(e.call("", "GET", "/api/v1/nothing-here", nil), http.StatusNotFound, "NOT_FOUND", nil)
}

func TestDraftCreateReloadEdit(t *testing.T) {
	e := newTestEnv(t)
	l := e.createLesson("reading-part5-basics", 5, SkillReading)
	if l.Status != StatusDraft || l.Version != 1 || l.CreatedBy != testAdminID {
		t.Fatalf("unexpected new lesson %+v", l)
	}
	q := e.addQuestion(l.ID, 1, "")
	if len(q.Options) != 3 || q.CorrectOptionLabel != "B" || q.Options[1].ID != q.CorrectOptionID {
		t.Fatalf("unexpected question %+v", q)
	}

	var detail LessonDetailDTO
	e.expect(e.admin("GET", "/api/v1/admin/lessons/"+l.ID, nil), http.StatusOK, "", &detail)
	if len(detail.Questions) != 1 || detail.Questions[0].Explanation == "" || detail.Questions[0].CorrectOptionID == "" {
		t.Fatalf("reload lost data: %+v", detail)
	}

	edit := questionBody(1, "")
	edit["prompt"] = "Updated prompt"
	edit["options"] = []map[string]string{
		{"label": "A", "text": "w"}, {"label": "B", "text": "x"}, {"label": "C", "text": "y"}, {"label": "D", "text": "z"},
	}
	edit["correctOptionLabel"] = "D"
	edit["passage"] = "Read this short notice."
	var updated AuthoringQuestionDTO
	e.expect(e.admin("PATCH", "/api/v1/admin/questions/"+q.ID, edit), http.StatusOK, "", &updated)
	if updated.Prompt != "Updated prompt" || len(updated.Options) != 4 || updated.CorrectOptionLabel != "D" ||
		updated.Passage == nil {
		t.Fatalf("update not applied: %+v", updated)
	}

	var patched LessonDTO
	e.expect(e.admin("PATCH", "/api/v1/admin/lessons/"+l.ID, map[string]any{"title": "Renamed"}),
		http.StatusOK, "", &patched)
	if patched.Title != "Renamed" || patched.Slug != l.Slug {
		t.Fatalf("patch not applied: %+v", patched)
	}

	e.expect(e.admin("GET", "/api/v1/admin/lessons/"+l.ID, nil), http.StatusOK, "", &detail)
	if detail.Title != "Renamed" || detail.Questions[0].Prompt != "Updated prompt" || len(detail.Questions[0].Options) != 4 {
		t.Fatalf("reload after edit: %+v", detail)
	}
}

func TestValidationAndConflicts(t *testing.T) {
	e := newTestEnv(t)
	l := e.createLesson("dup-slug", 5, SkillReading)
	e.addQuestion(l.ID, 1, "")

	resp := e.admin("POST", "/api/v1/admin/lessons", map[string]any{"slug": "dup-slug", "title": "x", "toeicPart": 5, "skill": "reading"})
	e.expect(resp, http.StatusConflict, "DUPLICATE", nil)
	e.expectField(resp, "slug")

	resp = e.admin("POST", "/api/v1/admin/lessons/"+l.ID+"/questions", questionBody(1, ""))
	e.expect(resp, http.StatusConflict, "DUPLICATE", nil)
	e.expectField(resp, "position")

	two := questionBody(2, "")
	two["options"] = []map[string]string{{"label": "A", "text": "a"}, {"label": "B", "text": "b"}}
	resp = e.admin("POST", "/api/v1/admin/lessons/"+l.ID+"/questions", two)
	e.expect(resp, http.StatusUnprocessableEntity, "VALIDATION_ERROR", nil)
	e.expectField(resp, "options")

	foreign := questionBody(2, "")
	foreign["correctOptionLabel"] = "D"
	resp = e.admin("POST", "/api/v1/admin/lessons/"+l.ID+"/questions", foreign)
	e.expect(resp, http.StatusUnprocessableEntity, "VALIDATION_ERROR", nil)
	e.expectField(resp, "correctOptionLabel")

	resp = e.admin("POST", "/api/v1/admin/lessons/"+l.ID+"/questions", questionBody(2, "http://media.example.test/a.mp3"))
	e.expect(resp, http.StatusUnprocessableEntity, "VALIDATION_ERROR", nil)
	e.expectField(resp, "audioUrl")

	other := questionBody(2, "")
	other["type"] = "multiple_choice"
	e.expect(e.admin("POST", "/api/v1/admin/lessons/"+l.ID+"/questions", other), http.StatusUnprocessableEntity, "VALIDATION_ERROR", nil)

	resp = e.admin("POST", "/api/v1/admin/lessons", map[string]any{"slug": "x", "title": "x", "toeicPart": 5, "skill": "reading", "status": "published"})
	e.expect(resp, http.StatusUnprocessableEntity, "VALIDATION_ERROR", nil)
	e.expectField(resp, "status")
	e.expect(e.admin("PATCH", "/api/v1/admin/lessons/"+l.ID, map[string]any{"version": 9}), http.StatusUnprocessableEntity, "VALIDATION_ERROR", nil)

	e.expect(e.admin("POST", "/api/v1/admin/lessons", `{"slug":`), http.StatusBadRequest, "MALFORMED_JSON", nil)
	e.expect(e.admin("GET", "/api/v1/admin/lessons/not-a-uuid", nil), http.StatusNotFound, "NOT_FOUND", nil)
	e.expect(e.admin("GET", "/api/v1/admin/lessons/"+missingID, nil), http.StatusNotFound, "NOT_FOUND", nil)
	e.expect(e.admin("PATCH", "/api/v1/admin/questions/"+missingID, questionBody(1, "")), http.StatusNotFound, "NOT_FOUND", nil)

	// Nothing partial was saved by the rejected requests.
	var detail LessonDetailDTO
	e.expect(e.admin("GET", "/api/v1/admin/lessons/"+l.ID, nil), http.StatusOK, "", &detail)
	if len(detail.Questions) != 1 {
		t.Fatalf("expected exactly one saved question, got %d", len(detail.Questions))
	}
}

func TestPublishRejectsInvalidMaterial(t *testing.T) {
	e := newTestEnv(t)

	empty := e.createLesson("empty-lesson", 5, SkillReading)
	resp := e.admin("POST", "/api/v1/admin/lessons/"+empty.ID+"/publish", nil)
	e.expect(resp, http.StatusUnprocessableEntity, "PUBLICATION_INVALID", nil)
	e.expectField(resp, "questions")

	mismatch := e.createLesson("part2-reading", 2, SkillReading)
	e.addQuestion(mismatch.ID, 1, "/media/fixtures/q1.mp3")
	resp = e.admin("POST", "/api/v1/admin/lessons/"+mismatch.ID+"/publish", nil)
	e.expect(resp, http.StatusUnprocessableEntity, "PUBLICATION_INVALID", nil)
	e.expectField(resp, "skill")

	noAudio := e.createLesson("part2-no-audio", 2, SkillListening)
	e.addQuestion(noAudio.ID, 1, "/media/fixtures/q1.mp3")
	e.addQuestion(noAudio.ID, 2, "")
	resp = e.admin("POST", "/api/v1/admin/lessons/"+noAudio.ID+"/publish", nil)
	e.expect(resp, http.StatusUnprocessableEntity, "PUBLICATION_INVALID", nil)
	e.expectField(resp, "questions[1].audioUrl")

	for _, id := range []string{empty.ID, mismatch.ID, noAudio.ID} {
		var l LessonDTO
		e.expect(e.admin("GET", "/api/v1/admin/lessons/"+id, nil), http.StatusOK, "", &l)
		if l.Status != StatusDraft || l.PublishedAt != nil {
			t.Fatalf("rejected lesson %s changed: %+v", id, l)
		}
	}
	var published []LessonSummaryDTO
	e.expect(e.admin("GET", "/api/v1/admin/lessons?status=published", nil), http.StatusOK, "", &published)
	if len(published) != 0 {
		t.Fatalf("expected no published lessons, got %d", len(published))
	}

	// Audio alone cannot establish a versioned listening group.
	fixed := questionBody(2, "/media/fixtures/q2.mp3")
	e.expect(e.admin("PATCH", "/api/v1/admin/questions/"+mustQuestionID(t, e, noAudio.ID, 1), fixed), http.StatusOK, "", nil)
	resp = e.admin("POST", "/api/v1/admin/lessons/"+noAudio.ID+"/publish", nil)
	e.expect(resp, http.StatusUnprocessableEntity, "PUBLICATION_INVALID", nil)
	e.expectField(resp, "draftDefinition")

}

func mustQuestionID(t *testing.T, e *testEnv, lessonID string, index int) string {
	t.Helper()
	var detail LessonDetailDTO
	e.expect(e.admin("GET", "/api/v1/admin/lessons/"+lessonID, nil), http.StatusOK, "", &detail)
	return detail.Questions[index].ID
}

func TestPublishedContentIsImmutable(t *testing.T) {
	e := newTestEnv(t)
	l, questions := e.publishedReadingLesson("immutable-lesson")

	e.expect(e.admin("PATCH", "/api/v1/admin/lessons/"+l.ID, map[string]any{"title": "x"}), http.StatusConflict, "CONTENT_IMMUTABLE", nil)
	e.expect(e.admin("DELETE", "/api/v1/admin/lessons/"+l.ID, nil), http.StatusConflict, "CONTENT_IMMUTABLE", nil)
	e.expect(e.admin("POST", "/api/v1/admin/lessons/"+l.ID+"/questions", questionBody(3, "")), http.StatusConflict, "CONTENT_IMMUTABLE", nil)
	e.expect(e.admin("PATCH", "/api/v1/admin/questions/"+questions[0].ID, questionBody(1, "")), http.StatusConflict, "CONTENT_IMMUTABLE", nil)
	e.expect(e.admin("DELETE", "/api/v1/admin/questions/"+questions[0].ID, nil), http.StatusConflict, "CONTENT_IMMUTABLE", nil)
	e.expect(e.admin("POST", "/api/v1/admin/lessons/"+l.ID+"/publish", nil), http.StatusConflict, "INVALID_LIFECYCLE", nil)
}

func TestPublicReaderNeverExposesKeys(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	l, questions := e.publishedReadingLesson("public-lesson")

	public, err := PublishedLesson(ctx, e.pool, l.ID)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(public)
	for _, forbidden := range []string{"explanation", "correct", "answer", "isCorrect"} {
		if strings.Contains(strings.ToLower(string(raw)), strings.ToLower(forbidden)) {
			t.Fatalf("public lesson leaks %q: %s", forbidden, raw)
		}
	}
	if len(public.Questions) != 2 || len(public.Questions[0].Options) != 3 {
		t.Fatalf("unexpected public lesson %s", raw)
	}

	list, err := PublishedLessons(ctx, e.pool)
	if err != nil || len(list) != 1 || list[0].QuestionCount != 2 {
		t.Fatalf("published list = %+v, %v", list, err)
	}

	keys, err := AnswerKeys(ctx, e.pool, []string{questions[0].ID, questions[1].ID})
	if err != nil || keys[questions[0].ID] != questions[0].CorrectOptionID || len(keys) != 2 {
		t.Fatalf("answer keys = %v, %v", keys, err)
	}

	draft := e.createLesson("hidden-draft", 5, SkillReading)
	if _, err := PublishedLesson(ctx, e.pool, draft.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("draft visible to learners: %v", err)
	}
}

func TestArchiveKeepsExistingAttemptsUsable(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()

	draft := e.createLesson("draft-not-archivable", 5, SkillReading)
	e.expect(e.admin("POST", "/api/v1/admin/lessons/"+draft.ID+"/archive", nil), http.StatusConflict, "INVALID_LIFECYCLE", nil)

	l, _ := e.publishedReadingLesson("archive-lesson")
	var archived LessonDTO
	e.expect(e.admin("POST", "/api/v1/admin/lessons/"+l.ID+"/archive", nil), http.StatusOK, "", &archived)
	if archived.Status != StatusArchived || archived.ArchivedAt == nil {
		t.Fatalf("archive failed: %+v", archived)
	}
	e.expect(e.admin("POST", "/api/v1/admin/lessons/"+l.ID+"/archive", nil), http.StatusConflict, "INVALID_LIFECYCLE", nil)

	if _, err := PublishedLesson(ctx, e.pool, l.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("archived lesson still discoverable: %v", err)
	}
	existing, err := LessonForExistingAttempt(ctx, e.pool, l.ID)
	if err != nil || len(existing.Questions) != 2 {
		t.Fatalf("existing attempt lost content: %+v, %v", existing, err)
	}
	err = pgx.BeginFunc(ctx, e.pool, func(tx pgx.Tx) error {
		_, err := LockLessonForAttempt(ctx, tx, l.ID)
		return err
	})
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("new attempt on archived lesson: %v", err)
	}
}

func TestArchiveWaitsForAttemptStart(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	l, _ := e.publishedReadingLesson("race-lesson")

	tx, err := e.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	version, err := LockLessonForAttempt(ctx, tx, l.ID)
	if err != nil || version != 1 {
		t.Fatalf("lock = %d, %v", version, err)
	}

	done := make(chan error, 1)
	go func() {
		_, err := e.svc.Archive(ctx, l.ID)
		done <- err
	}()
	select {
	case err := <-done:
		t.Fatalf("archive did not wait for the attempt transaction: %v", err)
	case <-time.After(300 * time.Millisecond):
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("archive after attempt start: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("archive did not finish after the attempt committed")
	}
}

func TestDeleteRules(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()

	l := e.createLesson("deletable", 5, SkillReading)
	q := e.addQuestion(l.ID, 1, "")
	q2 := e.addQuestion(l.ID, 2, "")
	e.expect(e.admin("DELETE", "/api/v1/admin/questions/"+q.ID, nil), http.StatusNoContent, "", nil)

	// Simulate an FG04 table that references questions with ON DELETE RESTRICT.
	if _, err := e.pool.Exec(ctx, `CREATE TABLE attempt_items_probe (
		question_id uuid NOT NULL REFERENCES questions (id) ON DELETE RESTRICT)`); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(ctx, `INSERT INTO attempt_items_probe VALUES ($1)`, q2.ID); err != nil {
		t.Fatal(err)
	}
	e.expect(e.admin("DELETE", "/api/v1/admin/questions/"+q2.ID, nil), http.StatusConflict, "CONTENT_REFERENCED", nil)
	e.expect(e.admin("DELETE", "/api/v1/admin/lessons/"+l.ID, nil), http.StatusConflict, "CONTENT_REFERENCED", nil)

	if _, err := e.pool.Exec(ctx, `DELETE FROM attempt_items_probe`); err != nil {
		t.Fatal(err)
	}
	e.expect(e.admin("DELETE", "/api/v1/admin/lessons/"+l.ID, nil), http.StatusNoContent, "", nil)
	e.expect(e.admin("GET", "/api/v1/admin/lessons/"+l.ID, nil), http.StatusNotFound, "NOT_FOUND", nil)
}

func TestListPaginationAndFilters(t *testing.T) {
	e := newTestEnv(t)
	for _, slug := range []string{"list-a", "list-b", "list-c"} {
		e.createLesson(slug, 5, SkillReading)
	}
	e.publishedReadingLesson("list-published")

	var page []LessonSummaryDTO
	resp := e.admin("GET", "/api/v1/admin/lessons?page=1&pageSize=2", nil)
	e.expect(resp, http.StatusOK, "", &page)
	if len(page) != 2 || resp.Body.Meta == nil || resp.Body.Meta.Total != 4 || page[0].Slug != "list-a" {
		t.Fatalf("page 1 = %+v meta %+v", page, resp.Body.Meta)
	}
	resp = e.admin("GET", "/api/v1/admin/lessons?page=2&pageSize=2", nil)
	e.expect(resp, http.StatusOK, "", &page)
	if len(page) != 2 || page[1].Slug != "list-published" || page[1].QuestionCount != 2 {
		t.Fatalf("page 2 = %+v", page)
	}
	resp = e.admin("GET", "/api/v1/admin/lessons?status=draft", nil)
	e.expect(resp, http.StatusOK, "", &page)
	if len(page) != 3 || resp.Body.Meta.PageSize != 20 {
		t.Fatalf("draft filter = %+v meta %+v", page, resp.Body.Meta)
	}
	resp = e.admin("GET", "/api/v1/admin/lessons?pageSize=101&status=deleted&page=0", nil)
	e.expect(resp, http.StatusUnprocessableEntity, "VALIDATION_ERROR", nil)
	for _, field := range []string{"pageSize", "status", "page"} {
		e.expectField(resp, field)
	}
}

func TestTeachingAuthoringAndCanonicalPublication(t *testing.T) {
	e := newTestEnv(t)
	l := e.createLesson("teaching-authoring", 7, SkillReading)
	path := "/api/v1/admin/lessons/" + l.ID + "/teachings"
	item := func(title string, position int) TeachingWrite {
		return TeachingWrite{Kind: "strategy", Title: title, Body: "**Read carefully.**", DisplayPhase: "after", Position: position}
	}
	var first Teaching
	e.expect(e.admin("POST", path, item("Second", 2)), http.StatusCreated, "", nil)
	e.expect(e.admin("POST", path, item("First", 1)), http.StatusCreated, "", &first)
	e.expect(e.admin("PUT", path+"/"+first.ID, item("Updated", 1)), http.StatusOK, "", nil)
	var rows []Teaching
	e.expect(e.admin("GET", path, nil), http.StatusOK, "", &rows)
	if len(rows) != 2 || rows[0].ID != first.ID || rows[0].Title != "Updated" || rows[1].Position != 2 {
		t.Fatalf("unexpected rows: %+v", rows)
	}
	e.expect(e.admin("POST", "/api/v1/admin/lessons/"+l.ID+"/publish", nil), http.StatusOK, "", nil)
	var raw []byte
	if err := e.pool.QueryRow(context.Background(), "SELECT payload FROM fg04_lesson_manifests WHERE lesson_id=$1", l.ID).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	got, err := lessonpersistence.DecodeLesson(raw)
	if err != nil || got.ToeicPart != 7 || got.Skill != attempts.SkillReading || len(got.Groups) != 0 || len(got.Teachings) != 2 || got.Teachings[0].Body != "**Read carefully.**" {
		t.Fatalf("manifest: %+v, %v", got, err)
	}
	e.expect(e.admin("PUT", path+"/"+first.ID, item("Immutable", 1)), http.StatusConflict, "", nil)
}

func TestTeachingsListCamelCaseAndRBAC(t *testing.T) {
	e := newTestEnv(t)
	l := e.createLesson("teachings-camelcase", 5, SkillReading)
	path := "/api/v1/admin/lessons/" + l.ID + "/teachings"

	e.expect(e.call("", http.MethodGet, path, nil), http.StatusUnauthorized, "UNAUTHENTICATED", nil)
	e.expect(e.call("learner", http.MethodGet, path, nil), http.StatusForbidden, "FORBIDDEN", nil)

	e.expect(e.admin(http.MethodPost, path, TeachingWrite{
		Kind:         "grammar",
		Title:        "CamelCase Title",
		Body:         "Check exact JSON keys.",
		DisplayPhase: "before",
		Position:     1,
	}), http.StatusCreated, "", nil)

	resp := e.admin(http.MethodGet, path, nil)
	var rows []map[string]any
	e.expect(resp, http.StatusOK, "", &rows)
	if len(rows) != 1 {
		t.Fatalf("expected 1 teaching, got %d: %s", len(rows), resp.Raw)
	}
	for _, wantKey := range []string{"id", "lessonId", "kind", "title", "body", "displayPhase", "position"} {
		if _, ok := rows[0][wantKey]; !ok {
			t.Fatalf("missing camelCase key %q in %s", wantKey, resp.Raw)
		}
	}
	for _, badKey := range []string{"ID", "LessonID", "Kind", "Title", "Body", "DisplayPhase", "Position"} {
		if _, exists := rows[0][badKey]; exists {
			t.Fatalf("unexpected PascalCase key %q in %s", badKey, resp.Raw)
		}
	}

	// Teachings remain readable on published and archived lessons.
	e.expect(e.admin(http.MethodPost, "/api/v1/admin/lessons/"+l.ID+"/publish", nil), http.StatusOK, "", nil)
	e.expect(e.admin(http.MethodGet, path, nil), http.StatusOK, "", &rows)
	if len(rows) != 1 || rows[0]["title"] != "CamelCase Title" {
		t.Fatalf("published teachings list = %+v", rows)
	}
	e.expect(e.admin(http.MethodPost, "/api/v1/admin/lessons/"+l.ID+"/archive", nil), http.StatusOK, "", nil)
	e.expect(e.admin(http.MethodGet, path, nil), http.StatusOK, "", &rows)
	if len(rows) != 1 || rows[0]["title"] != "CamelCase Title" {
		t.Fatalf("archived teachings list = %+v", rows)
	}
}

func TestDeleteTeachingLifecycleAndOptimisticLock(t *testing.T) {
	e := newTestEnv(t)
	l := e.createLesson("delete-teaching-draft", 5, SkillReading)
	other := e.createLesson("delete-teaching-other", 5, SkillReading)
	path := "/api/v1/admin/lessons/" + l.ID + "/teachings"

	var t1, t2, foreign Teaching
	e.expect(e.admin(http.MethodPost, path, TeachingWrite{Kind: "grammar", Title: "T1", Body: "Body 1", DisplayPhase: "before", Position: 1}), http.StatusCreated, "", &t1)
	e.expect(e.admin(http.MethodPost, path, TeachingWrite{Kind: "strategy", Title: "T2", Body: "Body 2", DisplayPhase: "after", Position: 2}), http.StatusCreated, "", &t2)
	e.expect(e.admin(http.MethodPost, "/api/v1/admin/lessons/"+other.ID+"/teachings", TeachingWrite{Kind: "grammar", Title: "Foreign", Body: "Other", DisplayPhase: "before", Position: 1}), http.StatusCreated, "", &foreign)

	// RBAC checks
	e.expect(e.call("", http.MethodDelete, path+"/"+t1.ID, nil), http.StatusUnauthorized, "UNAUTHENTICATED", nil)
	e.expect(e.call("learner", http.MethodDelete, path+"/"+t1.ID, nil), http.StatusForbidden, "FORBIDDEN", nil)

	// Foreign and missing teaching IDs return 404
	e.expect(e.admin(http.MethodDelete, path+"/"+foreign.ID, nil), http.StatusNotFound, "NOT_FOUND", nil)
	e.expect(e.admin(http.MethodDelete, path+"/"+missingID, nil), http.StatusNotFound, "NOT_FOUND", nil)

	// Invalid and stale baseRevision checks
	var detail LessonDetailDTO
	e.expect(e.admin(http.MethodGet, "/api/v1/admin/lessons/"+l.ID, nil), http.StatusOK, "", &detail)
	e.expect(e.admin(http.MethodDelete, path+"/"+t1.ID+"?baseRevision=abc", nil), http.StatusUnprocessableEntity, "VALIDATION_ERROR", nil)
	e.expect(e.admin(http.MethodDelete, path+"/"+t1.ID+"?baseRevision="+strconv.FormatInt(detail.DraftRevision-1, 10), nil), http.StatusConflict, "STALE_VERSION", nil)

	// Matching baseRevision deletes teaching row cleanly (204)
	e.expect(e.admin(http.MethodDelete, path+"/"+t1.ID+"?baseRevision="+strconv.FormatInt(detail.DraftRevision, 10), nil), http.StatusNoContent, "", nil)
	var rows []Teaching
	e.expect(e.admin(http.MethodGet, path, nil), http.StatusOK, "", &rows)
	if len(rows) != 1 || rows[0].ID != t2.ID {
		t.Fatalf("expected only T2 after delete, got %+v", rows)
	}

	// Publish remaining teaching -> DELETE on published and archived must return 409 CONTENT_IMMUTABLE
	e.expect(e.admin(http.MethodPost, "/api/v1/admin/lessons/"+l.ID+"/publish", nil), http.StatusOK, "", nil)
	e.expect(e.admin(http.MethodDelete, path+"/"+t2.ID, nil), http.StatusConflict, "CONTENT_IMMUTABLE", nil)
	e.expect(e.admin(http.MethodPost, "/api/v1/admin/lessons/"+l.ID+"/archive", nil), http.StatusOK, "", nil)
	e.expect(e.admin(http.MethodDelete, path+"/"+t2.ID, nil), http.StatusConflict, "CONTENT_IMMUTABLE", nil)
}

func (e *testEnv) uploadMedia(role, lessonID, mediaRole, description, filename string, content []byte) apiResponse {
	e.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if mediaRole != "" {
		_ = mw.WriteField("role", mediaRole)
	}
	if description != "" {
		_ = mw.WriteField("description", description)
	}
	if filename != "" {
		part, err := mw.CreateFormFile("file", filename)
		if err != nil {
			e.t.Fatal(err)
		}
		if _, err := part.Write(content); err != nil {
			e.t.Fatal(err)
		}
	}
	if err := mw.Close(); err != nil {
		e.t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost, e.server.URL+"/api/v1/admin/lessons/"+lessonID+"/media-assets", &buf)
	if err != nil {
		e.t.Fatal(err)
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if role != "" {
		req.Header.Set(testRoleHeader, role)
	}
	resp, err := e.server.Client().Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	out := apiResponse{Status: resp.StatusCode}
	out.Raw, _ = io.ReadAll(resp.Body)
	if len(out.Raw) > 0 {
		if err := json.Unmarshal(out.Raw, &out.Body); err != nil {
			e.t.Fatalf("POST media-assets: invalid JSON %q: %v", out.Raw, err)
		}
	}
	return out
}

func TestUploadPart1MediaPublishAndManifestCompatibility(t *testing.T) {
	e := newTestEnv(t)
	lesson := e.createLesson("part1-media-upload", 1, SkillListening)
	pngData := makeValidPNG(t)

	// RBAC checks
	e.expect(e.uploadMedia("", lesson.ID, "photo", "Unauth", "p.png", pngData), http.StatusUnauthorized, "UNAUTHENTICATED", nil)
	e.expect(e.uploadMedia("learner", lesson.ID, "photo", "Forbidden", "p.png", pngData), http.StatusForbidden, "FORBIDDEN", nil)

	// Unconfigured storage fails closed with 503 MEDIA_UNAVAILABLE
	e.expect(e.uploadMedia("admin", lesson.ID, "photo", "No storage", "p.png", pngData), http.StatusServiceUnavailable, "MEDIA_UNAVAILABLE", nil)

	// Attach local fixture storage backed by an isolated temp directory
	storage, err := NewLocalFixtureStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	e.svc.WithMediaStorage(storage)

	// Reject SVG and mismatched role with 422 VALIDATION_ERROR
	e.expect(e.uploadMedia("admin", lesson.ID, "photo", "Bad SVG", "evil.svg", []byte("<svg xmlns='http://www.w3.org/2000/svg'/>")), http.StatusUnprocessableEntity, "VALIDATION_ERROR", nil)
	e.expect(e.uploadMedia("admin", lesson.ID, "audio", "Wrong role", "p.png", pngData), http.StatusUnprocessableEntity, "VALIDATION_ERROR", nil)

	// Upload Part 1 PNG photo (201 Created) and verify SHA-256 deduplication
	var photo, photoDup draftMediaCandidate
	e.expect(e.uploadMedia("admin", lesson.ID, "photo", "Cafe counter photo", "cafe.png", pngData), http.StatusCreated, "", &photo)
	if photo.ID == "" || photo.Version != 1 || photo.Kind != attempts.ResourcePhoto || photo.Role != "photo" || photo.Description != "Cafe counter photo" {
		t.Fatalf("unexpected photo candidate: %+v", photo)
	}
	e.expect(e.uploadMedia("admin", lesson.ID, "photo", "Duplicate upload", "cafe2.png", pngData), http.StatusCreated, "", &photoDup)
	if photoDup.ID != photo.ID {
		t.Fatalf("expected deduplicated photo ID %s, got %s", photo.ID, photoDup.ID)
	}

	// Upload Part 1 WAV audio (201 Created)
	var audio draftMediaCandidate
	e.expect(e.uploadMedia("admin", lesson.ID, "audio", "Part 1 narration", "q1.wav", makeValidWAV()), http.StatusCreated, "", &audio)
	if audio.ID == "" || audio.Kind != attempts.ResourceAudio || audio.Role != "audio" {
		t.Fatalf("unexpected audio candidate: %+v", audio)
	}

	// Verify GET /media-candidates exposes both uploaded assets
	var candidates []draftMediaCandidate
	e.expect(e.admin(http.MethodGet, "/api/v1/admin/lessons/"+lesson.ID+"/media-candidates", nil), http.StatusOK, "", &candidates)
	foundPhoto, foundAudio := false, false
	for _, c := range candidates {
		if c.ID == photo.ID && c.Role == "photo" {
			foundPhoto = true
		}
		if c.ID == audio.ID && c.Role == "audio" {
			foundAudio = true
		}
	}
	if !foundPhoto || !foundAudio {
		t.Fatalf("uploaded media missing from media-candidates: %+v", candidates)
	}

	// Create Part 1 question (4 options A-D required for TOEIC Part 1), bind uploaded photo+audio in PUT /draft-definition, and publish
	var q AuthoringQuestionDTO
	e.expect(e.admin(http.MethodPost, "/api/v1/admin/lessons/"+lesson.ID+"/questions", map[string]any{
		"prompt":   "Select the statement that best describes the photo.",
		"position": 1,
		"audioUrl": "/media/fixtures/q1.mp3",
		"options": []map[string]string{
			{"label": "A", "text": "She is pouring coffee."},
			{"label": "B", "text": "He is wiping the counter."},
			{"label": "C", "text": "They are waiting outside."},
			{"label": "D", "text": "The chairs are stacked up."},
		},
		"correctOptionLabel": "A",
		"explanation":        "Choice A matches the photo.",
	}), http.StatusCreated, "", &q)
	var draft publicationDraft
	e.expect(e.admin(http.MethodGet, "/api/v1/admin/lessons/"+lesson.ID+"/draft-definition", nil), http.StatusOK, "", &draft)
	groupID := "00000000-0000-4000-8000-000000000701"
	patchBody := map[string]any{
		"baseRevision": draft.Revision,
		"changes": map[string]any{
			"groups": []map[string]any{{
				"id":          groupID,
				"version":     1,
				"toeicPart":   1,
				"format":      "PHOTO_DESCRIPTION",
				"questionIds": []string{q.ID},
				"resources": []map[string]any{
					{"id": photo.ID, "version": 1, "role": "photo", "position": 1},
					{"id": audio.ID, "version": 1, "role": "audio", "position": 2},
				},
			}},
		},
	}
	e.expect(e.admin(http.MethodPut, "/api/v1/admin/lessons/"+lesson.ID+"/draft-definition", patchBody), http.StatusOK, "", nil)
	e.expect(e.admin(http.MethodPost, "/api/v1/admin/lessons/"+lesson.ID+"/publish", nil), http.StatusOK, "", nil)

	// Upload on published lesson returns 409 CONTENT_IMMUTABLE
	e.expect(e.uploadMedia("admin", lesson.ID, "photo", "Too late", "p.png", pngData), http.StatusConflict, "CONTENT_IMMUTABLE", nil)

	// Verify compiled FG04 manifest passes unmodified learner delivery.DescribePreparation
	var raw []byte
	if err := e.pool.QueryRow(context.Background(), `SELECT payload FROM fg04_lesson_manifests WHERE lesson_id=$1`, lesson.ID).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	compiled, err := lessonpersistence.DecodeLesson(raw)
	if err != nil {
		t.Fatalf("DecodeLesson: %v", err)
	}
	prep, err := lessondelivery.DescribePreparation(
		lessondelivery.PreparedTarget{VersionRef: compiled.VersionRef, Kind: "lesson"},
		compiled.Kind, "", compiled.Groups, "",
	)
	if err != nil {
		t.Fatalf("unmodified learner DescribePreparation rejected compiled manifest: %v", err)
	}
	if prep.QuestionCount != 1 || len(prep.Resources) != 2 {
		t.Fatalf("unexpected learner preparation: %+v", prep)
	}
	for _, r := range prep.Resources {
		if !strings.HasPrefix(r.URL, "/media/fixtures/") {
			t.Fatalf("unexpected prepared resource URL: %+v", r)
		}
	}
}
