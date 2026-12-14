package birdie

import (
	"context"
	"errors"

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
	Review       ReviewReader
	knowledge    *knowledgeBase
	sourceLesson func(context.Context, string, string) (attempts.Lesson, error)
	sourceReview func(context.Context, string, Context) error
}

func (r ContextResolver) checkSourceContext(ctx context.Context, actor string, resource Context) error {
	if resource.Type == QuestionReview {
		if r.sourceReview == nil {
			return ErrPolicyUnavailable
		}
		return r.sourceReview(ctx, actor, resource)
	}
	if r.sourceLesson == nil {
		return ErrPolicyUnavailable
	}
	lesson, err := r.sourceLesson(ctx, actor, resource.ID)
	if errors.Is(err, attempts.ErrNotFound) || errors.Is(err, attempts.ErrMapLocked) {
		return ErrContextNotFound
	}
	if err != nil {
		return ErrPolicyUnavailable
	}
	if len(delivery.ProjectLesson(lesson).Teachings) == 0 {
		return ErrInvalidContext
	}
	return nil
}

func (r ContextResolver) Resolve(ctx context.Context, actor string, request ChatRequest) (LearningContext, error) {
	if err := request.ValidateActionContext(); err != nil {
		return LearningContext{}, err
	}
	if request.Action == ExplainContent {
		return LearningContext{}, nil
	}
	if request.Action == ExplainWithSources {
		if r.knowledge == nil {
			return LearningContext{}, ErrContextDisabled
		}
		if err := r.checkSourceContext(ctx, actor, request.Context); err != nil {
			return LearningContext{}, err
		}
		passages := r.knowledge.retrieve(request.Message)
		if len(passages) == 0 {
			return LearningContext{}, ErrInsufficientContext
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
