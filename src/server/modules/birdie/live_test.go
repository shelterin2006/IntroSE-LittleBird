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
	requireLiveProvider(t)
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
			t.Fatalf("grounded live provider request failed: %v", err)
		}
		if len(reply.Sources) != 1 || reply.Sources[0].ID != "teaching:t1@1:1" || reply.Sources[0].Title == "" {
			t.Fatal("grounded response did not identify the expected source")
		}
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

func requireLiveProvider(t *testing.T) {
	t.Helper()
	if os.Getenv("BIRDIE_LIVE_SMOKE") != "1" {
		t.Skip("opt-in Birdie provider smoke")
	}
	if verified, err := providerVerified(os.Getenv); err != nil || !verified {
		t.Fatal("set BIRDIE_PROVIDER_VERIFIED=true for an approved live provider")
	}
}
