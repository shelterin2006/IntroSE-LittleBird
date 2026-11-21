package characters

import (
	"encoding/base64"
	"encoding/binary"
	"errors"
	"strings"
	"testing"
)

const onePixelPNG = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII="

func validInput(t *testing.T) ImportInput {
	t.Helper()
	data, err := base64.StdEncoding.DecodeString(onePixelPNG)
	if err != nil {
		t.Fatal(err)
	}
	return ImportInput{
		Key: "new-arrival-blue", Version: 1, DisplayName: "Blue New Arrival",
		AltText: "Pixel-art learner in a blue jacket", Provenance: "Project-authored prototype",
		MIMEType: "image/png", ImageData: data,
	}
}

func TestValidateImportAcceptsReviewedPNG(t *testing.T) {
	info, err := ValidateImport(validInput(t))
	if err != nil {
		t.Fatal(err)
	}
	if info.MIMEType != "image/png" || info.Width != 1 || info.Height != 1 || len(info.SHA256) != 32 {
		t.Fatalf("info=%+v", info)
	}
	if got := ETag(info.SHA256); !strings.HasPrefix(got, `"sha256-`) || !strings.HasSuffix(got, `"`) {
		t.Fatalf("ETag=%q", got)
	}
}

func TestValidateImportAcceptsBoundedWebPContainer(t *testing.T) {
	data := make([]byte, 30)
	copy(data, "RIFF")
	binary.LittleEndian.PutUint32(data[4:8], uint32(len(data)-8))
	copy(data[8:12], "WEBP")
	copy(data[12:16], "VP8X")
	binary.LittleEndian.PutUint32(data[16:20], 10)
	data[24], data[27] = 15, 31 // 16x32 canvas (stored as size minus one).
	input := validInput(t)
	input.MIMEType, input.ImageData = "image/webp", data
	info, err := ValidateImport(input)
	if err != nil {
		t.Fatal(err)
	}
	if info.Width != 16 || info.Height != 32 || info.MIMEType != "image/webp" {
		t.Fatalf("info=%+v", info)
	}
}

func TestValidateImportRejectsMetadataAndImageBoundaries(t *testing.T) {
	tests := []struct {
		name string
		edit func(*ImportInput)
	}{
		{"unsafe key", func(input *ImportInput) { input.Key = "../avatar" }},
		{"zero version", func(input *ImportInput) { input.Version = 0 }},
		{"blank name", func(input *ImportInput) { input.DisplayName = " " }},
		{"blank alt", func(input *ImportInput) { input.AltText = " " }},
		{"blank provenance", func(input *ImportInput) { input.Provenance = " " }},
		{"empty bytes", func(input *ImportInput) { input.ImageData = nil }},
		{"oversized bytes", func(input *ImportInput) { input.ImageData = make([]byte, MaxImageBytes+1) }},
		{"mime mismatch", func(input *ImportInput) { input.MIMEType = "image/webp" }},
		{"executable svg", func(input *ImportInput) { input.MIMEType = "image/svg+xml" }},
		{"corrupt png", func(input *ImportInput) { input.ImageData = []byte("\x89PNG\r\n\x1a\ncorrupt") }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := validInput(t)
			tc.edit(&input)
			if _, err := ValidateImport(input); !errors.Is(err, ErrInvalidAsset) {
				t.Fatalf("err=%v, want ErrInvalidAsset", err)
			}
		})
	}
}
