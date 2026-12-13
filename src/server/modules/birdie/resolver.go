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

type PracticeContext struct {
	DailyStudyMinutes *int
	StartingStage     string
	Observations      []string
	Candidates        []LessonCandidate
}

type LessonCandidate struct {
	ID    string
	Title string
}

type LearningContext struct {
	Review    *ReviewEvidence
	Practice  *PracticeContext
	Knowledge []knowledgePassage `json:",omitempty"`
}

type ReviewReader interface {
	ResolveReview(ctx context.Context, actor string, resource Context) (ReviewEvidence, error)
	RecheckReview(ctx context.Context, actor string, resource Context) error
}

type PracticeReader interface {
	ResolvePractice(ctx context.Context, actor string, review *ReviewEvidence) (PracticeContext, error)
	RecheckCandidates(ctx context.Context, actor string, candidates []LessonCandidate) error
}

type ContextResolver struct {
	Review    ReviewReader
	Practice  PracticeReader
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
	var result LearningContext
	if request.Context.Type == QuestionReview {
		if r.Review == nil {
			return LearningContext{}, ErrPolicyUnavailable
		}
		review, err := r.Review.ResolveReview(ctx, actor, request.Context)
		if err != nil {
			return LearningContext{}, err
		}
		result.Review = &review
	}
	if request.Action == SuggestPractice {
		if r.Practice == nil {
			return LearningContext{}, ErrPolicyUnavailable
		}
		practice, err := r.Practice.ResolvePractice(ctx, actor, result.Review)
		if err != nil {
			return LearningContext{}, err
		}
		result.Practice = &practice
	}
	return result, nil
}
