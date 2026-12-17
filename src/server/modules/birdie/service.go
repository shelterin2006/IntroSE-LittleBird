package birdie

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"time"
)

var (
	ErrPolicyUnavailable   = errors.New("POLICY_UNAVAILABLE")
	ErrAIUnavailable       = errors.New("AI_UNAVAILABLE")
	ErrInsufficientContext = errors.New("INSUFFICIENT_CONTEXT")
	ErrContextNotFound     = errors.New("CONTEXT_NOT_FOUND")
	ErrAssessmentActive    = errors.New("ASSESSMENT_ACTIVE")
)

type Generator interface {
	Prepare(string, ChatRequest, LearningContext, int) (PreparedPrompt, error)
	Generate(context.Context, PreparedPrompt, func(error)) (ModelResult, error)
}

type FallbackSend func(context.Context, string, ChatRequest, LearningContext, func(context.Context, func(error)) (ModelResult, error)) (ModelResult, error)

type Service struct {
	Resolver  ContextResolver
	Generator Generator
	Quota     *Quota
	// DispatchFallback rechecks access to stored evidence before the fallback write.
	DispatchFallback FallbackSend
	ImageTokenCost   int
	HasActiveMock    func(context.Context, string) (bool, error)
}

func (s Service) checkAssessment(ctx context.Context, actor string) error {
	if s.HasActiveMock == nil {
		return nil
	}
	active, err := s.HasActiveMock(ctx, actor)
	if err != nil {
		return ErrPolicyUnavailable
	}
	if active {
		return ErrAssessmentActive
	}
	return nil
}

func (s Service) Chat(ctx context.Context, actor string, request ChatRequest) (ChatResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, TotalTimeout)
	defer cancel()
	if actor == "" || ctx.Err() != nil {
		return ChatResponse{}, ErrPolicyUnavailable
	}
	if err := request.ValidateActionContext(); err != nil {
		return ChatResponse{}, err
	}
	if err := validatePrompt(request); err != nil {
		return ChatResponse{}, err
	}
	if s.Generator == nil || s.Quota == nil {
		return ChatResponse{}, ErrAIUnavailable
	}
	if err := s.checkAssessment(ctx, actor); err != nil {
		return ChatResponse{}, err
	}
	visualReview := false
	if request.Action == ExplainWithSources && request.Context.Type == QuestionReview && s.Resolver.sources != nil {
		if reader, ok := s.Resolver.Review.(interface {
			NeedsVisualReview(context.Context, string, Context) (bool, error)
		}); ok {
			needsImage, err := reader.NeedsVisualReview(ctx, actor, request.Context)
			if err != nil {
				return ChatResponse{}, err
			}
			if needsImage {
				visualReview = true
				request.Action = ExplainMistake
			}
		}
	}
	if request.Action == ExplainWithSources {
		if agent, ok := s.Generator.(AgentGenerator); ok {
			answer, err := s.chatAgentic(ctx, actor, request, agent)
			if err != nil {
				return ChatResponse{}, err
			}
			if err := s.checkAssessment(ctx, actor); err != nil {
				return ChatResponse{}, err
			}
			return answer, nil
		}
	}
	learning, err := s.Resolver.Resolve(ctx, actor, request)
	if err != nil {
		return ChatResponse{}, err
	}
	if visualReview {
		// The RAG review surface does not share the learner's selected answer.
		learning.Review.Selected = ""
	}
	deadline, _ := ctx.Deadline()
	providerDeadline := deadline.Add(-ResponseBudget)
	provider, cancelProvider := context.WithDeadline(ctx, providerDeadline)
	defer cancelProvider()
	requiresImage := learning.Review != nil && learning.Review.RequiresImage
	firstModel, retryModel := PrimaryModel, FallbackModel
	if learning.Review != nil && (requiresImage || len(learning.Review.Images) > 0) {
		firstModel, retryModel = FallbackModel, PrimaryModel
	}
	primaryDeadline := time.Now().Add(PrimaryTimeout)
	if requiresImage {
		// Image-essential reviews cannot fall back to text, so use the remaining provider budget.
		primaryDeadline = providerDeadline
	}
	primary, cancelPrimary := context.WithDeadline(provider, primaryDeadline)
	result, err := s.generate(primary, actor, firstModel, request, learning, false)
	cancelPrimary()
	if eligibleFallback(err) && provider.Err() == nil && s.DispatchFallback != nil && !requiresImage {
		if err := s.recheck(provider, actor, request, learning); err != nil {
			return ChatResponse{}, err
		}
		result, err = s.generate(provider, actor, retryModel, request, learning, true)
	}
	cancelProvider()
	if err != nil {
		return ChatResponse{}, mapServiceError(err)
	}
	if err := s.recheck(ctx, actor, request, learning); err != nil {
		return ChatResponse{}, err
	}
	if ctx.Err() != nil {
		return ChatResponse{}, ErrPolicyUnavailable
	}
	if err := s.checkAssessment(ctx, actor); err != nil {
		return ChatResponse{}, err
	}
	if visualReview {
		result.Mode = ResponseModeRAG
		result.EvidenceRefs = []string{learning.Review.References[0]}
		result.Sources = []KnowledgeSource{{ID: result.EvidenceRefs[0], Title: "Pinned submitted question"}}
	}
	return result, nil
}

func mapServiceError(err error) error {
	var failure ProviderFailure
	if errors.As(err, &failure) {
		slog.Info("birdie provider request failed", "reason", string(failure))
		if failure == ProviderRateLimit || failure == ProviderModelLimit || failure == ProviderInvalidCredentials {
			return failure
		}
	} else if errors.Is(err, ErrRateLimited) || errors.Is(err, ErrLearnerTokenLimit) || errors.Is(err, ErrProviderCooldown) || errors.Is(err, ErrQuotaStorage) {
		slog.Info("birdie quota denied", "reason", err.Error())
	}
	if errors.As(err, &failure) || errors.Is(err, ErrInvalidConfiguration) || errors.Is(err, ErrInvalidCandidate) {
		return ErrAIUnavailable
	}
	return err
}

func (s Service) generate(ctx context.Context, actor, model string, request ChatRequest, learning LearningContext, fallback bool) (ChatResponse, error) {
	prompt, err := s.Generator.Prepare(model, request, learning, s.ImageTokenCost)
	if err != nil {
		return ChatResponse{}, err
	}
	if ctx.Err() != nil {
		return ChatResponse{}, ProviderDeadline
	}
	if err := s.checkAssessment(ctx, actor); err != nil {
		return ChatResponse{}, err
	}
	reservation, err := s.Quota.reserve(ctx, actor, model, prompt.inputTokens, prompt.request.MaxTokens)
	if err != nil {
		return ChatResponse{}, err
	}
	prompt.request.MaxTokens = reservation.outputTokens
	var result ModelResult
	if fallback {
		result, err = s.DispatchFallback(ctx, actor, request, learning, func(sendCtx context.Context, wrote func(error)) (ModelResult, error) {
			return s.Generator.Generate(sendCtx, prompt, wrote)
		})
	} else {
		result, err = s.Generator.Generate(ctx, prompt, nil)
	}
	accounting, cancel := context.WithTimeout(context.WithoutCancel(ctx), ResponseBudget)
	defer cancel()
	if result.Cooldown > 0 {
		scope := ""
		if errors.Is(err, ProviderModelLimit) {
			scope = model
		}
		if storeErr := s.Quota.storeCooldown(accounting, scope, time.Now().Add(result.Cooldown)); storeErr != nil {
			return ChatResponse{}, storeErr
		}
	}
	if storeErr := s.Quota.reconcile(accounting, reservation, result); storeErr != nil {
		return ChatResponse{}, storeErr
	}
	if err != nil {
		return ChatResponse{}, err
	}
	if ctx.Err() != nil {
		return ChatResponse{}, ProviderDeadline
	}
	answer, err := ValidateCandidate(result.Content, request.Action, referenceAllowlist(learning))
	if err != nil {
		return ChatResponse{}, err
	}
	for _, ref := range answer.EvidenceRefs {
		for _, passage := range learning.Knowledge {
			if passage.ID == ref {
				answer.Sources = append(answer.Sources, passage.KnowledgeSource)
				break
			}
		}
	}
	return answer, nil
}

func (s Service) recheck(ctx context.Context, actor string, request ChatRequest, learning LearningContext) error {
	if request.Action == ExplainWithSources {
		current, err := s.Resolver.Resolve(ctx, actor, request)
		if err != nil {
			return err
		}
		if !slices.Equal(current.Knowledge, learning.Knowledge) {
			return ErrInsufficientContext
		}
		return nil
	}
	if learning.Review != nil {
		if err := s.Resolver.Review.RecheckReview(ctx, actor, request.Context); err != nil {
			return err
		}
	}
	return nil
}

func eligibleFallback(err error) bool {
	return errors.Is(err, ProviderDeadline) || errors.Is(err, ProviderModelLimit) ||
		errors.Is(err, ProviderInvalidOutput) || errors.Is(err, ErrInvalidCandidate)
}

func referenceAllowlist(learning LearningContext) AllowedReferences {
	allowed := AllowedReferences{Evidence: map[string]struct{}{}}
	for _, passage := range learning.Knowledge {
		allowed.Evidence[passage.ID] = struct{}{}
	}
	if learning.Review != nil {
		for _, ref := range learning.Review.References {
			allowed.Evidence[ref] = struct{}{}
		}
	}
	return allowed
}
