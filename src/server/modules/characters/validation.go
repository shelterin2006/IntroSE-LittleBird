package characters

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	_ "image/png"
	"regexp"
	"strings"
)

var stableKeyPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

var (
	ErrInvalidAsset = errors.New("character asset is invalid")
	ErrNotFound     = errors.New("character asset not found")
	ErrConflict     = errors.New("character asset version conflicts with existing bytes")
)

type ImageInfo struct {
	MIMEType string
	Width    int
	Height   int
	SHA256   []byte
}

type ImportInput struct {
	Key         string
	Version     int
	DisplayName string
	AltText     string
	Provenance  string
	MIMEType    string
	ImageData   []byte
}

func ValidateImport(input ImportInput) (ImageInfo, error) {
	if !stableKeyPattern.MatchString(input.Key) || len(input.Key) > 80 || input.Version <= 0 ||
		len([]rune(strings.TrimSpace(input.DisplayName))) < 1 || len([]rune(strings.TrimSpace(input.DisplayName))) > 80 ||
		len([]rune(strings.TrimSpace(input.AltText))) < 1 || len([]rune(strings.TrimSpace(input.AltText))) > 160 ||
		strings.TrimSpace(input.Provenance) == "" {
		return ImageInfo{}, ErrInvalidAsset
	}
	if len(input.ImageData) < 1 || len(input.ImageData) > MaxImageBytes {
		return ImageInfo{}, fmt.Errorf("%w: image must contain 1 to %d bytes", ErrInvalidAsset, MaxImageBytes)
	}
	width, height, detected, err := decodeDimensions(input.ImageData)
	if err != nil || detected != input.MIMEType {
		return ImageInfo{}, fmt.Errorf("%w: image bytes do not match the declared PNG or WebP type", ErrInvalidAsset)
	}
	if width < 1 || height < 1 || width > MaxImageDimension || height > MaxImageDimension {
		return ImageInfo{}, fmt.Errorf("%w: dimensions must be at most %dx%d", ErrInvalidAsset, MaxImageDimension, MaxImageDimension)
	}
	digest := sha256.Sum256(input.ImageData)
	return ImageInfo{MIMEType: detected, Width: width, Height: height, SHA256: digest[:]}, nil
}

func ETag(digest []byte) string {
	return `"sha256-` + base64.RawURLEncoding.EncodeToString(digest) + `"`
}

func decodeDimensions(data []byte) (int, int, string, error) {
	if bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")) {
		config, format, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil || format != "png" {
			return 0, 0, "", ErrInvalidAsset
		}
		return config.Width, config.Height, "image/png", nil
	}
	width, height, err := webPDimensions(data)
	if err != nil {
		return 0, 0, "", ErrInvalidAsset
	}
	return width, height, "image/webp", nil
}

// webPDimensions validates the RIFF/WEBP container and reads the canvas size from VP8X, VP8L or VP8.
func webPDimensions(data []byte) (int, int, error) {
	if len(data) < 30 || string(data[0:4]) != "RIFF" || string(data[8:12]) != "WEBP" {
		return 0, 0, ErrInvalidAsset
	}
	declared := int(binary.LittleEndian.Uint32(data[4:8])) + 8
	if declared > len(data) || declared < 30 {
		return 0, 0, ErrInvalidAsset
	}
	switch string(data[12:16]) {
	case "VP8X":
		return 1 + int(data[24]) + int(data[25])<<8 + int(data[26])<<16,
			1 + int(data[27]) + int(data[28])<<8 + int(data[29])<<16, nil
	case "VP8L":
		if data[20] != 0x2f {
			return 0, 0, ErrInvalidAsset
		}
		bits := binary.LittleEndian.Uint32(data[21:25])
		return 1 + int(bits&0x3fff), 1 + int((bits>>14)&0x3fff), nil
	case "VP8 ":
		if len(data) < 30 || data[23] != 0x9d || data[24] != 0x01 || data[25] != 0x2a {
			return 0, 0, ErrInvalidAsset
		}
		return int(binary.LittleEndian.Uint16(data[26:28]) & 0x3fff),
			int(binary.LittleEndian.Uint16(data[28:30]) & 0x3fff), nil
	default:
		return 0, 0, ErrInvalidAsset
	}
}
