package birdie

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/server/modules/lessons/attempts"
)

// LearnerStudyProfile holds strictly non-identifying study metadata used for
// personalized practice recommendations. It never stores email, name, or user ID.
type LearnerStudyProfile struct {
	HasGoals           bool     `json:"hasGoals"`
	TargetScore        int      `json:"targetScore,omitempty"`
	DailyStudyMinutes  int      `json:"dailyStudyMinutes,omitempty"`
	LearningMotivation string   `json:"learningMotivation,omitempty"`
	PlacementSubmitted bool     `json:"placementSubmitted"`
	StartingStage      string   `json:"startingStage,omitempty"`
	WeakSkills         []string `json:"weakSkills,omitempty"`
}

// UnlockedLessonSummary exposes public metadata of an accessible lesson so Birdie
// can recommend unlocked practice lessons without leaking answer keys.
type UnlockedLessonSummary struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	ToeicPart   int    `json:"toeicPart,omitempty"`
	Skill       string `json:"skill,omitempty"`
	Description string `json:"description,omitempty"`
}

type LearnerProfileReader interface {
	ReadStudyProfile(ctx context.Context, actor string) (LearnerStudyProfile, error)
}

type SQLProfileReader struct {
	Pool *pgxpool.Pool
}

func (r SQLProfileReader) ReadStudyProfile(ctx context.Context, actor string) (LearnerStudyProfile, error) {
	if r.Pool == nil || actor == "" {
		return LearnerStudyProfile{}, nil
	}
	var out LearnerStudyProfile
	var targetScore, dailyMinutes int
	var motivation string
	err := r.Pool.QueryRow(ctx,
		`SELECT target_score, daily_minutes, learning_motivation FROM onboarding WHERE user_id=$1`,
		actor,
	).Scan(&targetScore, &dailyMinutes, &motivation)
	if err == nil {
		out.HasGoals = true
		out.TargetScore = targetScore
		out.DailyStudyMinutes = dailyMinutes
		out.LearningMotivation = strings.TrimSpace(motivation)
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return LearnerStudyProfile{}, ErrPolicyUnavailable
	}

	var startingStage string
	var resultPayload []byte
	err = r.Pool.QueryRow(ctx, `SELECT d.starting_stage, r.payload
		FROM lesson_attempts a
		JOIN attempt_results r ON r.attempt_id=a.id
		JOIN diagnostic_results d ON d.attempt_id=a.id
		WHERE a.owner_id=$1 AND a.kind='diagnostic' AND a.status='submitted'
		ORDER BY a.submitted_at DESC, a.id DESC LIMIT 1`, actor).Scan(&startingStage, &resultPayload)
	if err == nil {
		out.PlacementSubmitted = true
		out.StartingStage = strings.TrimSpace(startingStage)
		var grade attempts.Result
		if json.Unmarshal(resultPayload, &grade) == nil && grade.WeakSkills != nil {
			for _, sk := range *grade.WeakSkills {
				if trimmed := strings.TrimSpace(string(sk)); trimmed != "" {
					out.WeakSkills = append(out.WeakSkills, trimmed)
				}
			}
		}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return LearnerStudyProfile{}, ErrPolicyUnavailable
	}
	return out, nil
}

var practiceSuggestionPattern = regexp.MustCompile(`(?i)\b(?:goi y|de xuat|recommend|suggest)\b.*\b(?:bai|luyen|practice|lesson|part[ \t]*[1-7]|lo trinh|hoc)\b|\b(?:bai|luyen|practice|lesson)\b.*\b(?:phu hop|muc tieu|thoi luong|target|daily|minutes|phut)\b`)

func asksForPracticeSuggestion(request ChatRequest) bool {
	if request.Action == SuggestPractice {
		return true
	}
	if request.Context.Type != WorldMap {
		return false
	}
	return practiceSuggestionPattern.MatchString(normalizeTopic(request.Message))
}
