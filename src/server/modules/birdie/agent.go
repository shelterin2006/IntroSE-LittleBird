package birdie

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

const (
	minRefineMargin = 3 * time.Second
	ResponseModeRAG = "rag"
	ResponseModeLLM = "llm"
)

// AgentGenerator extends Generator with strict JSON-schema prompt builders
// for the server-orchestrated DeepSeek Adaptive Agentic RAG loop.
type AgentGenerator interface {
	Generator
	PrepareAgentPlan(model string, request ChatRequest, tools []ToolDefinition, lessonSources []KnowledgeSource) (PreparedPrompt, error)
	PrepareAgentStep(model string, request ChatRequest, evidence []knowledgePassage, remainingRounds int, tools []ToolDefinition) (PreparedPrompt, error)
	PrepareAgentFinal(model string, request ChatRequest, evidence []knowledgePassage) (PreparedPrompt, error)
	PrepareAgentDirectLLM(model string, request ChatRequest) (PreparedPrompt, error)
}

func allowsDirectLLM(ctxType ContextType) bool {
	return ctxType == WorldMap || ctxType == LessonTeaching || ctxType == QuestionReview
}

func allowsPreflightDirectLLM(ctxType ContextType) bool {
	return ctxType == WorldMap || ctxType == LessonTeaching
}

func configuredSecret(g Generator) string {
	if client, ok := g.(*ExperientialClient); ok && client != nil {
		return client.key
	}
	return ""
}

func (s Service) chatAgentic(ctx context.Context, actor string, request ChatRequest, agent AgentGenerator) (ChatResponse, error) {
	if err := checkLearningText(request, LearningContext{}, configuredSecret(s.Generator)); err != nil {
		return ChatResponse{}, err
	}
	if s.Resolver.sources == nil {
		return ChatResponse{}, ErrContextDisabled
	}

	deadline, _ := ctx.Deadline()
	providerDeadline := deadline.Add(-ResponseBudget)
	provider, cancelProvider := context.WithDeadline(ctx, providerDeadline)
	defer cancelProvider()

	var (
		workingEvidence []knowledgePassage
		llmCalls        int
		toolCallsUsed   int
		fallbackUsed    bool
		activeModel     = PrimaryModel
	)
	if s.DispatchFallback != nil && s.Quota.modelInCooldown(provider, PrimaryModel) {
		activeModel = FallbackModel
		fallbackUsed = true
	}

	overview := asksForLessonOverview(request)
	reviewOverview := asksForReviewOverview(request)
	topic := shortLearningTopic(request)
	scope, preflightErr := s.Resolver.sources.preflight(provider, actor, request.Context, topic)
	if preflightErr != nil {
		// On authorized Map or Lesson contexts with zero approved sources, switch directly to LLM mode.
		if !overview && errors.Is(preflightErr, ErrInsufficientContext) && allowsPreflightDirectLLM(request.Context.Type) {
			return s.finishDirectLLM(ctx, provider, cancelProvider, actor, request, agent, activeModel, &llmCalls, toolCallsUsed, &fallbackUsed)
		}
		return ChatResponse{}, preflightErr
	}
	if scope.requiresImage && scope.review != nil {
		return s.finishMultimodalReview(ctx, provider, cancelProvider, actor, request, scope.review, scope.lessonPassages)
	}
	if overview {
		return s.finishGrounded(ctx, provider, cancelProvider, actor, request, agent, lessonOverviewEvidence(scope.lessonPassages), activeModel, llmCalls, toolCallsUsed, fallbackUsed)
	}
	if reviewOverview {
		return s.finishGrounded(ctx, provider, cancelProvider, actor, request, agent, reviewOverviewEvidence(scope.lessonPassages, request), activeModel, llmCalls, toolCallsUsed, fallbackUsed)
	}
	if len(scope.initialEvidence) > 0 {
		return s.finishGrounded(ctx, provider, cancelProvider, actor, request, agent, scope.initialEvidence, activeModel, llmCalls, toolCallsUsed, fallbackUsed)
	}

	tools, err := newAgentToolSession(actor, request.Context, s.Resolver.sources, scope.lessonPassages)
	if err != nil {
		return ChatResponse{}, err
	}

	executeTools := func(calls []AgentToolCall) error {
		for _, call := range calls {
			if toolCallsUsed >= MaxToolCallsPerRequest {
				return ErrInvalidCandidate
			}
			toolCallsUsed++
			hits, execErr := tools.Execute(provider, call)
			if execErr != nil {
				return execErr
			}
			workingEvidence = mergeWorkingEvidence(workingEvidence, hits)
		}
		return nil
	}

	// Step A: Plan query & tool calls (or switch to Direct LLM / abstain).
	runPlan := func(model string, useFallback bool) (ModelResult, error) {
		planPrompt, prepErr := agent.PrepareAgentPlan(model, request, tools.AllowedTools(), tools.LessonOutline())
		if prepErr != nil {
			return ModelResult{}, prepErr
		}
		planCtx, cancelPlan := stepDeadlineContext(provider, AgentPlanTimeout)
		defer cancelPlan()
		return s.invokeAgentModel(planCtx, actor, model, request, nil, planPrompt, useFallback)
	}
	planRaw, err := runPlan(activeModel, activeModel == FallbackModel)
	var plan AgentPlan
	if err == nil {
		plan, err = ValidateAgentPlan(planRaw.Content, tools.AllowedToolNames())
		if err != nil {
			slog.Info("birdie agentic rag invalid candidate", "stage", "plan")
		}
	}
	if err != nil && activeModel == PrimaryModel && !fallbackUsed && eligibleFallback(err) && provider.Err() == nil && s.DispatchFallback != nil {
		slog.Info("birdie agentic rag falling back to Luna", "stage", "plan", "reason", err.Error())
		activeModel = FallbackModel
		fallbackUsed = true
		planRaw, err = runPlan(FallbackModel, true)
		if err == nil {
			plan, err = ValidateAgentPlan(planRaw.Content, tools.AllowedToolNames())
			if err != nil {
				slog.Info("birdie agentic rag invalid candidate", "stage", "plan")
			}
		}
	}
	llmCalls++
	if err != nil {
		return ChatResponse{}, mapServiceError(err)
	}
	if plan.Decision == "direct_llm" || plan.Decision == "abstain" {
		if plan.Decision == "direct_llm" && allowsDirectLLM(request.Context.Type) {
			return s.finishDirectLLM(ctx, provider, cancelProvider, actor, request, agent, activeModel, &llmCalls, toolCallsUsed, &fallbackUsed)
		}
		slog.Info("birdie agentic rag abstained", "context", request.Context.Type, "stage", "plan", "llm_calls", llmCalls, "tool_calls", toolCallsUsed)
		return ChatResponse{}, ErrInsufficientContext
	}
	if err := executeTools(plan.ToolCalls); err != nil {
		return ChatResponse{}, mapServiceError(err)
	}
	if singleTopic(topic) && len(plan.ToolCalls) == 1 {
		// An exact source title after one query rewrite can go straight to synthesis.
		call := plan.ToolCalls[0]
		if call.Tool == ToolSearchCatalogue || call.Tool == ToolSearchLesson {
			if matches := exactTopicEvidence(normalizeTopic(call.Query), workingEvidence); len(matches) > 0 {
				return s.finishGrounded(ctx, provider, cancelProvider, actor, request, agent, matches, activeModel, llmCalls, toolCallsUsed, fallbackUsed)
			}
		}
	}

	// Step B: Lightweight evidence grading/routing (flat schema, no nullable response).
	remainingRounds := MaxRetrievalRounds - 1
	if time.Until(providerDeadline) < minRefineMargin {
		remainingRounds = 0
	}
	runStep := func(model string, useFallback bool) (ModelResult, error) {
		stepPrompt, prepErr := agent.PrepareAgentStep(model, request, workingEvidence, remainingRounds, tools.AllowedTools())
		if prepErr != nil {
			return ModelResult{}, prepErr
		}
		stepCtx, cancelStep := stepDeadlineContext(provider, AgentStepTimeout)
		defer cancelStep()
		return s.invokeAgentModel(stepCtx, actor, model, request, workingEvidence, stepPrompt, useFallback)
	}
	stepRaw, stepErr := runStep(activeModel, activeModel == FallbackModel)
	if stepErr != nil && activeModel == PrimaryModel && !fallbackUsed && eligibleFallback(stepErr) && provider.Err() == nil && s.DispatchFallback != nil {
		slog.Info("birdie agentic rag falling back to Luna", "stage", "step", "reason", stepErr.Error())
		activeModel = FallbackModel
		fallbackUsed = true
		stepRaw, stepErr = runStep(FallbackModel, true)
	}
	llmCalls++

	if stepErr != nil {
		if len(workingEvidence) > 0 && eligibleFallback(stepErr) && provider.Err() == nil {
			slog.Info("birdie agentic rag bypassing grader to synthesis", "reason", stepErr.Error())
		} else {
			return ChatResponse{}, mapServiceError(stepErr)
		}
	} else {
		step, parseErr := ValidateAgentStep(stepRaw.Content, tools.AllowedToolNames(), len(workingEvidence) > 0, remainingRounds)
		if parseErr != nil && len(workingEvidence) == 0 && activeModel == PrimaryModel && !fallbackUsed && provider.Err() == nil && s.DispatchFallback != nil {
			slog.Info("birdie agentic rag falling back to Luna", "stage", "step", "reason", parseErr.Error())
			activeModel = FallbackModel
			fallbackUsed = true
			stepRaw, stepErr = runStep(FallbackModel, true)
			if stepErr != nil {
				return ChatResponse{}, mapServiceError(stepErr)
			}
			step, parseErr = ValidateAgentStep(stepRaw.Content, tools.AllowedToolNames(), len(workingEvidence) > 0, remainingRounds)
		}
		if parseErr != nil {
			slog.Info("birdie agentic rag invalid candidate", "stage", "step")
			if len(workingEvidence) == 0 {
				return ChatResponse{}, mapServiceError(parseErr)
			}
		} else {
			switch step.Decision {
			case "direct_llm":
				if allowsDirectLLM(request.Context.Type) {
					return s.finishDirectLLM(ctx, provider, cancelProvider, actor, request, agent, activeModel, &llmCalls, toolCallsUsed, &fallbackUsed)
				}
				return ChatResponse{}, ErrInsufficientContext
			case "abstain":
				slog.Info("birdie agentic rag abstained", "context", request.Context.Type, "stage", "step", "llm_calls", llmCalls, "tool_calls", toolCallsUsed)
				return ChatResponse{}, ErrInsufficientContext
			case "refine":
				if time.Until(providerDeadline) >= minRefineMargin {
					if err := executeTools(step.ToolCalls); err != nil {
						return ChatResponse{}, mapServiceError(err)
					}
				}
				if len(workingEvidence) == 0 {
					if allowsDirectLLM(request.Context.Type) {
						return s.finishDirectLLM(ctx, provider, cancelProvider, actor, request, agent, activeModel, &llmCalls, toolCallsUsed, &fallbackUsed)
					}
					slog.Info("birdie agentic rag abstained", "context", request.Context.Type, "stage", "round2_empty", "llm_calls", llmCalls, "tool_calls", toolCallsUsed)
					return ChatResponse{}, ErrInsufficientContext
				}
			case "answer":
				// Proceed to Step C flat grounded synthesis.
			}
		}
	}

	// Step C: Flat grounded RAG synthesis (DeepSeek primary + optional Luna fallback).
	if len(workingEvidence) == 0 {
		if allowsDirectLLM(request.Context.Type) {
			return s.finishDirectLLM(ctx, provider, cancelProvider, actor, request, agent, activeModel, &llmCalls, toolCallsUsed, &fallbackUsed)
		}
		return ChatResponse{}, ErrInsufficientContext
	}
	return s.finishGrounded(ctx, provider, cancelProvider, actor, request, agent, workingEvidence, activeModel, llmCalls, toolCallsUsed, fallbackUsed)
}

func (s Service) finishMultimodalReview(ctx, provider context.Context, cancelProvider context.CancelFunc, actor string, request ChatRequest, review *ReviewEvidence, passages []knowledgePassage) (ChatResponse, error) {
	workingEvidence := reviewOverviewEvidence(passages, request)
	learning := LearningContext{Review: review, Knowledge: workingEvidence}
	// Image-essential reviews must use the vision-capable model and never fall back to text-only PrimaryModel.
	answer, err := s.generate(provider, actor, FallbackModel, request, learning, false)
	cancelProvider()
	if err != nil {
		return ChatResponse{}, mapServiceError(err)
	}
	if len(workingEvidence) > 0 {
		if err := s.Resolver.sources.recheckPassages(ctx, actor, request.Context, workingEvidence); err != nil {
			return ChatResponse{}, err
		}
	}
	if ctx.Err() != nil {
		return ChatResponse{}, ErrPolicyUnavailable
	}
	attachResolvedSources(&answer, workingEvidence)
	answer.Mode = ResponseModeRAG
	slog.Info("birdie multimodal review completed", "context", request.Context.Type, "mode", ResponseModeRAG, "sources", len(answer.Sources))
	return answer, nil
}

func (s Service) finishGrounded(ctx, provider context.Context, cancelProvider context.CancelFunc, actor string, request ChatRequest, agent AgentGenerator, workingEvidence []knowledgePassage, activeModel string, llmCalls, toolCallsUsed int, fallbackUsed bool) (ChatResponse, error) {
	if llmCalls >= MaxAgentLLMCalls {
		return ChatResponse{}, ErrAIUnavailable
	}
	var finalAnswer ChatResponse
	var finalErr error
	if activeModel == FallbackModel {
		fallbackUsed = true
		finalAnswer, finalErr = s.synthesizeFallback(provider, actor, request, agent, workingEvidence)
		llmCalls++
		if finalErr != nil {
			return ChatResponse{}, mapServiceError(finalErr)
		}
	} else {
		finalPrompt, err := agent.PrepareAgentFinal(PrimaryModel, request, workingEvidence)
		if err != nil {
			return ChatResponse{}, mapServiceError(err)
		}
		finalCtx, cancelFinal := stepDeadlineContext(provider, PrimaryTimeout)
		finalRaw, err := s.invokeAgentModel(finalCtx, actor, PrimaryModel, request, workingEvidence, finalPrompt, false)
		cancelFinal()
		llmCalls++
		finalErr = err

		allowedRefs := evidenceAllowlist(workingEvidence)
		if finalErr == nil {
			parsed, parseErr := ValidateAgentFinal(finalRaw.Content, allowedRefs)
			if parseErr != nil {
				slog.Info("birdie agentic rag invalid candidate", "stage", "final")
				finalErr = parseErr
			} else {
				finalAnswer = parsed
			}
		}
		if finalErr != nil {
			if eligibleFallback(finalErr) && provider.Err() == nil && s.DispatchFallback != nil {
				fallbackUsed = true
				answer, fbErr := s.synthesizeFallback(provider, actor, request, agent, workingEvidence)
				if fbErr != nil {
					return ChatResponse{}, mapServiceError(fbErr)
				}
				finalAnswer = answer
			} else {
				return ChatResponse{}, mapServiceError(finalErr)
			}
		}
	}

	cancelProvider()
	if err := s.checkAssessmentPolicy(ctx, actor); err != nil {
		return ChatResponse{}, err
	}
	if err := s.Resolver.sources.recheckPassages(ctx, actor, request.Context, workingEvidence); err != nil {
		return ChatResponse{}, err
	}
	if ctx.Err() != nil {
		return ChatResponse{}, ErrPolicyUnavailable
	}
	attachResolvedSources(&finalAnswer, workingEvidence)
	finalAnswer.Mode = ResponseModeRAG
	slog.Info("birdie agentic rag completed", "context", request.Context.Type, "mode", ResponseModeRAG, "llm_calls", llmCalls, "tool_calls", toolCallsUsed, "sources", len(finalAnswer.Sources), "fallback", fallbackUsed)
	return finalAnswer, nil
}

func (s Service) finishDirectLLM(ctx, provider context.Context, cancelProvider context.CancelFunc, actor string, request ChatRequest, agent AgentGenerator, activeModel string, llmCalls *int, toolCallsUsed int, fallbackUsed *bool) (ChatResponse, error) {
	if *llmCalls >= MaxAgentLLMCalls {
		return ChatResponse{}, ErrAIUnavailable
	}
	useFallback := activeModel == FallbackModel
	if useFallback {
		*fallbackUsed = true
	}
	prompt, err := agent.PrepareAgentDirectLLM(activeModel, request)
	if err != nil {
		return ChatResponse{}, mapServiceError(err)
	}
	directCtx, cancelDirect := stepDeadlineContext(provider, PrimaryTimeout)
	raw, directErr := s.invokeAgentModel(directCtx, actor, activeModel, request, nil, prompt, useFallback)
	cancelDirect()
	*llmCalls++

	var answer ChatResponse
	if directErr == nil {
		answer, directErr = ValidateCandidate(raw.Content, ExplainContent, AllowedReferences{})
	}
	if directErr != nil {
		if !useFallback && eligibleFallback(directErr) && provider.Err() == nil && s.DispatchFallback != nil && !*fallbackUsed {
			*fallbackUsed = true
			fbPrompt, err := agent.PrepareAgentDirectLLM(FallbackModel, request)
			if err != nil {
				return ChatResponse{}, mapServiceError(err)
			}
			fbRaw, fbErr := s.invokeAgentModel(provider, actor, FallbackModel, request, nil, fbPrompt, true)
			if fbErr != nil {
				return ChatResponse{}, mapServiceError(fbErr)
			}
			answer, fbErr = ValidateCandidate(fbRaw.Content, ExplainContent, AllowedReferences{})
			if fbErr != nil {
				return ChatResponse{}, mapServiceError(fbErr)
			}
		} else {
			return ChatResponse{}, mapServiceError(directErr)
		}
	}
	return s.finalizeDirectLLMResponse(ctx, cancelProvider, actor, request, &answer, *llmCalls, toolCallsUsed, *fallbackUsed)
}

func (s Service) finalizeDirectLLMResponse(ctx context.Context, cancelProvider context.CancelFunc, actor string, request ChatRequest, answer *ChatResponse, llmCalls, toolCallsUsed int, fallbackUsed bool) (ChatResponse, error) {
	cancelProvider()
	if err := s.checkAssessmentPolicy(ctx, actor); err != nil {
		return ChatResponse{}, err
	}
	if ctx.Err() != nil {
		return ChatResponse{}, ErrPolicyUnavailable
	}
	answer.Sources = nil
	answer.EvidenceRefs = []string{}
	answer.Mode = ResponseModeLLM
	slog.Info("birdie agentic rag completed", "context", request.Context.Type, "mode", ResponseModeLLM, "llm_calls", llmCalls, "tool_calls", toolCallsUsed, "sources", 0, "fallback", fallbackUsed)
	return *answer, nil
}

func (s Service) synthesizeFallback(provider context.Context, actor string, request ChatRequest, agent AgentGenerator, workingEvidence []knowledgePassage) (ChatResponse, error) {
	if err := s.Resolver.sources.recheckPassages(provider, actor, request.Context, workingEvidence); err != nil {
		return ChatResponse{}, err
	}
	fallbackPrompt, err := agent.PrepareAgentFinal(FallbackModel, request, workingEvidence)
	if err != nil {
		return ChatResponse{}, err
	}
	raw, err := s.invokeAgentModel(provider, actor, FallbackModel, request, workingEvidence, fallbackPrompt, true)
	if err != nil {
		return ChatResponse{}, err
	}
	return ValidateAgentFinal(raw.Content, evidenceAllowlist(workingEvidence))
}

func (s Service) invokeAgentModel(ctx context.Context, actor, model string, request ChatRequest, evidence []knowledgePassage, prompt PreparedPrompt, fallback bool) (ModelResult, error) {
	if ctx.Err() != nil {
		return ModelResult{}, ProviderDeadline
	}
	reservation, err := s.Quota.reserve(ctx, actor, model, prompt.inputTokens, prompt.request.MaxTokens)
	if err != nil {
		return ModelResult{}, err
	}
	prompt.request.MaxTokens = reservation.outputTokens
	var result ModelResult
	if fallback {
		result, err = s.DispatchFallback(ctx, actor, request, LearningContext{Knowledge: evidence}, func(sendCtx context.Context, wrote func(error)) (ModelResult, error) {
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
			return ModelResult{}, storeErr
		}
	}
	if storeErr := s.Quota.reconcile(accounting, reservation, result); storeErr != nil {
		return ModelResult{}, storeErr
	}
	if err != nil {
		return ModelResult{}, err
	}
	if ctx.Err() != nil {
		return ModelResult{}, ProviderDeadline
	}
	return result, nil
}

func stepDeadlineContext(parent context.Context, budget time.Duration) (context.Context, context.CancelFunc) {
	target := time.Now().Add(budget)
	if parentDeadline, ok := parent.Deadline(); ok && parentDeadline.Before(target) {
		target = parentDeadline
	}
	return context.WithDeadline(parent, target)
}

func evidenceAllowlist(passages []knowledgePassage) AllowedReferences {
	allowed := AllowedReferences{Evidence: make(map[string]struct{}, len(passages))}
	for _, p := range passages {
		allowed.Evidence[p.ID] = struct{}{}
	}
	return allowed
}

func attachResolvedSources(answer *ChatResponse, passages []knowledgePassage) {
	answer.Sources = nil
	for _, ref := range answer.EvidenceRefs {
		for _, passage := range passages {
			if passage.ID == ref {
				answer.Sources = append(answer.Sources, passage.KnowledgeSource)
				break
			}
		}
	}
}
