package birdie

import (
	"context"
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	"littlebird/server/modules/lessons/attempts"
)

var fixtureLessonVersion = attempts.VersionRef{ID: "lesson", Version: 1}

func TestLessonOverviewRequiresCurrentLessonContext(t *testing.T) {
	for _, tc := range []struct {
		context ContextType
		message string
		want    bool
	}{
		{LessonTeaching, "Tóm tắt phần này", true},
		{LessonTeaching, "Bạn có thể tóm tắt lại bài học này giúp tôi không?", true},
		{LessonTeaching, "Could you summarise this lesson?", true},
		{LessonTeaching, "Tóm tắt đoạn tôi vừa dán", false},
		{LessonTeaching, "Summarize the previous lesson", false},
		{WorldMap, "Tóm tắt phần này", false},
		{QuestionReview, "Tóm tắt phần này", false},
	} {
		if got := asksForLessonOverview(ChatRequest{Context: Context{Type: tc.context}, Message: tc.message}); got != tc.want {
			t.Errorf("context=%s message=%q: got %t, want %t", tc.context, tc.message, got, tc.want)
		}
	}
}

func TestReviewOverviewDetectionAndPriority(t *testing.T) {
	for _, tc := range []struct {
		context ContextType
		message string
		want    bool
	}{
		{QuestionReview, "Why is this answer correct?", true},
		{QuestionReview, "Tại sao đáp án này đúng?", true},
		{QuestionReview, "Giải thích câu này giúp mình", true},
		{QuestionReview, "Phân tích ngữ pháp câu này", true},
		{QuestionReview, "Explain my stored choice and the correct answer briefly.", true},
		{QuestionReview, "Tóm tắt bài này", true},
		{QuestionReview, "Summarize this lesson", true},
		{QuestionReview, "Explain invoice due dates", false},
		{QuestionReview, "Explain heliotrope greenhouse", false},
		{QuestionReview, "Horse là gì?", false},
		{QuestionReview, "What is Mercury?", false},
		{LessonTeaching, "Why is this answer correct?", false},
		{WorldMap, "Why is this answer correct?", false},
	} {
		if got := asksForReviewOverview(ChatRequest{Context: Context{Type: tc.context}, Message: tc.message}); got != tc.want {
			t.Errorf("context=%s message=%q: got %t, want %t", tc.context, tc.message, got, tc.want)
		}
	}

	passages := []knowledgePassage{
		{KnowledgeSource: KnowledgeSource{ID: "lesson:l1@1:1", Title: "Part 5 Grammar"}, Text: "Lesson summary"},
		{KnowledgeSource: KnowledgeSource{ID: "teaching:t1@1:1", Title: "Connectors"}, Text: "Despite + noun phrase"},
		{KnowledgeSource: KnowledgeSource{ID: "question:q1@1:prompt:1", Title: "Question prompt"}, Text: "____ the delay..."},
		{KnowledgeSource: KnowledgeSource{ID: "question:q1@1:options:1", Title: "Question options and answer key"}, Text: "Options: A | B"},
		{KnowledgeSource: KnowledgeSource{ID: "question:q1@1:explanation:1", Title: "Question explanation"}, Text: "Use Despite."},
		{KnowledgeSource: KnowledgeSource{ID: "question:q1@1:passage:p1@1:1", Title: "Question passage"}, Text: "Passage body."},
	}
	qEv := reviewOverviewEvidence(passages, ChatRequest{Context: Context{Type: QuestionReview}, Message: "Why is this answer correct?"})
	wantQ := []string{"question:q1@1:explanation:1", "question:q1@1:prompt:1", "question:q1@1:options:1", "question:q1@1:passage:p1@1:1"}
	if len(qEv) != len(wantQ) {
		t.Fatalf("got %+v, want %v", qEv, wantQ)
	}
	for i, id := range wantQ {
		if qEv[i].ID != id {
			t.Fatalf("question overview[%d]=%q, want %q", i, qEv[i].ID, id)
		}
	}
	lEv := reviewOverviewEvidence(passages, ChatRequest{Context: Context{Type: QuestionReview}, Message: "Tóm tắt bài này"})
	if len(lEv) == 0 || lEv[0].ID != "teaching:t1@1:1" || lEv[1].ID != "lesson:l1@1:1" {
		t.Fatalf("lesson overview on review should prioritize teaching and lesson metadata, got %+v", lEv)
	}
}

func TestLessonOverviewPrioritizesContiguousTeachingChunks(t *testing.T) {
	passages := []knowledgePassage{
		{KnowledgeSource: KnowledgeSource{ID: "lesson:l1@1:1", Title: "Part 1"}, Text: "Lesson summary"},
		{KnowledgeSource: KnowledgeSource{ID: "teaching:t1@1:1", Title: "Picture Descriptions"}, Text: "Chunk 1"},
		{KnowledgeSource: KnowledgeSource{ID: "teaching:t1@1:2", Title: "Picture Descriptions"}, Text: "Chunk 2"},
		{KnowledgeSource: KnowledgeSource{ID: "question:q1@1:1", Title: "Question"}, Text: "Prompt 1"},
		{KnowledgeSource: KnowledgeSource{ID: "question:q2@1:1", Title: "Question"}, Text: "Prompt 2"},
	}
	got := lessonOverviewEvidence(passages)
	want := []string{"teaching:t1@1:1", "teaching:t1@1:2", "lesson:l1@1:1", "question:q1@1:1"}
	if len(got) != len(want) {
		t.Fatalf("got %d excerpts (%+v), want %v", len(got), got, want)
	}
	for i, id := range want {
		if got[i].ID != id {
			t.Fatalf("index %d: got %q, want %q (all=%+v)", i, got[i].ID, id, got)
		}
	}

	manyTeachings := []knowledgePassage{
		{KnowledgeSource: KnowledgeSource{ID: "lesson:l1@1:1", Title: "Part 1"}, Text: "Lesson summary"},
		{KnowledgeSource: KnowledgeSource{ID: "teaching:t1@1:1", Title: "Section 1"}, Text: "T1-1"},
		{KnowledgeSource: KnowledgeSource{ID: "teaching:t1@1:2", Title: "Section 1"}, Text: "T1-2"},
		{KnowledgeSource: KnowledgeSource{ID: "teaching:t1@1:3", Title: "Section 1"}, Text: "T1-3"},
		{KnowledgeSource: KnowledgeSource{ID: "teaching:t1@1:4", Title: "Section 1"}, Text: "T1-4"},
		{KnowledgeSource: KnowledgeSource{ID: "teaching:t2@1:1", Title: "Section 2"}, Text: "T2-1"},
	}
	balanced := lessonOverviewEvidence(manyTeachings)
	wantBalanced := []string{"teaching:t1@1:1", "teaching:t2@1:1", "teaching:t1@1:2", "teaching:t1@1:3"}
	if len(balanced) != len(wantBalanced) {
		t.Fatalf("got %d balanced excerpts (%+v), want %v", len(balanced), balanced, wantBalanced)
	}
	for i, id := range wantBalanced {
		if balanced[i].ID != id {
			t.Fatalf("balanced index %d: got %q, want %q", i, balanced[i].ID, id)
		}
	}
}

func sourceTeachingFixture(context.Context, string, string) (attempts.Lesson, error) {
	return attempts.Lesson{
		VersionRef: fixtureLessonVersion, Published: true, Title: "Grammar",
		Teachings: []attempts.Teaching{
			{ID: "t1", Title: "Since and for", Body: "Use since for a starting point and for a duration.", DisplayPhase: "before"},
			{ID: "t2", Title: "Cau bi dong", Body: "Cau bi dong uses be followed by a past participle.", DisplayPhase: "both"},
			{ID: "t3", Title: "Review answer", Body: "Protected explanation", DisplayPhase: "after"},
		},
		Groups: []attempts.Group{{}},
	}, nil
}

func TestKnowledgeRankingAndBounds(t *testing.T) {
	base := appendKnowledge(nil, "teaching:t1@1", "Since and for", "Use since for a starting point.")
	base = appendKnowledge(base, "teaching:t2@1", "Cau bi dong", "Use a past participle.")
	base = appendKnowledge(base, "teaching:t3@1", "Present perfect", "Use have or has with a past participle.")
	for _, tc := range []struct{ query, first string }{
		{"When do I use since and for?", "teaching:t1@1:1"},
		{"Gi\u1ea3i th\u00edch C\u00c2U B\u1eca \u0110\u1ed8NG!", "teaching:t2@1:1"},
		{"since", "teaching:t1@1:1"},
		{"Compare since and for with the present perfect", "teaching:t1@1:1"},
		{"What happened since Mars was discovered?", ""},
		{"What's the surface temperature of Mercury?", ""},
	} {
		t.Run(tc.query, func(t *testing.T) {
			hits := retrieveKnowledge(tc.query, base)
			if tc.first == "" {
				if len(hits) != 0 {
					t.Fatalf("unexpected matches: %+v", hits)
				}
				return
			}
			if len(hits) == 0 || len(hits) > maxKnowledgeResults || hits[0].ID != tc.first {
				t.Fatalf("unexpected matches: %+v", hits)
			}
		})
	}
	long := appendKnowledge(nil, "teaching:long@1", "Grammar", strings.Repeat("Grammar rules and examples. ", 100))
	if len(long) < 2 {
		t.Fatal("long text was not split into excerpts")
	}
	for _, excerpt := range long {
		if !utf8.ValidString(excerpt.Text) || utf8.RuneCountInString(excerpt.Text) > maxKnowledgeText {
			t.Fatal("excerpt exceeds its character budget")
		}
	}
	if got := appendKnowledge(nil, "teaching:private@1", "Private", "Mail learner@example.test"); len(got) != 0 {
		t.Fatal("private text was eligible for retrieval")
	}
	parts := appendKnowledge(nil, "lesson:p1@1", "Part 1 · Picture Descriptions", "Workplace pictures.")
	parts = appendKnowledge(parts, "lesson:p6@1", "Part 6 · Text Completion", "Workplace email connectors.")
	if hits := retrieveKnowledge("Part 6", parts); len(hits) != 1 || hits[0].ID != "lesson:p6@1:1" {
		t.Fatalf("Part 6 query should match Part 6 only, got %+v", hits)
	}
}

func TestTeachingSourcesUseAuthorizedEditionAndPhase(t *testing.T) {
	allow := false
	read := func(ctx context.Context, actor, id string) (attempts.Lesson, error) {
		if actor != "learner" || id != "lesson" {
			return attempts.Lesson{}, attempts.ErrMapLocked
		}
		return sourceTeachingFixture(ctx, actor, id)
	}
	resolver := ContextResolver{sources: &lessonSources{lesson: read, allowLesson: func(ref attempts.VersionRef) bool {
		return allow && ref == fixtureLessonVersion
	}}}
	req := ChatRequest{Action: ExplainWithSources, Context: Context{Type: LessonTeaching, ID: "lesson"}, Message: "Explain since and for"}
	if _, err := resolver.Resolve(t.Context(), "learner", req); !errors.Is(err, ErrInsufficientContext) {
		t.Fatalf("unapproved lesson: %v", err)
	}
	allow = true
	context, err := resolver.Resolve(t.Context(), "learner", req)
	if err != nil || len(context.Knowledge) != 1 || context.Knowledge[0].ID != "teaching:t1@1:1" || context.Review != nil {
		t.Fatalf("invalid teaching sources: %+v %v", context.Knowledge, err)
	}
	req.Message = "Protected explanation"
	if _, err := resolver.Resolve(t.Context(), "learner", req); !errors.Is(err, ErrInsufficientContext) {
		t.Fatalf("after-only teaching was searchable: %v", err)
	}
	if _, err := resolver.Resolve(t.Context(), "foreign", req); !errors.Is(err, ErrContextNotFound) {
		t.Fatalf("locked lesson: %v", err)
	}
}

func TestReviewTeachingUsesMatchingLessonEdition(t *testing.T) {
	var version = fixtureLessonVersion
	sources := lessonSources{
		review: func(context.Context, string, Context) (reviewSources, error) {
			return reviewSources{lesson: fixtureLessonVersion}, nil
		},
		lesson: func(ctx context.Context, actor, id string) (attempts.Lesson, error) {
			lesson, err := sourceTeachingFixture(ctx, actor, id)
			lesson.VersionRef = version
			return lesson, err
		},
		allowLesson: func(attempts.VersionRef) bool { return true },
	}
	req := ChatRequest{Action: ExplainWithSources, Context: Context{Type: QuestionReview, ID: "question", AttemptID: "attempt"}, Message: "Protected explanation"}
	passages, err := sources.retrieve(t.Context(), "learner", req)
	if err != nil || len(passages) != 1 || passages[0].ID != "teaching:t3@1:1" {
		t.Fatalf("review-only teaching was not available: %v, %v", passages, err)
	}
	version.Version++
	if _, err := sources.retrieve(t.Context(), "learner", req); !errors.Is(err, ErrInsufficientContext) {
		t.Fatalf("review used teaching from a newer version: %v", err)
	}
}
