package profile

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/server/modules/lessons/attempts"
)

var ErrNotFound = errors.New("profile not found")
var ErrVersionConflict = errors.New("profile version conflict")
var ErrInvalidCharacter = errors.New("character asset is not selectable")

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[1-5][0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$`)

type CompleteOnboardingInput struct {
	DailyStudyMinutes  int     `json:"dailyStudyMinutes"`
	LearningMotivation string  `json:"learningMotivation"`
	TargetScore        int     `json:"targetScore"`
	AssessmentSkipped  bool    `json:"assessmentSkipped"`
	ExamDate           *string `json:"examDate,omitempty"`
}

type Profile struct {
	UserID      string         `json:"userId"`
	DisplayName string         `json:"displayName"`
	Occupation  string         `json:"occupation"`
	AvatarKey   *string        `json:"avatarKey,omitempty"` // Temporary compatibility field for migration 0006 clients.
	Version     int            `json:"profileVersion"`
	Character   *CharacterView `json:"character"`
}

type ProfileOverview struct {
	Profile
	Goals           *Onboarding        `json:"goals"`
	Diagnostic      DiagnosticOverview `json:"diagnostic"`
	NexusDiagnostic DiagnosticOverview `json:"nexusDiagnostic"`
}

type ActiveDiagnosticAttempt struct {
	ID        string    `json:"id"`
	StartedAt time.Time `json:"startedAt"`
}

type DiagnosticOverview struct {
	Status          string                    `json:"status"`
	AttemptID       string                    `json:"attemptId,omitempty"`
	SubmittedAt     *time.Time                `json:"submittedAt,omitempty"`
	TotalCount      int                       `json:"totalCount"`
	CorrectCount    int                       `json:"correctCount"`
	IncorrectCount  int                       `json:"incorrectAnsweredCount"`
	UnansweredCount int                       `json:"unansweredCount"`
	Accuracy        float64                   `json:"accuracy"`
	SkillResults    []attempts.CategoryResult `json:"skillResults"`
	StartingStage   string                    `json:"startingStage,omitempty"`
	WeakSkills      []attempts.Skill          `json:"weakSkills"`
	ScoringVersion  string                    `json:"scoringVersion,omitempty"`
	ActiveAttempt   *ActiveDiagnosticAttempt  `json:"activeAttempt,omitempty"`
}

type CharacterView struct {
	ID          string `json:"id"`
	Key         string `json:"key"`
	Version     int    `json:"version"`
	DisplayName string `json:"displayName"`
	AltText     string `json:"altText"`
	ImageURL    string `json:"imageUrl"`
}

type OptionalString struct {
	Present bool
	Value   *string
}

func (value *OptionalString) UnmarshalJSON(data []byte) error {
	value.Present = true
	if string(data) == "null" {
		value.Value = nil
		return nil
	}
	var decoded string
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	value.Value = &decoded
	return nil
}

type ProfilePatch struct {
	DisplayName      *string        `json:"displayName"`
	Occupation       *string        `json:"occupation"`
	CharacterAssetID OptionalString `json:"characterAssetId"`
	ExpectedVersion  *int           `json:"expectedVersion"`
}

type Onboarding struct {
	DailyStudyMinutes  int       `json:"dailyStudyMinutes"`
	LearningMotivation string    `json:"learningMotivation"`
	TargetScore        int       `json:"targetScore"`
	AssessmentSkipped  bool      `json:"assessmentSkipped"`
	ExamDate           *string   `json:"examDate"`
	CompletedAt        time.Time `json:"completedAt"`
	UpdatedAt          time.Time `json:"updatedAt"`
}

type rowQuerier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type Service struct {
	pool    *pgxpool.Pool
	querier rowQuerier
}

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

func (s *Service) db() rowQuerier {
	if s.querier != nil {
		return s.querier
	}
	return s.pool
}

func (s *Service) ReadProfile(ctx context.Context, ownerID string) (Profile, error) {
	var result Profile
	var assetID, assetKey, assetName, altText *string
	var assetVersion *int
	err := s.db().QueryRow(ctx, `SELECT p.user_id::text,p.display_name,p.occupation,p.avatar_key,p.version,
		a.id::text,a.stable_key,a.version,a.display_name,a.alt_text
		FROM profiles p LEFT JOIN character_assets a ON a.id=p.avatar_asset_id WHERE p.user_id=$1`, ownerID).
		Scan(&result.UserID, &result.DisplayName, &result.Occupation, &result.AvatarKey, &result.Version,
			&assetID, &assetKey, &assetVersion, &assetName, &altText)
	if errors.Is(err, pgx.ErrNoRows) {
		return Profile{}, ErrNotFound
	}
	if err == nil && assetID != nil && assetKey != nil && assetVersion != nil && assetName != nil && altText != nil {
		result.Character = &CharacterView{ID: *assetID, Key: *assetKey, Version: *assetVersion,
			DisplayName: *assetName, AltText: *altText, ImageURL: "/api/v1/character-assets/" + *assetID + "/image"}
	}
	return result, err
}

func (s *Service) ReadOverview(ctx context.Context, ownerID string) (ProfileOverview, error) {
	profile, err := s.ReadProfile(ctx, ownerID)
	if err != nil {
		return ProfileOverview{}, err
	}
	goals, hasGoals, err := s.ReadOnboarding(ctx, ownerID)
	if err != nil {
		return ProfileOverview{}, err
	}
	diagnostic, err := s.readLatestDiagnostic(ctx, ownerID, false)
	if err != nil {
		return ProfileOverview{}, err
	}
	nexusDiagnostic, err := s.readLatestDiagnostic(ctx, ownerID, true)
	if err != nil {
		return ProfileOverview{}, err
	}
	activeAttempt, err := s.readActiveDiagnostic(ctx, ownerID)
	if err != nil {
		return ProfileOverview{}, err
	}
	if activeAttempt != nil {
		diagCopy := *activeAttempt
		nexusCopy := *activeAttempt
		diagnostic.ActiveAttempt = &diagCopy
		nexusDiagnostic.ActiveAttempt = &nexusCopy
	}
	overview := ProfileOverview{Profile: profile, Diagnostic: diagnostic, NexusDiagnostic: nexusDiagnostic}
	if hasGoals {
		overview.Goals = &goals
	}
	return overview, nil
}

func (s *Service) readActiveDiagnostic(ctx context.Context, ownerID string) (*ActiveDiagnosticAttempt, error) {
	var active ActiveDiagnosticAttempt
	err := s.db().QueryRow(ctx, `SELECT id::text, started_at
		FROM lesson_attempts
		WHERE owner_id=$1 AND kind='diagnostic' AND status='in_progress'
		ORDER BY started_at DESC, id DESC LIMIT 1`, ownerID).
		Scan(&active.ID, &active.StartedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	active.StartedAt = active.StartedAt.UTC()
	return &active, nil
}

func (s *Service) readLatestDiagnostic(ctx context.Context, ownerID string, nexusOnly bool) (DiagnosticOverview, error) {
	var attemptID, startingStage, scoringVersion string
	var submittedAt time.Time
	var raw []byte
	err := s.db().QueryRow(ctx, `SELECT a.id::text,a.submitted_at,r.payload,d.starting_stage,d.scoring_version
		FROM lesson_attempts a
		JOIN attempt_results r ON r.attempt_id=a.id
		JOIN diagnostic_results d ON d.attempt_id=a.id
		WHERE a.owner_id=$1 AND a.kind='diagnostic' AND a.status='submitted'
  AND (NOT $2 OR EXISTS (
   SELECT 1 FROM assessment_forms f
   JOIN assessment_manifests m ON m.form_id=f.id
   WHERE f.id=a.target_id AND f.version=a.content_version AND f.slug='nexus-checkpoint'
    AND f.kind='nexus_checkpoint' AND f.status IN ('published','archived')
  ))
  ORDER BY a.submitted_at DESC,a.id DESC LIMIT 1`, ownerID, nexusOnly).
		Scan(&attemptID, &submittedAt, &raw, &startingStage, &scoringVersion)
	if errors.Is(err, pgx.ErrNoRows) {
		return DiagnosticOverview{Status: "not_started", SkillResults: []attempts.CategoryResult{}, WeakSkills: []attempts.Skill{}}, nil
	}
	if err != nil {
		return DiagnosticOverview{}, err
	}
	return decodeDiagnosticOverview(raw, attemptID, submittedAt, startingStage, scoringVersion)
}

func decodeDiagnosticOverview(raw []byte, attemptID string, submittedAt time.Time, startingStage, scoringVersion string) (DiagnosticOverview, error) {
	var result attempts.Result
	if err := json.Unmarshal(raw, &result); err != nil {
		return DiagnosticOverview{}, err
	}
	weakSkills := []attempts.Skill{}
	if result.WeakSkills != nil {
		weakSkills = append(weakSkills, (*result.WeakSkills)...)
	}
	return DiagnosticOverview{
		Status: "submitted", AttemptID: attemptID, SubmittedAt: &submittedAt,
		TotalCount: result.TotalCount, CorrectCount: result.CorrectCount,
		IncorrectCount: result.IncorrectAnsweredCount, UnansweredCount: result.UnansweredCount,
		Accuracy: result.Accuracy, SkillResults: append([]attempts.CategoryResult{}, result.SkillResults...),
		StartingStage: startingStage, WeakSkills: weakSkills, ScoringVersion: scoringVersion,
	}, nil
}

func (s *Service) UpdateProfile(ctx context.Context, ownerID string, patch ProfilePatch) (Profile, error) {
	if fields := ValidateProfilePatch(patch); fields != nil {
		return Profile{}, &ProfileValidationError{Fields: fields}
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Profile{}, err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	var currentVersion int
	if err := tx.QueryRow(ctx, `SELECT version FROM profiles WHERE user_id=$1 FOR UPDATE`, ownerID).Scan(&currentVersion); errors.Is(err, pgx.ErrNoRows) {
		return Profile{}, ErrNotFound
	} else if err != nil {
		return Profile{}, err
	}
	if patch.ExpectedVersion != nil && *patch.ExpectedVersion != currentVersion {
		return Profile{}, ErrVersionConflict
	}
	if patch.CharacterAssetID.Present && patch.CharacterAssetID.Value != nil {
		var active bool
		selectErr := tx.QueryRow(ctx, `SELECT status='active' FROM character_assets WHERE id=$1`, *patch.CharacterAssetID.Value).Scan(&active)
		if errors.Is(selectErr, pgx.ErrNoRows) || (selectErr == nil && !active) {
			return Profile{}, ErrInvalidCharacter
		} else if selectErr != nil {
			return Profile{}, selectErr
		}
	}
	name, occupation := "", ""
	if patch.DisplayName != nil {
		name = strings.TrimSpace(*patch.DisplayName)
	}
	if patch.Occupation != nil {
		occupation = strings.TrimSpace(*patch.Occupation)
	}
	var characterID *string
	if patch.CharacterAssetID.Present {
		characterID = patch.CharacterAssetID.Value
	}
	_, err = tx.Exec(ctx, `UPDATE profiles SET
		display_name=CASE WHEN $2 THEN $3 ELSE display_name END,
		occupation=CASE WHEN $4 THEN $5 ELSE occupation END,
		avatar_asset_id=CASE WHEN $6 THEN $7::uuid ELSE avatar_asset_id END,
		version=version+1,updated_at=now() WHERE user_id=$1`, ownerID,
		patch.DisplayName != nil, name, patch.Occupation != nil, occupation,
		patch.CharacterAssetID.Present, characterID)
	if err != nil {
		return Profile{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Profile{}, err
	}
	return s.ReadProfile(ctx, ownerID)
}

type ProfileValidationError struct{ Fields map[string]string }

func (e *ProfileValidationError) Error() string { return "profile fields are invalid" }

func ValidateProfilePatch(patch ProfilePatch) map[string]string {
	fields := map[string]string{}
	if patch.DisplayName == nil && patch.Occupation == nil && !patch.CharacterAssetID.Present {
		fields["profile"] = "At least one editable field is required"
	}
	if patch.DisplayName != nil {
		if length := len([]rune(strings.TrimSpace(*patch.DisplayName))); length < 1 || length > 80 {
			fields["displayName"] = "Must contain 1 to 80 characters"
		}
	}
	if patch.Occupation != nil && len([]rune(strings.TrimSpace(*patch.Occupation))) > 100 {
		fields["occupation"] = "Must contain at most 100 characters"
	}
	if patch.CharacterAssetID.Present && patch.CharacterAssetID.Value != nil && !uuidPattern.MatchString(strings.TrimSpace(*patch.CharacterAssetID.Value)) {
		fields["characterAssetId"] = "Must be a valid character asset ID or null"
	}
	if patch.ExpectedVersion != nil && *patch.ExpectedVersion < 1 {
		fields["expectedVersion"] = "Must be a positive profile version"
	}
	if len(fields) == 0 {
		return nil
	}
	return fields
}

func (s *Service) ReadOnboarding(ctx context.Context, ownerID string) (Onboarding, bool, error) {
	var result Onboarding
	err := s.db().QueryRow(ctx, `SELECT daily_minutes,learning_motivation,target_score,
		assessment_skipped,exam_date::text,completed_at,updated_at FROM onboarding WHERE user_id=$1`, ownerID).
		Scan(&result.DailyStudyMinutes, &result.LearningMotivation, &result.TargetScore,
			&result.AssessmentSkipped, &result.ExamDate, &result.CompletedAt, &result.UpdatedAt)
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
	var profileExists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM profiles WHERE user_id=$1)`, ownerID).Scan(&profileExists); err != nil {
		return Onboarding{}, err
	}
	if !profileExists {
		return Onboarding{}, ErrNotFound
	}
	_, err = tx.Exec(ctx, `INSERT INTO onboarding
		(user_id,target_score,daily_minutes,learning_motivation,exam_date,assessment_skipped)
		VALUES ($1,$2,$3,$4,$5,$6)
		ON CONFLICT (user_id) DO UPDATE SET target_score=EXCLUDED.target_score,
		 daily_minutes=EXCLUDED.daily_minutes,learning_motivation=EXCLUDED.learning_motivation,
		 exam_date=EXCLUDED.exam_date,assessment_skipped=EXCLUDED.assessment_skipped,
		 completed_at=now(),updated_at=now()`, ownerID, input.TargetScore, input.DailyStudyMinutes,
		input.LearningMotivation, input.ExamDate, input.AssessmentSkipped)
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
	if len(fields) == 0 {
		return nil
	}
	return fields
}
