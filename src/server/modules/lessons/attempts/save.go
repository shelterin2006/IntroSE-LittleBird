package attempts

import "context"

func (s *Service) SaveAnswer(ctx context.Context, ownerID, attemptID, questionID, selectedOptionID string) (Answer, error) {
	confirmed := Answer{}
	err := s.transactions.WithinTransaction(ctx, func(tx Transaction) error {
		attempt, err := s.ownedAttempt(ctx, tx, ownerID, attemptID, AttemptAccessSave)
		if err != nil {
			return err
		}
		if attempt.Manifest.Kind == AttemptTest {
			return ErrNotFound
		}
		if attempt.Status != StatusInProgress {
			return ErrConflict
		}
		questionFound, optionFound := false, false
		for _, group := range attempt.Manifest.Groups {
			for _, question := range group.Questions {
				if question.ID != questionID {
					continue
				}
				questionFound = true
				for _, option := range question.Options {
					if option.ID == selectedOptionID {
						optionFound = true
						break
					}
				}
			}
		}
		if !questionFound || !optionFound {
			return ErrNotFound
		}
		confirmed = Answer{QuestionID: questionID, SelectedOptionID: selectedOptionID}
		replaced := false
		for i := range attempt.Answers {
			if attempt.Answers[i].QuestionID == questionID {
				attempt.Answers[i] = confirmed
				replaced = true
				break
			}
		}
		if !replaced {
			attempt.Answers = append(attempt.Answers, confirmed)
		}
		return tx.PutAttempt(ctx, attempt)
	})
	return confirmed, err
}
