package attempts

import (
	"context"
)

type Service struct {
	transactions Transactor
	ids          IDGenerator
	clock        Clock
	grade        GradeFunc
	estimate     EstimateFunc
	diagnostic   DiagnosticExtension
}

type ServiceOption func(*Service)

func WithGrader(grade GradeFunc) ServiceOption { return func(s *Service) { s.grade = grade } }
func WithEstimator(estimate EstimateFunc) ServiceOption {
	return func(s *Service) { s.estimate = estimate }
}
func WithDiagnosticExtension(extension DiagnosticExtension) ServiceOption {
	return func(s *Service) { s.diagnostic = extension }
}

func NewService(transactions Transactor, ids IDGenerator, clock Clock, options ...ServiceOption) *Service {
	service := &Service{transactions: transactions, ids: ids, clock: clock}
	for _, option := range options {
		option(service)
	}
	return service
}

func (s *Service) StartLesson(ctx context.Context, ownerID, lessonID string) (Attempt, error) {
	return s.startLesson(ctx, ownerID, nil, func(tx Transaction) (Lesson, error) {
		return tx.LessonForStart(ctx, lessonID)
	})
}

func (s *Service) StartPractice(ctx context.Context, ownerID, locationID, placementID string) (Attempt, error) {
	practice := &PracticePlacement{LocationID: locationID, PlacementID: placementID}
	return s.startLesson(ctx, ownerID, practice, func(tx Transaction) (Lesson, error) {
		return tx.PracticeLessonForStart(ctx, ownerID, locationID, placementID)
	})
}

func (s *Service) startLesson(ctx context.Context, ownerID string, practice *PracticePlacement, load func(Transaction) (Lesson, error)) (Attempt, error) {
	var created Attempt
	err := s.transactions.WithinTransaction(ctx, func(tx Transaction) error {
		lesson, err := load(tx)
		if err != nil {
			return err
		}
		if practice != nil {
			practice.Title = lesson.Title
		} else {
			if access, ok := tx.(PreparedLessonAccess); ok {
				if err := access.AuthorizePreparedLesson(ctx, ownerID, lesson.ID, ""); err != nil {
					return err
				}
			}
		}
		if lesson.IsTeachingOnly() {
			return teachingOnlyStartError{}
		}
		created = Attempt{
			ID: s.ids.NewID(), OwnerID: ownerID, Status: StatusInProgress, StartedAt: s.clock.Now().UTC(),
			Manifest: Manifest{Kind: AttemptLesson, Target: lesson.VersionRef, CompletionEXP: lesson.CompletionEXP,
				PlaybackPolicy: PlaybackUnlimited, Practice: practice, Groups: lesson.Groups},
		}
		return tx.PutAttempt(ctx, created)
	})
	return created, err
}

// StartSampleDiagnostic composes one published Listening lesson and one published Reading lesson
// into an immutable diagnostic attempt. The sample transport chooses the source lessons, while
// grading and placement remain server-authoritative through the normal submit transaction.
func (s *Service) StartSampleDiagnostic(ctx context.Context, ownerID, listeningLessonID, readingLessonID string) (Attempt, error) {
	var created Attempt
	err := s.transactions.WithinTransaction(ctx, func(tx Transaction) error {
		listening, err := tx.LessonForStart(ctx, listeningLessonID)
		if err != nil {
			return err
		}
		reading, err := tx.LessonForStart(ctx, readingLessonID)
		if err != nil {
			return err
		}
		if access, ok := tx.(PreparedLessonAccess); ok {
			if err := access.AuthorizePreparedLesson(ctx, ownerID, listeningLessonID, ""); err != nil {
				return err
			}
			if err := access.AuthorizePreparedLesson(ctx, ownerID, readingLessonID, ""); err != nil {
				return err
			}
		}
		if listening.IsTeachingOnly() || reading.IsTeachingOnly() {
			return teachingOnlyStartError{}
		}
		groups := append([]Group{}, listening.Groups...)
		groups = append(groups, reading.Groups...)
		for index := range groups {
			groups[index].Position = index + 1
		}
		manifest := Manifest{
			Kind:           AttemptDiagnostic,
			Target:         VersionRef{ID: "d1000000-0000-4000-8000-000000000001", Version: 1},
			PlaybackPolicy: PlaybackRestricted,
			Groups:         groups,
		}
		if err := ValidateDiagnosticManifest(manifest); err != nil {
			return err
		}
		created = Attempt{
			ID: s.ids.NewID(), OwnerID: ownerID, Status: StatusInProgress, StartedAt: s.clock.Now().UTC(),
			Manifest: manifest,
		}
		return tx.PutAttempt(ctx, created)
	})
	return created, err
}

func (s *Service) Read(ctx context.Context, ownerID, attemptID string) (Attempt, error) {
	var found Attempt
	err := s.transactions.WithinTransaction(ctx, func(tx Transaction) error {
		var err error
		found, err = tx.Attempt(ctx, attemptID)
		if err != nil {
			return err
		}
		if found.OwnerID != ownerID {
			return ErrNotFound
		}
		if found.Status == StatusSubmitted {
			result, resultErr := tx.Result(ctx, found.ID)
			if resultErr != nil {
				return resultErr
			}
			found.Result = &result
		}
		return nil
	})
	return found, err
}

type teachingOnlyStartError struct{}

func (teachingOnlyStartError) Error() string                 { return "Open the lesson to read its teachings." }
func (teachingOnlyStartError) ValidationIssuesPresent() bool { return true }
