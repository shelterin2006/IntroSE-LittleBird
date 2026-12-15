package birdie

import (
	"context"
	"errors"
	"fmt"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/delivery"
)

type ReviewEvidence struct {
	ToeicPart     int
	Prompt        string
	Choices       []string
	Selected      string
	Correct       string
	Explanation   string
	Transcript    string
	Passage       string
	Images        [][]byte
	RequiresImage bool
	References    []string
}

type LearningContext struct {
	Review    *ReviewEvidence
	Knowledge []knowledgePassage `json:",omitempty"`
}

type ReviewReader interface {
	ResolveReview(ctx context.Context, actor string, resource Context) (ReviewEvidence, error)
	RecheckReview(ctx context.Context, actor string, resource Context) error
}

type ContextResolver struct {
	Review  ReviewReader
	sources *lessonSources
}

type lessonSources struct {
	lesson        func(context.Context, string, string) (attempts.Lesson, error)
	catalogue     func(context.Context, string, delivery.ListFilter) (delivery.LessonPage, error)
	review        func(context.Context, string, Context) (reviewSources, error)
	allowLesson   func(attempts.VersionRef) bool
	allowQuestion func(attempts.VersionRef) bool
}

func (s lessonSources) fromReview(ctx context.Context, actor string, resource Context) ([]knowledgePassage, error) {
	pinned, err := s.review(ctx, actor, resource)
	if err != nil {
		return nil, err
	}
	lesson, err := s.lesson(ctx, actor, pinned.lesson.ID)
	if errors.Is(err, attempts.ErrNotFound) || errors.Is(err, attempts.ErrMapLocked) {
		return pinned.passages, nil
	}
	if err != nil {
		return nil, ErrPolicyUnavailable
	}
	if lesson.VersionRef != pinned.lesson || !s.allowLesson(lesson.VersionRef) {
		return pinned.passages, nil
	}
	for _, teaching := range lesson.Teachings {
		if teaching.DisplayPhase == "after" || teaching.DisplayPhase == "both" {
			pinned.passages = appendKnowledge(pinned.passages,
				fmt.Sprintf("teaching:%s@%d", teaching.ID, lesson.Version), teaching.Title, teaching.Body)
		}
	}
	return pinned.passages, nil
}

func (s lessonSources) fromTeaching(ctx context.Context, actor, lessonID string) ([]knowledgePassage, error) {
	lesson, err := s.lesson(ctx, actor, lessonID)
	if errors.Is(err, attempts.ErrNotFound) || errors.Is(err, attempts.ErrMapLocked) {
		return nil, ErrContextNotFound
	}
	if err != nil {
		return nil, ErrPolicyUnavailable
	}
	return s.projectPublished(lesson), nil
}

func (s lessonSources) projectPublished(lesson attempts.Lesson) []knowledgePassage {
	public := delivery.ProjectLesson(lesson)
	var passages []knowledgePassage
	if s.allowLesson(lesson.VersionRef) {
		for _, teaching := range public.Teachings {
			passages = appendKnowledge(passages,
				fmt.Sprintf("teaching:%s@%d", teaching.ID, lesson.Version), teaching.Title, teaching.Body)
		}
		passages = appendKnowledge(passages, fmt.Sprintf("lesson:%s@%d", public.ID, public.Version), public.Title, public.Description)
	}
	for _, group := range public.Groups {
		for _, question := range group.Questions {
			ref := attempts.VersionRef{ID: question.ID, Version: question.Version}
			if question.Prompt != nil && s.allowQuestion != nil && s.allowQuestion(ref) {
				passages = appendKnowledge(passages,
					fmt.Sprintf("question:%s@%d:prompt", ref.ID, ref.Version), "Question prompt", *question.Prompt)
			}
		}
	}
	return passages
}

func (s lessonSources) fromMap(ctx context.Context, actor, message string) ([]knowledgePassage, error) {
	const pageSize = 32
	if s.catalogue == nil {
		return nil, ErrPolicyUnavailable
	}
	var best []knowledgePassage
	for page := 1; ; page++ {
		result, err := s.catalogue(ctx, actor, delivery.ListFilter{Page: page, PageSize: pageSize})
		if err != nil || ctx.Err() != nil {
			return nil, ErrPolicyUnavailable
		}
		for _, lesson := range result.Lessons {
			best = retrieveKnowledge(message, append(best, s.projectPublished(lesson)...))
		}
		if len(result.Lessons) < pageSize || page*pageSize >= result.Total {
			return best, nil
		}
	}
}

func (s lessonSources) retrieve(ctx context.Context, actor string, request ChatRequest) ([]knowledgePassage, error) {
	var candidates []knowledgePassage
	var err error
	switch request.Context.Type {
	case WorldMap:
		candidates, err = s.fromMap(ctx, actor, request.Message)
	case QuestionReview:
		candidates, err = s.fromReview(ctx, actor, request.Context)
	default:
		candidates, err = s.fromTeaching(ctx, actor, request.Context.ID)
	}
	if err != nil {
		return nil, err
	}
	passages := retrieveKnowledge(request.Message, candidates)
	if len(passages) == 0 {
		return nil, ErrInsufficientContext
	}
	return passages, nil
}

func (r ContextResolver) Resolve(ctx context.Context, actor string, request ChatRequest) (LearningContext, error) {
	if err := request.ValidateActionContext(); err != nil {
		return LearningContext{}, err
	}
	if request.Action == ExplainContent {
		return LearningContext{}, nil
	}
	if request.Action == ExplainWithSources {
		if r.sources == nil {
			return LearningContext{}, ErrContextDisabled
		}
		passages, err := r.sources.retrieve(ctx, actor, request)
		if err != nil {
			return LearningContext{}, err
		}
		return LearningContext{Knowledge: passages}, nil
	}
	if r.Review == nil {
		return LearningContext{}, ErrPolicyUnavailable
	}
	review, err := r.Review.ResolveReview(ctx, actor, request.Context)
	if err != nil {
		return LearningContext{}, err
	}
	return LearningContext{Review: &review}, nil
}
