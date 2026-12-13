package birdie

import "context"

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
	Review    ReviewReader
	knowledge *knowledgeBase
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
