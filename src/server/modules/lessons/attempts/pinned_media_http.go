package attempts

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"
)

const maxPinnedMediaBytes = 24 << 20

// PublicMediaReader reads the exact R2 public URL pinned in an attempt manifest.
// The origin comes from trusted server configuration, never from the request.
type PublicMediaReader struct {
	origin *url.URL
	client *http.Client
}

func NewPublicMediaReader(origin string, client *http.Client) *PublicMediaReader {
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.User != nil ||
		(parsed.Path != "" && parsed.Path != "/") || parsed.RawQuery != "" || parsed.Fragment != "" {
		parsed = nil
	}
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	copy := *client
	copy.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &PublicMediaReader{origin: parsed, client: &copy}
}

func (r *PublicMediaReader) ReadPinnedMedia(ctx context.Context, resource Resource) ([]byte, string, error) {
	if r.origin == nil || (resource.Kind != ResourceAudio && resource.Kind != ResourcePhoto && resource.Kind != ResourceGraphic) {
		return nil, "", errors.New("media origin or resource kind unavailable")
	}
	u, err := url.Parse(resource.Body)
	if err != nil || u.Scheme != "https" || !strings.EqualFold(u.Host, r.origin.Host) || u.User != nil ||
		u.Opaque != "" || u.RawQuery != "" || u.Fragment != "" || u.Path == "" ||
		path.Clean(u.Path) != u.Path || strings.ContainsAny(u.Path, "\\\x00\r\n") {
		return nil, "", errors.New("pinned media URL is outside the configured origin")
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, "", err
	}
	response, err := r.client.Do(request)
	if err != nil {
		return nil, "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK || response.ContentLength > maxPinnedMediaBytes {
		return nil, "", errors.New("pinned media response unavailable")
	}
	mime := strings.ToLower(strings.TrimSpace(strings.Split(response.Header.Get("Content-Type"), ";")[0]))
	if !pinnedMIME(resource.Kind, mime) {
		return nil, "", errors.New("pinned media content type differs from resource kind")
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxPinnedMediaBytes+1))
	if err != nil || len(data) == 0 || len(data) > maxPinnedMediaBytes ||
		(response.ContentLength >= 0 && int64(len(data)) != response.ContentLength) {
		return nil, "", errors.New("pinned media bytes are incomplete or oversized")
	}
	return data, mime, nil
}
