package birdie

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/delivery"
)

type scriptedAgentReply struct {
	model   string
	content string
	tokens  int
	err     error
}

type scriptedAgentGenerator struct {
	replies  []scriptedAgentReply
	calls    []string
	stages   []string
	evidence [][]knowledgePassage
	outlines [][]KnowledgeSource
}

func (g *scriptedAgentGenerator) Prepare(model string, _ ChatRequest, _ LearningContext, _ int) (PreparedPrompt, error) {
	return PreparedPrompt{request: completionRequest{Model: model, MaxTokens: 100}, inputTokens: 10}, nil
}

func (g *scriptedAgentGenerator) PrepareAgentPlan(model string, _ ChatRequest, _ []ToolDefinition, lessonSources []KnowledgeSource) (PreparedPrompt, error) {
	g.stages = append(g.stages, "plan")
	g.outlines = append(g.outlines, slices.Clone(lessonSources))
	return PreparedPrompt{request: completionRequest{Model: model, MaxTokens: PlannerMaxTokens}, inputTokens: 20}, nil
}

func (g *scriptedAgentGenerator) PrepareAgentStep(model string, _ ChatRequest, evidence []knowledgePassage, _ int, _ []ToolDefinition) (PreparedPrompt, error) {
	g.stages = append(g.stages, "step")
	g.evidence = append(g.evidence, slices.Clone(evidence))
	return PreparedPrompt{request: completionRequest{Model: model, MaxTokens: MaxOutputTokens}, inputTokens: 40}, nil
}

func (g *scriptedAgentGenerator) PrepareAgentFinal(model string, _ ChatRequest, evidence []knowledgePassage) (PreparedPrompt, error) {
	g.stages = append(g.stages, "final")
	g.evidence = append(g.evidence, slices.Clone(evidence))
	return PreparedPrompt{request: completionRequest{Model: model, MaxTokens: MaxOutputTokens}, inputTokens: 40}, nil
}

func (g *scriptedAgentGenerator) PrepareAgentDirectLLM(model string, _ ChatRequest) (PreparedPrompt, error) {
	g.stages = append(g.stages, "direct_llm")
	return PreparedPrompt{request: completionRequest{Model: model, MaxTokens: MaxOutputTokens}, inputTokens: 30}, nil
}

func (g *scriptedAgentGenerator) Generate(_ context.Context, prompt PreparedPrompt, wrote func(error)) (ModelResult, error) {
	idx := len(g.calls)
	g.calls = append(g.calls, prompt.request.Model)
	if wrote != nil {
		wrote(nil)
	}
	if idx >= len(g.replies) {
		return ModelResult{}, errors.New("unexpected extra LLM call")
	}
	reply := g.replies[idx]
	if reply.model != "" && reply.model != prompt.request.Model {
		return ModelResult{}, errors.New("unexpected model: " + prompt.request.Model)
	}
	out := reply.tokens
	if out == 0 {
		out = 10
	}
	return ModelResult{Content: []byte(reply.content), TotalTokens: out + 20, OutputTokens: &out}, reply.err
}

func agentTestSources(allowLesson func(attempts.VersionRef) bool) *lessonSources {
	return &lessonSources{
		lesson: sourceTeachingFixture,
		catalogue: func(ctx context.Context, actor string, _ delivery.ListFilter) (delivery.LessonPage, error) {
			l1, _ := sourceTeachingFixture(ctx, actor, "lesson")
			l2 := attempts.Lesson{
				VersionRef: attempts.VersionRef{ID: "lesson-2", Version: 1},
				Published:  true, Title: "Past Simple",
				Teachings: []attempts.Teaching{
					{ID: "t-past", Title: "Past simple tense", Body: "Use past simple for completed actions with ago or yesterday.", DisplayPhase: "before"},
				},
			}
			return delivery.LessonPage{Lessons: []attempts.Lesson{l1, l2}, Total: 2}, nil
		},
		allowLesson: allowLesson,
	}
}

func agentAnswerJSON(answer string, refs ...string) string {
	if refs == nil {
		refs = []string{}
	}
	b, _ := json.Marshal(ChatResponse{
		Answer:               answer,
		Examples:             []Example{},
		KeyTakeaway:          "Key",
		RelatedConcepts:      []string{},
		RecommendedLessonIDs: []string{},
		EvidenceRefs:         refs,
		FollowUpQuestions:    []string{},
	})
	return string(b)
}

func TestAgenticRAGFollowUpUsesThreeCalls(t *testing.T) {
	gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{
		{model: PrimaryModel, tokens: 12, content: `{"decision":"retrieve","toolCalls":[{"tool":"search_lesson","query":"since and for","contentTypes":["teaching"],"sourceId":""}]}`},
		{model: PrimaryModel, tokens: 10, content: `{"decision":"answer","toolCalls":[]}`},
		{model: PrimaryModel, tokens: 28, content: agentAnswerJSON("Dùng since cho mốc thời gian và for cho khoảng thời gian.", "teaching:t1@1:1")},
	}}
	q, err := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
	if err != nil {
		t.Fatal(err)
	}
	svc := Service{
		Resolver:  ContextResolver{sources: agentTestSources(func(attempts.VersionRef) bool { return true })},
		Generator: gen,
		Quota:     q,
	}
	reply, err := svc.Chat(t.Context(), "learner", ChatRequest{
		Action: ExplainWithSources, Context: Context{Type: LessonTeaching, ID: "lesson"}, Message: "When do I use since and for?",
		History: []Message{{Role: "user", Content: "Tell me about the present perfect."}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !slices.Equal(gen.calls, []string{PrimaryModel, PrimaryModel, PrimaryModel}) || !slices.Equal(gen.stages, []string{"plan", "step", "final"}) {
		t.Fatalf("expected 3-call plan+step+final flow, got calls=%v stages=%v", gen.calls, gen.stages)
	}
	if len(reply.Sources) != 1 || reply.Sources[0].ID != "teaching:t1@1:1" || reply.Sources[0].Title != "Since and for" || reply.Mode != ResponseModeRAG {
		t.Fatalf("unexpected sources/mode: %+v", reply)
	}
	rem, err := q.learnerQuota(t.Context(), "learner")
	if err != nil || rem.RemainingTokens != LearnerDailyOutputTokens-50 {
		t.Fatalf("expected 50 output tokens reconciled across 3 calls, got %+v err=%v", rem, err)
	}
}

func TestAgenticRAGSkipsPlanningOrGradingForExactTeaching(t *testing.T) {
	final := scriptedAgentReply{model: PrimaryModel, tokens: 20, content: agentAnswerJSON("Since marks a starting point.", "teaching:t1@1:1")}
	plan := scriptedAgentReply{model: PrimaryModel, tokens: 10, content: `{"decision":"retrieve","toolCalls":[{"tool":"search_lesson","query":"since and for","contentTypes":["teaching"]}]}`}
	for _, tc := range []struct {
		name, message string
		replies       []scriptedAgentReply
		stages        []string
		usedTokens    int
	}{
		{"exact title", "When do I use since and for?", []scriptedAgentReply{final}, []string{"final"}, 20},
		{"bilingual title", "Khi nào dùng since và for?", []scriptedAgentReply{final}, []string{"final"}, 20},
		{"rewritten title", "Từ chỉ thời lượng", []scriptedAgentReply{plan, final}, []string{"plan", "final"}, 30},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gen := &scriptedAgentGenerator{replies: tc.replies}
			quota, err := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
			if err != nil {
				t.Fatal(err)
			}
			svc := Service{
				Resolver:  ContextResolver{sources: agentTestSources(func(attempts.VersionRef) bool { return true })},
				Generator: gen,
				Quota:     quota,
			}
			reply, err := svc.Chat(t.Context(), "learner", ChatRequest{
				Action: ExplainWithSources, Context: Context{Type: LessonTeaching, ID: "lesson"}, Message: tc.message,
			})
			if err != nil || !slices.Equal(gen.stages, tc.stages) || len(gen.calls) != len(tc.replies) {
				t.Fatalf("unexpected stages %v and error %v", gen.stages, err)
			}
			if reply.Mode != ResponseModeRAG || len(reply.Sources) != 1 || reply.Sources[0].ID != "teaching:t1@1:1" {
				t.Fatalf("expected an approved citation, got %+v", reply)
			}
			remaining, err := quota.learnerQuota(t.Context(), "learner")
			if err != nil || remaining.RemainingTokens != LearnerDailyOutputTokens-tc.usedTokens {
				t.Fatalf("unexpected quota %+v, error %v", remaining, err)
			}
		})
	}
}

func TestAgenticRAGSummarizesTheCurrentLesson(t *testing.T) {
	for _, approved := range []bool{true, false} {
		t.Run(fmt.Sprintf("approved=%t", approved), func(t *testing.T) {
			gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{{
				model: PrimaryModel, content: agentAnswerJSON("Bài này giải thích since và for.", "teaching:t1@1:1"),
			}}}
			quota, err := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
			if err != nil {
				t.Fatal(err)
			}
			sources := agentTestSources(func(attempts.VersionRef) bool { return approved })
			sources.catalogue = nil // A lesson overview must not read the catalogue.
			svc := Service{Resolver: ContextResolver{sources: sources}, Generator: gen, Quota: quota}
			answer, err := svc.Chat(t.Context(), "learner", ChatRequest{
				Action: ExplainWithSources, Context: Context{Type: LessonTeaching, ID: "lesson"},
				Message: "Tóm tắt phần này", History: []Message{{Role: "user", Content: "What does invoice mean?"}},
			})
			if !approved {
				if !errors.Is(err, ErrInsufficientContext) || len(gen.calls) != 0 {
					t.Fatalf("unapproved overview reached the model: %v, stages=%v", err, gen.stages)
				}
				return
			}
			if err != nil || answer.Mode != ResponseModeRAG || len(answer.Sources) != 1 || !slices.Equal(gen.stages, []string{"final"}) {
				t.Fatalf("expected a cited overview in one call: %+v, %v, stages=%v", answer, err, gen.stages)
			}
			if len(gen.evidence[0]) != 2 || gen.evidence[0][0].ID != "teaching:t1@1:1" || gen.evidence[0][1].ID != "teaching:t2@1:1" {
				t.Fatalf("model received sources beyond the visible lesson: %+v", gen.evidence[0])
			}
		})
	}
}

func TestAgenticRAGUsesLessonOutlineForImplicitRequests(t *testing.T) {
	gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{
		{model: PrimaryModel, tokens: 12, content: `{"decision":"retrieve","toolCalls":[{"tool":"get_source_excerpt","query":"","contentTypes":[],"sourceId":"teaching:t1@1:1"}]}`},
		{model: PrimaryModel, tokens: 10, content: `{"decision":"answer","toolCalls":[]}`},
		{model: PrimaryModel, tokens: 24, content: agentAnswerJSON("- Dùng since cho mốc thời gian.\n- Dùng for cho khoảng thời gian.", "teaching:t1@1:1")},
	}}
	quota, err := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
	if err != nil {
		t.Fatal(err)
	}
	sources := agentTestSources(func(attempts.VersionRef) bool { return true })
	sources.lesson = func(ctx context.Context, actor, id string) (attempts.Lesson, error) {
		lesson, err := sourceTeachingFixture(ctx, actor, id)
		lesson.Description = "Overview of present perfect time expressions."
		return lesson, err
	}
	svc := Service{Resolver: ContextResolver{sources: sources}, Generator: gen, Quota: quota}
	reply, err := svc.Chat(t.Context(), "learner", ChatRequest{
		Action: ExplainWithSources, Context: Context{Type: LessonTeaching, ID: "lesson"},
		Message: "Tóm tắt phần này ngắn gọn bằng gạch đầu dòng",
	})
	if err != nil || reply.Mode != ResponseModeRAG || len(reply.Sources) != 1 || reply.Sources[0].ID != "teaching:t1@1:1" {
		t.Fatalf("expected grounded RAG reply via lesson outline, got reply=%+v err=%v", reply, err)
	}
	if !slices.Equal(gen.stages, []string{"plan", "step", "final"}) {
		t.Fatalf("expected plan+step+final stages, got %v", gen.stages)
	}
	if len(gen.outlines) != 1 || len(gen.outlines[0]) != 3 ||
		gen.outlines[0][0].ID != "teaching:t1@1:1" || gen.outlines[0][1].ID != "teaching:t2@1:1" || gen.outlines[0][2].ID != "lesson:lesson@1:1" {
		t.Fatalf("expected teaching-first lessonSources outline, got %+v", gen.outlines)
	}
}

func TestAgenticRAGRound2VietnameseRewriteAndMultiLessonCitations(t *testing.T) {
	gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{
		// Round 1: searches Vietnamese phrase -> 0 hits on English fixture
		{model: PrimaryModel, tokens: 15, content: `{"decision":"retrieve","toolCalls":[{"tool":"search_catalogue","query":"moc thoi gian hien tai hoan thanh","contentTypes":[],"sourceId":""}]}`},
		// Step B sees empty workingEvidence -> refines with rewritten English bilingual queries across 2 lessons
		{model: PrimaryModel, tokens: 20, content: `{"decision":"refine","toolCalls":[{"tool":"search_catalogue","query":"since and for","contentTypes":["teaching"],"sourceId":""},{"tool":"search_catalogue","query":"past simple yesterday","contentTypes":["teaching"],"sourceId":""}]}`},
		// Step C synthesizes citing both lessons (flat birdie_response schema)
		{model: PrimaryModel, tokens: 35, content: agentAnswerJSON("So sánh since/for với thì quá khứ đơn.", "teaching:t1@1:1", "teaching:t-past@1:1")},
	}}
	q, err := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
	if err != nil {
		t.Fatal(err)
	}
	svc := Service{
		Resolver:  ContextResolver{sources: agentTestSources(func(attempts.VersionRef) bool { return true })},
		Generator: gen,
		Quota:     q,
	}
	reply, err := svc.Chat(t.Context(), "learner", ChatRequest{
		Action: ExplainWithSources, Context: Context{Type: WorldMap}, Message: "So sánh cách dùng mốc thời gian với quá khứ đơn",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(gen.calls) != 3 || !slices.Equal(gen.stages, []string{"plan", "step", "final"}) {
		t.Fatalf("expected 3-call refinement flow, got calls=%v stages=%v", gen.calls, gen.stages)
	}
	if len(reply.Sources) != 2 || reply.Sources[0].ID != "teaching:t1@1:1" || reply.Sources[1].ID != "teaching:t-past@1:1" {
		t.Fatalf("expected 2 multi-lesson sources, got %+v", reply.Sources)
	}
	rem, _ := q.learnerQuota(t.Context(), "learner")
	if rem.RemainingTokens != LearnerDailyOutputTokens-70 {
		t.Fatalf("expected 70 tokens deducted across 3 calls, got %+v", rem)
	}
}

func TestAgenticRAGDirectLLMFallbackAndReviewGrounding(t *testing.T) {
	// 1. Authorized lesson with empty approved scope -> switches directly to LLM mode (1 call, no fake sources)
	t.Run("empty approved scope switches to direct LLM on lesson", func(t *testing.T) {
		gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{
			{model: PrimaryModel, tokens: 18, content: agentAnswerJSON("Horse nghĩa là con ngựa.")},
		}}
		q, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
		svc := Service{
			Resolver:  ContextResolver{sources: agentTestSources(func(attempts.VersionRef) bool { return false })},
			Generator: gen,
			Quota:     q,
		}
		reply, err := svc.Chat(t.Context(), "learner", ChatRequest{
			Action: ExplainWithSources, Context: Context{Type: LessonTeaching, ID: "lesson"}, Message: "Horse là gì?",
		})
		if err != nil || reply.Mode != ResponseModeLLM || len(reply.Sources) != 0 || len(reply.EvidenceRefs) != 0 || !slices.Equal(gen.stages, []string{"direct_llm"}) {
			t.Fatalf("expected 1-call direct LLM mode, got reply=%+v err=%v stages=%v", reply, err, gen.stages)
		}
	})

	// 2. Planner routes out-of-source Map query directly to LLM mode (2 calls, 0 tool executions)
	t.Run("planner switches Map query to direct LLM", func(t *testing.T) {
		gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{
			{model: PrimaryModel, tokens: 10, content: `{"decision":"direct_llm","toolCalls":[]}`},
			{model: PrimaryModel, tokens: 22, content: agentAnswerJSON("Horse là danh từ nghĩa là con ngựa.")},
		}}
		q, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
		svc := Service{
			Resolver:  ContextResolver{sources: agentTestSources(func(attempts.VersionRef) bool { return true })},
			Generator: gen,
			Quota:     q,
		}
		reply, err := svc.Chat(t.Context(), "learner", ChatRequest{
			Action: ExplainWithSources, Context: Context{Type: WorldMap}, Message: "Horse là gì?",
		})
		if err != nil || reply.Mode != ResponseModeLLM || len(reply.Sources) != 0 || !slices.Equal(gen.stages, []string{"plan", "direct_llm"}) {
			t.Fatalf("expected plan+direct_llm flow, got reply=%+v err=%v stages=%v", reply, err, gen.stages)
		}
	})

	// 3. Round 2 leaves workingEvidence empty on Lesson -> switches automatically to Direct LLM (3 calls)
	t.Run("empty round 2 switches Lesson query to direct LLM", func(t *testing.T) {
		gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{
			{model: PrimaryModel, tokens: 10, content: `{"decision":"retrieve","toolCalls":[{"tool":"search_lesson","query":"horse animal","contentTypes":[],"sourceId":""}]}`},
			{model: PrimaryModel, tokens: 10, content: `{"decision":"refine","toolCalls":[{"tool":"search_lesson","query":"horse meaning","contentTypes":[],"sourceId":""}]}`},
			{model: PrimaryModel, tokens: 20, content: agentAnswerJSON("Horse nghĩa là con ngựa.")},
		}}
		q, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
		svc := Service{
			Resolver:  ContextResolver{sources: agentTestSources(func(attempts.VersionRef) bool { return true })},
			Generator: gen,
			Quota:     q,
		}
		reply, err := svc.Chat(t.Context(), "learner", ChatRequest{
			Action: ExplainWithSources, Context: Context{Type: LessonTeaching, ID: "lesson"}, Message: "Horse là gì?",
		})
		if err != nil || reply.Mode != ResponseModeLLM || len(reply.Sources) != 0 || !slices.Equal(gen.stages, []string{"plan", "step", "direct_llm"}) {
			t.Fatalf("expected 3-call switch to direct LLM, got reply=%+v err=%v stages=%v", reply, err, gen.stages)
		}
	})

	// 4. QuestionReview stays strictly grounded: unapproved review fails preflight with 0 LLM calls
	t.Run("unapproved question review still denies with zero LLM calls", func(t *testing.T) {
		gen := &scriptedAgentGenerator{}
		q, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
		sources := &lessonSources{
			review: func(context.Context, string, Context) (reviewSources, error) {
				return reviewSources{}, ErrInsufficientContext
			},
		}
		svc := Service{Resolver: ContextResolver{sources: sources}, Generator: gen, Quota: q}
		if _, err := svc.Chat(t.Context(), "learner", ChatRequest{
			Action: ExplainWithSources, Context: Context{Type: QuestionReview, ID: "q1", AttemptID: "a1"}, Message: "Explain",
		}); !errors.Is(err, ErrInsufficientContext) || len(gen.calls) != 0 {
			t.Fatalf("unapproved review must fail with 0 calls, got err=%v calls=%d", err, len(gen.calls))
		}
	})

	// 5. QuestionReview planner abstain stays strictly grounded (returns ErrInsufficientContext)
	t.Run("question review abstain does not switch to direct LLM", func(t *testing.T) {
		gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{
			{model: PrimaryModel, tokens: 10, content: `{"decision":"abstain","toolCalls":[]}`},
		}}
		q, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
		sources := &lessonSources{
			review: func(context.Context, string, Context) (reviewSources, error) {
				return reviewSources{
					lesson:   fixtureLessonVersion,
					passages: appendKnowledge(nil, "question:q1@1:explanation", "Question explanation", "Invoice due dates"),
				}, nil
			},
		}
		svc := Service{Resolver: ContextResolver{sources: sources}, Generator: gen, Quota: q}
		if _, err := svc.Chat(t.Context(), "learner", ChatRequest{
			Action: ExplainWithSources, Context: Context{Type: QuestionReview, ID: "q1", AttemptID: "a1"}, Message: "What is Mercury?",
		}); !errors.Is(err, ErrInsufficientContext) || len(gen.calls) != 1 {
			t.Fatalf("review abstain must return ErrInsufficientContext, got err=%v calls=%d", err, len(gen.calls))
		}
	})
}

func TestAgenticRAGQuestionReviewSupportsRAGAndDirectLLM(t *testing.T) {
	reviewFixture := func() *lessonSources {
		passages := appendKnowledge(nil, "question:q1@1:prompt", "Question prompt", "____ the delay, the shipment arrived early.")
		passages = appendKnowledge(passages, "question:q1@1:explanation", "Question explanation", "Use Despite before a noun phrase.")
		passages = appendKnowledge(passages, "question:q1@1:options", "Question options and answer key", "Options: A. Although | B. Despite | C. Because | D. Unless\nCorrect answer: B. Despite")
		passages = appendKnowledge(passages, "question:q1@1:passage:p1@1", "Question passage", "The shipment cleared customs ahead of schedule.")
		return &lessonSources{
			review: func(context.Context, string, Context) (reviewSources, error) {
				return reviewSources{lesson: fixtureLessonVersion, passages: passages}, nil
			},
			lesson:      sourceTeachingFixture,
			allowLesson: func(attempts.VersionRef) bool { return true },
		}
	}

	t.Run("direct review question uses 1-call RAG with prioritized question evidence", func(t *testing.T) {
		for _, msg := range []string{"Why is this answer correct?", "Tại sao đáp án này đúng?"} {
			gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{
				{model: PrimaryModel, tokens: 24, content: agentAnswerJSON("Chọn B (Despite) vì sau chỗ trống là cụm danh từ.", "question:q1@1:explanation:1", "question:q1@1:options:1")},
			}}
			q, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
			svc := Service{Resolver: ContextResolver{sources: reviewFixture()}, Generator: gen, Quota: q}
			reply, err := svc.Chat(t.Context(), "learner", ChatRequest{
				Action: ExplainWithSources, Context: Context{Type: QuestionReview, ID: "q1", AttemptID: "a1"}, Message: msg,
			})
			if err != nil || reply.Mode != ResponseModeRAG || len(reply.Sources) != 2 || !slices.Equal(gen.stages, []string{"final"}) {
				t.Fatalf("message=%q expected 1-call RAG review, got reply=%+v err=%v stages=%v", msg, reply, err, gen.stages)
			}
			if len(gen.evidence) != 1 || len(gen.evidence[0]) != 4 ||
				gen.evidence[0][0].ID != "question:q1@1:explanation:1" ||
				gen.evidence[0][1].ID != "question:q1@1:prompt:1" ||
				gen.evidence[0][2].ID != "question:q1@1:options:1" ||
				gen.evidence[0][3].ID != "question:q1@1:passage:p1@1:1" {
				t.Fatalf("message=%q unexpected prioritized review evidence: %+v", msg, gen.evidence)
			}
		}
	})

	t.Run("lesson summary from results page cites matching-edition lesson teachings including before phase", func(t *testing.T) {
		gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{
			{model: PrimaryModel, tokens: 26, content: agentAnswerJSON("Bài học ôn cách dùng since/for và câu bị động.", "teaching:t1@1:1", "teaching:t2@1:1")},
		}}
		q, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
		svc := Service{Resolver: ContextResolver{sources: reviewFixture()}, Generator: gen, Quota: q}
		reply, err := svc.Chat(t.Context(), "learner", ChatRequest{
			Action: ExplainWithSources, Context: Context{Type: QuestionReview, ID: "q1", AttemptID: "a1"}, Message: "Tóm tắt bài này",
		})
		if err != nil || reply.Mode != ResponseModeRAG || len(reply.Sources) != 2 || !slices.Equal(gen.stages, []string{"final"}) {
			t.Fatalf("expected 1-call lesson summary RAG from results page, got reply=%+v err=%v stages=%v", reply, err, gen.stages)
		}
		if len(gen.evidence) != 1 || gen.evidence[0][0].ID != "teaching:t1@1:1" {
			t.Fatalf("expected before-phase teaching t1 in lesson overview evidence, got %+v", gen.evidence)
		}
	})

	t.Run("implicit review question uses review outline and get_source_excerpt", func(t *testing.T) {
		gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{
			{model: PrimaryModel, tokens: 12, content: `{"decision":"retrieve","toolCalls":[{"tool":"get_source_excerpt","query":"","contentTypes":[],"sourceId":"question:q1@1:explanation:1"},{"tool":"get_source_excerpt","query":"","contentTypes":[],"sourceId":"question:q1@1:options:1"}]}`},
			{model: PrimaryModel, tokens: 10, content: `{"decision":"answer","toolCalls":[]}`},
			{model: PrimaryModel, tokens: 24, content: agentAnswerJSON("Chọn B (Despite) thay vì A (Although) vì sau chỗ trống là cụm danh từ.", "question:q1@1:explanation:1", "question:q1@1:options:1")},
		}}
		q, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
		svc := Service{Resolver: ContextResolver{sources: reviewFixture()}, Generator: gen, Quota: q}
		reply, err := svc.Chat(t.Context(), "learner", ChatRequest{
			Action: ExplainWithSources, Context: Context{Type: QuestionReview, ID: "q1", AttemptID: "a1"}, Message: "Tại sao chọn B mà không chọn A?",
		})
		if err != nil || reply.Mode != ResponseModeRAG || len(reply.Sources) != 2 || !slices.Equal(gen.stages, []string{"plan", "step", "final"}) {
			t.Fatalf("expected outline-guided RAG on question review, got reply=%+v err=%v stages=%v", reply, err, gen.stages)
		}
		if len(gen.outlines) != 1 || len(gen.outlines[0]) < 4 || gen.outlines[0][0].ID != "question:q1@1:explanation:1" {
			t.Fatalf("expected prioritized review outline in planner prompt, got %+v", gen.outlines)
		}
	})

	t.Run("general English question on results page switches to Direct LLM mode", func(t *testing.T) {
		gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{
			{model: PrimaryModel, tokens: 10, content: `{"decision":"direct_llm","toolCalls":[]}`},
			{model: PrimaryModel, tokens: 20, content: agentAnswerJSON("Horse nghĩa là con ngựa.")},
		}}
		q, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
		svc := Service{Resolver: ContextResolver{sources: reviewFixture()}, Generator: gen, Quota: q}
		reply, err := svc.Chat(t.Context(), "learner", ChatRequest{
			Action: ExplainWithSources, Context: Context{Type: QuestionReview, ID: "q1", AttemptID: "a1"}, Message: "Horse là gì?",
		})
		if err != nil || reply.Mode != ResponseModeLLM || len(reply.Sources) != 0 || len(reply.EvidenceRefs) != 0 || !slices.Equal(gen.stages, []string{"plan", "direct_llm"}) {
			t.Fatalf("expected plan+direct_llm on results page, got reply=%+v err=%v stages=%v", reply, err, gen.stages)
		}
	})

	t.Run("unmatched search on results page switches cleanly to Direct LLM when grader picks direct_llm", func(t *testing.T) {
		gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{
			{model: PrimaryModel, tokens: 10, content: `{"decision":"retrieve","toolCalls":[{"tool":"search_review_evidence","query":"affect effect","contentTypes":[],"sourceId":""}]}`},
			{model: PrimaryModel, tokens: 10, content: `{"decision":"direct_llm","toolCalls":[]}`},
			{model: PrimaryModel, tokens: 22, content: agentAnswerJSON("Affect là động từ (ảnh hưởng), effect là danh từ (tác động).")},
		}}
		q, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
		svc := Service{Resolver: ContextResolver{sources: reviewFixture()}, Generator: gen, Quota: q}
		reply, err := svc.Chat(t.Context(), "learner", ChatRequest{
			Action: ExplainWithSources, Context: Context{Type: QuestionReview, ID: "q1", AttemptID: "a1"}, Message: "Phân biệt affect và effect?",
		})
		if err != nil || reply.Mode != ResponseModeLLM || len(reply.Sources) != 0 || !slices.Equal(gen.stages, []string{"plan", "step", "direct_llm"}) {
			t.Fatalf("expected plan+step+direct_llm on results page, got reply=%+v err=%v stages=%v", reply, err, gen.stages)
		}
	})
}

func TestAgentAbstainsWithoutDirectLLM(t *testing.T) {
	abstain := scriptedAgentReply{content: `{"decision":"abstain","toolCalls":[]}`}
	retrieve := scriptedAgentReply{content: `{"decision":"retrieve","toolCalls":[{"tool":"search_catalogue","query":"since and for"}]}`}
	for name, replies := range map[string][]scriptedAgentReply{
		"planner": {abstain},
		"grader":  {retrieve, abstain},
	} {
		t.Run(name, func(t *testing.T) {
			quota, err := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
			if err != nil {
				t.Fatal(err)
			}
			gen := &scriptedAgentGenerator{replies: replies}
			svc := Service{
				Resolver:  ContextResolver{sources: agentTestSources(func(attempts.VersionRef) bool { return true })},
				Generator: gen,
				Quota:     quota,
			}
			_, err = svc.Chat(t.Context(), "learner", ChatRequest{
				Action: ExplainWithSources, Context: Context{Type: WorldMap}, Message: "What should I do this weekend?",
			})
			if !errors.Is(err, ErrInsufficientContext) || len(gen.calls) != len(replies) {
				t.Fatalf("expected abstention without another model call, got err=%v stages=%v", err, gen.stages)
			}
		})
	}
}

func TestAgenticRAGFallbackRevocationAndForgedToolSecurity(t *testing.T) {
	// 1. Eligible Step C primary failure falls back to Luna once
	t.Run("eligible synthesis fallback to Luna", func(t *testing.T) {
		gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{
			{model: PrimaryModel, tokens: 10, content: `{"decision":"retrieve","toolCalls":[{"tool":"search_lesson","query":"since and for","contentTypes":[],"sourceId":""}]}`},
			{model: PrimaryModel, tokens: 10, content: `{"decision":"answer","toolCalls":[]}`},
			{model: PrimaryModel, err: ProviderDeadline},
			{model: FallbackModel, tokens: 25, content: agentAnswerJSON("Luna fallback answer.", "teaching:t1@1:1")},
		}}
		q, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
		fallbackDispatched := 0
		svc := Service{
			Resolver:  ContextResolver{sources: agentTestSources(func(attempts.VersionRef) bool { return true })},
			Generator: gen,
			Quota:     q,
			DispatchFallback: func(ctx context.Context, _ string, _ ChatRequest, _ LearningContext, send func(context.Context, func(error)) (ModelResult, error)) (ModelResult, error) {
				fallbackDispatched++
				return send(ctx, nil)
			},
		}
		reply, err := svc.Chat(t.Context(), "learner", ChatRequest{
			Action: ExplainWithSources, Context: Context{Type: LessonTeaching, ID: "lesson"}, Message: "When do I use since and for in the present perfect?",
		})
		if err != nil || reply.Answer != "Luna fallback answer." || fallbackDispatched != 1 ||
			!slices.Equal(gen.calls, []string{PrimaryModel, PrimaryModel, PrimaryModel, FallbackModel}) {
			t.Fatalf("unexpected fallback outcome: reply=%+v err=%v calls=%v dispatched=%d", reply, err, gen.calls, fallbackDispatched)
		}
	})

	// 2. Revoked source before fallback denies without calling DispatchFallback
	t.Run("revocation blocks fallback and final delivery", func(t *testing.T) {
		approved := true
		gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{
			{model: PrimaryModel, err: ProviderDeadline},
		}}
		q, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
		svc := Service{
			Resolver: ContextResolver{sources: agentTestSources(func(attempts.VersionRef) bool {
				// The approved exact title is withdrawn during the first synthesis call.
				if len(gen.calls) > 0 {
					approved = false
				}
				return approved
			})},
			Generator: gen,
			Quota:     q,
			DispatchFallback: func(context.Context, string, ChatRequest, LearningContext, func(context.Context, func(error)) (ModelResult, error)) (ModelResult, error) {
				t.Fatal("revoked source reached fallback")
				return ModelResult{}, nil
			},
		}
		if _, err := svc.Chat(t.Context(), "learner", ChatRequest{
			Action: ExplainWithSources, Context: Context{Type: LessonTeaching, ID: "lesson"}, Message: "When do I use since and for?",
		}); !errors.Is(err, ErrInsufficientContext) || len(gen.calls) != 1 {
			t.Fatalf("expected ErrInsufficientContext after one synthesis call, got %v and stages %v", err, gen.stages)
		}
	})

	// 3. Forged / disallowed tool rejected immediately
	t.Run("forged tool rejected", func(t *testing.T) {
		gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{
			{model: PrimaryModel, tokens: 10, content: `{"decision":"retrieve","toolCalls":[{"tool":"search_catalogue","query":"since","contentTypes":[],"sourceId":""}]}`},
		}}
		q, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
		svc := Service{
			Resolver:  ContextResolver{sources: agentTestSources(func(attempts.VersionRef) bool { return true })},
			Generator: gen,
			Quota:     q,
		}
		if _, err := svc.Chat(t.Context(), "learner", ChatRequest{
			Action: ExplainWithSources, Context: Context{Type: LessonTeaching, ID: "lesson"}, Message: "When do I use since and for in the present perfect?",
		}); !errors.Is(err, ErrAIUnavailable) || len(gen.calls) != 1 {
			t.Fatalf("forged tool must return ErrAIUnavailable after 1 call, got err=%v calls=%d", err, len(gen.calls))
		}
	})

	// 4. Mid-loop quota exhaustion stops immediately without extra calls
	t.Run("mid-loop quota exhaustion", func(t *testing.T) {
		gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{
			{model: PrimaryModel, tokens: 10, content: `{"decision":"retrieve","toolCalls":[{"tool":"search_lesson","query":"since and for","contentTypes":[],"sourceId":""}]}`},
		}}
		// Global daily limit of 1 permits Step A but blocks Step B
		q, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 1, testBudgets(20000))
		svc := Service{
			Resolver:  ContextResolver{sources: agentTestSources(func(attempts.VersionRef) bool { return true })},
			Generator: gen,
			Quota:     q,
		}
		if _, err := svc.Chat(t.Context(), "learner", ChatRequest{
			Action: ExplainWithSources, Context: Context{Type: LessonTeaching, ID: "lesson"}, Message: "When do I use since and for in the present perfect?",
		}); !errors.Is(err, ErrRateLimited) || len(gen.calls) != 1 {
			t.Fatalf("expected ErrRateLimited after Step A, got err=%v calls=%d", err, len(gen.calls))
		}
	})
	// 5. Primary 429 unavailable_route (ProviderModelLimit) falls back to Luna across plan/step/final and skips DeepSeek during model cooldown.
	t.Run("model capacity limit falls back to Luna across loop", func(t *testing.T) {
		gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{
			{model: PrimaryModel, err: ProviderModelLimit},
			{model: FallbackModel, tokens: 12, content: `{"decision":"retrieve","toolCalls":[{"tool":"search_lesson","query":"since and for","contentTypes":[],"sourceId":""}]}`},
			{model: FallbackModel, tokens: 10, content: `{"decision":"answer","toolCalls":[]}`},
			{model: FallbackModel, tokens: 24, content: agentAnswerJSON("Luna handled capacity fallback.", "teaching:t1@1:1")},
		}}
		q, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
		fallbackDispatched := 0
		svc := Service{
			Resolver:  ContextResolver{sources: agentTestSources(func(attempts.VersionRef) bool { return true })},
			Generator: gen,
			Quota:     q,
			DispatchFallback: func(ctx context.Context, _ string, _ ChatRequest, _ LearningContext, send func(context.Context, func(error)) (ModelResult, error)) (ModelResult, error) {
				fallbackDispatched++
				return send(ctx, nil)
			},
		}
		reply, err := svc.Chat(t.Context(), "learner", ChatRequest{
			Action: ExplainWithSources, Context: Context{Type: LessonTeaching, ID: "lesson"}, Message: "When do I use since and for in the present perfect?",
		})
		if err != nil || reply.Mode != ResponseModeRAG || reply.Answer != "Luna handled capacity fallback." || fallbackDispatched != 3 ||
			!slices.Equal(gen.calls, []string{PrimaryModel, FallbackModel, FallbackModel, FallbackModel}) {
			t.Fatalf("unexpected capacity fallback outcome: reply=%+v err=%v calls=%v dispatched=%d", reply, err, gen.calls, fallbackDispatched)
		}
		// While PrimaryModel is in model-only cooldown, the next request goes straight to FallbackModel without hitting PrimaryModel.
		q.Cooldown(PrimaryModel, time.Now().Add(10*time.Second))
		gen2 := &scriptedAgentGenerator{replies: []scriptedAgentReply{
			{model: FallbackModel, tokens: 10, content: `{"decision":"direct_llm","toolCalls":[]}`},
			{model: FallbackModel, tokens: 20, content: agentAnswerJSON("Horse nghĩa là con ngựa.")},
		}}
		svc.Generator = gen2
		reply2, err := svc.Chat(t.Context(), "learner", ChatRequest{
			Action: ExplainWithSources, Context: Context{Type: WorldMap}, Message: "Horse là gì?",
		})
		if err != nil || reply2.Mode != ResponseModeLLM || !slices.Equal(gen2.calls, []string{FallbackModel, FallbackModel}) {
			t.Fatalf("expected direct Luna routing during primary model cooldown, got reply=%+v err=%v calls=%v", reply2, err, gen2.calls)
		}
	})

	// 6. Account-wide ProviderRateLimit must NOT fall back to Luna.
	t.Run("shared provider rate limit does not fall back to Luna", func(t *testing.T) {
		gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{
			{model: PrimaryModel, err: ProviderRateLimit},
		}}
		q, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
		svc := Service{
			Resolver:  ContextResolver{sources: agentTestSources(func(attempts.VersionRef) bool { return true })},
			Generator: gen,
			Quota:     q,
			DispatchFallback: func(context.Context, string, ChatRequest, LearningContext, func(context.Context, func(error)) (ModelResult, error)) (ModelResult, error) {
				t.Fatal("shared provider rate limit must not fall back to Luna")
				return ModelResult{}, nil
			},
		}
		if _, err := svc.Chat(t.Context(), "learner", ChatRequest{
			Action: ExplainWithSources, Context: Context{Type: LessonTeaching, ID: "lesson"}, Message: "When do I use since and for in the present perfect?",
		}); !errors.Is(err, ProviderRateLimit) || len(gen.calls) != 1 {
			t.Fatalf("expected ProviderRateLimit after 1 call, got err=%v calls=%d", err, len(gen.calls))
		}
	})
}

func TestAgenticRAGLogsContainNoPromptOrExcerpts(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	defer slog.SetDefault(prev)

	gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{
		{model: PrimaryModel, tokens: 10, content: `{"decision":"retrieve","toolCalls":[{"tool":"search_lesson","query":"since and for unique-query-marker","contentTypes":[],"sourceId":""}]}`},
		{model: PrimaryModel, tokens: 10, content: `{"decision":"answer","toolCalls":[]}`},
		{model: PrimaryModel, tokens: 20, content: agentAnswerJSON("Answer text unique-answer-marker", "teaching:t1@1:1")},
	}}
	q, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
	svc := Service{
		Resolver:  ContextResolver{sources: agentTestSources(func(attempts.VersionRef) bool { return true })},
		Generator: gen,
		Quota:     q,
	}
	if _, err := svc.Chat(t.Context(), "learner", ChatRequest{
		Action: ExplainWithSources, Context: Context{Type: LessonTeaching, ID: "lesson"}, Message: "unique-learner-prompt since and for",
	}); err != nil {
		t.Fatal(err)
	}
	logged := buf.String()
	for _, secret := range []string{"unique-learner-prompt", "unique-query-marker", "unique-answer-marker", "Use since for a starting point"} {
		if strings.Contains(logged, secret) {
			t.Fatalf("log leaked sensitive content %q: %s", secret, logged)
		}
	}
}
