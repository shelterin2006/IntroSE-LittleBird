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
