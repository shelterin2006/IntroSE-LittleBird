package delivery

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"strings"

	"github.com/go-chi/chi/v5"
	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/shared/auth"
	"littlebird/server/shared/httpx"
)

type PreparedTarget struct {
	attempts.VersionRef
	Kind string `json:"kind"`
}

type PreparedResource struct {
	attempts.VersionRef
	Kind string `json:"kind"`
	Role string `json:"role"`
	URL  string `json:"url"`
	MIME string `json:"mimeType"`
}

type PreparationLimits struct {
	AssetBytes     int `json:"maxAssetBytes"`
	TotalBytes     int `json:"maxTotalBytes"`
	Concurrency    int `json:"concurrency"`
	TimeoutMS      int `json:"perRequestTimeoutMs"`
	TotalTimeoutMS int `json:"totalTimeoutMs"`
}

type Preparation struct {
	Target        PreparedTarget     `json:"target"`
	ActivityKind  string             `json:"activityKind"`
	Composition   string             `json:"composition,omitempty"`
	QuestionCount int                `json:"questionCount"`
	Resources     []PreparedResource `json:"resources"`
	Limits        PreparationLimits  `json:"limits"`
}

type PreflightAccess interface {
	AuthorizePreparedLesson(context.Context, string, string, string) error
}

// DescribePreparation builds the same public envelope for lesson and diagnostic
// adapters. The caller must authorize access before passing its private groups.
func DescribePreparation(target PreparedTarget, activity, composition string, groups []attempts.Group, mediaOrigin string) (Preparation, error) {
	output := Preparation{Target: target, ActivityKind: activity, Composition: composition, Resources: []PreparedResource{},
		Limits: PreparationLimits{24 << 20, 96 << 20, 3, 30000, 180000}}
	seen := map[attempts.VersionRef]PreparedResource{}
	origin, err := url.Parse(mediaOrigin)
	if err != nil || origin.Scheme != "https" || origin.Host == "" || origin.User != nil || (origin.Path != "" && origin.Path != "/") || origin.RawQuery != "" || origin.Fragment != "" {
		origin = nil
	}
	for _, g := range groups {
		output.QuestionCount += len(g.Questions)
		for _, item := range g.Resources {
			if item.Protected {
				continue
			}
			kind := ""
			switch item.Kind {
			case attempts.ResourceAudio:
				kind = "audio"
			case attempts.ResourcePhoto, attempts.ResourceGraphic:
				kind = "image"
			default:
				continue
			}
			if !item.Available || item.ID == "" || item.Version < 1 {
				return Preparation{}, attempts.ErrUnavailable
			}
			uri, err := url.Parse(item.Body)
			if err != nil || !allowedMediaURL(uri, origin) {
				return Preparation{}, attempts.ErrUnavailable
			}
			mime := map[string]string{".mp3": "audio/mpeg", ".ogg": "audio/ogg", ".wav": "audio/wav", ".m4a": "audio/mp4",
				".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".webp": "image/webp"}[strings.ToLower(path.Ext(uri.Path))]
			if !strings.HasPrefix(mime, kind+"/") {
				return Preparation{}, attempts.ErrUnavailable
			}
			descriptor := PreparedResource{VersionRef: item.VersionRef, Kind: kind, Role: item.Role, URL: uri.String(), MIME: mime}
			if old, ok := seen[item.VersionRef]; ok {
				if old.Kind != kind || old.URL != descriptor.URL {
					return Preparation{}, fmt.Errorf("%w: inconsistent media version", attempts.ErrUnavailable)
				}
				continue
			}
			seen[item.VersionRef] = descriptor
			output.Resources = append(output.Resources, descriptor)
		}
	}
	return output, nil
}

func allowedMediaURL(u, origin *url.URL) bool {
	if u.Opaque != "" || u.User != nil || u.Fragment != "" || u.RawQuery != "" || u.ForceQuery || u.Path == "" ||
		!strings.HasPrefix(u.Path, "/") || path.Clean(u.Path) != u.Path || strings.ContainsAny(u.Path, "\\\x00\r\n") {
		return false
	}
	if u.Scheme == "" && u.Host == "" {
		return strings.HasPrefix(u.Path, "/media/fixtures/")
	}
	return origin != nil && u.Scheme == "https" && strings.EqualFold(u.Host, origin.Host)
}

func (h *Handler) preflight(w http.ResponseWriter, r *http.Request) error {
	lessonID := chi.URLParam(r, "lessonID")
	p, _ := auth.FromContext(r.Context())
	access, ok := h.service.content.(PreflightAccess)
	if !ok {
		return httpx.NewError(503, "MEDIA_UNAVAILABLE", "Preparation is temporarily unavailable.", nil)
	}
	if err := access.AuthorizePreparedLesson(r.Context(), p.UserID, lessonID, r.URL.Query().Get("placementId")); err != nil {
		return mapError(err)
	}
	lesson, err := h.service.content.PublishedLessonForOwner(r.Context(), p.UserID, lessonID)
	if err != nil {
		return mapError(err)
	}
	if err := validateReadableLesson(lesson); err != nil {
		return mapError(err)
	}
	if raw := r.URL.Query().Get("version"); raw != "" {
		version := parseInt(raw)
		if version < 1 {
			return httpx.NewError(422, "VALIDATION_ERROR", "Version must be positive.", nil)
		}
		if version != lesson.Version {
			return httpx.NewError(409, "STALE_VERSION", "Prepare the current lesson version.", nil)
		}
	}
	activity, composition := "question", "question"
	if lesson.IsTeachingOnly() {
		activity, composition = "teaching", "teaching"
	} else if len(lesson.Teachings) > 0 {
		composition = "mixed"
	}
	prepared, err := DescribePreparation(PreparedTarget{lesson.VersionRef, "lesson"}, activity, composition, lesson.Groups, h.service.mediaOrigin)
	if err != nil {
		return httpx.NewError(503, "MEDIA_UNAVAILABLE", "Required lesson media is unavailable.", nil)
	}
	return WritePreparation(w, r, prepared, lesson.Groups, h.service.media)
}
