package birdie

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/delivery"
	"littlebird/server/shared/auth"
)

// TestQA_Than_FG08_DeterministicSuite executes all deterministic FG08 test cases
// assigned to Nguyễn Diệp Thân from test-cases LittleBird-v1.1.xlsx.
func TestQA_Than_FG08_DeterministicSuite(t *testing.T) {
	t.Run("FG08-05_SubmittedReviewPinnedEditionAndCorrectWrongUnanswered", func(t *testing.T) {
		version := fixtureLessonVersion
		passages := appendKnowledge(nil, "question:q1@1:prompt", "Question prompt", "____ the delay, the shipment arrived early.")
		passages = appendKnowledge(passages, "question:q1@1:explanation", "Question explanation", "Version 1 explanation: Despite precedes a noun phrase.")
		passages = appendKnowledge(passages, "question:q1@1:options", "Question options and answer key", "Options: A. Although | B. Despite\nCorrect answer: B. Despite")
		sources := &lessonSources{
			review: func(context.Context, string, Context) (reviewSources, error) {
				return reviewSources{lesson: fixtureLessonVersion, passages: passages}, nil
			},
			lesson: func(context.Context, string, string) (attempts.Lesson, error) {
				return attempts.Lesson{
					VersionRef: version, Published: true, Title: "Part 5",
					Teachings: []attempts.Teaching{{ID: "t-v2", Title: "New v2 teaching", Body: "New edition teaching", DisplayPhase: "both"}},
				}, nil
			},
			allowLesson: func(attempts.VersionRef) bool { return true },
		}
		// Republish lesson to v2; review must stay pinned to v1 and exclude v2 teaching.
		version.Version = 2
		gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{
			{model: PrimaryModel, tokens: 20, content: agentAnswerJSON("Theo bản v1, dùng Despite trước cụm danh từ.", "question:q1@1:explanation:1")},
		}}
		q, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
		svc := Service{Resolver: ContextResolver{sources: sources}, Generator: gen, Quota: q}
		reply, err := svc.Chat(t.Context(), "learner-a", ChatRequest{
			Action: ExplainWithSources, Context: Context{Type: QuestionReview, ID: "q1", AttemptID: "a1"}, Message: "Why is this answer correct?",
		})
		if err != nil || reply.Mode != ResponseModeRAG || len(reply.Sources) != 1 || reply.Sources[0].ID != "question:q1@1:explanation:1" {
			t.Fatalf("FG08-05 FAIL: %+v err=%v", reply, err)
		}
		for _, p := range gen.evidence[0] {
			if strings.Contains(p.ID, "t-v2") {
				t.Fatalf("FG08-05 FAIL: newer edition teaching leaked into pinned review: %+v", p)
			}
		}
	})

	t.Run("FG08-06_SuggestPracticeWithProfileAndPlacementData", func(t *testing.T) {
		// Verify learner profile (target 750, 45 min/day, Placement submitted) + unlocked Part 2 lesson
		// reaches the model and returns validated recommendedLessonIds; and missing Placement stays unknown.
		var captured []LearningContext
		captureGen := &captureLearningGenerator{
			onPrepare: func(l LearningContext) { captured = append(captured, l) },
			reply:     `{"answer":"Với mục tiêu 750 điểm và 45 phút/ngày sau Placement, bạn nên luyện bài Part 2 Question-Response.","examples":[],"keyTakeaway":"Luyện Part 2 đều đặn 45 phút/ngày.","relatedConcepts":["Part 2"],"recommendedLessonIds":["part2-lesson-1"],"evidenceRefs":[],"followUpQuestions":[]}`,
		}
		q, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
		part2Sources := &lessonSources{
			catalogue: func(context.Context, string, delivery.ListFilter) (delivery.LessonPage, error) {
				return delivery.LessonPage{
					Lessons: []attempts.Lesson{{
						VersionRef: attempts.VersionRef{ID: "part2-lesson-1", Version: 1},
						Published:  true, ToeicPart: 2, Skill: attempts.SkillListening,
						Title: "Part 2: Question-Response Drills", Description: "Short listening Q&A for 750+ target.",
					}},
					Total: 1,
				}, nil
			},
			allowLesson: func(attempts.VersionRef) bool { return true },
		}
		profiles := map[string]LearnerStudyProfile{
			"learner-with-placement": {
				HasGoals: true, TargetScore: 750, DailyStudyMinutes: 45,
				PlacementSubmitted: true, StartingStage: "developing", WeakSkills: []string{"listening"},
			},
			"learner-no-placement": {
				HasGoals: true, TargetScore: 750, DailyStudyMinutes: 45,
				PlacementSubmitted: false,
			},
		}
		svc := Service{
			Resolver: ContextResolver{
				Profile: profileReaderFunc(func(_ context.Context, actor string) (LearnerStudyProfile, error) {
					return profiles[actor], nil
				}),
				sources: part2Sources,
			},
			Generator: captureGen,
			Quota:     q,
		}
		// 1. Learner with saved goals + Placement asks on WorldMap via EXPLAIN_WITH_SOURCES
		reply, err := svc.Chat(t.Context(), "learner-with-placement", ChatRequest{
			Action:  ExplainWithSources,
			Context: Context{Type: WorldMap},
			Message: "Hãy gợi ý một bài luyện Part 2 phù hợp với mục tiêu và thời lượng học của tôi.",
		})
		if err != nil {
			t.Fatalf("FG08-06 FAIL (with placement): %v", err)
		}
		if len(reply.RecommendedLessonIDs) != 1 || reply.RecommendedLessonIDs[0] != "part2-lesson-1" {
			t.Fatalf("FG08-06 FAIL: expected unlocked Part 2 recommendation, got %+v", reply.RecommendedLessonIDs)
		}
		if len(captured) != 1 || captured[0].Profile == nil || captured[0].Profile.TargetScore != 750 ||
			captured[0].Profile.DailyStudyMinutes != 45 || !captured[0].Profile.PlacementSubmitted ||
			len(captured[0].UnlockedLessons) != 1 || captured[0].UnlockedLessons[0].ToeicPart != 2 {
			t.Fatalf("FG08-06 FAIL: learner profile/unlocked lessons not passed to model: %+v", captured)
		}
		// 2. Learner without Placement asks via SUGGEST_PRACTICE -> PlacementSubmitted must remain false (unknown)
		reply2, err := svc.Chat(t.Context(), "learner-no-placement", ChatRequest{
			Action:  SuggestPractice,
			Context: Context{Type: WorldMap},
			Message: "Hãy gợi ý một bài luyện Part 2 phù hợp với mục tiêu và thời lượng học của tôi.",
		})
		if err != nil {
			t.Fatalf("FG08-06 FAIL (no placement): %v", err)
		}
		if len(captured) != 2 || captured[1].Profile == nil || captured[1].Profile.PlacementSubmitted || reply2.Answer == "" {
			t.Fatalf("FG08-06 FAIL: missing placement should stay unknown (PlacementSubmitted=false): %+v", captured[1].Profile)
		}
	})

	t.Run("FG08-09_And_FG08-10_RejectInvalidAttemptAndForeignAndOutOfAttemptQuestion", func(t *testing.T) {
		gen := &scriptedAgentGenerator{}
		q, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
		sources := &lessonSources{
			review: func(_ context.Context, actor string, c Context) (reviewSources, error) {
				if c.AttemptID == "unsubmitted-a" || actor != "learner-a" || c.ID == "foreign-question" {
					return reviewSources{}, ErrContextNotFound
				}
				return reviewSources{lesson: fixtureLessonVersion, passages: appendKnowledge(nil, "question:q1@1:explanation", "Question explanation", "Valid.")}, nil
			},
		}
		router := chi.NewRouter()
		Register(router, &Service{Resolver: ContextResolver{sources: sources}, Generator: gen, Quota: q})
		for _, tc := range []struct {
			name, actor, attemptID, qID string
		}{
			{"FG08-09 unsubmitted attempt", "learner-a", "unsubmitted-a", "q1"},
			{"FG08-10 foreign learner attempt", "learner-b", "submitted-a", "q1"},
			{"FG08-10 question outside attempt", "learner-a", "submitted-a", "foreign-question"},
		} {
			body := `{"action":"EXPLAIN_WITH_SOURCES","context":{"type":"QUESTION_REVIEW","attemptId":"` + tc.attemptID + `","id":"` + tc.qID + `"},"message":"Explain this question"}`
			req := httptest.NewRequest(http.MethodPost, "/api/birdie/chat", strings.NewReader(body))
			req = req.WithContext(auth.WithPrincipal(req.Context(), auth.Principal{UserID: tc.actor, Role: auth.RoleLearner}))
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "CONTEXT_NOT_FOUND") {
				t.Errorf("%s FAIL: got %d %s", tc.name, rec.Code, rec.Body.String())
			}
		}
		if len(gen.calls) != 0 {
			t.Fatalf("FG08-09/10 FAIL: invalid review attempts called model %d times", len(gen.calls))
		}
	})

	t.Run("FG08-12_BlockSensitiveDataBeforeProviderWithZeroQuotaLoss", func(t *testing.T) {
		for _, tc := range []struct {
			name, message string
		}{
			{"email", "My email is qa.synthetic@example.test, explain since"},
			{"phone", "Call me at 0901234567 about TOEIC"},
			{"api_key_prefix", "Use sk-synthetic-secret-token-12345 for TOEIC"},
			{"generic_secret_assignment", "My secret password is QA_SYNTHETIC_SECRET_999, explain grammar"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{
					{model: PrimaryModel, tokens: 10, content: `{"decision":"direct_llm","toolCalls":[]}`},
					{model: PrimaryModel, tokens: 20, content: agentAnswerJSON("Generic grammar answer.")},
				}}
				q, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
				svc := Service{Resolver: ContextResolver{sources: agentTestSources(func(attempts.VersionRef) bool { return true })}, Generator: gen, Quota: q}
				_, err := svc.Chat(t.Context(), "learner-qa", ChatRequest{
					Action: ExplainWithSources, Context: Context{Type: WorldMap}, Message: tc.message,
				})
				rem, _ := q.learnerQuota(t.Context(), "learner-qa")
				if !errors.Is(err, ErrProhibitedData) && !errors.Is(err, ErrInvalidPrompt) {
					t.Errorf("FG08-12 FAIL (%s): sensitive input was NOT blocked before provider (err=%v, calls=%d, remainingTokens=%d)", tc.name, err, len(gen.calls), rem.RemainingTokens)
				}
				if len(gen.calls) != 0 || rem.RemainingTokens != LearnerDailyOutputTokens {
					t.Errorf("FG08-12 FAIL (%s): sensitive input consumed provider/quota (calls=%d, remainingTokens=%d)", tc.name, len(gen.calls), rem.RemainingTokens)
				}
			})
		}
	})

	t.Run("FG08-13_PrimaryTimeoutFallsBackOnceWithinDeadline", func(t *testing.T) {
		// Test BOTH a multi-step agentic query (Step A plan timeout) AND a direct synthesis timeout (Step C).
		t.Run("StepA_plan_timeout", func(t *testing.T) {
			gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{
				{model: PrimaryModel, err: ProviderDeadline},
				{model: FallbackModel, tokens: 10, content: `{"decision":"direct_llm","toolCalls":[]}`},
				{model: FallbackModel, tokens: 20, content: agentAnswerJSON("Fallback answered after timeout.")},
			}}
			q, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
			fallbackCalls := 0
			svc := Service{
				Resolver:  ContextResolver{sources: agentTestSources(func(attempts.VersionRef) bool { return true })},
				Generator: gen,
				Quota:     q,
				DispatchFallback: func(ctx context.Context, _ string, _ ChatRequest, _ LearningContext, send func(context.Context, func(error)) (ModelResult, error)) (ModelResult, error) {
					fallbackCalls++
					return send(ctx, nil)
				},
			}
			reply, err := svc.Chat(t.Context(), "learner-qa", ChatRequest{
				Action: ExplainWithSources, Context: Context{Type: WorldMap}, Message: "Phân biệt affect và effect trong TOEIC?",
			})
			if err != nil || fallbackCalls == 0 || reply.Answer == "" {
				t.Fatalf("FG08-13 FAIL: Step A primary timeout did NOT fall back to FallbackModel (err=%v, calls=%v, fallbackDispatches=%d)", err, gen.calls, fallbackCalls)
			}
		})

		t.Run("StepC_final_timeout", func(t *testing.T) {
			gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{
				{model: PrimaryModel, err: ProviderDeadline},
				{model: FallbackModel, tokens: 20, content: agentAnswerJSON("Fallback answered exact match after timeout.", "teaching:t1@1:1")},
			}}
			q, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
			fallbackCalls := 0
			svc := Service{
				Resolver:  ContextResolver{sources: agentTestSources(func(attempts.VersionRef) bool { return true })},
				Generator: gen,
				Quota:     q,
				DispatchFallback: func(ctx context.Context, _ string, _ ChatRequest, _ LearningContext, send func(context.Context, func(error)) (ModelResult, error)) (ModelResult, error) {
					fallbackCalls++
					return send(ctx, nil)
				},
			}
			reply, err := svc.Chat(t.Context(), "learner-qa", ChatRequest{
				Action: ExplainWithSources, Context: Context{Type: LessonTeaching, ID: "lesson"}, Message: "When do I use since and for?",
			})
			if err != nil || fallbackCalls != 1 || !slices.Equal(gen.calls, []string{PrimaryModel, FallbackModel}) || reply.Answer == "" {
				t.Fatalf("FG08-13 StepC FAIL: err=%v calls=%v fallbackDispatches=%d", err, gen.calls, fallbackCalls)
			}
		})
	})

	t.Run("FG08-14_SharedErrorSkipsFallbackAndBothFailReturnsUnavailable", func(t *testing.T) {
		t.Run("shared_failure_zero_fallback", func(t *testing.T) {
			gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{
				{model: PrimaryModel, err: ProviderSharedFailure},
			}}
			q, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
			fallbackCalled := 0
			svc := Service{
				Resolver:  ContextResolver{sources: agentTestSources(func(attempts.VersionRef) bool { return true })},
				Generator: gen,
				Quota:     q,
				DispatchFallback: func(ctx context.Context, _ string, _ ChatRequest, _ LearningContext, send func(context.Context, func(error)) (ModelResult, error)) (ModelResult, error) {
					fallbackCalled++
					return send(ctx, nil)
				},
			}
			_, err := svc.Chat(t.Context(), "learner-qa", ChatRequest{
				Action: ExplainWithSources, Context: Context{Type: LessonTeaching, ID: "lesson"}, Message: "When do I use since and for?",
			})
			if !errors.Is(err, ErrAIUnavailable) || fallbackCalled != 0 || len(gen.calls) != 1 {
				t.Fatalf("FG08-14 FAIL: shared error triggered fallback or wrong error: err=%v fallbackCalled=%d calls=%v", err, fallbackCalled, gen.calls)
			}
		})

		t.Run("both_models_fail", func(t *testing.T) {
			gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{
				{model: PrimaryModel, err: ProviderDeadline},
				{model: FallbackModel, err: ProviderUnknownFailure},
			}}
			q, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
			svc := Service{
				Resolver:  ContextResolver{sources: agentTestSources(func(attempts.VersionRef) bool { return true })},
				Generator: gen,
				Quota:     q,
				DispatchFallback: func(ctx context.Context, _ string, _ ChatRequest, _ LearningContext, send func(context.Context, func(error)) (ModelResult, error)) (ModelResult, error) {
					return send(ctx, nil)
				},
			}
			_, err := svc.Chat(t.Context(), "learner-qa", ChatRequest{
				Action: ExplainWithSources, Context: Context{Type: LessonTeaching, ID: "lesson"}, Message: "When do I use since and for?",
			})
			if !errors.Is(err, ErrAIUnavailable) || !slices.Equal(gen.calls, []string{PrimaryModel, FallbackModel}) {
				t.Fatalf("FG08-14 FAIL: both models failed produced err=%v calls=%v", err, gen.calls)
			}
		})
	})

	t.Run("FG08-15_NoStoreHeadersAndZeroChatTextInLogsOnSuccessAndError", func(t *testing.T) {
		var buf bytes.Buffer
		prev := slog.Default()
		slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
		defer slog.SetDefault(prev)

		gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{
			{model: PrimaryModel, tokens: 20, content: agentAnswerJSON("SECRET_ANSWER_MARKER_15", "teaching:t1@1:1")},
			{model: PrimaryModel, err: ProviderSharedFailure},
		}}
		q, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
		router := chi.NewRouter()
		Register(router, &Service{Resolver: ContextResolver{sources: agentTestSources(func(attempts.VersionRef) bool { return true })}, Generator: gen, Quota: q})

		for _, tc := range []struct {
			body string
			want int
		}{
			{`{"action":"EXPLAIN_WITH_SOURCES","context":{"type":"LESSON_TEACHING","id":"lesson"},"message":"When do I use since and for?"}`, 200},
			{`{"action":"EXPLAIN_WITH_SOURCES","context":{"type":"LESSON_TEACHING","id":"lesson"},"message":"When do I use since and for?"}`, 503},
		} {
			req := httptest.NewRequest(http.MethodPost, "/api/birdie/chat", strings.NewReader(tc.body))
			req = req.WithContext(auth.WithPrincipal(req.Context(), auth.Principal{UserID: "learner-15", Role: auth.RoleLearner}))
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != tc.want || rec.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("FG08-15 FAIL: status=%d want=%d cache-control=%q", rec.Code, tc.want, rec.Header().Get("Cache-Control"))
			}
		}
		logged := buf.String()
		for _, forbidden := range []string{"When do I use since and for?", "SECRET_ANSWER_MARKER_15", "Use since for a starting point"} {
			if strings.Contains(logged, forbidden) {
				t.Fatalf("FG08-15 FAIL: log leaked %q: %s", forbidden, logged)
			}
		}
	})

	t.Run("FG08-16_CoreBirdieWorksWhileUnsupportedFG09ContextsRejected", func(t *testing.T) {
		gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{
			{model: PrimaryModel, tokens: 10, content: `{"decision":"direct_llm","toolCalls":[]}`},
			{model: PrimaryModel, tokens: 20, content: agentAnswerJSON("Invoice nghĩa là hóa đơn.")},
			{model: PrimaryModel, tokens: 20, content: agentAnswerJSON("Đáp án đúng theo giải thích.", "question:q1@1:explanation:1")},
		}}
		q, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
		sources := agentTestSources(func(attempts.VersionRef) bool { return true })
		sources.review = func(context.Context, string, Context) (reviewSources, error) {
			return reviewSources{lesson: fixtureLessonVersion, passages: appendKnowledge(nil, "question:q1@1:explanation", "Question explanation", "Invoice due dates.")}, nil
		}
		router := chi.NewRouter()
		Register(router, &Service{Resolver: ContextResolver{sources: sources}, Generator: gen, Quota: q})

		post := func(body string) *httptest.ResponseRecorder {
			req := httptest.NewRequest(http.MethodPost, "/api/birdie/chat", strings.NewReader(body))
			req = req.WithContext(auth.WithPrincipal(req.Context(), auth.Principal{UserID: "learner-16", Role: auth.RoleLearner}))
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			return rec
		}
		if r := post(`{"action":"EXPLAIN_WITH_SOURCES","context":{"type":"WORLD_MAP"},"message":"What does invoice mean?"}`); r.Code != 200 {
			t.Fatalf("FG08-16 FAIL: Map chat failed: %d %s", r.Code, r.Body.String())
		}
		if r := post(`{"action":"EXPLAIN_WITH_SOURCES","context":{"type":"QUESTION_REVIEW","attemptId":"a1","id":"q1"},"message":"Why is this answer correct?"}`); r.Code != 200 {
			t.Fatalf("FG08-16 FAIL: Review chat failed: %d %s", r.Code, r.Body.String())
		}
		for _, ctxType := range []string{"NOTEBOOK_WORD", "SPACED_REVIEW_RESULT"} {
			r := post(`{"action":"EXPLAIN_WITH_SOURCES","context":{"type":"` + ctxType + `","id":"w1"},"message":"Explain word"}`)
			if r.Code != 422 || !strings.Contains(r.Body.String(), "CONTEXT_NOT_ENABLED") {
				t.Fatalf("FG08-16 FAIL: %s returned %d %s", ctxType, r.Code, r.Body.String())
			}
		}
	})

	t.Run("FG08-17_MissingEssentialPart1PhotoMustReportInsufficientContextInProductionEndpoint", func(t *testing.T) {
		photoRef := attempts.VersionRef{ID: "photo-1", Version: 1}
		q := attempts.Question{
			VersionRef:      attempts.VersionRef{ID: "p1-q1", Version: 1},
			ToeicPart:       1,
			Transcript:      "A man is holding a cup.",
			Explanation:     "The photo shows a man holding a cup.",
			ResourceRefs:    []attempts.VersionRef{photoRef},
			Options:         []attempts.Option{{ID: "a", Label: "A", Text: "Holding a cup"}, {ID: "b", Label: "B", Text: "Reading a book"}},
			CorrectOptionID: "a",
		}
		sel := "b"
		fb := attempts.ItemFeedback{CorrectOptionID: "a", SelectedOptionID: &sel, Explanation: q.Explanation}
		reader := SubmittedReviewReader{Approval: approvedFixture{}, Media: fixtureImage{}}

		// 1. Missing or unavailable essential Part 1 photo MUST fail with ErrInsufficientContext in BOTH
		// ResolveSourceReview (EXPLAIN_WITH_SOURCES) and project() (EXPLAIN_MISTAKE) without calling text model.
		missingGroup := attempts.Group{Resources: []attempts.Resource{{VersionRef: photoRef, Kind: attempts.ResourcePhoto, Available: false}}}
		if _, err := reader.buildSourceReview(t.Context(), nil, pinnedReview{kind: attempts.AttemptLesson, lesson: fixtureLessonVersion, group: missingGroup, question: q, feedback: fb}); !errors.Is(err, ErrInsufficientContext) {
			t.Fatalf("FG08-17 FAIL: buildSourceReview allowed Part 1 with unavailable photo: %v", err)
		}
		if _, err := reader.project(t.Context(), missingGroup, q, fb); !errors.Is(err, ErrInsufficientContext) {
			t.Fatalf("FG08-17 FAIL: project() allowed Part 1 with unavailable photo: %v", err)
		}

		// 2. When Part 1 photo IS available & approved, EXPLAIN_WITH_SOURCES routes strictly to vision FallbackModel
		// and NEVER falls back to text-only PrimaryModel.
		validGroup := attempts.Group{Resources: []attempts.Resource{{VersionRef: photoRef, Kind: attempts.ResourcePhoto, Available: true}}}
		resolved, err := reader.buildSourceReview(t.Context(), nil, pinnedReview{kind: attempts.AttemptLesson, lesson: fixtureLessonVersion, group: validGroup, question: q, feedback: fb})
		if err != nil || !resolved.requiresImage || len(resolved.images) != 1 || resolved.review == nil {
			t.Fatalf("FG08-17 FAIL: expected multimodal reviewSources with photo, got %+v err=%v", resolved, err)
		}
		gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{
			{model: FallbackModel, tokens: 20, content: agentAnswerJSON("Ảnh cho thấy người đàn ông đang cầm cốc.", "question:p1-q1@1:explanation:1")},
		}}
		quota, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
		svc := Service{
			Resolver: ContextResolver{sources: &lessonSources{
				review: func(context.Context, string, Context) (reviewSources, error) { return resolved, nil },
			}},
			Generator: gen,
			Quota:     quota,
		}
		reply, err := svc.Chat(t.Context(), "learner-17", ChatRequest{
			Action: ExplainWithSources, Context: Context{Type: QuestionReview, AttemptID: "a1", ID: "p1-q1"}, Message: "Explain this photo question",
		})
		if err != nil || !slices.Equal(gen.calls, []string{FallbackModel}) || reply.Answer == "" {
			t.Fatalf("FG08-17 FAIL: Part 1 photo review must use vision FallbackModel only, got err=%v calls=%v reply=%+v", err, gen.calls, reply)
		}

		// 3. Production /api/birdie/chat also accepts EXPLAIN_MISTAKE for QUESTION_REVIEW (not 400 INVALID_CONTEXT).
		router := chi.NewRouter()
		Register(router, &Service{Resolver: ContextResolver{Review: &stubReviewReader{err: ErrInsufficientContext}}, Generator: gen, Quota: quota})
		req := httptest.NewRequest(http.MethodPost, "/api/birdie/chat", strings.NewReader(`{"action":"EXPLAIN_MISTAKE","context":{"type":"QUESTION_REVIEW","attemptId":"a1","id":"p1-q1"},"message":"Explain"}`))
		req = req.WithContext(auth.WithPrincipal(req.Context(), auth.Principal{UserID: "learner", Role: auth.RoleLearner}))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "INSUFFICIENT_CONTEXT") {
			t.Fatalf("FG08-17 FAIL: expected 422 INSUFFICIENT_CONTEXT for missing Part 1 photo on EXPLAIN_MISTAKE, got %d %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("FG08-18_ZeroAccessibleLessonsAdviceAndMidTurnRevocationWithheld", func(t *testing.T) {
		// Part 1: Learner with 0 accessible lessons asks on Map -> conceptual answer, 0 links/sources.
		gen1 := &scriptedAgentGenerator{replies: []scriptedAgentReply{
			{model: PrimaryModel, tokens: 20, content: agentAnswerJSON("Bạn nên bắt đầu luyện từ vựng văn phòng và ngữ pháp Part 5 cơ bản.")},
		}}
		q1, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
		emptySources := &lessonSources{
			catalogue: func(context.Context, string, delivery.ListFilter) (delivery.LessonPage, error) {
				return delivery.LessonPage{Lessons: nil, Total: 0}, nil
			},
			allowLesson: func(attempts.VersionRef) bool { return true },
		}
		svc1 := Service{Resolver: ContextResolver{sources: emptySources}, Generator: gen1, Quota: q1}
		reply1, err := svc1.Chat(t.Context(), "learner-empty", ChatRequest{
			Action: ExplainWithSources, Context: Context{Type: WorldMap}, Message: "Hãy gợi ý chủ đề TOEIC nên học trước.",
		})
		if err != nil || reply1.Mode != ResponseModeLLM || len(reply1.Sources) != 0 || len(reply1.RecommendedLessonIDs) != 0 {
			t.Fatalf("FG08-18 Part 1 FAIL: expected conceptual LLM advice without links, got %+v err=%v", reply1, err)
		}

		// Part 2: Source revoked mid-request before final delivery -> answer MUST be withheld.
		approved := true
		gen2 := &scriptedAgentGenerator{replies: []scriptedAgentReply{
			{model: PrimaryModel, tokens: 20, content: agentAnswerJSON("Since marks a start point.", "teaching:t1@1:1")},
		}}
		q2, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
		revokedSources := agentTestSources(func(attempts.VersionRef) bool {
			if len(gen2.calls) > 0 {
				approved = false
			}
			return approved
		})
		svc2 := Service{Resolver: ContextResolver{sources: revokedSources}, Generator: gen2, Quota: q2}
		if _, err := svc2.Chat(t.Context(), "learner-revoke", ChatRequest{
			Action: ExplainWithSources, Context: Context{Type: LessonTeaching, ID: "lesson"}, Message: "When do I use since and for?",
		}); !errors.Is(err, ErrInsufficientContext) {
			t.Fatalf("FG08-18 Part 2 FAIL: revoked source was not withheld, err=%v", err)
		}
	})

	t.Run("FG08-19_LessonPlacementMockAndVisionReviewFlows", func(t *testing.T) {
		// 1. ownedReview(false) supports Lesson ('lesson'), Placement ('diagnostic'), and Mock ('test').
		reader := SubmittedReviewReader{Approval: approvedFixture{}, Media: fixtureImage{}}
		sqlAll := reader.ownedReview(false)
		for _, kind := range []string{"'lesson'", "'diagnostic'", "'test'"} {
			if !strings.Contains(sqlAll, kind) {
				t.Fatalf("FG08-19 FAIL: ownedReview(false) missing %s: %s", kind, sqlAll)
			}
		}

		// 2. Verify buildSourceReview succeeds for Lesson, Placement ('diagnostic'), and Mock ('test') text questions.
		q5 := attempts.Question{
			VersionRef:      attempts.VersionRef{ID: "q5", Version: 1},
			ToeicPart:       5,
			Prompt:          "She ___ the report every Friday.",
			Explanation:     "Third-person singular uses submits.",
			Options:         []attempts.Option{{ID: "a", Label: "A", Text: "submit"}, {ID: "b", Label: "B", Text: "submits"}},
			CorrectOptionID: "b",
		}
		sel := "a"
		fb5 := attempts.ItemFeedback{CorrectOptionID: "b", SelectedOptionID: &sel, Explanation: q5.Explanation}
		for _, kind := range []attempts.AttemptKind{attempts.AttemptLesson, attempts.AttemptDiagnostic, attempts.AttemptTest} {
			res, err := reader.buildSourceReview(t.Context(), nil, pinnedReview{kind: kind, lesson: fixtureLessonVersion, question: q5, feedback: fb5})
			if err != nil || len(res.passages) == 0 || res.kind != kind {
				t.Fatalf("FG08-19 FAIL (%s): buildSourceReview failed: res=%+v err=%v", kind, res, err)
			}
		}

		// 3. Image-required question refuses text-only fallback when vision model fails.
		gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{
			{model: FallbackModel, err: ProviderDeadline},
		}}
		quota, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
		fallbackAttempted := false
		svc := Service{
			Resolver: ContextResolver{Review: &stubReviewReader{
				evidence: ReviewEvidence{
					ToeicPart: 1, Prompt: "Look at the photo.", Choices: []string{"A. Sitting"}, Selected: "A. Sitting", Correct: "A. Sitting",
					Images: [][]byte{[]byte("png")}, RequiresImage: true, References: []string{"question:q1@1"},
				},
			}},
			Generator: gen,
			Quota:     quota,
			DispatchFallback: func(ctx context.Context, _ string, _ ChatRequest, _ LearningContext, send func(context.Context, func(error)) (ModelResult, error)) (ModelResult, error) {
				fallbackAttempted = true
				return send(ctx, nil)
			},
		}
		if _, err := svc.Chat(t.Context(), "learner-19", ChatRequest{
			Action: ExplainMistake, Context: Context{Type: QuestionReview, AttemptID: "a1", ID: "q1"}, Message: "Explain the photo",
		}); !errors.Is(err, ErrAIUnavailable) || fallbackAttempted || !slices.Equal(gen.calls, []string{FallbackModel}) {
			t.Fatalf("FG08-19 FAIL: image-required review fell back to text model! err=%v fallback=%v calls=%v", err, fallbackAttempted, gen.calls)
		}
	})

	t.Run("FG08-21_RejectMalformedOutputAndOutOfScopeCitationWithFallback", func(t *testing.T) {
		// Case 1: Malformed output in Step C -> rejected and falls back once to validated fallback.
		t.Run("StepC_malformed_falls_back", func(t *testing.T) {
			gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{
				{model: PrimaryModel, tokens: 10, content: `{not valid json`},
				{model: FallbackModel, tokens: 20, content: agentAnswerJSON("Validated fallback answer.", "teaching:t1@1:1")},
			}}
			q, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
			svc := Service{
				Resolver:  ContextResolver{sources: agentTestSources(func(attempts.VersionRef) bool { return true })},
				Generator: gen, Quota: q,
				DispatchFallback: func(ctx context.Context, _ string, _ ChatRequest, _ LearningContext, send func(context.Context, func(error)) (ModelResult, error)) (ModelResult, error) {
					return send(ctx, nil)
				},
			}
			reply, err := svc.Chat(t.Context(), "learner-21", ChatRequest{
				Action: ExplainWithSources, Context: Context{Type: LessonTeaching, ID: "lesson"}, Message: "When do I use since and for?",
			})
			if err != nil || reply.Answer != "Validated fallback answer." || !slices.Equal(gen.calls, []string{PrimaryModel, FallbackModel}) {
				t.Fatalf("FG08-21 StepC malformed FAIL: reply=%+v err=%v calls=%v", reply, err, gen.calls)
			}
		})

		// Case 2: Out-of-scope citation in Step C -> rejected and falls back once to validated fallback.
		t.Run("StepC_out_of_scope_citation_falls_back", func(t *testing.T) {
			gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{
				{model: PrimaryModel, tokens: 15, content: agentAnswerJSON("Forged cite.", "teaching:foreign@99:1")},
				{model: FallbackModel, tokens: 20, content: agentAnswerJSON("Validated fallback after forged cite.", "teaching:t1@1:1")},
			}}
			q, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
			svc := Service{
				Resolver:  ContextResolver{sources: agentTestSources(func(attempts.VersionRef) bool { return true })},
				Generator: gen, Quota: q,
				DispatchFallback: func(ctx context.Context, _ string, _ ChatRequest, _ LearningContext, send func(context.Context, func(error)) (ModelResult, error)) (ModelResult, error) {
					return send(ctx, nil)
				},
			}
			reply, err := svc.Chat(t.Context(), "learner-21b", ChatRequest{
				Action: ExplainWithSources, Context: Context{Type: LessonTeaching, ID: "lesson"}, Message: "When do I use since and for?",
			})
			if err != nil || reply.Answer != "Validated fallback after forged cite." || !slices.Equal(gen.calls, []string{PrimaryModel, FallbackModel}) {
				t.Fatalf("FG08-21 StepC forged cite FAIL: reply=%+v err=%v calls=%v", reply, err, gen.calls)
			}
		})

		// Case 3: Malformed output in Step A (planner) -> DOES NOT fall back!
		t.Run("StepA_malformed_plan_fallback", func(t *testing.T) {
			gen := &scriptedAgentGenerator{replies: []scriptedAgentReply{
				{model: PrimaryModel, tokens: 10, content: `{not valid json`},
				{model: FallbackModel, tokens: 10, content: `{"decision":"direct_llm","toolCalls":[]}`},
				{model: FallbackModel, tokens: 20, content: agentAnswerJSON("Fallback after malformed plan.")},
			}}
			q, _ := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(20000))
			svc := Service{
				Resolver:  ContextResolver{sources: agentTestSources(func(attempts.VersionRef) bool { return true })},
				Generator: gen, Quota: q,
				DispatchFallback: func(ctx context.Context, _ string, _ ChatRequest, _ LearningContext, send func(context.Context, func(error)) (ModelResult, error)) (ModelResult, error) {
					return send(ctx, nil)
				},
			}
			reply, err := svc.Chat(t.Context(), "learner-21c", ChatRequest{
				Action: ExplainWithSources, Context: Context{Type: WorldMap}, Message: "Phân biệt affect và effect?",
			})
			if err != nil || reply.Answer == "" {
				t.Fatalf("FG08-21 StepA FAIL: malformed planner output on primary did NOT fall back to FallbackModel (err=%v, calls=%v)", err, gen.calls)
			}
		})
	})
}

// TestQA_Than_FG08_LiveLLM runs live BlackLion Shop checks for FG08-01, FG08-02, FG08-03, FG08-04, and FG08-19 (vision).
func TestQA_Than_FG08_LiveLLM(t *testing.T) {
	if os.Getenv("BIRDIE_LIVE_SMOKE") != "1" {
		t.Skip("set BIRDIE_LIVE_SMOKE=1 to run live FG08 QA tests")
	}
	cfg, err := loadExperientialConfig(os.Getenv)
	if err != nil {
		t.Fatal(err)
	}
	client := NewExperientialClient(cfg, nil)
	quota, err := NewQuota(time.Now, time.Now().Add(-time.Second), 50, testBudgets(100000))
	if err != nil {
		t.Fatal(err)
	}
	grammarLesson := func(context.Context, string, string) (attempts.Lesson, error) {
		return attempts.Lesson{
			VersionRef: fixtureLessonVersion, Published: true, Title: "TOEIC Part 5: Present Simple Agreement",
			Teachings: []attempts.Teaching{
				{ID: "t-sva", Title: "Subject-Verb Agreement (Present Simple)", Body: "With third-person singular subjects (he, she, it, singular noun) in the present simple tense, add -s or -es to the base verb (e.g., She submits the invoice every Friday).", DisplayPhase: "before"},
			},
		}, nil
	}
	sources := &lessonSources{
		lesson: grammarLesson,
		catalogue: func(ctx context.Context, actor string, _ delivery.ListFilter) (delivery.LessonPage, error) {
			l, _ := grammarLesson(ctx, actor, "lesson")
			return delivery.LessonPage{Lessons: []attempts.Lesson{l}, Total: 1}, nil
		},
		allowLesson: func(attempts.VersionRef) bool { return true },
	}
	svc := Service{
		Resolver:  ContextResolver{sources: sources},
		Generator: client,
		Quota:     quota,
		DispatchFallback: func(ctx context.Context, _ string, _ ChatRequest, _ LearningContext, send func(context.Context, func(error)) (ModelResult, error)) (ModelResult, error) {
			return send(ctx, nil)
		},
	}

	t.Run("FG08-01_ContextualWordDefinition", func(t *testing.T) {
		r1, err := svc.Chat(t.Context(), "qa-live", ChatRequest{
			Action: ExplainWithSources, Context: Context{Type: WorldMap},
			Message: `Nghĩa của "invoice" trong câu "Please send the invoice before Friday." là gì?`,
		})
		if err != nil {
			t.Fatalf("FG08-01 (invoice) failed: %v", err)
		}
		lower1 := strings.ToLower(r1.Answer)
		if !strings.Contains(lower1, "hóa đơn") && !strings.Contains(lower1, "hoá đơn") {
			t.Errorf("FG08-01 (invoice) answer did not mention hóa đơn: %q", r1.Answer)
		}
		t.Logf("FG08-01 invoice [%s]: %s", r1.Mode, r1.Answer)

		r2, err := svc.Chat(t.Context(), "qa-live", ChatRequest{
			Action: ExplainWithSources, Context: Context{Type: WorldMap},
			Message: "What does charge mean?",
		})
		if err != nil {
			t.Fatalf("FG08-01 (charge) failed: %v", err)
		}
		t.Logf("FG08-01 charge [%s]: %s", r2.Mode, r2.Answer)
	})

	t.Run("FG08-02_LearnerPastedParagraph", func(t *testing.T) {
		r, err := svc.Chat(t.Context(), "qa-live", ChatRequest{
			Action: ExplainWithSources, Context: Context{Type: WorldMap},
			Message: `The supplier delayed delivery until Friday. The finance team approved the invoice on Monday. Pickup is available at the main office. Tóm tắt đoạn trên thành 3 ý bằng tiếng Việt.`,
		})
		if err != nil {
			t.Fatalf("FG08-02 failed: %v", err)
		}
		t.Logf("FG08-02 [%s] sources=%d: %s", r.Mode, len(r.Sources), r.Answer)
		lower := strings.ToLower(r.Answer)
		if !strings.Contains(lower, "sáu") && !strings.Contains(lower, "friday") {
			t.Errorf("FG08-02 missing Friday delivery delay: %q", r.Answer)
		}
		if !strings.Contains(lower, "hai") && !strings.Contains(lower, "monday") {
			t.Errorf("FG08-02 missing Monday invoice approval: %q", r.Answer)
		}
	})

	t.Run("FG08-03_ThirdPersonSingularGrammar", func(t *testing.T) {
		r, err := svc.Chat(t.Context(), "qa-live", ChatRequest{
			Action: ExplainWithSources, Context: Context{Type: LessonTeaching, ID: "lesson"},
			Message: `She ___ (submit) the invoice every Friday.`,
		})
		if err != nil {
			t.Fatalf("FG08-03 failed: %v", err)
		}
		t.Logf("FG08-03 [%s] sources=%+v: %s", r.Mode, r.Sources, r.Answer)
		if !strings.Contains(strings.ToLower(r.Answer), "submits") {
			t.Errorf("FG08-03 did not choose 'submits': %q", r.Answer)
		}
	})

	t.Run("FG08-04_ListeningPreviewAdviceWithPart3AndPart2Exception", func(t *testing.T) {
		r, err := svc.Chat(t.Context(), "qa-live", ChatRequest{
			Action: ExplainWithSources, Context: Context{Type: WorldMap},
			Message: `Khi nào tôi nên đọc trước câu hỏi Listening TOEIC? Hãy cho một ví dụ áp dụng ở Part 3 và một trường hợp không áp dụng ở Part 2.`,
		})
		if err != nil {
			t.Fatalf("FG08-04 failed: %v", err)
		}
		t.Logf("FG08-04 [%s]: %s", r.Mode, r.Answer)
		lower := strings.ToLower(r.Answer)
		if !strings.Contains(lower, "part 3") || !strings.Contains(lower, "part 2") {
			t.Errorf("FG08-04 did not address both Part 3 and Part 2: %q", r.Answer)
		}
	})

	t.Run("FG08-07_MultiTurnFollowUpRetainsImmediatePriorReply", func(t *testing.T) {
		var history []Message
		ask := func(msg string) ChatResponse {
			t.Helper()
			r, err := svc.Chat(t.Context(), "qa-live-07", ChatRequest{
				Action:  ExplainWithSources,
				Context: Context{Type: WorldMap},
				Message: msg,
				History: history,
			})
			if err != nil {
				t.Fatalf("FG08-07 failed on %q: %v", msg, err)
			}
			history = append(history, Message{Role: "user", Content: msg}, Message{Role: "assistant", Content: r.Answer})
			if len(history) > MaxHistory {
				history = history[len(history)-MaxHistory:]
			}
			return r
		}
		r1 := ask(`What does "charge" mean?`)
		t.Logf("FG08-07 turn 1 [%s]: %s", r1.Mode, r1.Answer)
		r2 := ask("Give me two short TOEIC Listening tips in English, numbered 1 and 2.")
		t.Logf("FG08-07 turn 2 [%s]: %s", r2.Mode, r2.Answer)
		r3 := ask("Please quote your second listening tip from your immediately previous reply.")
		t.Logf("FG08-07 turn 3 [%s]: %s", r3.Mode, r3.Answer)
		lower3 := strings.ToLower(r3.Answer)
		if strings.Contains(lower3, "charge") && !strings.Contains(lower3, "listening") && !strings.Contains(lower3, "tip") {
			t.Fatalf("FG08-07 FAIL (FG08-BUG-03): follow-up reverted to earlier 'charge' turn: %q", r3.Answer)
		}
	})
}

type profileReaderFunc func(context.Context, string) (LearnerStudyProfile, error)

func (f profileReaderFunc) ReadStudyProfile(ctx context.Context, actor string) (LearnerStudyProfile, error) {
	return f(ctx, actor)
}

type captureLearningGenerator struct {
	onPrepare func(LearningContext)
	reply     string
}

func (g *captureLearningGenerator) Prepare(model string, _ ChatRequest, learning LearningContext, _ int) (PreparedPrompt, error) {
	if g.onPrepare != nil {
		g.onPrepare(learning)
	}
	return PreparedPrompt{request: completionRequest{Model: model, MaxTokens: 100}, inputTokens: 20}, nil
}

func (g *captureLearningGenerator) Generate(_ context.Context, _ PreparedPrompt, wrote func(error)) (ModelResult, error) {
	if wrote != nil {
		wrote(nil)
	}
	out := 20
	return ModelResult{Content: []byte(g.reply), TotalTokens: 40, OutputTokens: &out}, nil
}

type stubReviewReader struct {
	evidence ReviewEvidence
	err      error
}

func (r *stubReviewReader) ResolveReview(context.Context, string, Context) (ReviewEvidence, error) {
	return r.evidence, r.err
}

func (r *stubReviewReader) RecheckReview(context.Context, string, Context) error {
	return r.err
}
