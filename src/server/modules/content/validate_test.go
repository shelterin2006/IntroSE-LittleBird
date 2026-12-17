package content

import (
	"strings"
	"testing"
)

func strPtr(s string) *string { return &s }

func testAudioPolicy(t *testing.T) AudioPolicy {
	t.Helper()
	p, err := NewAudioPolicy("https://media.example.test")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func validQuestionWrite() QuestionWrite {
	return QuestionWrite{
		Prompt:   "Choose the word that best completes the sentence.",
		Position: 1,
		Options: []OptionWrite{
			{Label: "A", Text: "run"}, {Label: "B", Text: "runs"}, {Label: "C", Text: "running"},
		},
		CorrectOptionLabel: "B",
		Explanation:        "A singular subject takes the -s form.",
	}
}

func TestValidateLessonCreate(t *testing.T) {
	valid := LessonCreate{Slug: "reading-part5-basics", Title: "Part 5 basics", ToeicPart: 5, Skill: SkillReading}
	cases := []struct {
		name   string
		mutate func(*LessonCreate)
		field  string
	}{
		{"valid", func(*LessonCreate) {}, ""},
		{"missing slug", func(l *LessonCreate) { l.Slug = "" }, "slug"},
		{"uppercase slug", func(l *LessonCreate) { l.Slug = "Reading-Part5" }, "slug"},
		{"double hyphen slug", func(l *LessonCreate) { l.Slug = "a--b" }, "slug"},
		{"slug too long", func(l *LessonCreate) { l.Slug = strings.Repeat("a", 101) }, "slug"},
		{"blank title", func(l *LessonCreate) { l.Title = "   " }, "title"},
		{"title too long", func(l *LessonCreate) { l.Title = strings.Repeat("t", 201) }, "title"},
		{"description too long", func(l *LessonCreate) { l.Description = strings.Repeat("d", 4001) }, "description"},
		{"part zero", func(l *LessonCreate) { l.ToeicPart = 0 }, "toeicPart"},
		{"part eight", func(l *LessonCreate) { l.ToeicPart = 8 }, "toeicPart"},
		{"unknown skill", func(l *LessonCreate) { l.Skill = "writing" }, "skill"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := valid
			tc.mutate(&in)
			fe := ValidateLessonCreate(in)
			if tc.field == "" {
				if len(fe) != 0 {
					t.Fatalf("expected no errors, got %v", fe)
				}
				return
			}
			if _, ok := fe[tc.field]; !ok {
				t.Fatalf("expected error on %q, got %v", tc.field, fe)
			}
		})
	}
}

func TestValidateQuestionWrite(t *testing.T) {
	audio := testAudioPolicy(t)
	cases := []struct {
		name   string
		mutate func(*QuestionWrite)
		field  string
	}{
		{"valid three options", func(*QuestionWrite) {}, ""},
		{"valid four options", func(q *QuestionWrite) {
			q.Options = append(q.Options, OptionWrite{Label: "D", Text: "ran"})
			q.CorrectOptionLabel = "D"
		}, ""},
		{"valid fixture audio", func(q *QuestionWrite) { q.AudioURL = strPtr("/media/fixtures/part2-q1.mp3") }, ""},
		{"valid allowlisted audio", func(q *QuestionWrite) { q.AudioURL = strPtr("https://media.example.test/a.mp3") }, ""},
		{"lowercase labels are normalized", func(q *QuestionWrite) {
			q.Options[0].Label, q.Options[1].Label, q.Options[2].Label = "a", "b", "c"
			q.CorrectOptionLabel = "b"
		}, ""},
		{"blank prompt", func(q *QuestionWrite) { q.Prompt = " " }, "prompt"},
		{"position zero", func(q *QuestionWrite) { q.Position = 0 }, "position"},
		{"other type", func(q *QuestionWrite) { q.Type = "multiple_choice" }, "type"},
		{"two options", func(q *QuestionWrite) { q.Options = q.Options[:2] }, "options"},
		{"five options", func(q *QuestionWrite) {
			q.Options = append(q.Options, OptionWrite{"D", "x"}, OptionWrite{"E", "y"})
		}, "options"},
		{"duplicate label", func(q *QuestionWrite) { q.Options[2].Label = "B" }, "options[2].label"},
		{"labels out of order", func(q *QuestionWrite) { q.Options[0].Label, q.Options[1].Label = "B", "A" }, "options[0].label"},
		{"blank option text", func(q *QuestionWrite) { q.Options[1].Text = "" }, "options[1].text"},
		{"duplicate option text", func(q *QuestionWrite) { q.Options[1].Text = " RUN " }, "options[1].text"},
		{"correct label not among options", func(q *QuestionWrite) { q.CorrectOptionLabel = "D" }, "correctOptionLabel"},
		{"missing correct label", func(q *QuestionWrite) { q.CorrectOptionLabel = "" }, "correctOptionLabel"},
		{"missing explanation", func(q *QuestionWrite) { q.Explanation = "" }, "explanation"},
		{"http audio", func(q *QuestionWrite) { q.AudioURL = strPtr("http://media.example.test/a.mp3") }, "audioUrl"},
		{"unknown host audio", func(q *QuestionWrite) { q.AudioURL = strPtr("https://evil.example/a.mp3") }, "audioUrl"},
		{"javascript audio", func(q *QuestionWrite) { q.AudioURL = strPtr("javascript:alert(1)") }, "audioUrl"},
		{"traversal fixture", func(q *QuestionWrite) { q.AudioURL = strPtr("/media/fixtures/../secret.mp3") }, "audioUrl"},
		{"userinfo audio", func(q *QuestionWrite) { q.AudioURL = strPtr("https://u:p@media.example.test/a.mp3") }, "audioUrl"},
		{"passage too long", func(q *QuestionWrite) { q.Passage = strPtr(strings.Repeat("p", 20001)) }, "passage"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := validQuestionWrite()
			in.Options = append([]OptionWrite(nil), in.Options...)
			tc.mutate(&in)
			normalizeQuestionWrite(&in)
			fe := ValidateQuestionWrite(in, audio)
			if tc.field == "" {
				if len(fe) != 0 {
					t.Fatalf("expected no errors, got %v", fe)
				}
				return
			}
			if _, ok := fe[tc.field]; !ok {
				t.Fatalf("expected error on %q, got %v", tc.field, fe)
			}
		})
	}
}

func TestNormalizeQuestionWriteDropsEmptyOptionals(t *testing.T) {
	in := validQuestionWrite()
	in.AudioURL = strPtr("  ")
	in.Passage = strPtr("")
	normalizeQuestionWrite(&in)
	if in.AudioURL != nil || in.Passage != nil {
		t.Fatalf("expected empty optionals to become nil, got audio=%v passage=%v", in.AudioURL, in.Passage)
	}
	if in.Type != TypeSingleChoice {
		t.Fatalf("expected default type, got %q", in.Type)
	}
}

func publishableQuestion(withAudio bool) Question {
	q := Question{
		ID: "q1", Prompt: "p", Type: TypeSingleChoice, Position: 1, Explanation: "because",
		Options:         []Option{{ID: "o1", Label: "A"}, {ID: "o2", Label: "B"}, {ID: "o3", Label: "C"}},
		CorrectOptionID: "o2",
	}
	if withAudio {
		q.AudioURL = strPtr("/media/fixtures/q1.mp3")
	}
	return q
}

func TestValidatePublish(t *testing.T) {
	audio := testAudioPolicy(t)
	reading := Lesson{ToeicPart: 5, Skill: SkillReading}
	listening := Lesson{ToeicPart: 2, Skill: SkillListening}

	cases := []struct {
		name      string
		lesson    Lesson
		questions func() []Question
		field     string
	}{
		{"valid reading", reading, func() []Question { return []Question{publishableQuestion(false)} }, ""},
		{"valid listening", listening, func() []Question { return []Question{publishableQuestion(true)} }, ""},
		{"empty lesson", reading, func() []Question { return nil }, "questions"},
		{"listening part with reading skill", Lesson{ToeicPart: 3, Skill: SkillReading},
			func() []Question { return []Question{publishableQuestion(true)} }, "skill"},
		{"reading part with listening skill", Lesson{ToeicPart: 6, Skill: SkillListening},
			func() []Question { return []Question{publishableQuestion(false)} }, "skill"},
		{"listening without audio", listening, func() []Question { return []Question{publishableQuestion(false)} },
			"questions[0].audioUrl"},
		{"missing key", reading, func() []Question {
			q := publishableQuestion(false)
			q.CorrectOptionID = ""
			return []Question{q}
		}, "questions[0].correctOptionLabel"},
		{"key from another question", reading, func() []Question {
			q := publishableQuestion(false)
			q.CorrectOptionID = "foreign"
			return []Question{q}
		}, "questions[0].correctOptionLabel"},
		{"too few options", reading, func() []Question {
			q := publishableQuestion(false)
			q.Options = q.Options[:2]
			return []Question{q}
		}, "questions[0].options"},
		{"duplicate labels", reading, func() []Question {
			q := publishableQuestion(false)
			q.Options[2].Label = "A"
			return []Question{q}
		}, "questions[0].options"},
		{"missing explanation on second question", reading, func() []Question {
			q2 := publishableQuestion(false)
			q2.ID, q2.Position, q2.Explanation = "q2", 2, " "
			return []Question{publishableQuestion(false), q2}
		}, "questions[1].explanation"},
		{"disallowed audio", reading, func() []Question {
			q := publishableQuestion(false)
			q.AudioURL = strPtr("https://evil.example/x.mp3")
			return []Question{q}
		}, "questions[0].audioUrl"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fe := ValidatePublish(tc.lesson, tc.questions(), audio)
			if tc.field == "" {
				if len(fe) != 0 {
					t.Fatalf("expected no errors, got %v", fe)
				}
				return
			}
			if _, ok := fe[tc.field]; !ok {
				t.Fatalf("expected error on %q, got %v", tc.field, fe)
			}
		})
	}
}

func TestNewAudioPolicyRejectsInvalidOrigins(t *testing.T) {
	for _, raw := range []string{"http://media.example.test", "https://media.example.test/path", "media.example.test",
		"https://media.example.test?x=1"} {
		if _, err := NewAudioPolicy(raw); err == nil {
			t.Errorf("expected %q to be rejected", raw)
		}
	}
	if _, err := NewAudioPolicy(" https://a.example , https://b.example:8443 "); err != nil {
		t.Fatalf("expected valid list, got %v", err)
	}
}
