package content

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

const maxAudioURLLength = 2048

// fixturePathPattern accepts approved local fixture paths served by the client, e.g.
// /media/fixtures/part2-q1.mp3. Dot segments are rejected separately.
var fixturePathPattern = regexp.MustCompile(`^/media/fixtures/[A-Za-z0-9._-]+(/[A-Za-z0-9._-]+)*$`)

// AudioPolicy decides which audio references questions may store. The server only stores and returns
// the reference; it never fetches or proxies the URL.
type AudioPolicy struct {
	origins map[string]struct{}
}

// NewAudioPolicy parses a comma-separated list of allowed HTTPS origins such as
// "https://media.example.org,https://cdn.example.org:8443". An empty list allows fixture paths only.
func NewAudioPolicy(allowedOrigins string) (AudioPolicy, error) {
	p := AudioPolicy{origins: map[string]struct{}{}}
	for _, raw := range strings.Split(allowedOrigins, ",") {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		u, err := url.Parse(raw)
		if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil ||
			(u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" {
			return AudioPolicy{}, fmt.Errorf("invalid audio origin %q: use https://host[:port]", raw)
		}
		p.origins[strings.ToLower(u.Scheme+"://"+u.Host)] = struct{}{}
	}
	return p, nil
}

// Check returns "" when raw is acceptable, otherwise a message for the audioUrl field.
func (p AudioPolicy) Check(raw string) string {
	const msg = "Audio must use an approved HTTPS origin or a /media/fixtures/ path"
	if len(raw) > maxAudioURLLength {
		return fmt.Sprintf("Audio URL must be at most %d characters", maxAudioURLLength)
	}
	if strings.HasPrefix(raw, "/") {
		if !fixturePathPattern.MatchString(raw) {
			return msg
		}
		for _, segment := range strings.Split(raw, "/") {
			if segment == "." || segment == ".." {
				return msg
			}
		}
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
		return msg
	}
	if _, ok := p.origins[strings.ToLower(u.Scheme+"://"+u.Host)]; !ok {
		return msg
	}
	return ""
}
