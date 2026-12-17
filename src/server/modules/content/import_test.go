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

func TestDraftImportValidationParts5To7AndTeachings(t *testing.T) {
	svc := NewService(nil, AudioPolicy{})
	ctx := context.Background()
	passage := "NOTICE: All staff badges must be renewed at Reception by Friday at 5:00 P.M."

	t.Run("rejects invalid teaching kind", func(t *testing.T) {
		in := pilotImport()
		in.Teachings = []TeachingWrite{{Kind: "unknown", Title: "T", Body: "B", DisplayPhase: "before", Position: 1}}
		if _, _, err := svc.ImportDraft(ctx, in, testAdminID); err == nil {
			t.Fatal("invalid teaching kind accepted")
		}
	})

	t.Run("rejects non-sequential teaching position", func(t *testing.T) {
		in := pilotImport()
		in.Teachings = []TeachingWrite{{Kind: "vocabulary", Title: "T", Body: "B", DisplayPhase: "before", Position: 2}}
		if _, _, err := svc.ImportDraft(ctx, in, testAdminID); err == nil {
			t.Fatal("non-sequential teaching position accepted")
		}
	})

	t.Run("rejects empty teaching body", func(t *testing.T) {
		in := pilotImport()
		in.Teachings = []TeachingWrite{{Kind: "tips_tricks", Title: "Tips", Body: "   ", DisplayPhase: "both", Position: 1}}
		if _, _, err := svc.ImportDraft(ctx, in, testAdminID); err == nil {
			t.Fatal("empty teaching body accepted")
		}
	})

	t.Run("rejects part 7 without passage", func(t *testing.T) {
		in := pilotImport()
		in.Lesson.Slug = "s5-reading-part7-test"
		in.Lesson.ToeicPart = 7
		in.Questions[0].Prompt = "What is the purpose of this notice?"
		in.Questions[0].Passage = nil
		if _, _, err := svc.ImportDraft(ctx, in, testAdminID); err == nil {
			t.Fatal("part 7 without passage accepted")
		}
	})

	t.Run("rejects part 5 with passage", func(t *testing.T) {
		in := pilotImport()
		in.Questions[0].Passage = &passage
		if _, _, err := svc.ImportDraft(ctx, in, testAdminID); err == nil {
			t.Fatal("part 5 with passage accepted")
		}
	})

	t.Run("rejects listening skill on part 5", func(t *testing.T) {
		in := pilotImport()
		in.Lesson.Skill = SkillListening
		if _, _, err := svc.ImportDraft(ctx, in, testAdminID); err == nil {
			t.Fatal("listening skill on part 5 accepted")
		}
	})

	t.Run("rejects empty lesson with no questions and no teachings", func(t *testing.T) {
		in := DraftImport{Lesson: LessonCreate{Slug: "s5-empty-lesson", Title: "Empty", ToeicPart: 1, Skill: SkillListening}}
		if _, _, err := svc.ImportDraft(ctx, in, testAdminID); err == nil {
			t.Fatal("empty lesson accepted")
		}
	})

	t.Run("rejects listening part 1 with questions", func(t *testing.T) {
		in := pilotImport()
		in.Lesson.ToeicPart = 1
		in.Lesson.Skill = SkillListening
		if _, _, err := svc.ImportDraft(ctx, in, testAdminID); err == nil {
			t.Fatal("listening question import without audio pipeline accepted")
		}
	})
}

func TestDraftImportPart7WithTeachingsIdempotentAndPublishable(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()
	passage := "MEMO: Please submit monthly expense reports to Accounting before 4:00 P.M. on Thursday."
	in := DraftImport{
		Lesson: LessonCreate{
			Slug:        "s5-reading-memo-test",
			Title:       "Part 7 Reading Memo",
			Description: "Reading comprehension with tips.",
			ToeicPart:   7,
			Skill:       SkillReading,
		},
		Teachings: []TeachingWrite{
			{Kind: "strategy", Title: "Skimming Memos", Body: "Read the header and deadline first.", DisplayPhase: "before", Position: 1},
			{Kind: "tips_tricks", Title: "Part 7 Tips", Body: "Match paraphrased time expressions.", DisplayPhase: "both", Position: 2},
		},
		Questions: []QuestionWrite{{
			Prompt:             "When are expense reports due?",
			Position:           1,
			Type:               TypeSingleChoice,
			Passage:            &passage,
			Explanation:        "The memo states before 4:00 P.M. on Thursday.",
			CorrectOptionLabel: "B",
			Options: []OptionWrite{
				{Label: "A", Text: "Wednesday morning"},
				{Label: "B", Text: "Thursday afternoon"},
				{Label: "C", Text: "Friday morning"},
				{Label: "D", Text: "Monday afternoon"},
			},
		}},
	}

	l, created, err := e.svc.ImportDraft(ctx, in, testAdminID)
	if err != nil || !created || l.Status != StatusDraft {
		t.Fatalf("first import: %+v %v %v", l, created, err)
	}
	again, created, err := e.svc.ImportDraft(ctx, in, testAdminID)
	if err != nil || created || again.ID != l.ID {
		t.Fatalf("idempotent retry: %+v %v %v", again, created, err)
	}
	pub, err := e.svc.Publish(ctx, l.ID)
	if err != nil || pub.Status != StatusPublished {
		t.Fatalf("publish mixed part 7: %+v %v", pub, err)
	}
	in.Teachings[0].Title = "Mutated title"
	if _, _, err := e.svc.ImportDraft(ctx, in, testAdminID); err != ErrImmutable {
		t.Fatalf("mutated teaching should fail with ErrImmutable, got %v", err)
	}
}
