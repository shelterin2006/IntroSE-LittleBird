package birdie

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"strings"
	"testing"
	"time"

	"littlebird/server/modules/lessons/attempts"
)

func TestExperientialLiveSmoke(t *testing.T) {
	if os.Getenv("BIRDIE_LIVE_SMOKE") != "1" || os.Getenv("BIRDIE_FREE_TIER_VERIFIED") != "true" {
		t.Skip("opt-in Free Tier smoke")
	}
	cfg, err := loadExperientialConfig(os.Getenv)
	if err != nil {
		t.Fatal(err)
	}
	client := NewExperientialClient(cfg, nil)
	t.Run("grounded", func(t *testing.T) {
		quota, err := NewQuota(time.Now, time.Now().Add(-time.Second), MaxAgentLLMCalls, testBudgets(20000))
		if err != nil {
			t.Fatal(err)
		}
		service := Service{Resolver: ContextResolver{sources: &lessonSources{
			lesson:      sourceTeachingFixture,
			allowLesson: func(ref attempts.VersionRef) bool { return ref == fixtureLessonVersion },
		}}, Generator: client, Quota: quota}
		reply, err := service.Chat(t.Context(), "fixture-learner", ChatRequest{
			Action: ExplainWithSources, Context: Context{Type: LessonTeaching, ID: "lesson"}, Message: "When do I use since and for?",
		})
		if err != nil {
			t.Fatalf("grounded Experiential Labs request failed: %v", err)
		}
		if len(reply.Sources) != 1 || reply.Sources[0].ID != "teaching:t1@1:1" || reply.Sources[0].Title == "" {
			t.Fatal("grounded response did not identify the expected source")
		}
	})
	t.Run("question-review-rag-and-llm", func(t *testing.T) {
		quota, err := NewQuota(time.Now, time.Now().Add(-time.Second), 20, testBudgets(60000))
		if err != nil {
			t.Fatal(err)
		}
		reviewPassages := appendKnowledge(nil, "question:q1@1:prompt", "Question prompt", "____ the unexpected delay in customs clearance, the shipment arrived ahead of the client's deadline.")
		reviewPassages = appendKnowledge(reviewPassages, "question:q1@1:explanation", "Question explanation", "Theo sau chỗ trống là cụm danh từ 'the unexpected delay in customs clearance' (không có động từ chia thì), và hai vế mang nghĩa tương phản. Do đó chọn giới từ 'Despite'. Although cần theo sau bởi mệnh đề S + V.")
		reviewPassages = appendKnowledge(reviewPassages, "question:q1@1:options", "Question options and answer key", "Options: A. Although | B. Despite | C. Because | D. Unless\nCorrect answer: B. Despite")
		service := Service{
			Resolver: ContextResolver{sources: &lessonSources{
				review: func(context.Context, string, Context) (reviewSources, error) {
					return reviewSources{lesson: fixtureLessonVersion, passages: reviewPassages}, nil
				},
				lesson: func(context.Context, string, string) (attempts.Lesson, error) {
					return attempts.Lesson{
						VersionRef:  fixtureLessonVersion,
						Published:   true,
						Title:       "TOEIC Part 5 Grammar: Verb Tenses & Connectors",
						Description: "Ngữ pháp trọng tâm TOEIC 650 (Part 5): liên từ vs. giới từ.",
						Teachings: []attempts.Teaching{
							{ID: "t-conn", Title: "Liên từ vs. Giới từ chỉ sự nhượng bộ", Body: "Although / Even though + Mệnh đề (S + V). Despite / In spite of + Cụm danh từ / V-ing.", DisplayPhase: "before"},
						},
					}, nil
				},
				allowLesson: func(ref attempts.VersionRef) bool { return ref == fixtureLessonVersion },
			}},
			Generator: client,
			Quota:     quota,
		}
		reviewCtx := Context{Type: QuestionReview, ID: "q1", AttemptID: "a1"}

		// 1. Direct review question -> RAG
		ragDirect, err := service.Chat(t.Context(), "fixture-learner", ChatRequest{
			Action: ExplainWithSources, Context: reviewCtx, Message: "Tại sao đáp án này đúng?",
		})
		if err != nil {
			t.Fatalf("live review direct RAG failed: %v", err)
		}
		if ragDirect.Mode != ResponseModeRAG || len(ragDirect.Sources) == 0 {
			t.Fatalf("expected RAG mode with sources for direct review question, got: %+v", ragDirect)
		}
		t.Logf("live review direct RAG OK: mode=%s sources=%d answer=%q", ragDirect.Mode, len(ragDirect.Sources), ragDirect.Answer)

		// 2. Implicit option comparison -> Agentic RAG via outline + get_source_excerpt
		ragImplicit, err := service.Chat(t.Context(), "fixture-learner", ChatRequest{
			Action: ExplainWithSources, Context: reviewCtx, Message: "Tại sao chọn B mà không chọn A?",
		})
		if err != nil {
			t.Fatalf("live review implicit RAG failed: %v", err)
		}
		if ragImplicit.Mode != ResponseModeRAG || len(ragImplicit.Sources) == 0 {
			t.Fatalf("expected RAG mode with sources for option comparison, got: %+v", ragImplicit)
		}
		t.Logf("live review implicit RAG OK: mode=%s sources=%d answer=%q", ragImplicit.Mode, len(ragImplicit.Sources), ragImplicit.Answer)

		// 3. Lesson summary from results page -> RAG citing matching-edition teaching
		ragLesson, err := service.Chat(t.Context(), "fixture-learner", ChatRequest{
			Action: ExplainWithSources, Context: reviewCtx, Message: "Tóm tắt bài này",
		})
		if err != nil {
			t.Fatalf("live review lesson summary RAG failed: %v", err)
		}
		if ragLesson.Mode != ResponseModeRAG || len(ragLesson.Sources) == 0 {
			t.Fatalf("expected RAG mode with sources for lesson summary, got: %+v", ragLesson)
		}
		t.Logf("live review lesson summary RAG OK: mode=%s sources=%d answer=%q", ragLesson.Mode, len(ragLesson.Sources), ragLesson.Answer)

		// 4. General vocabulary question outside lesson sources -> Direct LLM mode
		llmReply, err := service.Chat(t.Context(), "fixture-learner", ChatRequest{
			Action: ExplainWithSources, Context: reviewCtx, Message: "Horse là gì?",
		})
		if err != nil {
			t.Fatalf("live review direct LLM failed: %v", err)
		}
		if llmReply.Mode != ResponseModeLLM || len(llmReply.Sources) != 0 {
			t.Fatalf("expected LLM mode without sources for general vocabulary question on review page, got: %+v", llmReply)
		}
		t.Logf("live review direct LLM OK: mode=%s answer=%q", llmReply.Mode, llmReply.Answer)
	})
	for _, model := range []string{PrimaryModel, FallbackModel} {
		t.Run(model, func(t *testing.T) {
			request := ChatRequest{Action: ExplainContent, Message: "Give one short example using since."}
			prompt, err := client.Prepare(model, request, LearningContext{}, 0)
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(t.Context(), PrimaryTimeout)
			defer cancel()
			result, err := client.Generate(ctx, prompt, nil)
			if err != nil {
				t.Fatalf("provider failed: %v", err)
			}
			if _, err = ValidateCandidate(result.Content, request.Action, AllowedReferences{}); err != nil {
				t.Fatal(err)
			}
			t.Logf("validated live response, total tokens=%d", result.TotalTokens)
		})
	}
	t.Run("image-review-model", func(t *testing.T) {
		var picture bytes.Buffer
		img := image.NewRGBA(image.Rect(0, 0, 32, 32))
		red := image.NewUniform(color.RGBA{R: 255, A: 255})
		draw.Draw(img, img.Bounds(), red, image.Point{}, draw.Src)
		if err := png.Encode(&picture, img); err != nil {
			t.Fatal(err)
		}
		request := ChatRequest{Action: ExplainContent, Message: "Name the color in the attached picture. Include its English name in the answer."}
		learning := LearningContext{Review: &ReviewEvidence{RequiresImage: true, Images: [][]byte{picture.Bytes()}}}
		prompt, err := client.Prepare(FallbackModel, request, learning, 1024)
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(t.Context(), TotalTimeout-ResponseBudget)
		defer cancel()
		result, err := client.Generate(ctx, prompt, nil)
		if err != nil {
			t.Fatalf("provider failed: %v", err)
		}
		answer, err := ValidateCandidate(result.Content, request.Action, AllowedReferences{})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(strings.ToLower(answer.Answer), "red") && !strings.Contains(strings.ToLower(answer.Answer), "đỏ") {
			t.Fatal("answer did not identify the fixture color")
		}
		t.Logf("validated live response to synthetic image, total tokens=%d", result.TotalTokens)
	})
}
