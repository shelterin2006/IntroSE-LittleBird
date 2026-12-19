package birdie

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"time"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/shared/auth"
)

var (
	ErrPolicyUnavailable   = errors.New("POLICY_UNAVAILABLE")
	ErrAssessmentActive    = errors.New("ASSESSMENT_ACTIVE")
	ErrAIUnavailable       = errors.New("AI_UNAVAILABLE")
	ErrInsufficientContext = errors.New("INSUFFICIENT_CONTEXT")
	ErrContextNotFound     = errors.New("CONTEXT_NOT_FOUND")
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
	// ActiveAssessment reports whether the learner currently has an active in-progress
	// timed mock attempt that blocks Birdie access.
	ActiveAssessment func(ctx context.Context, actor string) (bool, error)
	// DispatchFallback rechecks access to stored evidence before the fallback write.
	DispatchFallback FallbackSend
	ImageTokenCost   int
}

func (s Service) checkAssessmentPolicy(ctx context.Context, actor string) error {
	if s.ActiveAssessment == nil {
		return nil
	}
	active, err := s.ActiveAssessment(ctx, actor)
	if err != nil {
		return ErrPolicyUnavailable
	}
	if active {
		return ErrAssessmentActive
	}
	return nil
}

// ExplainMockQuestion generates a concise TOEIC explanation for a submitted
// mock exam question using only non-personal question content.
func (s Service) ExplainMockQuestion(ctx context.Context, input attempts.MockBirdieInput) (string, error) {
	actor := "mock-review"
	if p, ok := auth.FromContext(ctx); ok && p.UserID != "" {
		actor = p.UserID
	}
	parts := []string{"Explain why the correct answer is right for this TOEIC question:"}
	if prompt := strings.TrimSpace(input.Prompt); prompt != "" {
		parts = append(parts, "Question: "+prompt)
	}
	if correct := strings.TrimSpace(input.CorrectAnswer); correct != "" {
		parts = append(parts, "Correct answer: "+correct)
	}
	if existing := strings.TrimSpace(input.Explanation); existing != "" {
		parts = append(parts, "Reference note: "+existing)
	}
	message := strings.Join(parts, "\n")
	if runes := []rune(message); len(runes) > MaxMessageRunes {
		message = string(runes[:MaxMessageRunes])
	}
	resp, err := s.Chat(ctx, actor, ChatRequest{
		Action:  ExplainContent,
		Context: Context{Type: FreeChat},
		Message: message,
	})
	if err != nil {
		return "", err
	}
	answer := strings.TrimSpace(resp.Answer)
	if takeaway := strings.TrimSpace(resp.KeyTakeaway); takeaway != "" && !strings.Contains(answer, takeaway) {
		answer += "\n\n" + takeaway
	}
	return answer, nil
}

func (s Service) Chat(ctx context.Context, actor string, request ChatRequest) (ChatResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, TotalTimeout)
	defer cancel()
	if actor == "" || ctx.Err() != nil {
		return ChatResponse{}, ErrPolicyUnavailable
	}
	if err := s.checkAssessmentPolicy(ctx, actor); err != nil {
		return ChatResponse{}, err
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
	if request.Action == ExplainWithSources {
		if request.Context.Type == WorldMap && asksForPracticeSuggestion(request) && s.Resolver.Profile != nil {
			request.Action = SuggestPractice
		} else if agent, ok := s.Generator.(AgentGenerator); ok {
			return s.chatAgentic(ctx, actor, request, agent)
		}
	}
	if err := checkLearningText(request, LearningContext{}, configuredSecret(s.Generator)); err != nil {
		return ChatResponse{}, err
	}
	learning, err := s.Resolver.Resolve(ctx, actor, request)
	if err != nil {
		return ChatResponse{}, err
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
	if request.Action == SuggestPractice {
		if len(result.RecommendedLessonIDs) > 0 && s.Resolver.sources != nil {
			current, err := s.Resolver.sources.listUnlockedLessons(ctx, actor)
			if err != nil {
				return ChatResponse{}, err
			}
			allowed := make(map[string]struct{}, len(current))
			for _, lesson := range current {
				allowed[lesson.ID] = struct{}{}
			}
			if !allowedIDs(result.RecommendedLessonIDs, allowed) {
				return ChatResponse{}, ErrInsufficientContext
			}
		}
		if len(result.Sources) == 0 {
			result.Mode = ResponseModeLLM
		} else {
			result.Mode = ResponseModeRAG
		}
	}
	if ctx.Err() != nil {
		return ChatResponse{}, ErrPolicyUnavailable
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
	if err := s.checkAssessmentPolicy(ctx, actor); err != nil {
		return err
	}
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
	allowed := AllowedReferences{
		Evidence: map[string]struct{}{},
		Lessons:  map[string]struct{}{},
	}
	for _, passage := range learning.Knowledge {
		allowed.Evidence[passage.ID] = struct{}{}
	}
	if learning.Review != nil {
		for _, ref := range learning.Review.References {
			allowed.Evidence[ref] = struct{}{}
		}
	}
	for _, lesson := range learning.UnlockedLessons {
		allowed.Lessons[lesson.ID] = struct{}{}
	}
	return allowed
}
