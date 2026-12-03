package progress

import (
	"context"
	"net/http"
	"sort"

	"github.com/go-chi/chi/v5"

	"littlebird/server/shared/auth"
	"littlebird/server/shared/httpx"
)

type StudyLesson struct {
	ID, Title string
	Part      int
}

type StudyInputs struct {
	DailyMinutes int
	WeakSkills   []string
	Practice     []PartTotals
	Lessons      []LessonProgress
	Candidates   []StudyLesson
}

type Recommendation struct {
	LessonID  string  `json:"lessonId"`
	Title     string  `json:"title"`
	ToeicPart int     `json:"toeicPart"`
	Skill     string  `json:"skill"`
	Action    string  `json:"action"`
	AttemptID *string `json:"attemptId"`
	Reason    string  `json:"reason"`
}

type StudyRecommendations struct {
	PolicyVersion string           `json:"policyVersion"`
	Items         []Recommendation `json:"items"`
}

func RankStudy(input StudyInputs) StudyRecommendations {
	weak := make(map[string]bool, len(input.WeakSkills))
	for _, skill := range input.WeakSkills {
		weak[skill] = true
	}
	practice := make(map[int]PartTotals, len(input.Practice))
	for _, totals := range input.Practice {
		practice[totals.ToeicPart] = totals
	}
	progress := make(map[string]LessonProgress, len(input.Lessons))
	for _, lesson := range input.Lessons {
		progress[lesson.LessonID] = lesson
	}

	type ranked struct {
		item                  Recommendation
		actionOrder, priority int
		correct, total        int64
	}
	candidates := make([]ranked, 0, len(input.Candidates))
	for _, lesson := range input.Candidates {
		state := progress[lesson.ID]
		skill := skillForPart(lesson.Part)
		item := Recommendation{LessonID: lesson.ID, Title: lesson.Title, ToeicPart: lesson.Part, Skill: skill}
		action := 1
		item.Action = "start"
		switch {
		case state.ActiveAttemptID != nil:
			action, item.Action, item.AttemptID = 0, "resume", state.ActiveAttemptID
		case state.SubmittedCount > 0:
			action, item.Action = 2, "review"
		}
		totals := practice[lesson.Part]
		correct, total := int64(totals.CorrectCount), int64(totals.TotalCount)
		var priority int
		switch {
		case total > 0 && 5*correct < 3*total:
			priority, item.Reason = 0, "weak_practice_part"
		case total == 0 && weak[skill]:
			priority, item.Reason = 1, "placement_weak_skill"
		case total == 0:
			priority, item.Reason = 2, "explore_unassessed_part"
		default:
			priority, item.Reason = 3, "maintain_practice"
		}
		candidates = append(candidates, ranked{item, action, priority, correct, total})
	}
	sort.Slice(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		switch {
		case a.actionOrder != b.actionOrder:
			return a.actionOrder < b.actionOrder
		case a.priority != b.priority:
			return a.priority < b.priority
		case a.correct*b.total != b.correct*a.total:
			return a.correct*b.total < b.correct*a.total
		case a.item.ToeicPart != b.item.ToeicPart:
			return a.item.ToeicPart < b.item.ToeicPart
		default:
			return a.item.LessonID < b.item.LessonID
		}
	})
	limit := 1
	switch {
	case input.DailyMinutes >= 30:
		limit = 3
	case input.DailyMinutes >= 15:
		limit = 2
	}
	limit = min(limit, len(candidates))
	items := make([]Recommendation, 0, limit)
	for _, candidate := range candidates[:limit] {
		items = append(items, candidate.item)
	}
	return StudyRecommendations{PolicyVersion: "study-v1", Items: items}
}

type RecommendationReader interface {
	RecommendationInputs(ctx context.Context, ownerID string) (StudyInputs, error)
}

func RegisterRecommendations(router chi.Router, reader RecommendationReader) {
	read := requireLearner(httpx.HandlerFunc(func(w http.ResponseWriter, r *http.Request) error {
		if r.URL.RawQuery != "" || r.ContentLength != 0 {
			return httpx.NewError(http.StatusBadRequest, "INVALID_REQUEST", "This endpoint does not accept parameters or a body.", nil)
		}
		principal, _ := auth.FromContext(r.Context())
		input, err := reader.RecommendationInputs(r.Context(), principal.UserID)
		if err != nil {
			return httpx.NewError(http.StatusServiceUnavailable, "RESOURCE_UNAVAILABLE", "Study recommendations are temporarily unavailable.", nil)
		}
		httpx.WriteData(w, http.StatusOK, RankStudy(input))
		return nil
	}))
	router.Get("/progress/me/recommendations", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		read.ServeHTTP(w, r)
	})
}
