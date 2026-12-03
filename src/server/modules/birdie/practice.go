package birdie

import (
	"context"
	"errors"
	"fmt"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/delivery"
	"littlebird/server/modules/lessons/progress"
	"littlebird/server/modules/profile"
)

type PracticeProfiles interface {
	ReadOverview(context.Context, string) (profile.ProfileOverview, error)
}

type PracticeProgress interface {
	PartTotals(context.Context, string) ([]progress.PartTotals, error)
}

type PracticeLessons interface {
	ListPublished(context.Context, delivery.ListFilter) (delivery.LessonPage, error)
	PublishedLesson(context.Context, string) (attempts.Lesson, error)
	AuthorizePreparedLesson(context.Context, string, string, string) error
}

type StoredPracticeReader struct {
	Profiles PracticeProfiles
	Progress PracticeProgress
	Lessons  PracticeLessons
}

func (r StoredPracticeReader) ResolvePractice(ctx context.Context, actor string, review *ReviewEvidence) (PracticeContext, error) {
	var projection PracticeContext
	if r.Profiles != nil {
		preferences, err := r.Profiles.ReadOverview(ctx, actor)
		switch {
		case err == nil:
			if preferences.Goals != nil && preferences.Goals.DailyStudyMinutes > 0 {
				minutes := preferences.Goals.DailyStudyMinutes
				projection.DailyStudyMinutes = &minutes
			}
			projection.StartingStage = preferences.Diagnostic.StartingStage
		case errors.Is(err, profile.ErrNotFound):
		default:
			return PracticeContext{}, ErrPolicyUnavailable
		}
	}
	part := 0
	if r.Progress != nil {
		results, err := r.Progress.PartTotals(ctx, actor)
		if err != nil {
			return PracticeContext{}, ErrPolicyUnavailable
		}
		var lowest float64 = 2
		for _, observed := range results {
			if observed.ToeicPart < 1 || observed.ToeicPart > 7 || observed.TotalCount <= 0 ||
				observed.CorrectCount < 0 || observed.CorrectCount > observed.TotalCount {
				continue
			}
			ratio := float64(observed.CorrectCount) / float64(observed.TotalCount)
			projection.Observations = append(projection.Observations,
				fmt.Sprintf("Part %d: %d correct of %d graded", observed.ToeicPart, observed.CorrectCount, observed.TotalCount))
			if ratio < lowest {
				part, lowest = observed.ToeicPart, ratio
			}
		}
	}
	if review != nil && review.ToeicPart >= 1 && review.ToeicPart <= 7 {
		part = review.ToeicPart
	}
	if part == 0 || r.Lessons == nil {
		return projection, nil
	}
	page, err := r.Lessons.ListPublished(ctx, delivery.ListFilter{Page: 1, PageSize: 12, ToeicPart: part})
	if err != nil {
		return PracticeContext{}, ErrPolicyUnavailable
	}
	for _, lesson := range page.Lessons {
		if err := r.Lessons.AuthorizePreparedLesson(ctx, actor, lesson.ID, ""); err != nil {
			if errors.Is(err, attempts.ErrNotFound) {
				continue
			}
			return PracticeContext{}, ErrPolicyUnavailable
		}
		projection.Candidates = append(projection.Candidates, LessonCandidate{ID: lesson.ID, Title: lesson.Title})
		if len(projection.Candidates) == 3 {
			break
		}
	}
	return projection, nil
}

func (r StoredPracticeReader) RecheckCandidates(ctx context.Context, actor string, candidates []LessonCandidate) error {
	if r.Lessons == nil && len(candidates) > 0 {
		return ErrAIUnavailable
	}
	for _, candidate := range candidates {
		lesson, err := r.Lessons.PublishedLesson(ctx, candidate.ID)
		if err != nil || lesson.Title != candidate.Title {
			return ErrAIUnavailable
		}
		if err := r.Lessons.AuthorizePreparedLesson(ctx, actor, candidate.ID, ""); err != nil {
			return ErrAIUnavailable
		}
	}
	return nil
}
