package content

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/persistence"
	"littlebird/server/modules/lessons/testsupport"
)

func TestCompileDraftPublicationFlatFG02Question(t *testing.T) {
	part, status := 105, "reviewed"
	draft := Lesson{ID: "draft-part5", Title: "Part 5", ToeicPart: 5, Skill: SkillReading, Status: StatusDraft, Version: 1, CreatedAt: time.Now()}
	q := Question{ID: "original-q", LessonID: draft.ID, Prompt: "She ___ early.", Position: 1, Explanation: "Grammar", SourceNumber: &part, DifficultyLevel: &part, DifficultyStatus: &status, CorrectOptionID: "option-b", Options: []Option{{ID: "option-a", Label: "A", Text: "arrive"}, {ID: "option-b", Label: "B", Text: "arrives"}, {ID: "option-c", Label: "C", Text: "arriving"}, {ID: "option-d", Label: "D", Text: "arrival"}}}
	difficulty := 5
	q.DifficultyLevel = &difficulty
	raw, err := CompileDraftPublication(draft, []Question{q}, nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := persistence.DecodeLesson(raw)
	if err != nil {
		t.Fatal(err)
	}
	item := got.Groups[0].Questions[0]
	if got.ID != draft.ID || item.ID != q.ID || item.CorrectOptionID != q.CorrectOptionID || *item.SourceNumber != part || *item.DifficultyLevel != difficulty || *item.DifficultyStatus != status {
		t.Fatalf("FG02 identity or source data lost: %+v", item)
	}
	teaching := Teaching{ID: "teaching-before", LessonID: draft.ID, Kind: "tips_tricks", Title: "Tip", Body: "Read the stem.", Position: 1, DisplayPhase: "before"}
	mixedRaw, err := CompileDraftPublicationWithTeachings(draft, []Question{q}, []Teaching{teaching}, nil)
	if err != nil {
		t.Fatal(err)
	}
	mixed, err := persistence.DecodeLesson(mixedRaw)
	if err != nil || mixed.Groups[0].Questions[0].ID != q.ID || len(mixed.Teachings) != 1 || mixed.Teachings[0].ID != teaching.ID || mixed.Groups[0].Questions[0].CorrectOptionID != q.CorrectOptionID {
		t.Fatalf("mixed FG02 adaptation: %+v %v", mixed, err)
	}
	teaching.LessonID = "foreign"
	if invalid, err := CompileDraftPublicationWithTeachings(draft, []Question{q}, []Teaching{teaching}, nil); err == nil || invalid != nil {
		t.Fatal("foreign teaching produced mixed manifest")
	}
	q.ID = "another-q"
	if invalid, err := CompileDraftPublication(draft, []Question{q, q}, nil); err == nil || invalid != nil {
		t.Fatal("duplicate source question produced a manifest")
	}
}

func TestCompileTeachingOnlyAndMixedPublication(t *testing.T) {
	lesson := attempts.Lesson{VersionRef: attempts.VersionRef{ID: "teaching-lesson", Version: 2}, Title: "Strategy", Published: true, Kind: "teaching", Teachings: []attempts.Teaching{{ID: "teaching-1", Kind: "strategy", Title: "Read first", Body: "Read the question first.", Position: 1, DisplayPhase: "before"}}}
	raw, err := CompilePublication(lesson)
	if err != nil {
		t.Fatal(err)
	}
	got, err := persistence.DecodeLesson(raw)
	if err != nil || got.Kind != "teaching" || len(got.Groups) != 0 || len(got.Teachings) != 1 || got.Teachings[0].Body != lesson.Teachings[0].Body {
		t.Fatalf("teaching round trip: %+v %v", got, err)
	}
	lesson.Groups = testsupport.ExpandedLesson().Groups[:1]
	lesson.Kind = "question"
	if raw, err := CompilePublication(lesson); err != nil || raw == nil {
		t.Fatalf("valid mixed content rejected: %v", err)
	} else if decoded, err := persistence.DecodeLesson(raw); err != nil || len(decoded.Teachings) != 1 || len(decoded.Groups) != 1 || decoded.Groups[0].Questions[0].CorrectOptionID == "" {
		t.Fatalf("mixed payload lost questions or teaching: %+v %v", decoded, err)
	}
	lesson.Teachings[0].DisplayPhase = "invalid"
	if raw, err := CompilePublication(lesson); err == nil || raw != nil {
		t.Fatal("invalid mixed teaching compiled")
	}
	lesson.Groups = nil
	lesson.Teachings = nil
	if raw, err := CompilePublication(lesson); err == nil || raw != nil {
		t.Fatal("empty teaching compiled")
	}
}

func TestCompileTeachingDraftPublicationFromFG02Rows(t *testing.T) {
	draft := Lesson{ID: "teaching-draft", Title: "Reading strategy", Skill: SkillReading, ToeicPart: 7, Status: StatusDraft, Version: 1}
	rows := []Teaching{{ID: "t1", LessonID: draft.ID, Kind: "strategy", Title: "Skim", Body: "Read headings.", Position: 1, DisplayPhase: "before"}}
	raw, err := CompileTeachingDraftPublication(draft, rows)
	if err != nil {
		t.Fatal(err)
	}
	got, err := persistence.DecodeLesson(raw)
	if err != nil || len(got.Groups) != 0 || len(got.Teachings) != 1 || got.Teachings[0].ID != rows[0].ID {
		t.Fatalf("FG02 teaching adapter: %+v %v", got, err)
	}
	rows[0].LessonID = "other"
	if invalid, err := CompileTeachingDraftPublication(draft, rows); err == nil || invalid != nil {
		t.Fatal("foreign teaching produced payload")
	}
	rows[0].LessonID = draft.ID
	draft.Skill = SkillListening
	if invalid, err := CompileTeachingDraftPublication(draft, rows); err == nil || invalid != nil {
		t.Fatal("teaching with incompatible Part and skill produced payload")
	}
}

func TestCompileDraftPublicationUsesExplicitImporterGroup(t *testing.T) {
	fixture := testsupport.ExpandedLesson()
	group := fixture.Groups[2]
	draft := Lesson{ID: "grouped-draft", Title: "Part 3", ToeicPart: 3, Skill: SkillListening, Status: StatusDraft, Version: 2}
	questions := make([]Question, 0, len(group.Questions))
	for _, source := range group.Questions {
		q := Question{ID: source.ID, LessonID: draft.ID, Prompt: source.Prompt, Position: source.Position, Explanation: source.Explanation, CorrectOptionID: source.CorrectOptionID}
		for _, option := range source.Options {
			q.Options = append(q.Options, Option{ID: option.ID, Label: option.Label, Text: option.Text})
		}
		questions = append(questions, q)
	}
	raw, err := CompileDraftPublication(draft, questions, []attempts.Group{group})
	if err != nil {
		t.Fatal(err)
	}
	got, err := persistence.DecodeLesson(raw)
	if err != nil || len(got.Groups) != 1 || len(got.Groups[0].Questions) != 3 || got.Groups[0].Resources[0].Version != group.Resources[0].Version || got.Groups[0].Questions[0].ID != questions[0].ID {
		t.Fatalf("group adapter lost membership or resources: %+v %v", got, err)
	}
	if invalid, err := CompileDraftPublication(draft, questions[:2], []attempts.Group{group}); err == nil || invalid != nil {
		t.Fatal("missing authoritative member compiled")
	}
	group.Resources[0].Version = 0
	if invalid, err := CompileDraftPublication(draft, questions, []attempts.Group{group}); err == nil || invalid != nil {
		t.Fatal("unversioned resource compiled")
	}
}

func TestAdminAndImporterPreparationShareDraftCompiler(t *testing.T) {
	fixture := testsupport.ExpandedLesson()
	group := fixture.Groups[2]
	draft := Lesson{ID: "shared-draft", Title: "Part 3", ToeicPart: 3, Skill: SkillListening, Status: StatusDraft, Version: 2}
	rows := make([]Question, 0, 3)
	for _, item := range group.Questions {
		row := Question{ID: item.ID, LessonID: draft.ID, Prompt: item.Prompt, Position: item.Position, Explanation: item.Explanation, CorrectOptionID: item.CorrectOptionID}
		for _, option := range item.Options {
			row.Options = append(row.Options, Option{ID: option.ID, Label: option.Label, Text: option.Text})
		}
		rows = append(rows, row)
	}
	// Importer export grouping and Admin draft grouping enter through the same
	// persisted envelope; FG02 rows remain authoritative for answers.
	for _, consumer := range []string{"admin", "importer"} {
		t.Run(consumer, func(t *testing.T) {
			rawDraft, err := persistence.EncodeDraft(persistence.DraftDefinition{LessonID: draft.ID, Revision: draft.Version, Groups: []attempts.Group{group}})
			if err != nil {
				t.Fatal(err)
			}
			if bytes.Contains(rawDraft, []byte(group.Questions[0].CorrectOptionID)) {
				t.Fatal("draft copied answer key")
			}
			compiled, err := PreparePublicationCandidate(draft, rows, rawDraft)
			if err != nil {
				t.Fatal(err)
			}
			got, err := persistence.DecodeLesson(compiled)
			if err != nil || got.Groups[0].Questions[0].CorrectOptionID != rows[0].CorrectOptionID || len(got.Groups[0].Questions) != 3 {
				t.Fatalf("shared compiler: %+v %v", got, err)
			}
			rows[0].ID = "missing"
			if bad, err := PreparePublicationCandidate(draft, rows, rawDraft); err == nil || bad != nil {
				t.Fatal("missing member produced payload")
			}
			rows[0].ID = group.Questions[0].ID
		})
	}
}

func TestCompilePublicationRejectsIncompleteLessonWithoutOutput(t *testing.T) {
	raw, err := CompilePublication(attempts.Lesson{})
	if err == nil || raw != nil {
		t.Fatalf("incomplete lesson: got output %q, error %v", raw, err)
	}
}

func TestCompilePublicationPreservesGroupsAndPrivateKeys(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	raw, err := CompilePublication(lesson)
	if err != nil {
		t.Fatal(err)
	}
	again, err := CompilePublication(lesson)
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatalf("compiler is not deterministic: %v", err)
	}
	restored, err := persistence.DecodeLesson(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(restored.Groups) != len(lesson.Groups) {
		t.Fatal("group membership changed")
	}
	for gi, group := range lesson.Groups {
		if len(restored.Groups[gi].Questions) != len(group.Questions) || len(restored.Groups[gi].Resources) != len(group.Resources) {
			t.Fatalf("group %d membership changed", gi)
		}
		for qi, question := range group.Questions {
			got := restored.Groups[gi].Questions[qi]
			if got.ID != question.ID || got.CorrectOptionID != question.CorrectOptionID {
				t.Fatalf("question %d/%d identity or key changed", gi, qi)
			}
		}
	}
}

func TestCompilePublicationRejectsDuplicateOriginalQuestionAcrossGroups(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	lesson.Groups[1].Questions[0].ID = lesson.Groups[0].Questions[0].ID
	raw, err := CompilePublication(lesson)
	if err == nil || raw != nil {
		t.Fatalf("duplicate original ID accepted: %v", err)
	}
}

func TestCompilePublicationRejectsIncompleteGroupAndMissingResource(t *testing.T) {
	for name, damage := range map[string]func(*attempts.Lesson){
		"part34_membership":  func(l *attempts.Lesson) { l.Groups[2].Questions = l.Groups[2].Questions[:2] },
		"missing_audio":      func(l *attempts.Lesson) { l.Groups[2].Resources = nil },
		"part6_membership":   func(l *attempts.Lesson) { l.Groups[6].Questions = l.Groups[6].Questions[:3] },
		"part7_pages":        func(l *attempts.Lesson) { l.Groups[8].Resources = l.Groups[8].Resources[:1] },
		"wrong_option_count": func(l *attempts.Lesson) { l.Groups[1].Questions[0].Options = l.Groups[1].Questions[0].Options[:2] },
	} {
		t.Run(name, func(t *testing.T) {
			lesson := testsupport.ExpandedLesson()
			damage(&lesson)
			raw, err := CompilePublication(lesson)
			if err == nil || raw != nil {
				t.Fatalf("invalid publication produced output: %v", err)
			}
		})
	}
}

func TestPublicationKeepsSyntheticGroupMembershipAndResourceOrder(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	raw, err := CompilePublication(lesson)
	if err != nil {
		t.Fatal(err)
	}
	got, err := persistence.DecodeLesson(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(lesson.Groups) != len(got.Groups) {
		t.Fatal("group count changed")
	}
	for i, want := range lesson.Groups {
		actual := got.Groups[i]
		if actual.VersionRef != want.VersionRef || actual.Position != want.Position || len(actual.Questions) != len(want.Questions) || len(actual.Resources) != len(want.Resources) {
			t.Fatalf("group %d changed", i)
		}
		for j, q := range want.Questions {
			a := actual.Questions[j]
			if a.VersionRef != q.VersionRef || a.Position != q.Position || !slices.Equal(a.ResourceRefs, q.ResourceRefs) || a.CorrectOptionID != q.CorrectOptionID {
				t.Fatalf("group %d question %d changed", i, j)
			}
		}
		for j, r := range want.Resources {
			a := actual.Resources[j]
			if a.VersionRef != r.VersionRef || a.Position != r.Position || a.Body != r.Body {
				t.Fatalf("group %d resource %d changed", i, j)
			}
		}
	}
}

func TestPublicationValidationFieldsSurfacesSpecificIssues(t *testing.T) {
	draft := Lesson{ID: "part1-draft", Title: "Testing lesson", ToeicPart: 1, Skill: SkillListening, Status: StatusDraft, Version: 1}
	q := Question{
		ID: "q1", LessonID: draft.ID, Prompt: "Look at the photo.", Position: 1, Explanation: "Explanation",
		CorrectOptionID: "opt-a",
		Options: []Option{
			{ID: "opt-a", Label: "A", Text: "He is sitting."},
			{ID: "opt-b", Label: "B", Text: "He is standing."},
			{ID: "opt-c", Label: "C", Text: "He is walking."},
		},
	}
	group := attempts.Group{
		VersionRef: attempts.VersionRef{ID: "g1", Version: 1}, ToeicPart: 1, Format: attempts.FormatPhotoDescription,
		Convention: attempts.ConventionStandard, Position: 1,
		Questions:  []attempts.Question{{VersionRef: attempts.VersionRef{ID: q.ID, Version: 1}, Position: 1, Level: attempts.LevelNewArrival}},
	}
	_, err := CompileDraftPublication(draft, []Question{q}, []attempts.Group{group})
	if err == nil {
		t.Fatal("expected Part 1 draft missing option D and media to fail compilation")
	}
	fields := publicationValidationFields("draftDefinition", err)
	if _, opaque := fields["draftDefinition"]; opaque {
		t.Fatalf("expected specific issue fields instead of opaque draftDefinition: %v", fields)
	}
	if got := fields["groups[0].questions[0].options"]; !strings.Contains(got, "Part 1 requires 4 options") {
		t.Fatalf("expected option count error, got %q (all=%v)", got, fields)
	}
	if got := fields["groups[0].resources"]; !strings.Contains(got, "photo") || !strings.Contains(got, "audio") {
		t.Fatalf("expected photo and audio resource errors, got %q (all=%v)", got, fields)
	}

	generic := publicationValidationFields("draftDefinition", fmt.Errorf("compile publication: missing group"))
	if generic["draftDefinition"] != "compile publication: missing group" {
		t.Fatalf("non-ValidationError should fall back to default field, got %v", generic)
	}
}

func TestCompileDraftPublicationDefaultsPart3Part5Part6(t *testing.T) {
	makeOpts := func(prefix string) []Option {
		return []Option{
			{ID: prefix + "-a", Label: "A", Text: prefix + " one"},
			{ID: prefix + "-b", Label: "B", Text: prefix + " two"},
			{ID: prefix + "-c", Label: "C", Text: prefix + " three"},
			{ID: prefix + "-d", Label: "D", Text: prefix + " four"},
		}
	}

	t.Run("Part 3 conversation defaults SpeakerCount to 2", func(t *testing.T) {
		draft := Lesson{ID: "p3-draft", Title: "Part 3", ToeicPart: 3, Skill: SkillListening, Status: StatusDraft, Version: 1}
		var qs []Question
		var members []attempts.Question
		for i := 1; i <= 3; i++ {
			id := fmt.Sprintf("p3-q%d", i)
			opts := makeOpts(id)
			qs = append(qs, Question{ID: id, LessonID: draft.ID, Prompt: fmt.Sprintf("Question %d?", i), Position: i, Explanation: "Reason", Options: opts, CorrectOptionID: opts[0].ID})
			members = append(members, attempts.Question{VersionRef: attempts.VersionRef{ID: id, Version: 1}, Position: i, Level: attempts.LevelNewArrival})
		}
		group := attempts.Group{
			VersionRef: attempts.VersionRef{ID: "p3-g1", Version: 1}, ToeicPart: 3, Format: attempts.FormatConversation,
			Convention: attempts.ConventionStandard, Position: 1, SpeakerCount: 0,
			Resources: []attempts.Resource{{
				VersionRef: attempts.VersionRef{ID: "p3-a1", Version: 1}, Kind: attempts.ResourceAudio, Role: "audio", Position: 1,
				AccessRef: "/api/v1/attempts/{attemptId}/resources/p3-a1", Body: "/media/fixtures/p3.mp3", Available: true,
				Review: attempts.ReviewRecord{Source: "test", RightsBasis: "test", EducationalRef: "test"},
			}},
			Questions: members,
		}
		raw, err := CompileDraftPublication(draft, qs, []attempts.Group{group})
		if err != nil {
			t.Fatalf("Part 3 draft compilation failed: %v", err)
		}
		decoded, err := persistence.DecodeLesson(raw)
		if err != nil || decoded.Groups[0].SpeakerCount != 2 {
			t.Fatalf("expected default SpeakerCount=2, got %+v err=%v", decoded.Groups, err)
		}
	})

	t.Run("Part 5 explicit group defaults BlankRef even without underscores", func(t *testing.T) {
		draft := Lesson{ID: "p5-draft", Title: "Part 5", ToeicPart: 5, Skill: SkillReading, Status: StatusDraft, Version: 1}
		opts := makeOpts("p5")
		q := Question{ID: "p5-q1", LessonID: draft.ID, Prompt: "Choose the correct verb.", Position: 1, Explanation: "Grammar", Options: opts, CorrectOptionID: opts[0].ID}
		group := attempts.Group{
			VersionRef: attempts.VersionRef{ID: "p5-g1", Version: 1}, ToeicPart: 5, Format: attempts.FormatSentenceCompletion,
			Convention: attempts.ConventionStandard, Position: 1,
			Questions:  []attempts.Question{{VersionRef: attempts.VersionRef{ID: q.ID, Version: 1}, Position: 1, Level: attempts.LevelNewArrival}},
		}
		if _, err := CompileDraftPublication(draft, []Question{q}, []attempts.Group{group}); err != nil {
			t.Fatalf("Part 5 explicit group compilation failed: %v", err)
		}
	})

	t.Run("Part 6 explicit group defaults distinct BlankRefs", func(t *testing.T) {
		draft := Lesson{ID: "p6-draft", Title: "Part 6", ToeicPart: 6, Skill: SkillReading, Status: StatusDraft, Version: 1}
		var qs []Question
		var members []attempts.Question
		for i := 1; i <= 4; i++ {
			id := fmt.Sprintf("p6-q%d", i)
			opts := makeOpts(id)
			qs = append(qs, Question{ID: id, LessonID: draft.ID, Prompt: fmt.Sprintf("Blank %d", i), Position: i, Explanation: "Reason", Options: opts, CorrectOptionID: opts[0].ID})
			members = append(members, attempts.Question{VersionRef: attempts.VersionRef{ID: id, Version: 1}, Position: i, Level: attempts.LevelNewArrival})
		}
		group := attempts.Group{
			VersionRef: attempts.VersionRef{ID: "p6-g1", Version: 1}, ToeicPart: 6, Format: attempts.FormatTextCompletion,
			Convention: attempts.ConventionStandard, Position: 1,
			Resources: []attempts.Resource{{
				VersionRef: attempts.VersionRef{ID: "p6-r1", Version: 1}, Kind: attempts.ResourcePassage, Role: "passage", Position: 1,
				AccessRef: "/api/v1/attempts/{attemptId}/resources/p6-r1", Body: "Email passage text.", Available: true,
				Review: attempts.ReviewRecord{Source: "test", RightsBasis: "test", EducationalRef: "test"},
			}},
			Questions: members,
		}
		if _, err := CompileDraftPublication(draft, qs, []attempts.Group{group}); err != nil {
			t.Fatalf("Part 6 explicit group compilation failed: %v", err)
		}
	})
}
