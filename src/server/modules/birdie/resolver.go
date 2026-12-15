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
	lesson      func(context.Context, string, string) (attempts.Lesson, error)
	review      func(context.Context, string, Context) (reviewSources, error)
	allowLesson func(attempts.VersionRef) bool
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
	public := delivery.ProjectLesson(lesson)
	if len(public.Teachings) == 0 {
		return nil, ErrInvalidContext
	}
	if !s.allowLesson(lesson.VersionRef) {
		return nil, ErrInsufficientContext
	}
	var passages []knowledgePassage
	for _, teaching := range public.Teachings {
		passages = appendKnowledge(passages,
			fmt.Sprintf("teaching:%s@%d", teaching.ID, lesson.Version), teaching.Title, teaching.Body)
	}
	passages = appendKnowledge(passages, fmt.Sprintf("lesson:%s@%d", public.ID, public.Version), public.Title, public.Description)
	return passages, nil
}

func (s lessonSources) retrieve(ctx context.Context, actor string, request ChatRequest) ([]knowledgePassage, error) {
	var candidates []knowledgePassage
	var err error
	if request.Context.Type == QuestionReview {
		candidates, err = s.fromReview(ctx, actor, request.Context)
	} else {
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
