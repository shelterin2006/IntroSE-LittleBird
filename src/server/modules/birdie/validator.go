package birdie

import (
	"errors"
	"unicode/utf8"
)

var ErrInvalidCandidate = errors.New("invalid Birdie response candidate")

type AllowedReferences struct {
	Lessons  map[string]struct{}
	Evidence map[string]struct{}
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
		!validStrings(wire.RecommendedLessonIDs, 3, 160) ||
		!validStrings(wire.EvidenceRefs, 16, 160) ||
		!validStrings(wire.FollowUpQuestions, 3, 200) {
		return ChatResponse{}, ErrInvalidCandidate
	}
	lessons, evidence := *wire.RecommendedLessonIDs, *wire.EvidenceRefs
	switch action {
	case ExplainContent:
		if len(lessons) > 0 || len(evidence) > 0 {
			return ChatResponse{}, ErrInvalidCandidate
		}
	case ExplainMistake:
		if len(lessons) > 0 {
			return ChatResponse{}, ErrInvalidCandidate
		}
	case ExplainWithSources:
		if len(lessons) > 0 || len(evidence) == 0 || len(evidence) > maxKnowledgeResults {
			return ChatResponse{}, ErrInvalidCandidate
		}
		if len(evidence) == 2 && evidence[0] == evidence[1] {
			return ChatResponse{}, ErrInvalidCandidate
		}
	case SuggestPractice:
	default:
		return ChatResponse{}, ErrInvalidCandidate
	}
	if !allowedIDs(lessons, allowed.Lessons) || !allowedIDs(evidence, allowed.Evidence) {
		return ChatResponse{}, ErrInvalidCandidate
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
		RelatedConcepts: *wire.RelatedConcepts, RecommendedLessonIDs: lessons,
		EvidenceRefs: evidence, FollowUpQuestions: *wire.FollowUpQuestions,
	}, nil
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

func allowedIDs(ids []string, allow map[string]struct{}) bool {
	for _, id := range ids {
		if _, ok := allow[id]; !ok {
			return false
		}
	}
	return true
}
