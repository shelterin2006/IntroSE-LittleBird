package attempts

import (
	"context"
	"errors"
	"slices"
	"sort"
	"strings"
	"time"
)

const AttemptTest AttemptKind = "test"
const mockPolicyVersion = "form-lookup-v1"
const MockMaxSeconds = 86400
const MockRequiredLevel = LevelNightCityLegend

var (
	errMockActive = errors.New("another mock is active")
	errMockLocked = errors.New("timed mock tests require level 10")
)

type mockLevelReader interface {
	LearnerExperience(ctx context.Context, owner string) (int, error)
}

type MockPolicy struct {
	LimitSeconds       int             `json:"limitSeconds"`
	AnswerGraceSeconds int             `json:"answerGraceSeconds"`
	ScoringVersion     string          `json:"scoringVersion"`
	Scores             map[Skill][]int `json:"scores,omitempty"`
}

type MockForm struct {
	ID            string     `json:"id"`
	Title         string     `json:"title"`
	Scope         string     `json:"scope"`
	Parts         []int      `json:"parts"`
	QuestionCount int        `json:"questionCount"`
	LimitSeconds  int        `json:"limitSeconds"`
	Manifest      Manifest   `json:"-"`
	Policy        MockPolicy `json:"-"`
}

type MockTiming struct {
	Deadline time.Time
	Policy   MockPolicy
	Position int
}
type MockRef struct {
	ID     string `json:"id"`
	FormID string `json:"formId"`
}
type MockScores struct {
	Status    string `json:"status"`
	Listening *int   `json:"listening,omitempty"`
	Reading   *int   `json:"reading,omitempty"`
	Total     *int   `json:"total,omitempty"`
	Version   string `json:"policyVersion"`
	Full      bool   `json:"qualifiesFullMock"`
}

type mockTx interface {
	Transaction
	MockForms(context.Context, string) ([]MockForm, error)
	MockFormInfo(context.Context, string) (MockForm, error)
	LockMockOwner(context.Context, string) error
	ActiveMock(context.Context, string) (*MockRef, error)
	DueMocks(context.Context, int) ([]string, error)
	MockTime(context.Context) (time.Time, error)
	MockTiming(context.Context, string) (MockTiming, error)
	InsertMockTiming(context.Context, string, string, MockTiming) error
	SaveMockPosition(context.Context, string, int) error
	SaveMockAnswer(context.Context, string, Answer) error
	FinishMock(context.Context, string, time.Time, MockScores) error
	MockScores(context.Context, string) (MockScores, error)
}

type MockEstimateFunc func(Result, Manifest, MockPolicy) PracticeScoreEstimate

func WithMockEstimator(f MockEstimateFunc) ServiceOption {
	return func(s *Service) { s.mockEstimate = f }
}

func (s *Service) mockTransaction(ctx context.Context, fn func(mockTx) error) error {
	return s.transactions.WithinTransaction(ctx, func(tx Transaction) error {
		m, ok := tx.(mockTx)
		if !ok {
			return ErrUnavailable
		}
		return fn(m)
	})
}

// ValidateMockForm computes the lobby projection from the exact frozen item order.
func ValidateMockForm(f *MockForm) bool {
	if f.Policy.LimitSeconds < 1 || f.Policy.LimitSeconds > MockMaxSeconds || f.Manifest.Kind != AttemptTest {
		return false
	}
	parts := map[int]bool{}
	ids := map[string]bool{}
	groups := map[string]bool{}
	groupPositions := map[int]bool{}
	listening := 0
	f.QuestionCount = 0
	f.Parts = nil
	for _, g := range f.Manifest.Groups {
		if !preparedUUID(g.ID) || g.Version < 1 || g.Position < 1 || groupPositions[g.Position] || groups[g.ID] || len(g.Questions) == 0 {
			return false
		}
		groups[g.ID] = true
		groupPositions[g.Position] = true
		questionPositions := map[int]bool{}
		for _, q := range g.Questions {
			if !preparedUUID(q.ID) || q.Version < 1 || q.Position < 1 || questionPositions[q.Position] || ids[q.ID] || q.GroupID != g.ID || q.ToeicPart != g.ToeicPart || q.ToeicPart < 1 || q.ToeicPart > 7 {
				return false
			}
			if q.ToeicPart <= 4 {
				if q.Skill != SkillListening {
					return false
				}
				listening++
			} else if q.Skill != SkillReading {
				return false
			}
			opts := map[string]bool{}
			for _, o := range q.Options {
				if !preparedUUID(o.ID) || opts[o.ID] {
					return false
				}
				opts[o.ID] = true
			}
			if !opts[q.CorrectOptionID] {
				return false
			}
			questionPositions[q.Position] = true
			parts[q.ToeicPart] = true
			ids[q.ID] = true
			f.QuestionCount++
		}
	}
	for p := range parts {
		f.Parts = append(f.Parts, p)
	}
	sort.Ints(f.Parts)
	f.LimitSeconds = f.Policy.LimitSeconds
	switch f.Scope {
	case "mock_full":
		return f.QuestionCount == 200 && listening == 100 && len(parts) == 7
	case "mock_partial":
		return f.QuestionCount > 0 && f.QuestionCount < 200
	}
	return false
}

func mockUnanswered(a Attempt) []int {
	saved := map[string]bool{}
	for _, v := range a.Answers {
		saved[v.QuestionID] = true
	}
	out := []int{}
	n := 0
	for _, g := range a.Manifest.Groups {
		for _, q := range g.Questions {
			n++
			if !saved[q.ID] {
				out = append(out, n)
			}
		}
	}
	return out
}

func mockScores(estimate PracticeScoreEstimate, version string, full bool) MockScores {
	if version == "" || len(version) > 100 || strings.TrimSpace(version) != version {
		version = mockPolicyVersion
	}
	out := MockScores{Status: "unavailable", Version: version}
	if estimate.Status != "available" || estimate.EstimatedTotalScore == nil {
		return out
	}
	var l, r *int
	for _, v := range estimate.Skills {
		if v.Status != "available" || v.Extrapolated || v.EstimatedScore == nil || *v.EstimatedScore < 5 || *v.EstimatedScore > 495 {
			continue
		}
		switch v.Skill {
		case SkillListening:
			l = v.EstimatedScore
		case SkillReading:
			r = v.EstimatedScore
		}
	}
	if l != nil && r != nil && *l+*r == *estimate.EstimatedTotalScore {
		out.Status, out.Listening, out.Reading, out.Total, out.Full = "available", l, r, estimate.EstimatedTotalScore, full
	}
	return out
}

func (s *Service) finishMock(ctx context.Context, tx mockTx, a *Attempt, t MockTiming, f MockForm, now time.Time) error {
	if a.Status == StatusSubmitted {
		return nil
	}
	if s.grade == nil {
		return ErrUnavailable
	}
	result, err := s.grade(a.ID, a.Manifest, a.Answers)
	if err != nil {
		return err
	}
	var estimate PracticeScoreEstimate
	if s.mockEstimate != nil {
		estimate = s.mockEstimate(result, a.Manifest, t.Policy)
	}
	if err = tx.PutResult(ctx, result); err != nil {
		return err
	}
	if err = tx.FinishMock(ctx, a.ID, now, mockScores(estimate, t.Policy.ScoringVersion, f.Scope == "mock_full")); err != nil {
		return err
	}
	a.Status, a.SubmittedAt = StatusSubmitted, &now
	return nil
}

func mockExpired(now, deadline time.Time) bool { return !now.Before(deadline) }

type mockAction struct {
	answer     *Answer
	position   *int
	submit     bool
	expiry     bool
	unanswered []int
	result     bool
}
type mockState struct {
	attempt Attempt
	timing  MockTiming
	now     time.Time
	form    MockForm
	grade   Result
	scores  MockScores
	warning []int
}

func (s *Service) mockState(ctx context.Context, tx mockTx, owner, id string, action mockAction) (mockState, error) {
	var out mockState
	a, err := tx.Attempt(ctx, id)
	if err != nil {
		return out, err
	}
	if a.Manifest.Kind != AttemptTest || (owner != "" && a.OwnerID != owner) {
		return out, ErrNotFound
	}
	t, err := tx.MockTiming(ctx, id)
	if err != nil {
		return out, err
	}
	f, err := tx.MockFormInfo(ctx, a.Manifest.Target.ID)
	if err != nil {
		return out, err
	}
	f.Manifest = a.Manifest
	f.Policy = t.Policy
	if !ValidateMockForm(&f) {
		return out, ErrUnavailable
	}
	now, err := tx.MockTime(ctx)
	if err != nil {
		return out, err
	}
	out = mockState{attempt: a, timing: t, now: now, form: f}
	if action.result {
		if a.Status != StatusSubmitted {
			return out, ErrConflict
		}
		out.grade, err = tx.Result(ctx, id)
		if err != nil {
			return out, err
		}
		out.scores, err = tx.MockScores(ctx, id)
		return out, err
	}
	if a.Status != StatusInProgress {
		return out, nil
	}
	if mockExpired(now, t.Deadline) {
		return out, s.finishMock(ctx, tx, &out.attempt, t, f, now)
	}
	if action.expiry {
		return out, nil
	}
	if action.submit {
		missing := mockUnanswered(a)
		if !slices.Equal(missing, action.unanswered) {
			out.warning = missing
			return out, nil
		}
		return out, s.finishMock(ctx, tx, &out.attempt, t, f, now)
	}
	if action.position != nil && (*action.position < 0 || *action.position >= f.QuestionCount) {
		return out, ErrNotFound
	}
	if action.answer != nil {
		valid := false
		for _, g := range a.Manifest.Groups {
			for _, q := range g.Questions {
				if q.ID == action.answer.QuestionID {
					valid = slices.ContainsFunc(q.Options, func(o Option) bool { return o.ID == action.answer.SelectedOptionID })
				}
			}
		}
		if !valid {
			return out, ErrNotFound
		}
		if err := tx.SaveMockAnswer(ctx, id, *action.answer); err != nil {
			return out, err
		}
		n := slices.IndexFunc(out.attempt.Answers, func(a Answer) bool { return a.QuestionID == action.answer.QuestionID })
		if n < 0 {
			out.attempt.Answers = append(out.attempt.Answers, *action.answer)
		} else {
			out.attempt.Answers[n] = *action.answer
		}
	}
	if action.position != nil {
		out.timing.Position = *action.position
		err = tx.SaveMockPosition(ctx, id, *action.position)
	}
	return out, err
}

func (s *Service) ExpireMocks(ctx context.Context) error {
	var ids []string
	err := s.mockTransaction(ctx, func(tx mockTx) error { var e error; ids, e = tx.DueMocks(ctx, 32); return e })
	if err != nil {
		return err
	}
	for _, id := range ids {
		err = errors.Join(err, s.mockTransaction(ctx, func(tx mockTx) error { _, e := s.mockState(ctx, tx, "", id, mockAction{expiry: true}); return e }))
	}
	return err
}
