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
	var created Attempt
	err := s.transactions.WithinTransaction(ctx, func(tx Transaction) error {
		lesson, err := tx.LessonForStart(ctx, lessonID)
		if err != nil {
			return err
		}
		created = Attempt{
			ID: s.ids.NewID(), OwnerID: ownerID, Status: StatusInProgress, StartedAt: s.clock.Now().UTC(),
			Manifest: Manifest{Kind: AttemptLesson, Target: lesson.VersionRef, PlaybackPolicy: PlaybackUnlimited, Groups: lesson.Groups},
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
