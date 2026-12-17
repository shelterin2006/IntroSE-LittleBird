package birdie

import (
	"context"
	"errors"
	"strings"
	"testing"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/delivery"
)

func TestAgentToolSessionEnforcesContextAllowlist(t *testing.T) {
	sources := &lessonSources{
		lesson: sourceTeachingFixture,
		catalogue: func(context.Context, string, delivery.ListFilter) (delivery.LessonPage, error) {
			l, _ := sourceTeachingFixture(context.Background(), "learner", "lesson")
			return delivery.LessonPage{Lessons: []attempts.Lesson{l}, Total: 1}, nil
		},
		review: func(context.Context, string, Context) (reviewSources, error) {
			return reviewSources{
				lesson:   fixtureLessonVersion,
				passages: appendKnowledge(nil, "question:q1@1:explanation", "Question explanation", "Invoice due dates"),
			}, nil
		},
		allowLesson: func(attempts.VersionRef) bool { return true },
	}
	for _, tc := range []struct {
		name     string
		resource Context
		allowed  AgentToolCall
		blocked  []AgentToolCall
	}{
		{
			name:     "WORLD_MAP allows search_catalogue and blocks lesson/review tools",
			resource: Context{Type: WorldMap},
			allowed:  AgentToolCall{Tool: ToolSearchCatalogue, Query: "since and for"},
			blocked: []AgentToolCall{
				{Tool: ToolSearchLesson, Query: "since"},
				{Tool: ToolSearchReviewEvidence, Query: "invoice"},
				{Tool: "run_sql", Query: "SELECT * FROM users"},
			},
		},
		{
			name:     "LESSON_TEACHING allows search_lesson and blocks catalogue/review tools",
			resource: Context{Type: LessonTeaching, ID: "lesson"},
			allowed:  AgentToolCall{Tool: ToolSearchLesson, Query: "since and for"},
			blocked: []AgentToolCall{
				{Tool: ToolSearchCatalogue, Query: "since"},
				{Tool: ToolSearchReviewEvidence, Query: "invoice"},
				{Tool: ToolSearchLesson, Query: "since", ContentTypes: []string{"map"}},
			},
		},
		{
			name:     "QUESTION_REVIEW allows search_review_evidence and blocks catalogue/lesson tools",
			resource: Context{Type: QuestionReview, ID: "q1", AttemptID: "a1"},
			allowed:  AgentToolCall{Tool: ToolSearchReviewEvidence, Query: "invoice due dates"},
			blocked: []AgentToolCall{
				{Tool: ToolSearchCatalogue, Query: "since"},
				{Tool: ToolSearchLesson, Query: "since"},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			scope, err := sources.preflight(t.Context(), "learner", tc.resource, "")
			if err != nil {
				t.Fatal(err)
			}
			session, err := newAgentToolSession("learner", tc.resource, sources, scope.lessonPassages)
			if err != nil {
				t.Fatal(err)
			}
			got, err := session.Execute(t.Context(), tc.allowed)
			if err != nil || len(got) == 0 {
				t.Fatalf("allowed tool failed: got=%+v err=%v", got, err)
			}
			for _, bad := range tc.blocked {
				if _, err := session.Execute(t.Context(), bad); !errors.Is(err, ErrInvalidCandidate) {
					t.Errorf("expected ErrInvalidCandidate for %+v, got %v", bad, err)
				}
			}
		})
	}
}

func TestGetSourceExcerptRejectsOutOfScopeAndUnapprovedIDs(t *testing.T) {
	approved := true
	sources := &lessonSources{
		lesson: func(ctx context.Context, actor, id string) (attempts.Lesson, error) {
			if id == "lesson-a" {
				return attempts.Lesson{
					VersionRef: attempts.VersionRef{ID: "lesson-a", Version: 1},
					Published:  true, Title: "Lesson A",
					Teachings: []attempts.Teaching{
						{ID: "ta", Title: "Since and for", Body: "Use since for start time.", DisplayPhase: "before"},
						{ID: "ta-after", Title: "Secret review", Body: "Post submission only.", DisplayPhase: "after"},
					},
					Groups: []attempts.Group{{}},
				}, nil
			}
			return attempts.Lesson{}, attempts.ErrNotFound
		},
		allowLesson: func(attempts.VersionRef) bool { return approved },
	}
	resource := Context{Type: LessonTeaching, ID: "lesson-a"}
	scope, err := sources.preflight(t.Context(), "learner", resource, "")
	if err != nil {
		t.Fatal(err)
	}
	session, err := newAgentToolSession("learner", resource, sources, scope.lessonPassages)
	if err != nil {
		t.Fatal(err)
	}
	got, err := session.Execute(t.Context(), AgentToolCall{Tool: ToolGetSourceExcerpt, SourceID: "teaching:ta@1:1"})
	if err != nil || len(got) != 1 || got[0].ID != "teaching:ta@1:1" {
		t.Fatalf("expected authorized excerpt, got=%+v err=%v", got, err)
	}
	used := got
	for _, outOfScope := range []string{"teaching:ta-after@1:1", "teaching:lesson-b@1:1", "question:foreign@1:explanation:1"} {
		got, err = session.Execute(t.Context(), AgentToolCall{Tool: ToolGetSourceExcerpt, SourceID: outOfScope})
		if err != nil || len(got) != 0 {
			t.Errorf("out-of-scope ID %q must return empty without leaking: got=%+v err=%v", outOfScope, got, err)
		}
	}
	approved = false
	if err := sources.recheckPassages(t.Context(), "learner", resource, used); !errors.Is(err, ErrInsufficientContext) {
		t.Fatalf("unapproved excerpt must be withheld after rechecking scope, got %v", err)
	}
}

func TestToolCallValidationAndWorkingEvidenceCaps(t *testing.T) {
	allowed := map[string]bool{ToolSearchCatalogue: true, ToolGetSourceExcerpt: true}
	for _, bad := range []AgentToolCall{
		{Tool: ToolSearchCatalogue, Query: "   "},
		{Tool: ToolSearchCatalogue, Query: strings.Repeat("a", maxToolQueryRunes+1)},
		{Tool: ToolSearchCatalogue, Query: "since", ContentTypes: []string{"sql"}},
		{Tool: ToolSearchCatalogue, Query: "since", ContentTypes: []string{"users"}},
		{Tool: ToolGetSourceExcerpt, SourceID: ""},
		{Tool: ToolGetSourceExcerpt, SourceID: strings.Repeat("s", maxToolSourceIDRunes+1)},
	} {
		if err := validateToolCall(bad, allowed); !errors.Is(err, ErrInvalidCandidate) {
			t.Errorf("expected ErrInvalidCandidate for %+v, got %v", bad, err)
		}
	}
	var merged []knowledgePassage
	incoming := []knowledgePassage{
		{KnowledgeSource: KnowledgeSource{ID: "s1", Title: "One"}, Text: "First excerpt"},
		{KnowledgeSource: KnowledgeSource{ID: "s1", Title: "One"}, Text: "Duplicate excerpt"},
		{KnowledgeSource: KnowledgeSource{ID: "s2", Title: "Private"}, Text: "Email learner@example.test"},
		{KnowledgeSource: KnowledgeSource{ID: "s3", Title: "Three"}, Text: "Third excerpt"},
		{KnowledgeSource: KnowledgeSource{ID: "s4", Title: "Four"}, Text: "Fourth excerpt"},
		{KnowledgeSource: KnowledgeSource{ID: "s5", Title: "Five"}, Text: "Fifth excerpt"},
		{KnowledgeSource: KnowledgeSource{ID: "s6", Title: "Six"}, Text: "Sixth excerpt"},
	}
	merged = mergeWorkingEvidence(merged, incoming)
	if len(merged) != maxWorkingExcerpts {
		t.Fatalf("expected %d deduplicated safe excerpts, got %d (%+v)", maxWorkingExcerpts, len(merged), merged)
	}
	for _, p := range merged {
		if p.ID == "s2" {
			t.Fatal("excerpt with private email entered working evidence")
		}
	}
}

func TestAgentToolSessionLessonOutline(t *testing.T) {
	sources := &lessonSources{lesson: sourceTeachingFixture, allowLesson: func(attempts.VersionRef) bool { return true }}
	passages := []knowledgePassage{
		{KnowledgeSource: KnowledgeSource{ID: "lesson:l1@1:1", Title: "Overview"}, Text: "desc"},
		{KnowledgeSource: KnowledgeSource{ID: "question:q1@1:1", Title: "Q1"}, Text: "prompt"},
		{KnowledgeSource: KnowledgeSource{ID: "teaching:t1@1:1", Title: "Actions"}, Text: "body 1"},
		{KnowledgeSource: KnowledgeSource{ID: "teaching:t1@1:2", Title: "Actions"}, Text: "body 2"},
	}
	lessonSession, err := newAgentToolSession("learner", Context{Type: LessonTeaching, ID: "l1"}, sources, passages)
	if err != nil {
		t.Fatal(err)
	}
	outline := lessonSession.LessonOutline()
	wantIDs := []string{"teaching:t1@1:1", "teaching:t1@1:2", "lesson:l1@1:1", "question:q1@1:1"}
	if len(outline) != len(wantIDs) {
		t.Fatalf("got outline %+v, want %v", outline, wantIDs)
	}
	for i, wantID := range wantIDs {
		if outline[i].ID != wantID {
			t.Fatalf("outline[%d] = %+v, want ID %q", i, outline[i], wantID)
		}
	}
	// Non-lesson/non-review contexts must not expose a lesson outline.
	mapSession, err := newAgentToolSession("learner", Context{Type: WorldMap}, sources, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := mapSession.LessonOutline(); len(got) != 0 {
		t.Fatalf("WORLD_MAP must not expose lessonOutline, got %+v", got)
	}
	// QUESTION_REVIEW exposes prioritized review outline and stays bounded to its own passages.
	reviewPassages := []knowledgePassage{
		{KnowledgeSource: KnowledgeSource{ID: "teaching:t1@1:1", Title: "Grammar"}, Text: "Rule"},
		{KnowledgeSource: KnowledgeSource{ID: "question:q1@1:prompt:1", Title: "Question prompt"}, Text: "Prompt"},
		{KnowledgeSource: KnowledgeSource{ID: "question:q1@1:explanation:1", Title: "Question explanation"}, Text: "Explanation"},
		{KnowledgeSource: KnowledgeSource{ID: "question:q1@1:options:1", Title: "Question options and answer key"}, Text: "Options"},
	}
	reviewSession, err := newAgentToolSession("learner", Context{Type: QuestionReview, ID: "q1", AttemptID: "a1"}, sources, reviewPassages)
	if err != nil {
		t.Fatal(err)
	}
	reviewOutline := reviewSession.LessonOutline()
	wantReviewIDs := []string{"question:q1@1:explanation:1", "question:q1@1:prompt:1", "question:q1@1:options:1", "teaching:t1@1:1"}
	if len(reviewOutline) != len(wantReviewIDs) {
		t.Fatalf("got review outline %+v, want %v", reviewOutline, wantReviewIDs)
	}
	for i, wantID := range wantReviewIDs {
		if reviewOutline[i].ID != wantID {
			t.Fatalf("reviewOutline[%d] = %+v, want ID %q", i, reviewOutline[i], wantID)
		}
	}
	if got, err := reviewSession.Execute(t.Context(), AgentToolCall{Tool: ToolGetSourceExcerpt, SourceID: "question:q1@1:explanation:1"}); err != nil || len(got) != 1 {
		t.Fatalf("review get_source_excerpt failed: got=%+v err=%v", got, err)
	}
	if got, err := reviewSession.Execute(t.Context(), AgentToolCall{Tool: ToolGetSourceExcerpt, SourceID: "question:other@1:explanation:1"}); err != nil || len(got) != 0 {
		t.Fatalf("review get_source_excerpt leaked out-of-scope ID: got=%+v err=%v", got, err)
	}
	// Cap at maxLessonOutline entries.
	many := make([]knowledgePassage, maxLessonOutline+5)
	for i := range many {
		many[i] = knowledgePassage{KnowledgeSource: KnowledgeSource{ID: "teaching:t@1:" + strings.Repeat("1", i+1), Title: "T"}, Text: "x"}
	}
	capped, err := newAgentToolSession("learner", Context{Type: LessonTeaching, ID: "l1"}, sources, many)
	if err != nil {
		t.Fatal(err)
	}
	if got := capped.LessonOutline(); len(got) != maxLessonOutline {
		t.Fatalf("expected outline capped at %d, got %d", maxLessonOutline, len(got))
	}
}
