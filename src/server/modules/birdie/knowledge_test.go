package birdie

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"littlebird/server/modules/lessons/attempts"
)

func sourceTeachingFixture(context.Context, string, string) (attempts.Lesson, error) {
	return attempts.Lesson{Teachings: []attempts.Teaching{{Title: "Grammar", Body: "Teaching fixture."}}}, nil
}

func TestKnowledgeRetrieval(t *testing.T) {
	index, err := loadKnowledge(demoKnowledge)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		query string
		ids   []string
	}{
		{"When do I use since and for?", []string{"since-and-for"}},
		{"Giải thích CÂU BỊ ĐỘNG!", []string{"passive-voice"}},
		{"giai thich thi hien tai hoan thanh", []string{"present-perfect"}},
		{"since", []string{"since-and-for"}},
		{"Compare since and for with the present perfect and passive voice", []string{"since-and-for", "passive-voice"}},
		{"part 70", nil},
		{"What happened since Mars was discovered?", nil},
		{"What file format should I use for a spreadsheet?", nil},
		{"  ?!  ", nil},
	} {
		t.Run(tc.query, func(t *testing.T) {
			var ids []string
			for _, passage := range index.retrieve(tc.query) {
				ids = append(ids, passage.ID)
			}
			if !slices.Equal(ids, tc.ids) {
				t.Fatalf("got %v, want %v", ids, tc.ids)
			}
		})
	}
}

func TestKnowledgeRejectsInvalidCorpus(t *testing.T) {
	const valid = `{"id":"guide","title":"Guide","text":"Sample paragraph.","topics":["sample topic"]}`
	for _, tc := range []struct{ name, raw string }{
		{"malformed", `[{`},
		{"empty", `[]`},
		{"duplicate ID", "[" + valid + "," + valid + "]"},
		{"empty normalized topic", "[" + strings.Replace(valid, "sample topic", "?!", 1) + "]"},
		{"private data", "[" + strings.Replace(valid, "Sample paragraph.", "example@example.test", 1) + "]"},
		{"passage too long", "[" + strings.Replace(valid, "Sample paragraph.", strings.Repeat("á", maxKnowledgeText+1), 1) + "]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := loadKnowledge([]byte(tc.raw)); err == nil {
				t.Fatal("invalid corpus was accepted")
			}
		})
	}
}

func TestRAGPromptUsesOnlyRetrievedPassages(t *testing.T) {
	index, err := loadKnowledge(demoKnowledge)
	if err != nil {
		t.Fatal(err)
	}
	req := ChatRequest{Action: ExplainWithSources, Context: Context{Type: LessonTeaching, ID: "lesson"}, Message: "Explain passive voice."}
	resolver := ContextResolver{knowledge: index, sourceLesson: sourceTeachingFixture}
	learning, err := resolver.Resolve(t.Context(), "learner", req)
	if err != nil {
		t.Fatal(err)
	}
	prompt, err := NewWorkersAIClient(WorkersAIConfig{APIKey: "fixture-key", MaxTokens: MaxOutputTokens, ReasoningEffort: "low"}, nil).Prepare(PrimaryModel, req, learning, 2048)
	if err != nil {
		t.Fatal(err)
	}
	var payload struct{ Messages []struct{ Content string } }
	if err := json.Unmarshal(prompt.body, &payload); err != nil || len(payload.Messages) != 2 {
		t.Fatalf("invalid prompt: %v", err)
	}
	if !strings.Contains(payload.Messages[1].Content, "passive-voice") ||
		strings.Contains(payload.Messages[1].Content, "since-and-for") ||
		strings.Contains(payload.Messages[1].Content, "topics") {
		t.Fatal("prompt did not isolate the retrieved passage from the rest of the corpus")
	}
	req.Context = Context{Type: FreeChat}
	if _, err := resolver.Resolve(t.Context(), "learner", req); err != ErrInvalidContext {
		t.Fatalf("free chat can use RAG: %v", err)
	}
}

func TestSourcesRequireTeachingOrAuthorizedLessonReview(t *testing.T) {
	index, err := loadKnowledge(demoKnowledge)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name      string
		resource  Context
		lesson    attempts.Lesson
		reviewErr error
		want      error
	}{
		{name: "question-only lesson", resource: Context{Type: LessonTeaching, ID: "lesson"}, want: ErrInvalidContext},
		{name: "after-only teaching", resource: Context{Type: LessonTeaching, ID: "lesson"}, lesson: attempts.Lesson{Groups: []attempts.Group{{}}, Teachings: []attempts.Teaching{{DisplayPhase: "after"}}}, want: ErrInvalidContext},
		{name: "submitted lesson review", resource: Context{Type: QuestionReview, ID: "question", AttemptID: "attempt"}},
		{name: "unavailable review", resource: Context{Type: QuestionReview, ID: "question", AttemptID: "attempt"}, reviewErr: ErrContextNotFound, want: ErrContextNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resolver := ContextResolver{
				knowledge:    index,
				sourceLesson: func(context.Context, string, string) (attempts.Lesson, error) { return tc.lesson, nil },
				sourceReview: func(context.Context, string, Context) error { return tc.reviewErr },
			}
			learning, err := resolver.Resolve(t.Context(), "learner", ChatRequest{Action: ExplainWithSources, Context: tc.resource, Message: "Explain passive voice."})
			if err != tc.want || (err == nil && (len(learning.Knowledge) == 0 || learning.Review != nil)) {
				t.Fatalf("unexpected grounded context or error: %v", err)
			}
		})
	}
}
