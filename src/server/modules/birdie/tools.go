package birdie

import (
	"context"
	"strings"
	"unicode/utf8"
)

const (
	ToolSearchCatalogue      = "search_catalogue"
	ToolSearchLesson         = "search_lesson"
	ToolSearchReviewEvidence = "search_review_evidence"
	ToolGetSourceExcerpt     = "get_source_excerpt"

	maxToolQueryRunes    = 200
	maxToolSourceIDRunes = 160
	maxLessonOutline     = 12
)

var lessonContentTypes = []string{"lesson", "teaching", "question"}

type ToolDefinition struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Parameters  string `json:"parameters"`
}

type AgentToolCall struct {
	Tool         string   `json:"tool"`
	Query        string   `json:"query"`
	ContentTypes []string `json:"contentTypes"`
	SourceID     string   `json:"sourceId"`
}

type agentToolSession struct {
	actor          string
	resource       Context
	sources        *lessonSources
	allowed        map[string]bool
	defs           []ToolDefinition
	lessonPassages []knowledgePassage
}

func newAgentToolSession(actor string, resource Context, sources *lessonSources, lessonPassages []knowledgePassage) (*agentToolSession, error) {
	if sources == nil {
		return nil, ErrContextDisabled
	}
	var defs []ToolDefinition
	switch resource.Type {
	case WorldMap:
		defs = []ToolDefinition{
			{
				Name:        ToolSearchCatalogue,
				Description: "Search approved published lessons, visible teachings, and visible question prompts across the learner's accessible TOEIC catalogue. Use concise bilingual English/Vietnamese keywords.",
				Parameters:  `{"query":"1-200 chars","contentTypes":["lesson","teaching","question"]}`,
			},
			{
				Name:        ToolGetSourceExcerpt,
				Description: "Fetch a specific approved excerpt by exact sourceId within the learner's accessible catalogue.",
				Parameters:  `{"sourceId":"exact excerpt ID"}`,
			},
		}
	case LessonTeaching:
		if len(lessonPassages) == 0 {
			return nil, ErrInsufficientContext
		}
		defs = []ToolDefinition{
			{
				Name:        ToolSearchLesson,
				Description: "Search approved metadata, visible teachings, and visible question prompts strictly inside the current lesson.",
				Parameters:  `{"query":"1-200 chars","contentTypes":["lesson","teaching","question"]}`,
			},
			{
				Name:        ToolGetSourceExcerpt,
				Description: "Fetch an approved excerpt from the current lesson by exact sourceId (use IDs from lessonSources when the learner asks to summarize, translate, or explain this lesson/section).",
				Parameters:  `{"sourceId":"exact excerpt ID"}`,
			},
		}
	case QuestionReview:
		defs = []ToolDefinition{
			{
				Name:        ToolSearchReviewEvidence,
				Description: "Search the pinned question prompt, options, answer key, stored explanation, evidence, transcript, approved linked passages, and matching-edition lesson teachings for this submitted question.",
				Parameters:  `{"query":"1-200 chars"}`,
			},
			{
				Name:        ToolGetSourceExcerpt,
				Description: "Fetch a specific approved excerpt by exact sourceId from lessonSources strictly inside this submitted question's pinned review evidence and matching-edition lesson teachings.",
				Parameters:  `{"sourceId":"exact excerpt ID"}`,
			},
		}
	default:
		return nil, ErrInvalidContext
	}
	allowed := make(map[string]bool, len(defs))
	for _, d := range defs {
		allowed[d.Name] = true
	}
	return &agentToolSession{
		actor:          actor,
		resource:       resource,
		sources:        sources,
		allowed:        allowed,
		defs:           defs,
		lessonPassages: lessonPassages,
	}, nil
}

func (s *agentToolSession) AllowedTools() []ToolDefinition {
	out := make([]ToolDefinition, len(s.defs))
	copy(out, s.defs)
	return out
}

func (s *agentToolSession) AllowedToolNames() map[string]bool {
	out := make(map[string]bool, len(s.allowed))
	for k, v := range s.allowed {
		out[k] = v
	}
	return out
}

// LessonOutline exposes only verified IDs and titles (never raw bodies or answers)
// so the planner on LESSON_TEACHING and QUESTION_REVIEW knows what sections exist on the current page.
func (s *agentToolSession) LessonOutline() []KnowledgeSource {
	if (s.resource.Type != LessonTeaching && s.resource.Type != QuestionReview) || len(s.lessonPassages) == 0 {
		return nil
	}
	var ordered []knowledgePassage
	if s.resource.Type == QuestionReview {
		ordered = prioritizeReviewPassages(s.lessonPassages)
	} else {
		ordered = prioritizeLessonPassages(s.lessonPassages)
	}
	limit := min(len(ordered), maxLessonOutline)
	outline := make([]KnowledgeSource, 0, limit)
	for _, passage := range ordered[:limit] {
		outline = append(outline, passage.KnowledgeSource)
	}
	return outline
}

func validateToolCall(call AgentToolCall, allowed map[string]bool) error {
	if !allowed[call.Tool] {
		return ErrInvalidCandidate
	}
	switch call.Tool {
	case ToolSearchCatalogue, ToolSearchLesson:
		if !validText(call.Query, maxToolQueryRunes) || len(call.ContentTypes) > len(lessonContentTypes) {
			return ErrInvalidCandidate
		}
		for _, ct := range call.ContentTypes {
			switch ct {
			case "lesson", "teaching", "question":
			default:
				return ErrInvalidCandidate
			}
		}
	case ToolSearchReviewEvidence:
		if !validText(call.Query, maxToolQueryRunes) {
			return ErrInvalidCandidate
		}
	case ToolGetSourceExcerpt:
		if !validText(call.SourceID, maxToolSourceIDRunes) {
			return ErrInvalidCandidate
		}
	default:
		return ErrInvalidCandidate
	}
	return nil
}

func includesContentType(types map[string]bool, kind string) bool {
	return len(types) == 0 || types[kind]
}

func contentTypeSet(types []string) map[string]bool {
	if len(types) == 0 {
		return nil
	}
	set := make(map[string]bool, len(types))
	for _, ct := range types {
		set[ct] = true
	}
	return set
}

func (s *agentToolSession) Execute(ctx context.Context, call AgentToolCall) ([]knowledgePassage, error) {
	if err := validateToolCall(call, s.allowed); err != nil {
		return nil, err
	}
	switch call.Tool {
	case ToolSearchCatalogue:
		return s.sources.searchMap(ctx, s.actor, call.Query, contentTypeSet(call.ContentTypes))
	case ToolSearchLesson:
		var candidates []knowledgePassage
		types := contentTypeSet(call.ContentTypes)
		for _, passage := range s.lessonPassages {
			kind, _, _ := strings.Cut(passage.ID, ":")
			if includesContentType(types, kind) {
				candidates = append(candidates, passage)
			}
		}
		return retrieveKnowledge(call.Query, candidates), nil
	case ToolSearchReviewEvidence:
		passages := s.lessonPassages
		if len(passages) == 0 {
			var err error
			passages, err = s.sources.fromReview(ctx, s.actor, s.resource)
			if err != nil {
				return nil, err
			}
		}
		return retrieveKnowledge(call.Query, passages), nil
	case ToolGetSourceExcerpt:
		id := strings.TrimSpace(call.SourceID)
		if s.resource.Type == LessonTeaching || (s.resource.Type == QuestionReview && len(s.lessonPassages) > 0) {
			for _, passage := range s.lessonPassages {
				if passage.ID == id {
					return []knowledgePassage{passage}, nil
				}
			}
			return nil, nil
		}
		p, ok, err := s.sources.findSourceByID(ctx, s.actor, s.resource, id)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, nil
		}
		return []knowledgePassage{p}, nil
	default:
		return nil, ErrInvalidCandidate
	}
}

func mergeWorkingEvidence(existing, incoming []knowledgePassage) []knowledgePassage {
	out := make([]knowledgePassage, 0, min(len(existing)+len(incoming), maxWorkingExcerpts))
	seen := make(map[string]bool, maxWorkingExcerpts)
	for _, p := range existing {
		if len(out) >= maxWorkingExcerpts {
			break
		}
		if seen[p.ID] || !utf8.ValidString(p.Title+p.Text) || checkOutboundText(p.Title+" "+p.Text, "") != nil {
			continue
		}
		seen[p.ID] = true
		out = append(out, p)
	}
	for _, p := range incoming {
		if len(out) >= maxWorkingExcerpts {
			break
		}
		if seen[p.ID] || !utf8.ValidString(p.Title+p.Text) || checkOutboundText(p.Title+" "+p.Text, "") != nil {
			continue
		}
		seen[p.ID] = true
		out = append(out, p)
	}
	return out
}
