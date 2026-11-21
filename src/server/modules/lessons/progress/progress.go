// Package progress projects a learner's own FG04 attempts into the map, sector and Hero sheet
// summaries. It only reads stored attempts and graded results; it never grades or awards points.
package progress

import (
	"context"
	"math"
	"net/http"

	"github.com/go-chi/chi/v5"

	"littlebird/server/shared/auth"
	"littlebird/server/shared/httpx"
)

// LessonProgress summarizes the caller's attempts for one lesson. Best* compare stored results by
// accuracy; they are nil until a lesson attempt has been submitted.
type LessonProgress struct {
	LessonID               string  `json:"lessonId"`
	SubmittedCount         int     `json:"submittedCount"`
	BestCorrectCount       *int    `json:"bestCorrectCount"`
	BestTotalCount         *int    `json:"bestTotalCount"`
	LastSubmittedAttemptID *string `json:"lastSubmittedAttemptId"`
	ActiveAttemptID        *string `json:"activeAttemptId"`
}

// PartProgress aggregates every graded item of one TOEIC part across the caller's submitted
// lesson and diagnostic attempts. Accuracy is a percentage and is nil when nothing was assessed.
type PartProgress struct {
	ToeicPart    int      `json:"toeicPart"`
	Skill        string   `json:"skill"`
	AttemptCount int      `json:"attemptCount"`
	TotalCount   int      `json:"totalCount"`
	CorrectCount int      `json:"correctCount"`
	Accuracy     *float64 `json:"accuracy"`
}

type Summary struct {
	Lessons []LessonProgress `json:"lessons"`
	Parts   []PartProgress   `json:"parts"`
}

// PartTotals is the raw aggregate a Reader returns for one part.
type PartTotals struct {
	ToeicPart    int
	AttemptCount int
	TotalCount   int
	CorrectCount int
}

type Reader interface {
	LessonProgress(ctx context.Context, ownerID string) ([]LessonProgress, error)
	PartTotals(ctx context.Context, ownerID string) ([]PartTotals, error)
}

// Load returns lessons the caller has touched and all seven parts in order, including parts
// without evidence, so clients never infer missing parts.
func Load(ctx context.Context, reader Reader, ownerID string) (Summary, error) {
	lessons, err := reader.LessonProgress(ctx, ownerID)
	if err != nil {
		return Summary{}, err
	}
	totals, err := reader.PartTotals(ctx, ownerID)
	if err != nil {
		return Summary{}, err
	}
	parts := make([]PartProgress, 7)
	for i := range parts {
		parts[i] = PartProgress{ToeicPart: i + 1, Skill: skillForPart(i + 1)}
	}
	for _, total := range totals {
		if total.ToeicPart < 1 || total.ToeicPart > 7 {
			continue
		}
		part := &parts[total.ToeicPart-1]
		part.AttemptCount, part.TotalCount, part.CorrectCount = total.AttemptCount, total.TotalCount, total.CorrectCount
		if total.TotalCount > 0 {
			value := math.Round(float64(total.CorrectCount)*10000/float64(total.TotalCount)) / 100
			part.Accuracy = &value
		}
	}
	if lessons == nil {
		lessons = []LessonProgress{}
	}
	return Summary{Lessons: lessons, Parts: parts}, nil
}

func skillForPart(part int) string {
	if part <= 4 {
		return "listening"
	}
	return "reading"
}

type Handler struct{ reader Reader }

func NewHandler(reader Reader) *Handler { return &Handler{reader: reader} }

func (h *Handler) Register(router chi.Router) {
	router.With(requireLearner).Get("/progress/me", httpx.HandlerFunc(h.read).ServeHTTP)
}

func (h *Handler) read(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.FromContext(r.Context())
	summary, err := Load(r.Context(), h.reader, principal.UserID)
	if err != nil {
		return err
	}
	httpx.WriteData(w, http.StatusOK, summary)
	return nil
}

func requireLearner(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		principal, ok := auth.FromContext(r.Context())
		if !ok {
			httpx.WriteError(w, r, httpx.NewError(http.StatusUnauthorized, "UNAUTHENTICATED", "Please sign in to continue.", nil))
			return
		}
		if principal.Role != auth.RoleLearner {
			httpx.WriteError(w, r, httpx.NewError(http.StatusForbidden, "FORBIDDEN", "Only learners have study progress.", nil))
			return
		}
		next.ServeHTTP(w, r)
	})
}
