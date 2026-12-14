package world

import (
	"errors"
	"fmt"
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

// MergeTowerBestScore updates summary with a submitted attempt without ever downgrading best score.
func MergeTowerBestScore(summary *TowerAttemptSummary, attemptID string, correct, total int) {
	if summary.LastSubmittedAttemptID == "" {
		summary.LastSubmittedAttemptID = attemptID
	}
	if summary.BestCorrectCount == nil || correct > *summary.BestCorrectCount {
		c, t := correct, total
		summary.BestCorrectCount = &c
		summary.BestTotalCount = &t
	}
}

// BuildTowerState derives the full 3-floor progression state using the shared learner level.
func BuildTowerState(level, exp int, scanComplete bool, lessons []TowerLessonRef, attemptsByLesson map[string]TowerAttemptSummary) TowerState {
	bound := BindTowerLessons(lessons)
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
			if summary, has := attemptsByLesson[ref.ID]; has {
				floor.ActiveAttemptID = summary.ActiveAttemptID
				floor.LastSubmittedAttemptID = summary.LastSubmittedAttemptID
				floor.BestCorrectCount = summary.BestCorrectCount
				floor.BestTotalCount = summary.BestTotalCount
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
