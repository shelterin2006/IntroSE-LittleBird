package world

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"littlebird/server/modules/lessons/attempts"
)

const (
	FloorStatusLocked     = "locked"
	FloorStatusAvailable  = "available"
	FloorStatusInProgress = "in_progress"
	FloorStatusCleared    = "cleared"
)

// FloorLockedError reports that a learner's authoritative level is below the floor threshold.
type FloorLockedError struct {
	Floor         int
	RequiredLevel int
	CurrentLevel  int
}

func (e *FloorLockedError) Error() string {
	return fmt.Sprintf("Floor %d requires Level %d (current Level %d).", e.Floor, e.RequiredLevel, e.CurrentLevel)
}

var ErrFloorUnavailable = errors.New("tower floor has no published lesson available")

// TowerFloorSpec defines a fixed milestone floor in minimal NEXUS Tower progression (TASK-80).
type TowerFloorSpec struct {
	Floor         int
	Title         string
	Description   string
	RequiredLevel int
}

// DefaultTowerFloors locks in the approved 3-floor schedule (Option A: Lv 1 / Lv 3 / Lv 5).
var DefaultTowerFloors = []TowerFloorSpec{
	{
		Floor:         1,
		Title:         "Floor 1 · Entry Drill",
		Description:   "Opening tower challenge to establish your climb baseline.",
		RequiredLevel: 1,
	},
	{
		Floor:         2,
		Title:         "Floor 2 · Mid-Tier Mock",
		Description:   "Intermediate tower assessment unlocking at Level 3.",
		RequiredLevel: 3,
	},
	{
		Floor:         3,
		Title:         "Floor 3 · Tower Trial",
		Description:   "Capstone minimal tower challenge unlocking at Level 5.",
		RequiredLevel: 5,
	},
}

type TowerLessonRef struct {
	ID    string
	Title string
}

type TowerAttemptSummary struct {
	ActiveAttemptID        string
	LastSubmittedAttemptID string
	BestCorrectCount       *int
	BestTotalCount         *int
}

type TowerFloor struct {
	Floor                  int    `json:"floor"`
	Title                  string `json:"title"`
	Description            string `json:"description"`
	RequiredLevel          int    `json:"requiredLevel"`
	Unlocked               bool   `json:"unlocked"`
	Status                 string `json:"status"`
	LessonID               string `json:"lessonId,omitempty"`
	LessonTitle            string `json:"lessonTitle,omitempty"`
	ActiveAttemptID        string `json:"activeAttemptId,omitempty"`
	LastSubmittedAttemptID string `json:"lastSubmittedAttemptId,omitempty"`
	BestCorrectCount       *int   `json:"bestCorrectCount,omitempty"`
	BestTotalCount         *int   `json:"bestTotalCount,omitempty"`
}

type TowerState struct {
	Level        int          `json:"level"`
	Exp          int          `json:"exp"`
	ScanComplete bool         `json:"scanComplete"`
	Floors       []TowerFloor `json:"floors"`
}

type TowerStartResult struct {
	Floor     int    `json:"floor"`
	AttemptID string `json:"attemptId"`
	Resumed   bool   `json:"resumed"`
}

// TowerFloorSpecByNumber looks up one of the fixed milestone floors (1..3).
func TowerFloorSpecByNumber(floor int) (TowerFloorSpec, bool) {
	for _, spec := range DefaultTowerFloors {
		if spec.Floor == floor {
			return spec, true
		}
	}
	return TowerFloorSpec{}, false
}

// BindTowerLessons deterministically maps ordered published graded lessons onto floors 1..3.
// Distinct lessons are preferred; when fewer than 3 exist, the last available lesson is reused.
func BindTowerLessons(ordered []TowerLessonRef) map[int]TowerLessonRef {
	bound := make(map[int]TowerLessonRef, len(DefaultTowerFloors))
	if len(ordered) == 0 {
		return bound
	}
	for i, spec := range DefaultTowerFloors {
		idx := i
		if idx >= len(ordered) {
			idx = len(ordered) - 1
		}
		bound[spec.Floor] = ordered[idx]
	}
	return bound
}

// MergeTowerBestScore updates summary's best score without ever downgrading it.
func MergeTowerBestScore(summary *TowerAttemptSummary, correct, total int) {
	if summary.BestCorrectCount == nil || correct > *summary.BestCorrectCount {
		c, t := correct, total
		summary.BestCorrectCount = &c
		summary.BestTotalCount = &t
	}
}

// BuildTowerState derives the full 3-floor progression state using the shared learner level.
func BuildTowerState(level, exp int, scanComplete bool, lessons []TowerLessonRef, attemptsByLesson map[string]TowerAttemptSummary) TowerState {
	bound := BindTowerLessons(lessons)
	claimedLessons := make(map[string]bool, len(DefaultTowerFloors))
	floors := make([]TowerFloor, 0, len(DefaultTowerFloors))
	for _, spec := range DefaultTowerFloors {
		unlocked := level >= spec.RequiredLevel
		floor := TowerFloor{
			Floor:         spec.Floor,
			Title:         spec.Title,
			Description:   spec.Description,
			RequiredLevel: spec.RequiredLevel,
			Unlocked:      unlocked,
			Status:        FloorStatusLocked,
		}
		if ref, ok := bound[spec.Floor]; ok {
			floor.LessonID = ref.ID
			floor.LessonTitle = ref.Title
			if unlocked && !claimedLessons[ref.ID] {
				claimedLessons[ref.ID] = true
				if summary, has := attemptsByLesson[ref.ID]; has {
					floor.ActiveAttemptID = summary.ActiveAttemptID
					floor.LastSubmittedAttemptID = summary.LastSubmittedAttemptID
					floor.BestCorrectCount = summary.BestCorrectCount
					floor.BestTotalCount = summary.BestTotalCount
				}
			}
		}
		if unlocked {
			switch {
			case floor.ActiveAttemptID != "":
				floor.Status = FloorStatusInProgress
			case floor.LastSubmittedAttemptID != "":
				floor.Status = FloorStatusCleared
			default:
				floor.Status = FloorStatusAvailable
			}
		}
		floors = append(floors, floor)
	}
	return TowerState{
		Level:        level,
		Exp:          exp,
		ScanComplete: scanComplete,
		Floors:       floors,
	}
}

// LessonStarter abstracts attempts.Service.StartLesson for clean unit testing and wiring.
type LessonStarter interface {
	StartLesson(ctx context.Context, ownerID, lessonID string) (attempts.Attempt, error)
}

// Tower reads the learner's authoritative EXP/level, diagnostic scan completion, published graded
// lessons, and owner-scoped attempt history in one RepeatableRead snapshot.
func (s *Store) Tower(ctx context.Context, ownerID string) (TowerState, error) {
	if err := s.Reconcile(ctx, ownerID); err != nil {
		return TowerState{}, err
	}
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return TowerState{}, err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()

	var exp int
	if err := tx.QueryRow(ctx, `SELECT coalesce(sum(amount),0) FROM lesson_exp_awards WHERE owner_id=$1`, ownerID).Scan(&exp); err != nil {
		return TowerState{}, err
	}
	level, ok := levelForEXP(exp)
	if !ok {
		return TowerState{}, errors.New("invalid learner experience")
	}

	var scanComplete bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM lesson_attempts
			WHERE owner_id=$1 AND kind='diagnostic' AND status='submitted'
		)`, ownerID).Scan(&scanComplete); err != nil {
		return TowerState{}, err
	}

	lessonRows, err := tx.Query(ctx, `
		SELECT l.id::text, l.title
		FROM lessons l
		JOIN fg04_lesson_manifests m ON m.lesson_id = l.id AND m.content_version = l.version
		WHERE l.status = 'published'
		  AND EXISTS (SELECT 1 FROM questions q WHERE q.lesson_id = l.id)
		  AND NOT EXISTS (SELECT 1 FROM practice_set_series s WHERE s.lesson_id = l.id)
		  AND `+LearnerLessonVisibility+`
		ORDER BY l.toeic_part, l.slug, l.id`)
	if err != nil {
		return TowerState{}, err
	}
	var lessons []TowerLessonRef
	for lessonRows.Next() {
		var ref TowerLessonRef
		if err := lessonRows.Scan(&ref.ID, &ref.Title); err != nil {
			lessonRows.Close()
			return TowerState{}, err
		}
		lessons = append(lessons, ref)
	}
	if err := lessonRows.Err(); err != nil {
		lessonRows.Close()
		return TowerState{}, err
	}
	lessonRows.Close()

	attemptRows, err := tx.Query(ctx, `
		SELECT a.id::text, a.target_id::text, a.status, r.correct_count, r.total_count
		FROM lesson_attempts a
		LEFT JOIN attempt_results r ON r.attempt_id = a.id
		WHERE a.owner_id = $1 AND a.kind = 'lesson'
		ORDER BY coalesce(a.submitted_at, a.started_at) DESC, a.id DESC`, ownerID)
	if err != nil {
		return TowerState{}, err
	}
	byLesson := map[string]TowerAttemptSummary{}
	for attemptRows.Next() {
		var id, targetID, status string
		var correct, total *int
		if err := attemptRows.Scan(&id, &targetID, &status, &correct, &total); err != nil {
			attemptRows.Close()
			return TowerState{}, err
		}
		summary := byLesson[targetID]
		if status == "in_progress" && summary.ActiveAttemptID == "" {
			summary.ActiveAttemptID = id
		} else if status == "submitted" {
			if summary.LastSubmittedAttemptID == "" {
				summary.LastSubmittedAttemptID = id
			}
			c, tot := 0, 0
			if correct != nil {
				c = *correct
			}
			if total != nil {
				tot = *total
			}
			MergeTowerBestScore(&summary, c, tot)
		}
		byLesson[targetID] = summary
	}
	if err := attemptRows.Err(); err != nil {
		attemptRows.Close()
		return TowerState{}, err
	}
	attemptRows.Close()

	if err := tx.Commit(ctx); err != nil {
		return TowerState{}, err
	}
	return BuildTowerState(level, exp, scanComplete, lessons, byLesson), nil
}

// StartTowerFloor enforces authoritative level unlocks, resumes an active attempt if present,
// or starts a new lesson attempt for the requested Tower floor.
func (s *Store) StartTowerFloor(ctx context.Context, ownerID string, floorNum int, starter LessonStarter) (TowerStartResult, error) {
	spec, ok := TowerFloorSpecByNumber(floorNum)
	if !ok {
		return TowerStartResult{}, ErrNotFound
	}
	// Serialize concurrent starts for the same learner+floor so double-clicks resume instead of duplicating attempts.
	lockTx, err := s.pool.Begin(ctx)
	if err != nil {
		return TowerStartResult{}, err
	}
	defer func() { _ = lockTx.Rollback(context.WithoutCancel(ctx)) }()
	if _, err := lockTx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, fmt.Sprintf("tower-floor:%s:%d", ownerID, spec.Floor)); err != nil {
		return TowerStartResult{}, err
	}

	state, err := s.Tower(ctx, ownerID)
	if err != nil {
		return TowerStartResult{}, err
	}
	var target *TowerFloor
	for i := range state.Floors {
		if state.Floors[i].Floor == spec.Floor {
			target = &state.Floors[i]
			break
		}
	}
	if target == nil {
		return TowerStartResult{}, ErrNotFound
	}
	if !target.Unlocked {
		return TowerStartResult{}, &FloorLockedError{
			Floor:         target.Floor,
			RequiredLevel: target.RequiredLevel,
			CurrentLevel:  state.Level,
		}
	}
	if target.LessonID == "" || starter == nil {
		return TowerStartResult{}, ErrFloorUnavailable
	}
	if target.ActiveAttemptID != "" {
		return TowerStartResult{Floor: target.Floor, AttemptID: target.ActiveAttemptID, Resumed: true}, nil
	}
	attempt, err := starter.StartLesson(ctx, ownerID, target.LessonID)
	if err != nil {
		return TowerStartResult{}, err
	}
	return TowerStartResult{Floor: target.Floor, AttemptID: attempt.ID, Resumed: false}, nil
}
