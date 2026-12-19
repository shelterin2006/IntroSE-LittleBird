package birdie

import (
	"errors"
	"unicode/utf8"
)

var ErrInvalidCandidate = errors.New("invalid Birdie response candidate")

type AllowedReferences struct {
	Evidence map[string]struct{}
	Lessons  map[string]struct{}
}

type AgentPlan struct {
	Decision  string          `json:"decision"`
	ToolCalls []AgentToolCall `json:"toolCalls"`
}

type AgentStep struct {
	Decision  string          `json:"decision"`
	ToolCalls []AgentToolCall `json:"toolCalls"`
}

func ValidateCandidate(raw []byte, action Action, allowed AllowedReferences) (ChatResponse, error) {
	var wire struct {
		Answer   *string `json:"answer"`
		Examples *[]struct {
			English    *string `json:"english"`
			Vietnamese *string `json:"vietnamese"`
		} `json:"examples"`
		KeyTakeaway          *string   `json:"keyTakeaway"`
		RelatedConcepts      *[]string `json:"relatedConcepts"`
		RecommendedLessonIDs *[]string `json:"recommendedLessonIds"`
		EvidenceRefs         *[]string `json:"evidenceRefs"`
		FollowUpQuestions    *[]string `json:"followUpQuestions"`
	}
	if !utf8.Valid(raw) || decodeStrict(raw, &wire) != nil ||
		wire.Answer == nil || !validText(*wire.Answer, 1800) ||
		wire.KeyTakeaway == nil || utf8.RuneCountInString(*wire.KeyTakeaway) > 400 ||
		wire.Examples == nil || len(*wire.Examples) > 3 ||
		!validStrings(wire.RelatedConcepts, 5, 120) ||
		!validStrings(wire.RecommendedLessonIDs, 3, maxIDRunes) ||
		!validStrings(wire.EvidenceRefs, 16, 160) ||
		!validStrings(wire.FollowUpQuestions, 3, 200) {
		return ChatResponse{}, ErrInvalidCandidate
	}
	recommended := *wire.RecommendedLessonIDs
	evidence := *wire.EvidenceRefs
	switch action {
	case ExplainContent:
		if len(evidence) > 0 || len(recommended) > 0 {
			return ChatResponse{}, ErrInvalidCandidate
		}
	case ExplainMistake:
		if len(recommended) > 0 {
			return ChatResponse{}, ErrInvalidCandidate
		}
	case SuggestPractice:
		if len(evidence) > maxWorkingExcerpts || !uniqueStrings(recommended) || !allowedIDs(recommended, allowed.Lessons) {
			return ChatResponse{}, ErrInvalidCandidate
		}
	case ExplainWithSources:
		if len(evidence) == 0 || len(evidence) > maxWorkingExcerpts {
			return ChatResponse{}, ErrInvalidCandidate
		}
		if !uniqueStrings(evidence) || !uniqueStrings(recommended) || !allowedIDs(recommended, allowed.Lessons) {
			return ChatResponse{}, ErrInvalidCandidate
		}
	default:
		return ChatResponse{}, ErrInvalidCandidate
	}
	if !allowedIDs(evidence, allowed.Evidence) {
		return ChatResponse{}, ErrInvalidCandidate
	}
	if recommended == nil {
		recommended = []string{}
	}
	examples := make([]Example, 0, len(*wire.Examples))
	for _, example := range *wire.Examples {
		if example.English == nil || example.Vietnamese == nil ||
			utf8.RuneCountInString(*example.English) > 300 ||
			utf8.RuneCountInString(*example.Vietnamese) > 300 {
			return ChatResponse{}, ErrInvalidCandidate
		}
		examples = append(examples, Example{English: *example.English, Vietnamese: *example.Vietnamese})
	}
	return ChatResponse{
		Answer: *wire.Answer, Examples: examples, KeyTakeaway: *wire.KeyTakeaway,
		RelatedConcepts: *wire.RelatedConcepts, RecommendedLessonIDs: recommended,
		EvidenceRefs: evidence, FollowUpQuestions: *wire.FollowUpQuestions,
	}, nil
}

func ValidateAgentPlan(raw []byte, allowedTools map[string]bool) (AgentPlan, error) {
	var wire struct {
		Decision  *string          `json:"decision"`
		ToolCalls *[]AgentToolCall `json:"toolCalls"`
	}
	if !utf8.Valid(raw) || decodeStrict(raw, &wire) != nil || wire.Decision == nil || wire.ToolCalls == nil {
		return AgentPlan{}, ErrInvalidCandidate
	}
	calls := *wire.ToolCalls
	switch *wire.Decision {
	case "abstain", "direct_llm":
		if len(calls) != 0 {
			return AgentPlan{}, ErrInvalidCandidate
		}
	case "retrieve":
		if len(calls) == 0 || len(calls) > MaxToolCallsPerRound {
			return AgentPlan{}, ErrInvalidCandidate
		}
		for _, call := range calls {
			if err := validateToolCall(call, allowedTools); err != nil {
				return AgentPlan{}, ErrInvalidCandidate
			}
		}
	default:
		return AgentPlan{}, ErrInvalidCandidate
	}
	return AgentPlan{Decision: *wire.Decision, ToolCalls: calls}, nil
}

func ValidateAgentStep(raw []byte, allowedTools map[string]bool, hasEvidence bool, remainingRounds int) (AgentStep, error) {
	var wire struct {
		Decision  *string          `json:"decision"`
		ToolCalls *[]AgentToolCall `json:"toolCalls"`
	}
	if !utf8.Valid(raw) || decodeStrict(raw, &wire) != nil || wire.Decision == nil || wire.ToolCalls == nil {
		return AgentStep{}, ErrInvalidCandidate
	}
	calls := *wire.ToolCalls
	switch *wire.Decision {
	case "abstain", "direct_llm":
		if len(calls) != 0 {
			return AgentStep{}, ErrInvalidCandidate
		}
		return AgentStep{Decision: *wire.Decision}, nil
	case "answer":
		if !hasEvidence || len(calls) != 0 {
			return AgentStep{}, ErrInvalidCandidate
		}
		return AgentStep{Decision: "answer"}, nil
	case "refine":
		if remainingRounds <= 0 || len(calls) == 0 || len(calls) > MaxToolCallsPerRound {
			return AgentStep{}, ErrInvalidCandidate
		}
		for _, call := range calls {
			if err := validateToolCall(call, allowedTools); err != nil {
				return AgentStep{}, ErrInvalidCandidate
			}
		}
		return AgentStep{Decision: "refine", ToolCalls: calls}, nil
	default:
		return AgentStep{}, ErrInvalidCandidate
	}
}

func ValidateAgentFinal(raw []byte, allowed AllowedReferences) (ChatResponse, error) {
	return ValidateCandidate(raw, ExplainWithSources, allowed)
}

func validStrings(values *[]string, maxCount, maxRunes int) bool {
	if values == nil || len(*values) > maxCount {
		return false
	}
	for _, value := range *values {
		if !validText(value, maxRunes) {
			return false
		}
	}
	return true
}

func uniqueStrings(ids []string) bool {
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if _, dup := seen[id]; dup {
			return false
		}
		seen[id] = struct{}{}
	}
	return true
}

func allowedIDs(ids []string, allow map[string]struct{}) bool {
	for _, id := range ids {
		if _, ok := allow[id]; !ok {
			return false
		}
	}
	return true
}
