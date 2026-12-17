package content

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// MaxUploadedMediaBytes matches learner preflight AssetBytes (24 MiB).
	MaxUploadedMediaBytes = 24 << 20
	maxMediaDescription   = 80
)

// ErrMediaUnavailable signals that private media storage is not configured or failed.
var ErrMediaUnavailable = errors.New("media storage unavailable")

// StoredMediaObject describes a binary asset persisted in object or local fixture storage.
type StoredMediaObject struct {
	Storage   string
	Bucket    string
	ObjectKey string
	PublicURL string
}

// MediaStorage persists validated binary media uploads without exposing credentials or paths.
type MediaStorage interface {
	StorageBackend() (storage, bucket string)
	PutObject(ctx context.Context, objectKey, contentType, sha256Hex string, data []byte) (StoredMediaObject, error)
}

// ValidatedUpload holds server-verified metadata extracted from raw uploaded bytes.
type ValidatedUpload struct {
	Kind        string // "image" or "audio"
	Role        string // "photo", "graphic", or "audio"
	MimeType    string
	Extension   string
	ByteSize    int64
	SHA256      string
	Width       *int
	Height      *int
	Description string
	Data        []byte
}

// ValidateUploadedMedia inspects actual file magic bytes, enforces size limits, and checks
// role/part compatibility. It never trusts client filenames or Content-Type headers.
func ValidateUploadedMedia(data []byte, role string, toeicPart int, description string) (ValidatedUpload, error) {
	fe := FieldErrors{}
	role = strings.ToLower(strings.TrimSpace(role))
	description = strings.TrimSpace(description)
	if utf8.RuneCountInString(description) > maxMediaDescription {
		fe["description"] = fmt.Sprintf("Must be at most %d characters", maxMediaDescription)
	}
	if len(data) == 0 {
		fe["file"] = "Select a non-empty image or audio file"
		return ValidatedUpload{}, invalid(fe)
	}
	if len(data) > MaxUploadedMediaBytes {
		fe["file"] = "File must be at most 24 MiB"
		return ValidatedUpload{}, invalid(fe)
	}

	kind, mimeType, ext, width, height, ok := detectAllowedMedia(data)
	if !ok {
		fe["file"] = "Unsupported file format. Upload PNG, JPEG, WebP, MP3, WAV, OGG, or M4A"
		return ValidatedUpload{}, invalid(fe)
	}
	if msg := validateRoleForPart(role, kind, toeicPart); msg != "" {
		fe["role"] = msg
	}
	if len(fe) > 0 {
		return ValidatedUpload{}, invalid(fe)
	}
	sum := sha256.Sum256(data)
	return ValidatedUpload{
		Kind:        kind,
		Role:        role,
		MimeType:    mimeType,
		Extension:   ext,
		ByteSize:    int64(len(data)),
		SHA256:      hex.EncodeToString(sum[:]),
		Width:       width,
		Height:      height,
		Description: description,
		Data:        data,
	}, nil
}

func validateRoleForPart(role, kind string, toeicPart int) string {
	switch toeicPart {
	case 1:
		if role == "photo" && kind == "image" {
			return ""
		}
		if role == "audio" && kind == "audio" {
			return ""
		}
		return "Part 1 accepts photo (image) or audio files"
	case 2:
		if role == "audio" && kind == "audio" {
			return ""
		}
		return "Part 2 accepts audio files only"
	case 3, 4:
		if role == "audio" && kind == "audio" {
			return ""
		}
		if role == "graphic" && kind == "image" {
			return ""
		}
		return fmt.Sprintf("Part %d accepts audio or graphic (image) files", toeicPart)
	default:
		return "Media upload is supported for Listening Parts 1–4 only"
	}
}

func detectAllowedMedia(data []byte) (kind, mimeType, ext string, width, height *int, ok bool) {
	// Reject HTML/XML/SVG prefixes explicitly before any sniffing.
	trimmed := bytes.TrimSpace(data[:min(len(data), 512)])
	if bytes.HasPrefix(bytes.ToLower(trimmed), []byte("<svg")) ||
		bytes.HasPrefix(bytes.ToLower(trimmed), []byte("<?xml")) ||
		bytes.HasPrefix(bytes.ToLower(trimmed), []byte("<!doctype")) ||
		bytes.HasPrefix(bytes.ToLower(trimmed), []byte("<html")) {
		return "", "", "", nil, nil, false
	}

	// PNG
	if len(data) >= 8 && bytes.Equal(data[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}) {
		cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
			return "", "", "", nil, nil, false
		}
		w, h := cfg.Width, cfg.Height
		return "image", "image/png", ".png", &w, &h, true
	}
	// JPEG
	if len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF {
		cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
			return "", "", "", nil, nil, false
		}
		w, h := cfg.Width, cfg.Height
		return "image", "image/jpeg", ".jpg", &w, &h, true
	}
	// WebP (RIFF....WEBP)
	if len(data) >= 16 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP" {
		return "image", "image/webp", ".webp", nil, nil, true
	}
	// WAV (RIFF....WAVE)
	if len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WAVE" {
		return "audio", "audio/wav", ".wav", nil, nil, true
	}
	// OGG
	if len(data) >= 4 && string(data[:4]) == "OggS" {
		return "audio", "audio/ogg", ".ogg", nil, nil, true
	}
	// MP3 (ID3 tag or MPEG frame sync)
	if (len(data) >= 3 && string(data[:3]) == "ID3") ||
		(len(data) >= 2 && data[0] == 0xFF && (data[1]&0xE0) == 0xE0 && (data[1]&0x06) != 0) {
		return "audio", "audio/mpeg", ".mp3", nil, nil, true
	}
	// M4A / MP4 audio (ftyp box)
	if len(data) >= 12 && string(data[4:8]) == "ftyp" {
		brand := string(data[8:12])
		if brand == "M4A " || brand == "M4B " || brand == "mp42" || brand == "isom" || brand == "iso2" {
			return "audio", "audio/mp4", ".m4a", nil, nil, true
		}
	}
	return "", "", "", nil, nil, false
}

func newMediaUUID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

// LocalFixtureStorage writes validated development uploads into MEDIA_FIXTURES_DIR
// so the existing /media/fixtures/ handler and learner preflight serve them unchanged.
type LocalFixtureStorage struct {
	dir string
}

func NewLocalFixtureStorage(dir string) (*LocalFixtureStorage, error) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return nil, fmt.Errorf("empty fixture directory")
	}
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return nil, fmt.Errorf("fixture directory unavailable")
	}
	return &LocalFixtureStorage{dir: dir}, nil
}

func (s *LocalFixtureStorage) StorageBackend() (string, string) {
	return "local", "local-fixtures"
}

func (s *LocalFixtureStorage) PutObject(_ context.Context, objectKey, _, _ string, data []byte) (StoredMediaObject, error) {
	if objectKey == "" || strings.ContainsAny(objectKey, "/\\") || strings.HasPrefix(objectKey, ".") {
		return StoredMediaObject{}, ErrMediaUnavailable
	}
	root, err := os.OpenRoot(s.dir)
	if err != nil {
		return StoredMediaObject{}, ErrMediaUnavailable
	}
	defer root.Close()
	f, err := root.OpenFile(objectKey, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o644)
	if err != nil {
		return StoredMediaObject{}, ErrMediaUnavailable
	}
	_, writeErr := f.Write(data)
	closeErr := f.Close()
	if writeErr != nil || closeErr != nil {
		_ = root.Remove(objectKey)
		return StoredMediaObject{}, ErrMediaUnavailable
	}
	return StoredMediaObject{
		Storage:   "local",
		Bucket:    "local-fixtures",
		ObjectKey: objectKey,
		PublicURL: "/media/fixtures/" + objectKey,
	}, nil
}

// R2MediaStorage uploads validated objects to Cloudflare R2 using S3-compatible AWS SigV4 PUT.
type R2MediaStorage struct {
	endpoint  *url.URL
	bucket    string
	publicURL string
	accessKey string
	secretKey string
	client    *http.Client
	now       func() time.Time
}

func NewR2MediaStorage(endpoint, bucket, publicURL, accessKey, secretKey string, client *http.Client) (*R2MediaStorage, error) {
	ep, err := url.Parse(strings.TrimRight(strings.TrimSpace(endpoint), "/"))
	if err != nil || (ep.Scheme != "https" && ep.Scheme != "http") || ep.Host == "" {
		return nil, fmt.Errorf("invalid R2_ENDPOINT")
	}
	pub, err := url.Parse(strings.TrimRight(strings.TrimSpace(publicURL), "/"))
	if err != nil || pub.Scheme != "https" || pub.Host == "" {
		return nil, fmt.Errorf("invalid R2_PUBLIC_URL")
	}
	bucket = strings.TrimSpace(bucket)
	accessKey = strings.TrimSpace(accessKey)
	secretKey = strings.TrimSpace(secretKey)
	if bucket == "" || accessKey == "" || secretKey == "" {
		return nil, fmt.Errorf("incomplete R2 credentials")
	}
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	return &R2MediaStorage{
		endpoint:  ep,
		bucket:    bucket,
		publicURL: pub.String(),
		accessKey: accessKey,
		secretKey: secretKey,
		client:    client,
		now:       time.Now,
	}, nil
}

func (s *R2MediaStorage) StorageBackend() (string, string) {
	return "r2", s.bucket
}

func (s *R2MediaStorage) PutObject(ctx context.Context, objectKey, contentType, sha256Hex string, data []byte) (StoredMediaObject, error) {
	key := "admin-uploads/" + strings.TrimLeft(objectKey, "/")
	if strings.Contains(key, "..") || strings.Contains(key, "\\") {
		return StoredMediaObject{}, ErrMediaUnavailable
	}
	target := s.endpoint.String() + "/" + url.PathEscape(s.bucket) + "/" + key
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, target, bytes.NewReader(data))
	if err != nil {
		return StoredMediaObject{}, ErrMediaUnavailable
	}
	req.ContentLength = int64(len(data))
	req.Header.Set("Content-Type", contentType)
	s.signSigV4(req, sha256Hex, s.now().UTC())

	resp, err := s.client.Do(req)
	if err != nil {
		return StoredMediaObject{}, ErrMediaUnavailable
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return StoredMediaObject{}, ErrMediaUnavailable
	}
	return StoredMediaObject{
		Storage:   "r2",
		Bucket:    s.bucket,
		ObjectKey: key,
		PublicURL: s.publicURL + "/" + key,
	}, nil
}

func (s *R2MediaStorage) signSigV4(req *http.Request, payloadHash string, now time.Time) {
	const region = "auto"
	const service = "s3"
	amzDate := now.Format("20060102T150405Z")
	dateStamp := now.Format("20060102")
	host := req.URL.Host
	req.Header.Set("Host", host)
	req.Header.Set("X-Amz-Date", amzDate)
	req.Header.Set("X-Amz-Content-Sha256", payloadHash)

	canonicalHeaders := fmt.Sprintf("content-type:%s\nhost:%s\nx-amz-content-sha256:%s\nx-amz-date:%s\n",
		req.Header.Get("Content-Type"), host, payloadHash, amzDate)
	signedHeaders := "content-type;host;x-amz-content-sha256;x-amz-date"
	canonicalRequest := strings.Join([]string{
		req.Method,
		req.URL.EscapedPath(),
		req.URL.RawQuery,
		canonicalHeaders,
		signedHeaders,
		payloadHash,
	}, "\n")
	crHash := sha256.Sum256([]byte(canonicalRequest))
	scope := fmt.Sprintf("%s/%s/%s/aws4_request", dateStamp, region, service)
	stringToSign := strings.Join([]string{
		"AWS4-HMAC-SHA256",
		amzDate,
		scope,
		hex.EncodeToString(crHash[:]),
	}, "\n")

	kDate := hmacSHA256([]byte("AWS4"+s.secretKey), dateStamp)
	kRegion := hmacSHA256(kDate, region)
	kService := hmacSHA256(kRegion, service)
	kSigning := hmacSHA256(kService, "aws4_request")
	signature := hex.EncodeToString(hmacSHA256(kSigning, stringToSign))

	req.Header.Set("Authorization", fmt.Sprintf(
		"AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		s.accessKey, scope, signedHeaders, signature,
	))
}

func hmacSHA256(key []byte, data string) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(data))
	return mac.Sum(nil)
}

// NewMediaStorageFromEnv selects R2 when write credentials are configured, or local
// MEDIA_FIXTURES_DIR in development. Returns nil (fail closed to 503) when unconfigured.
func NewMediaStorageFromEnv(appEnv string, getenv func(string) string) MediaStorage {
	if r2, err := NewR2MediaStorage(
		getenv("R2_ENDPOINT"),
		getenv("R2_BUCKET"),
		getenv("R2_PUBLIC_URL"),
		getenv("R2_ACCESS_KEY_ID"),
		getenv("R2_SECRET_ACCESS_KEY"),
		nil,
	); err == nil {
		return r2
	}
	if appEnv == "development" {
		if local, err := NewLocalFixtureStorage(getenv("MEDIA_FIXTURES_DIR")); err == nil {
			return local
		}
	}
	return nil
}
