package vocabulary

import (
	"fmt"
	"math"
	"strings"
	"time"
)

const (
	// SchedulerVersion identifies the deterministic SM-2 variant documented in srs-rules.md.
	SchedulerVersion = "sm2-v1"

	MinEaseFactor          = 1.30
	DefaultEaseFactor      = 2.50
	MasteredIntervalDays   = 21
	MasteredMinRepetitions = 4
	RelearnDelay           = 10 * time.Minute

	RatingAgain = "again"
	RatingHard  = "hard"
	RatingGood  = "good"
	RatingEasy  = "easy"

	StateNew      = "new"
	StateLearning = "learning"
	StateReview   = "review"
	StateMastered = "mastered"
)

// SRSState captures the persisted spaced-repetition scheduling fields of a learner_vocabulary card.
type SRSState struct {
	State        string
	EaseFactor   float64
	IntervalDays int
	Repetitions  int
	Lapses       int
	DueAt        time.Time
}

// NormalizeRating trims and lowercases a raw recall rating string.
func NormalizeRating(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

// IsValidRating reports whether rating is one of the 4 supported recall ratings.
func IsValidRating(rating string) bool {
	switch rating {
	case RatingAgain, RatingHard, RatingGood, RatingEasy:
		return true
	default:
		return false
	}
}

// ScheduleReview deterministically computes the next SRS state for a card given its previous
// schedule, learner recall rating, and review timestamp. It strictly follows srs-rules.md (sm2-v1).
func ScheduleReview(prev SRSState, rawRating string, now time.Time) (SRSState, error) {
	rating := NormalizeRating(rawRating)
	if !IsValidRating(rating) {
		return SRSState{}, fmt.Errorf("%w: unsupported rating %q", ErrInvalidInput, rawRating)
	}

	reviewTime := now.UTC()
	prevEF := prev.EaseFactor
	if prevEF <= 0 {
		prevEF = DefaultEaseFactor
	}
	prevInterval := prev.IntervalDays
	if prevInterval < 0 {
		prevInterval = 0
	}
	prevReps := prev.Repetitions
	if prevReps < 0 {
		prevReps = 0
	}
	prevLapses := prev.Lapses
	if prevLapses < 0 {
		prevLapses = 0
	}

	next := SRSState{
		Lapses: prevLapses,
	}

	switch rating {
	case RatingAgain:
		next.Repetitions = 0
		next.Lapses = prevLapses + 1
		next.EaseFactor = clampEase(prevEF - 0.20)
		next.IntervalDays = 0
		next.State = StateLearning
		next.DueAt = reviewTime.Add(RelearnDelay)
		return next, nil

	case RatingHard:
		next.Repetitions = prevReps + 1
		next.EaseFactor = clampEase(prevEF - 0.15)
		switch prevReps {
		case 0:
			next.IntervalDays = 1
		case 1:
			next.IntervalDays = 3
		default:
			scaled := int(math.Round(float64(prevInterval) * 1.2))
			next.IntervalDays = maxInt(prevInterval+1, scaled)
		}
		next.State = nextStateForProgress(next.IntervalDays, next.Repetitions, false)
		next.DueAt = reviewTime.Add(time.Duration(next.IntervalDays) * 24 * time.Hour)
		return next, nil

	case RatingGood:
		next.Repetitions = prevReps + 1
		next.EaseFactor = clampEase(prevEF)
		switch prevReps {
		case 0:
			next.IntervalDays = 1
		case 1:
			next.IntervalDays = 6
		default:
			scaled := int(math.Round(float64(prevInterval) * next.EaseFactor))
			next.IntervalDays = maxInt(prevInterval+1, scaled)
		}
		next.State = nextStateForProgress(next.IntervalDays, next.Repetitions, false)
		next.DueAt = reviewTime.Add(time.Duration(next.IntervalDays) * 24 * time.Hour)
		return next, nil

	case RatingEasy:
		next.Repetitions = prevReps + 1
		next.EaseFactor = clampEase(prevEF + 0.15)
		switch prevReps {
		case 0:
			next.IntervalDays = 4
		case 1:
			next.IntervalDays = 10
		default:
			scaled := int(math.Round(float64(prevInterval) * next.EaseFactor * 1.3))
			next.IntervalDays = maxInt(prevInterval+1, scaled)
		}
		next.State = nextStateForProgress(next.IntervalDays, next.Repetitions, true)
		next.DueAt = reviewTime.Add(time.Duration(next.IntervalDays) * 24 * time.Hour)
		return next, nil
	}

	return SRSState{}, fmt.Errorf("%w: unsupported rating %q", ErrInvalidInput, rawRating)
}

func clampEase(ef float64) float64 {
	rounded := math.Round(ef*100) / 100
	if rounded < MinEaseFactor {
		return MinEaseFactor
	}
	return rounded
}

func nextStateForProgress(intervalDays, repetitions int, isEasy bool) string {
	if intervalDays >= MasteredIntervalDays && repetitions >= MasteredMinRepetitions {
		return StateMastered
	}
	if isEasy || repetitions >= 2 {
		return StateReview
	}
	return StateLearning
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
