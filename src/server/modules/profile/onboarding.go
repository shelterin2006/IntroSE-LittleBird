package profile

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("profile not found")

type AssessmentSnapshot struct {
	CorrectCount     int `json:"correctCount"`
	TotalQuestions   int `json:"totalQuestions"`
	SkippedCount     int `json:"skippedCount"`
	ListeningCorrect int `json:"listeningCorrect"`
	ListeningTotal   int `json:"listeningTotal"`
	ReadingCorrect   int `json:"readingCorrect"`
	ReadingTotal     int `json:"readingTotal"`
}

type CompleteOnboardingInput struct {
	DisplayName        string             `json:"displayName"`
	Occupation         string             `json:"occupation"`
	DailyStudyMinutes  int                `json:"dailyStudyMinutes"`
	LearningMotivation string             `json:"learningMotivation"`
	CurrentLevel       string             `json:"currentLevel"`
	EvaluatedBand      string             `json:"evaluatedBand"`
	TargetScore        int                `json:"targetScore"`
	AssessmentSkipped  bool               `json:"assessmentSkipped"`
	ExamDate           *string            `json:"examDate,omitempty"`
	AssessmentResult   AssessmentSnapshot `json:"assessmentResult"`
}

type Profile struct {
	UserID      string  `json:"userId"`
	DisplayName string  `json:"displayName"`
	Occupation  string  `json:"occupation"`
	AvatarKey   *string `json:"avatarKey"`
}

type Onboarding struct {
	Profile
	DailyStudyMinutes  int                `json:"dailyStudyMinutes"`
	LearningMotivation string             `json:"learningMotivation"`
	CurrentLevel       string             `json:"currentLevel"`
	EvaluatedBand      string             `json:"evaluatedBand"`
	TargetScore        int                `json:"targetScore"`
	AssessmentSkipped  bool               `json:"assessmentSkipped"`
	ExamDate           *string            `json:"examDate"`
	AssessmentResult   AssessmentSnapshot `json:"assessmentResult"`
	IsNewUser          bool               `json:"isNewUser"`
	CompletedAt        time.Time          `json:"completedAt"`
}

type Service struct{ pool *pgxpool.Pool }

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

func (s *Service) ReadProfile(ctx context.Context, ownerID string) (Profile, error) {
	var result Profile
	err := s.pool.QueryRow(ctx, `SELECT user_id::text,display_name,occupation,avatar_key
		FROM profiles WHERE user_id=$1`, ownerID).
		Scan(&result.UserID, &result.DisplayName, &result.Occupation, &result.AvatarKey)
	if errors.Is(err, pgx.ErrNoRows) {
		return Profile{}, ErrNotFound
	}
	return result, err
}

func (s *Service) ReadOnboarding(ctx context.Context, ownerID string) (Onboarding, bool, error) {
	var result Onboarding
	err := s.pool.QueryRow(ctx, `SELECT p.user_id::text,p.display_name,p.occupation,p.avatar_key,
		o.daily_minutes,o.learning_motivation,o.current_level,o.evaluated_band,o.target_score,
		o.assessment_skipped,o.exam_date::text,o.diagnostic_correct_count,o.diagnostic_total_count,
		o.diagnostic_skipped_count,o.listening_correct_count,o.listening_total_count,
		o.reading_correct_count,o.reading_total_count,o.completed_at
		FROM profiles p JOIN onboarding o ON o.user_id=p.user_id WHERE p.user_id=$1`, ownerID).
		Scan(&result.UserID, &result.DisplayName, &result.Occupation, &result.AvatarKey,
			&result.DailyStudyMinutes, &result.LearningMotivation, &result.CurrentLevel,
			&result.EvaluatedBand, &result.TargetScore, &result.AssessmentSkipped, &result.ExamDate,
			&result.AssessmentResult.CorrectCount, &result.AssessmentResult.TotalQuestions,
			&result.AssessmentResult.SkippedCount, &result.AssessmentResult.ListeningCorrect,
			&result.AssessmentResult.ListeningTotal, &result.AssessmentResult.ReadingCorrect,
			&result.AssessmentResult.ReadingTotal, &result.CompletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Onboarding{}, false, nil
	}
	return result, err == nil, err
}

func (s *Service) CompleteOnboarding(ctx context.Context, ownerID string, input CompleteOnboardingInput) (Onboarding, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return Onboarding{}, err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	command, err := tx.Exec(ctx, `UPDATE profiles SET display_name=$2,occupation=$3,updated_at=now()
		WHERE user_id=$1`, ownerID, strings.TrimSpace(input.DisplayName), strings.TrimSpace(input.Occupation))
	if err != nil {
		return Onboarding{}, err
	}
	if command.RowsAffected() != 1 {
		return Onboarding{}, ErrNotFound
	}
	_, err = tx.Exec(ctx, `INSERT INTO onboarding
		(user_id,target_score,daily_minutes,learning_motivation,exam_date,current_level,evaluated_band,
		 assessment_skipped,diagnostic_correct_count,diagnostic_total_count,diagnostic_skipped_count,
		 listening_correct_count,listening_total_count,reading_correct_count,reading_total_count)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
		ON CONFLICT (user_id) DO UPDATE SET target_score=EXCLUDED.target_score,
		 daily_minutes=EXCLUDED.daily_minutes,learning_motivation=EXCLUDED.learning_motivation,
		 exam_date=EXCLUDED.exam_date,current_level=EXCLUDED.current_level,
		 evaluated_band=EXCLUDED.evaluated_band,assessment_skipped=EXCLUDED.assessment_skipped,
		 diagnostic_correct_count=EXCLUDED.diagnostic_correct_count,
		 diagnostic_total_count=EXCLUDED.diagnostic_total_count,
		 diagnostic_skipped_count=EXCLUDED.diagnostic_skipped_count,
		 listening_correct_count=EXCLUDED.listening_correct_count,
		 listening_total_count=EXCLUDED.listening_total_count,
		 reading_correct_count=EXCLUDED.reading_correct_count,
		 reading_total_count=EXCLUDED.reading_total_count,completed_at=now(),updated_at=now()`,
		ownerID, input.TargetScore, input.DailyStudyMinutes, input.LearningMotivation, input.ExamDate,
		strings.TrimSpace(input.CurrentLevel), strings.TrimSpace(input.EvaluatedBand), input.AssessmentSkipped,
		input.AssessmentResult.CorrectCount, input.AssessmentResult.TotalQuestions,
		input.AssessmentResult.SkippedCount, input.AssessmentResult.ListeningCorrect,
		input.AssessmentResult.ListeningTotal, input.AssessmentResult.ReadingCorrect,
		input.AssessmentResult.ReadingTotal)
	if err != nil {
		return Onboarding{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Onboarding{}, err
	}
	result, ok, err := s.ReadOnboarding(ctx, ownerID)
	if err != nil {
		return Onboarding{}, err
	}
	if !ok {
		return Onboarding{}, ErrNotFound
	}
	return result, nil
}

func ValidateOnboarding(input CompleteOnboardingInput) map[string]string {
	fields := map[string]string{}
	if length := len([]rune(strings.TrimSpace(input.DisplayName))); length < 1 || length > 80 {
		fields["displayName"] = "Must contain 1 to 80 characters"
	}
	if len([]rune(strings.TrimSpace(input.Occupation))) > 100 {
		fields["occupation"] = "Must contain at most 100 characters"
	}
	if input.DailyStudyMinutes < 5 || input.DailyStudyMinutes > 180 {
		fields["dailyStudyMinutes"] = "Must be between 5 and 180"
	}
	validMotivation := map[string]bool{"graduation": true, "job_application": true, "career_promotion": true, "self_improvement": true}
	if !validMotivation[input.LearningMotivation] {
		fields["learningMotivation"] = "Unsupported motivation"
	}
	if input.TargetScore < 10 || input.TargetScore > 990 || input.TargetScore%5 != 0 {
		fields["targetScore"] = "Must be between 10 and 990 in steps of 5"
	}
	if strings.TrimSpace(input.CurrentLevel) == "" || len([]rune(input.CurrentLevel)) > 100 {
		fields["currentLevel"] = "Must contain 1 to 100 characters"
	}
	if strings.TrimSpace(input.EvaluatedBand) == "" || len([]rune(input.EvaluatedBand)) > 50 {
		fields["evaluatedBand"] = "Must contain 1 to 50 characters"
	}
	snapshot := input.AssessmentResult
	if snapshot.TotalQuestions < 0 || snapshot.CorrectCount < 0 || snapshot.CorrectCount > snapshot.TotalQuestions ||
		snapshot.SkippedCount < 0 || snapshot.SkippedCount > snapshot.TotalQuestions {
		fields["assessmentResult"] = "Overall counts are invalid"
	}
	if snapshot.ListeningTotal < 0 || snapshot.ListeningCorrect < 0 || snapshot.ListeningCorrect > snapshot.ListeningTotal ||
		snapshot.ReadingTotal < 0 || snapshot.ReadingCorrect < 0 || snapshot.ReadingCorrect > snapshot.ReadingTotal ||
		snapshot.ListeningTotal+snapshot.ReadingTotal != snapshot.TotalQuestions ||
		snapshot.ListeningCorrect+snapshot.ReadingCorrect != snapshot.CorrectCount {
		fields["assessmentResult"] = "Skill counts must reconcile with the overall counts"
	}
	if len(fields) == 0 {
		return nil
	}
	return fields
}
