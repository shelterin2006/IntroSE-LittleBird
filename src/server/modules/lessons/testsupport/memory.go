package testsupport

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"littlebird/server/modules/lessons/attempts"
	lessoncontent "littlebird/server/modules/lessons/content"
	"littlebird/server/modules/lessons/delivery"
)

type Memory struct {
	mu    sync.Mutex
	state memoryState
	ids   attempts.IDGenerator
	clock attempts.Clock
}

type memoryState struct {
	lessons     map[string]attempts.Lesson
	attempts    map[string]attempts.Attempt
	results     map[string]attempts.Result
	awards      map[[2]string]int
	diagnostics map[string]attempts.DiagnosticResult
}

func NewMemory(lessons []attempts.Lesson, ids attempts.IDGenerator, clock attempts.Clock) *Memory {
	state := newMemoryState()
	for _, lesson := range lessons {
		state.lessons[lesson.ID] = cloneLesson(lesson)
	}
	return &Memory{state: state, ids: ids, clock: clock}
}

func newMemoryState() memoryState {
	return memoryState{
		lessons: map[string]attempts.Lesson{}, attempts: map[string]attempts.Attempt{},
		results: map[string]attempts.Result{}, diagnostics: map[string]attempts.DiagnosticResult{},
		awards: map[[2]string]int{},
	}
}

func (m *Memory) NewID() string {
	if m.ids == nil {
		panic("testsupport.Memory has no ID generator")
	}
	return m.ids.NewID()
}

func (m *Memory) Now() time.Time {
	if m.clock == nil {
		panic("testsupport.Memory has no clock")
	}
	return m.clock.Now().UTC()
}

// WithinTransaction serializes mutations and commits a defensive copy only on success.
func (m *Memory) WithinTransaction(ctx context.Context, fn func(attempts.Transaction) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	working := cloneState(m.state)
	if err := fn((*memoryTx)(&working)); err != nil {
		return err
	}
	m.state = working
	return nil
}

func (m *Memory) ListPublished(ctx context.Context, ownerID string, filter delivery.ListFilter) (delivery.LessonPage, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return delivery.LessonPage{}, err
	}
	items := []attempts.Lesson{}
	for _, lesson := range m.state.lessons {
		if lesson.Published && (filter.ToeicPart == 0 || lessonHasPart(lesson, filter.ToeicPart)) {
			items = append(items, cloneLesson(lesson))
		}
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].CreatedAt.Equal(items[j].CreatedAt) {
			return items[i].ID < items[j].ID
		}
		return items[i].CreatedAt.Before(items[j].CreatedAt)
	})
	total := len(items)
	page, size := filter.Page, filter.PageSize
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}
	start := (page - 1) * size
	if start >= total {
		return delivery.LessonPage{Lessons: []attempts.Lesson{}, Total: total}, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return delivery.LessonPage{Lessons: items[start:end], Total: total}, nil
}

func (m *Memory) PublishedLesson(ctx context.Context, lessonID string) (attempts.Lesson, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return attempts.Lesson{}, err
	}
	lesson, ok := m.state.lessons[lessonID]
	if !ok || !lesson.Published {
		return attempts.Lesson{}, attempts.ErrNotFound
	}
	return cloneLesson(lesson), nil
}

// ReplaceLesson is a test-only source mutation used to prove existing manifests are snapshots.
func (m *Memory) ReplaceLesson(lesson attempts.Lesson) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.state.lessons[lesson.ID] = cloneLesson(lesson)
}

type memoryTx memoryState

// Memory lessons have no map placement; map policy is exercised by the SQL
// integration tests and by the dedicated world policy tests.
func (tx *memoryTx) AuthorizeLessonStart(context.Context, string, string) error { return nil }

func (tx *memoryTx) AuthorizedLessonForStart(ctx context.Context, _, lessonID string) (attempts.Lesson, error) {
	return tx.LessonForStart(ctx, lessonID)
}

func (m *Memory) AuthorizeLesson(context.Context, string, string) error { return nil }

func (m *Memory) PublishedLessonForOwner(ctx context.Context, _, lessonID string) (attempts.Lesson, error) {
	return m.PublishedLesson(ctx, lessonID)
}

func (tx *memoryTx) PracticeLessonForStart(context.Context, string, string, string) (attempts.Lesson, error) {
	return attempts.Lesson{}, attempts.ErrNotFound
}

func (tx *memoryTx) LessonForStart(ctx context.Context, lessonID string) (attempts.Lesson, error) {
	if err := ctx.Err(); err != nil {
		return attempts.Lesson{}, err
	}
	lesson, ok := tx.lessons[lessonID]
	if !ok || !lesson.Published {
		return attempts.Lesson{}, attempts.ErrNotFound
	}
	if lesson.IsTeachingOnly() {
		return cloneLesson(lesson), nil
	}
	if err := lessoncontent.ValidateLesson(lesson); err != nil {
		return attempts.Lesson{}, err
	}
	return cloneLesson(lesson), nil
}

func (tx *memoryTx) AuthorizePreparedLesson(ctx context.Context, _ string, _ string, placementID string) error {
	if placementID != "" {
		return attempts.ErrNotFound
	}
	return ctx.Err()
}

func (tx *memoryTx) Attempt(ctx context.Context, attemptID string) (attempts.Attempt, error) {
	if err := ctx.Err(); err != nil {
		return attempts.Attempt{}, err
	}
	attempt, ok := tx.attempts[attemptID]
	if !ok {
		return attempts.Attempt{}, attempts.ErrNotFound
	}
	return cloneAttempt(attempt), nil
}

func (tx *memoryTx) PutAttempt(ctx context.Context, attempt attempts.Attempt) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if attempt.ID == "" {
		return fmt.Errorf("attempt id is required")
	}
	tx.attempts[attempt.ID] = cloneAttempt(attempt)
	return nil
}

func (tx *memoryTx) Result(ctx context.Context, attemptID string) (attempts.Result, error) {
	if err := ctx.Err(); err != nil {
		return attempts.Result{}, err
	}
	result, ok := tx.results[attemptID]
	if !ok {
		return attempts.Result{}, attempts.ErrNotFound
	}
	return cloneResult(result), nil
}

func (tx *memoryTx) PutResult(ctx context.Context, result attempts.Result) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if result.AttemptID == "" {
		return fmt.Errorf("result attempt id is required")
	}
	if _, exists := tx.results[result.AttemptID]; exists {
		return attempts.ErrConflict
	}
	tx.results[result.AttemptID] = cloneResult(result)
	return nil
}

func (tx *memoryTx) PutDiagnosticResult(ctx context.Context, result attempts.DiagnosticResult) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if result.AttemptID == "" {
		return fmt.Errorf("diagnostic result attempt id is required")
	}
	if _, exists := tx.diagnostics[result.AttemptID]; exists {
		return attempts.ErrConflict
	}
	copy := result
	copy.WeakSkills = append([]attempts.Skill(nil), result.WeakSkills...)
	tx.diagnostics[result.AttemptID] = copy
	return nil
}

func (tx *memoryTx) AwardLessonCompletion(ctx context.Context, attemptID string, amount int) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	attempt := tx.attempts[attemptID]
	if _, ok := tx.results[attemptID]; !ok || attempt.Status != attempts.StatusSubmitted || attempt.Manifest.Kind != attempts.AttemptLesson {
		return attempts.ErrConflict
	}
	key := [2]string{attempt.OwnerID, attempt.Manifest.Target.ID}
	if _, exists := tx.awards[key]; !exists {
		tx.awards[key] = amount
	}
	return nil
}

func lessonHasPart(lesson attempts.Lesson, part int) bool {
	for _, group := range lesson.Groups {
		if group.ToeicPart == part {
			return true
		}
	}
	return false
}

func cloneState(source memoryState) memoryState {
	copy := newMemoryState()
	for id, lesson := range source.lessons {
		copy.lessons[id] = cloneLesson(lesson)
	}
	for id, attempt := range source.attempts {
		copy.attempts[id] = cloneAttempt(attempt)
	}
	for id, result := range source.results {
		copy.results[id] = cloneResult(result)
	}
	for key, amount := range source.awards {
		copy.awards[key] = amount
	}
	for id, diagnostic := range source.diagnostics {
		d := diagnostic
		d.WeakSkills = append([]attempts.Skill(nil), diagnostic.WeakSkills...)
		copy.diagnostics[id] = d
	}
	return copy
}

func cloneAttempt(source attempts.Attempt) attempts.Attempt {
	copy := source
	copy.Manifest.Groups = make([]attempts.Group, len(source.Manifest.Groups))
	for i, group := range source.Manifest.Groups {
		lesson := cloneLesson(attempts.Lesson{Groups: []attempts.Group{group}})
		copy.Manifest.Groups[i] = lesson.Groups[0]
	}
	copy.Answers = append([]attempts.Answer(nil), source.Answers...)
	if source.SubmittedAt != nil {
		value := *source.SubmittedAt
		copy.SubmittedAt = &value
	}
	if source.Result != nil {
		value := cloneResult(*source.Result)
		copy.Result = &value
	}
	return copy
}

func cloneResult(source attempts.Result) attempts.Result {
	copy := source
	copy.SkillResults = append([]attempts.CategoryResult(nil), source.SkillResults...)
	copy.PartResults = append([]attempts.CategoryResult(nil), source.PartResults...)
	copy.Feedback = append([]attempts.ItemFeedback(nil), source.Feedback...)
	for i := range copy.Feedback {
		copy.Feedback[i].ReviewResourceRefs = append([]attempts.VersionRef(nil), source.Feedback[i].ReviewResourceRefs...)
		if source.Feedback[i].SelectedOptionID != nil {
			value := *source.Feedback[i].SelectedOptionID
			copy.Feedback[i].SelectedOptionID = &value
		}
	}
	if source.PracticeScoreEstimate != nil {
		value := *source.PracticeScoreEstimate
		value.Skills = append([]attempts.SkillEstimate(nil), source.PracticeScoreEstimate.Skills...)
		for i := range value.Skills {
			if source.PracticeScoreEstimate.Skills[i].Raw100 != nil {
				raw := *source.PracticeScoreEstimate.Skills[i].Raw100
				value.Skills[i].Raw100 = &raw
			}
			if source.PracticeScoreEstimate.Skills[i].EstimatedScore != nil {
				score := *source.PracticeScoreEstimate.Skills[i].EstimatedScore
				value.Skills[i].EstimatedScore = &score
			}
		}
		if source.PracticeScoreEstimate.EstimatedTotalScore != nil {
			total := *source.PracticeScoreEstimate.EstimatedTotalScore
			value.EstimatedTotalScore = &total
		}
		copy.PracticeScoreEstimate = &value
	}
	return copy
}

type SequenceIDs struct {
	mu     sync.Mutex
	Prefix string
	Next   int
}

func (s *SequenceIDs) NewID() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Next++
	return fmt.Sprintf("%s-%d", s.Prefix, s.Next)
}

type FixedClock struct{ Value time.Time }

func (c FixedClock) Now() time.Time { return c.Value }
