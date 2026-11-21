package content

import (
	"context"
	"testing"
)

func TestDraftImportRejectsUnsupportedBeforeDatabase(t *testing.T) {
	svc := NewService(nil, AudioPolicy{})
	_, _, err := svc.ImportDraft(context.Background(), DraftImport{Lesson: LessonCreate{ToeicPart: 2}}, testAdminID)
	if err == nil {
		t.Fatal("unsupported Listening import accepted")
	}
}

func pilotImport() DraftImport {
	return DraftImport{Lesson: LessonCreate{Slug: "ingestion-original-test01-part05", Title: "Original pilot", ToeicPart: 5, Skill: SkillReading}, Questions: []QuestionWrite{{Prompt: "The courier ____ at nine.", Position: 1, Type: TypeSingleChoice, Explanation: "Singular subject.", CorrectOptionLabel: "A", Options: []OptionWrite{{Label: "A", Text: "arrives"}, {Label: "B", Text: "arriving"}, {Label: "C", Text: "arrival"}, {Label: "D", Text: "arrive"}}}}}
}

func TestDraftImportAtomicIdempotentAndPrivate(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	in := pilotImport()
	l, created, err := e.svc.ImportDraft(ctx, in, testAdminID)
	if err != nil || !created || l.Status != StatusDraft {
		t.Fatalf("first import: %+v %v %v", l, created, err)
	}
	again, created, err := e.svc.ImportDraft(ctx, in, testAdminID)
	if err != nil || created || again.ID != l.ID {
		t.Fatalf("repeat import: %+v %v %v", again, created, err)
	}
	var lessons, questions, options, keys int
	if err := e.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM lessons),(SELECT count(*) FROM questions),(SELECT count(*) FROM question_options),(SELECT count(*) FROM answer_keys)`).Scan(&lessons, &questions, &options, &keys); err != nil {
		t.Fatal(err)
	}
	if lessons != 1 || questions != 1 || options != 4 || keys != 1 {
		t.Fatalf("counts=%d/%d/%d/%d", lessons, questions, options, keys)
	}
	if _, err := PublishedLesson(ctx, e.pool, l.ID); err != ErrNotFound {
		t.Fatalf("draft exposed: %v", err)
	}
	if _, _, err := e.svc.ImportDraft(ctx, in, testLearnerID); err == nil {
		t.Fatal("learner imported")
	}
	if _, err := e.svc.Publish(ctx, l.ID); err != nil {
		t.Fatal(err)
	}
	in.Questions[0].Prompt = "Changed ____ text."
	if _, _, err := e.svc.ImportDraft(ctx, in, testAdminID); err != ErrImmutable {
		t.Fatalf("published overwrite: %v", err)
	}
}

func TestDraftImportRollsBackDatabaseFailureAndCanRetry(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	in := pilotImport()
	_, err := e.pool.Exec(ctx, `CREATE FUNCTION reject_import_key() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'injected key persistence failure'; END $$; CREATE TRIGGER reject_import_key BEFORE INSERT ON answer_keys FOR EACH ROW EXECUTE FUNCTION reject_import_key();`)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := e.svc.ImportDraft(ctx, in, testAdminID); err == nil {
		t.Fatal("failure hidden")
	}
	var count int
	if err := e.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM lessons)+(SELECT count(*) FROM questions)+(SELECT count(*) FROM question_options)+(SELECT count(*) FROM answer_keys)`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("partial transaction persisted %d rows", count)
	}
	if _, err := e.pool.Exec(ctx, `DROP TRIGGER reject_import_key ON answer_keys`); err != nil {
		t.Fatal(err)
	}
	if _, created, err := e.svc.ImportDraft(ctx, in, testAdminID); err != nil || !created {
		t.Fatalf("retry: %v", err)
	}
}
