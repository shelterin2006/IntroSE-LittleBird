package vocabulary

import (
	"errors"
	"testing"
	"time"
)

func TestScheduleReviewWorkedSequence(t *testing.T) {
	baseTime := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	state := SRSState{
		State:        StateNew,
		EaseFactor:   DefaultEaseFactor,
		IntervalDays: 0,
		Repetitions:  0,
		Lapses:       0,
		DueAt:        baseTime,
	}

	steps := []struct {
		name         string
		rating       string
		wantState    string
		wantEF       float64
		wantInterval int
		wantReps     int
		wantLapses   int
		wantOffset   time.Duration
	}{
		{"step 1 good", RatingGood, StateLearning, 2.50, 1, 1, 0, 24 * time.Hour},
		{"step 2 good", RatingGood, StateReview, 2.50, 6, 2, 0, 6 * 24 * time.Hour},
		{"step 3 good", RatingGood, StateReview, 2.50, 15, 3, 0, 15 * 24 * time.Hour},
		{"step 4 good mastered", RatingGood, StateMastered, 2.50, 38, 4, 0, 38 * 24 * time.Hour},
		{"step 5 again lapse", RatingAgain, StateLearning, 2.30, 0, 0, 1, 10 * time.Minute},
		{"step 6 hard", RatingHard, StateLearning, 2.15, 1, 1, 1, 24 * time.Hour},
		{"step 7 easy", RatingEasy, StateReview, 2.30, 10, 2, 1, 10 * 24 * time.Hour},
	}

	now := baseTime
	for _, tc := range steps {
		t.Run(tc.name, func(t *testing.T) {
			next, err := ScheduleReview(state, tc.rating, now)
			if err != nil {
				t.Fatalf("ScheduleReview(%q) returned unexpected error: %v", tc.rating, err)
			}
			if next.State != tc.wantState {
				t.Errorf("state = %q, want %q", next.State, tc.wantState)
			}
			if next.EaseFactor != tc.wantEF {
				t.Errorf("ease_factor = %.2f, want %.2f", next.EaseFactor, tc.wantEF)
			}
			if next.IntervalDays != tc.wantInterval {
				t.Errorf("interval_days = %d, want %d", next.IntervalDays, tc.wantInterval)
			}
			if next.Repetitions != tc.wantReps {
				t.Errorf("repetitions = %d, want %d", next.Repetitions, tc.wantReps)
			}
			if next.Lapses != tc.wantLapses {
				t.Errorf("lapses = %d, want %d", next.Lapses, tc.wantLapses)
			}
			wantDue := now.Add(tc.wantOffset)
			if !next.DueAt.Equal(wantDue) {
				t.Errorf("due_at = %s, want %s", next.DueAt.Format(time.RFC3339), wantDue.Format(time.RFC3339))
			}
			state = next
			now = now.Add(24 * time.Hour)
		})
	}
}

func TestScheduleReviewAllFourRatingsFromNew(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 30, 0, 0, time.UTC)
	initial := SRSState{
		State:        StateNew,
		EaseFactor:   DefaultEaseFactor,
		IntervalDays: 0,
		Repetitions:  0,
		Lapses:       0,
		DueAt:        now,
	}

	cases := []struct {
		rating       string
		wantState    string
		wantEF       float64
		wantInterval int
		wantReps     int
		wantLapses   int
		wantDue      time.Time
	}{
		{RatingAgain, StateLearning, 2.30, 0, 0, 1, now.Add(10 * time.Minute)},
		{RatingHard, StateLearning, 2.35, 1, 1, 0, now.Add(24 * time.Hour)},
		{RatingGood, StateLearning, 2.50, 1, 1, 0, now.Add(24 * time.Hour)},
		{RatingEasy, StateReview, 2.65, 4, 1, 0, now.Add(4 * 24 * time.Hour)},
	}

	for _, tc := range cases {
		t.Run(tc.rating, func(t *testing.T) {
			got, err := ScheduleReview(initial, tc.rating, now)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.State != tc.wantState || got.EaseFactor != tc.wantEF || got.IntervalDays != tc.wantInterval ||
				got.Repetitions != tc.wantReps || got.Lapses != tc.wantLapses || !got.DueAt.Equal(tc.wantDue) {
				t.Fatalf("got %+v, want state=%s ef=%.2f interval=%d reps=%d lapses=%d due=%s",
					got, tc.wantState, tc.wantEF, tc.wantInterval, tc.wantReps, tc.wantLapses, tc.wantDue)
			}
		})
	}
}

func TestScheduleReviewEaseFactorMinimumFloor(t *testing.T) {
	now := time.Date(2026, 12, 3, 8, 0, 0, 0, time.UTC)
	state := SRSState{
		State:        StateReview,
		EaseFactor:   1.40,
		IntervalDays: 6,
		Repetitions:  2,
		Lapses:       1,
		DueAt:        now,
	}

	// Again drops 0.20 -> clamped to 1.30
	afterAgain, err := ScheduleReview(state, RatingAgain, now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if afterAgain.EaseFactor != MinEaseFactor {
		t.Fatalf("afterAgain.EaseFactor = %.2f, want %.2f", afterAgain.EaseFactor, MinEaseFactor)
	}
	if afterAgain.Lapses != 2 || afterAgain.Repetitions != 0 {
		t.Fatalf("expected lapses=2 reps=0, got lapses=%d reps=%d", afterAgain.Lapses, afterAgain.Repetitions)
	}

	// Hard drops 0.15 from 1.30 -> remains clamped at 1.30
	afterHard, err := ScheduleReview(afterAgain, RatingHard, now.Add(time.Hour))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if afterHard.EaseFactor != MinEaseFactor {
		t.Fatalf("afterHard.EaseFactor = %.2f, want %.2f", afterHard.EaseFactor, MinEaseFactor)
	}
}

func TestScheduleReviewInvalidRatingRejected(t *testing.T) {
	now := time.Date(2026, 12, 3, 8, 0, 0, 0, time.UTC)
	_, err := ScheduleReview(SRSState{EaseFactor: 2.50}, "perfect", now)
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}
