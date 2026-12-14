// Package progress exposes a learner's stored results, completion history and experience.
package progress

import (
	"context"
	"math"
	"net/http"

	"github.com/go-chi/chi/v5"

	"littlebird/server/modules/lessons/attempts"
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
	ChipInstalled bool     `json:"chipInstalled"`
	ToeicPart     int      `json:"toeicPart"`
	Skill         string   `json:"skill"`
	AttemptCount  int      `json:"attemptCount"`
	TotalCount    int      `json:"totalCount"`
	CorrectCount  int      `json:"correctCount"`
	Accuracy      *float64 `json:"accuracy"`
}

type Summary struct {
	NexusCompleted bool             `json:"nexusCompleted"`
	Lessons        []LessonProgress `json:"lessons"`
	Parts          []PartProgress   `json:"parts"`
	TotalEXP       int              `json:"totalExp"`
	Level          int              `json:"level"`
	LevelName      string           `json:"levelName"`
	LevelMinEXP    int              `json:"levelMinExp"`
	NextLevelEXP   *int             `json:"nextLevelExp"`
	Skills         []SkillProgress  `json:"skills"`
}

type SkillProgress struct {
	Skill        string   `json:"skill"`
	CorrectCount int      `json:"correctCount"`
	TotalCount   int      `json:"totalCount"`
	Accuracy     *float64 `json:"accuracy"`
}

// PartTotals is the raw aggregate a Reader returns for one part.
type PartTotals struct {
	ToeicPart    int
	AttemptCount int
	TotalCount   int
	CorrectCount int
}

type Reader interface {
	ProgressTotals(ctx context.Context, ownerID string) ([]LessonProgress, []PartTotals, int, bool, error)
}

// Load returns lessons the caller has touched and all seven parts in order, including parts
// without evidence, so clients never infer missing parts.
func Load(ctx context.Context, reader Reader, ownerID string) (Summary, error) {
	lessons, totals, totalEXP, nexusCompleted, err := reader.ProgressTotals(ctx, ownerID)
	if err != nil {
		return Summary{}, err
	}
	parts := make([]PartProgress, 7)
	for i := range parts {
		parts[i] = PartProgress{ToeicPart: i + 1, Skill: skillForPart(i + 1), ChipInstalled: nexusCompleted}
	}
	for _, total := range totals {
		if total.ToeicPart < 1 || total.ToeicPart > 7 {
			continue
		}
		part := &parts[total.ToeicPart-1]
		part.AttemptCount, part.TotalCount, part.CorrectCount = total.AttemptCount, total.TotalCount, total.CorrectCount
		part.Accuracy = accuracy(total.CorrectCount, total.TotalCount)
		part.ChipInstalled = nexusCompleted || part.Accuracy != nil
	}
	skills := []SkillProgress{{Skill: "listening"}, {Skill: "reading"}}
	for _, part := range parts {
		skill := &skills[0]
		if part.Skill == "reading" {
			skill = &skills[1]
		}
		skill.CorrectCount += part.CorrectCount
		skill.TotalCount += part.TotalCount
	}
	for i := range skills {
		skills[i].Accuracy = accuracy(skills[i].CorrectCount, skills[i].TotalCount)
	}
	level, _ := attempts.LevelForExperience(totalEXP)
	var nextEXP *int
	if next, ok := attempts.DefinitionForLevel(level.Level + 1); ok {
		nextEXP = &next.MinExperience
	}
	if lessons == nil {
		lessons = []LessonProgress{}
	}
	return Summary{NexusCompleted: nexusCompleted, Lessons: lessons, Parts: parts, TotalEXP: totalEXP, Level: int(level.Level),
		LevelName: level.Name, LevelMinEXP: level.MinExperience, NextLevelEXP: nextEXP, Skills: skills}, nil
}

func accuracy(correct, total int) *float64 {
	if total == 0 {
		return nil
	}
	value := math.Round(float64(correct)*10000/float64(total)) / 100
	return &value
}

func skillForPart(part int) string {
	if part <= 4 {
		return "listening"
	}
	return "reading"
}

type ProgressReader interface {
	Reader
	HistoryReader
}

type Handler struct{ reader ProgressReader }

func NewHandler(reader ProgressReader) *Handler { return &Handler{reader: reader} }

func (h *Handler) Register(router chi.Router) {
	router.With(requireLearner).Get("/progress/me", httpx.HandlerFunc(h.read).ServeHTTP)
	router.With(requireLearner).Get("/progress/me/history", httpx.HandlerFunc(h.history).ServeHTTP)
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
