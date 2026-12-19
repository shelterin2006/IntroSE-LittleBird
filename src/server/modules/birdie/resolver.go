package birdie

import (
	"context"
	"errors"
	"fmt"
	"slices"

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
	Review          *ReviewEvidence         `json:",omitempty"`
	Knowledge       []knowledgePassage      `json:",omitempty"`
	Profile         *LearnerStudyProfile    `json:",omitempty"`
	UnlockedLessons []UnlockedLessonSummary `json:",omitempty"`
}

type ReviewReader interface {
	ResolveReview(ctx context.Context, actor string, resource Context) (ReviewEvidence, error)
	RecheckReview(ctx context.Context, actor string, resource Context) error
}

type ContextResolver struct {
	Review  ReviewReader
	Profile LearnerProfileReader
	sources *lessonSources
}

type lessonSources struct {
	lesson        func(context.Context, string, string) (attempts.Lesson, error)
	catalogue     func(context.Context, string, delivery.ListFilter) (delivery.LessonPage, error)
	review        func(context.Context, string, Context) (reviewSources, error)
	allowLesson   func(attempts.VersionRef) bool
	allowQuestion func(attempts.VersionRef) bool
}

func (s lessonSources) fromReview(ctx context.Context, actor string, resource Context) ([]knowledgePassage, error) {
	resolved, err := s.fromReviewDetailed(ctx, actor, resource)
	if err != nil {
		return nil, err
	}
	return resolved.passages, nil
}

func (s lessonSources) fromReviewDetailed(ctx context.Context, actor string, resource Context) (reviewSources, error) {
	pinned, err := s.review(ctx, actor, resource)
	if err != nil {
		return reviewSources{}, err
	}
	if s.lesson == nil || (pinned.kind != "" && pinned.kind != attempts.AttemptLesson) {
		return pinned, nil
	}
	lesson, err := s.lesson(ctx, actor, pinned.lesson.ID)
	if errors.Is(err, attempts.ErrNotFound) || errors.Is(err, attempts.ErrMapLocked) {
		return pinned, nil
	}
	if err != nil {
		return reviewSources{}, ErrPolicyUnavailable
	}
	if lesson.VersionRef != pinned.lesson || s.allowLesson == nil || !s.allowLesson(lesson.VersionRef) {
		return pinned, nil
	}
	for _, teaching := range lesson.Teachings {
		if teaching.DisplayPhase == "before" || teaching.DisplayPhase == "after" || teaching.DisplayPhase == "both" {
			pinned.passages = appendKnowledge(pinned.passages,
				fmt.Sprintf("teaching:%s@%d", teaching.ID, lesson.Version), teaching.Title, teaching.Body)
		}
	}
	pinned.passages = appendKnowledge(pinned.passages,
		fmt.Sprintf("lesson:%s@%d", lesson.ID, lesson.Version), lesson.Title, lesson.Description)
	return pinned, nil
}

func (s lessonSources) listUnlockedLessons(ctx context.Context, actor string) ([]UnlockedLessonSummary, error) {
	const pageSize = 32
	if s.catalogue == nil {
		return nil, nil
	}
	var out []UnlockedLessonSummary
	for page := 1; ; page++ {
		result, err := s.catalogue(ctx, actor, delivery.ListFilter{Page: page, PageSize: pageSize})
		if err != nil || ctx.Err() != nil {
			return nil, ErrPolicyUnavailable
		}
		for _, lesson := range result.Lessons {
			if !lesson.Published {
				continue
			}
			part := lesson.ToeicPart
			skill := string(lesson.Skill)
			if part == 0 && len(lesson.Groups) > 0 {
				part = lesson.Groups[0].ToeicPart
				if skill == "" && len(lesson.Groups[0].Questions) > 0 {
					skill = string(lesson.Groups[0].Questions[0].Skill)
				}
			}
			out = append(out, UnlockedLessonSummary{
				ID:          lesson.ID,
				Title:       lesson.Title,
				ToeicPart:   part,
				Skill:       skill,
				Description: lesson.Description,
			})
			if len(out) >= 32 {
				return out, nil
			}
		}
		if len(result.Lessons) < pageSize || page*pageSize >= result.Total {
			return out, nil
		}
	}
}

func (s lessonSources) fromTeaching(ctx context.Context, actor, lessonID string) ([]knowledgePassage, error) {
	return s.fromTeachingFiltered(ctx, actor, lessonID, nil)
}

func (s lessonSources) fromTeachingFiltered(ctx context.Context, actor, lessonID string, allowedTypes map[string]bool) ([]knowledgePassage, error) {
	if s.lesson == nil {
		return nil, ErrPolicyUnavailable
	}
	lesson, err := s.lesson(ctx, actor, lessonID)
	if errors.Is(err, attempts.ErrNotFound) || errors.Is(err, attempts.ErrMapLocked) {
		return nil, ErrContextNotFound
	}
	if err != nil {
		return nil, ErrPolicyUnavailable
	}
	return s.projectPublishedFiltered(lesson, allowedTypes), nil
}

func (s lessonSources) projectPublished(lesson attempts.Lesson) []knowledgePassage {
	return s.projectPublishedFiltered(lesson, nil)
}

func (s lessonSources) projectPublishedFiltered(lesson attempts.Lesson, allowedTypes map[string]bool) []knowledgePassage {
	public := delivery.ProjectLesson(lesson)
	var passages []knowledgePassage
	if s.allowLesson != nil && s.allowLesson(lesson.VersionRef) {
		if includesContentType(allowedTypes, "teaching") {
			for _, teaching := range public.Teachings {
				passages = appendKnowledge(passages,
					fmt.Sprintf("teaching:%s@%d", teaching.ID, lesson.Version), teaching.Title, teaching.Body)
			}
		}
		if includesContentType(allowedTypes, "lesson") {
			passages = appendKnowledge(passages, fmt.Sprintf("lesson:%s@%d", public.ID, public.Version), public.Title, public.Description)
		}
	}
	if includesContentType(allowedTypes, "question") && s.allowQuestion != nil {
		for _, group := range public.Groups {
			for _, question := range group.Questions {
				ref := attempts.VersionRef{ID: question.ID, Version: question.Version}
				if question.Prompt != nil && s.allowQuestion(ref) {
					passages = appendKnowledge(passages,
						fmt.Sprintf("question:%s@%d:prompt", ref.ID, ref.Version), "Question prompt", *question.Prompt)
				}
			}
		}
	}
	return passages
}

func (s lessonSources) fromMap(ctx context.Context, actor, message string) ([]knowledgePassage, error) {
	return s.searchMap(ctx, actor, message, nil)
}

func (s lessonSources) searchMap(ctx context.Context, actor, query string, allowedTypes map[string]bool) ([]knowledgePassage, error) {
	const pageSize = 32
	if s.catalogue == nil {
		return nil, ErrPolicyUnavailable
	}
	var best []knowledgePassage
	for page := 1; ; page++ {
		result, err := s.catalogue(ctx, actor, delivery.ListFilter{Page: page, PageSize: pageSize})
		if err != nil || ctx.Err() != nil {
			return nil, ErrPolicyUnavailable
		}
		for _, lesson := range result.Lessons {
			projected := s.projectPublishedFiltered(lesson, allowedTypes)
			if len(projected) > 0 {
				best = retrieveKnowledge(query, append(best, projected...))
			}
		}
		if len(result.Lessons) < pageSize || page*pageSize >= result.Total {
			return best, nil
		}
	}
}

type sourceScope struct {
	initialEvidence []knowledgePassage
	lessonPassages  []knowledgePassage
	review          *ReviewEvidence
	requiresImage   bool
}

// preflight authorizes the context, checks for approved sources, and caches the
// authorized lesson projection for LessonTeaching so tools reuse one read.
func (s lessonSources) preflight(ctx context.Context, actor string, resource Context, topic string) (sourceScope, error) {
	switch resource.Type {
	case WorldMap:
		const pageSize = 32
		if s.catalogue == nil {
			return sourceScope{}, ErrPolicyUnavailable
		}
		var found bool
		for page := 1; ; page++ {
			result, err := s.catalogue(ctx, actor, delivery.ListFilter{Page: page, PageSize: pageSize})
			if err != nil || ctx.Err() != nil {
				return sourceScope{}, ErrPolicyUnavailable
			}
			for _, lesson := range result.Lessons {
				passages := s.projectPublished(lesson)
				if len(passages) > 0 {
					found = true
					if matches := exactTopicEvidence(topic, passages); len(matches) > 0 || topic == "" {
						return sourceScope{initialEvidence: matches}, nil
					}
				}
			}
			if found || len(result.Lessons) < pageSize || page*pageSize >= result.Total {
				break
			}
		}
		if !found {
			return sourceScope{}, ErrInsufficientContext
		}
		return sourceScope{}, nil
	case QuestionReview:
		resolved, err := s.fromReviewDetailed(ctx, actor, resource)
		if err != nil {
			return sourceScope{}, err
		}
		if len(resolved.passages) == 0 && !resolved.requiresImage {
			return sourceScope{}, ErrInsufficientContext
		}
		return sourceScope{
			lessonPassages: resolved.passages,
			review:         resolved.review,
			requiresImage:  resolved.requiresImage,
		}, nil
	case LessonTeaching:
		passages, err := s.fromTeaching(ctx, actor, resource.ID)
		if err != nil {
			return sourceScope{}, err
		}
		if len(passages) == 0 {
			return sourceScope{}, ErrInsufficientContext
		}
		return sourceScope{initialEvidence: relevantLessonEvidence(topic, passages), lessonPassages: passages}, nil
	default:
		return sourceScope{}, ErrInvalidContext
	}
}

// recheckPassages confirms every retrieved excerpt remains authorized, approved,
// and unchanged at its exact version before fallback or final delivery.
func (s lessonSources) recheckPassages(ctx context.Context, actor string, resource Context, used []knowledgePassage) error {
	if len(used) == 0 {
		return ErrInsufficientContext
	}
	switch resource.Type {
	case WorldMap:
		const pageSize = 32
		if s.catalogue == nil {
			return ErrPolicyUnavailable
		}
		remaining := make(map[string]knowledgePassage, len(used))
		for _, p := range used {
			remaining[p.ID] = p
		}
		for page := 1; ; page++ {
			result, err := s.catalogue(ctx, actor, delivery.ListFilter{Page: page, PageSize: pageSize})
			if err != nil || ctx.Err() != nil {
				return ErrPolicyUnavailable
			}
			for _, lesson := range result.Lessons {
				for _, p := range s.projectPublished(lesson) {
					if want, ok := remaining[p.ID]; ok && p == want {
						delete(remaining, p.ID)
					}
				}
				if len(remaining) == 0 {
					return nil
				}
			}
			if len(result.Lessons) < pageSize || page*pageSize >= result.Total {
				return ErrInsufficientContext
			}
		}
	case QuestionReview:
		passages, err := s.fromReview(ctx, actor, resource)
		if err != nil {
			return err
		}
		for _, p := range used {
			if !slices.Contains(passages, p) {
				return ErrInsufficientContext
			}
		}
		return nil
	case LessonTeaching:
		passages, err := s.fromTeaching(ctx, actor, resource.ID)
		if err != nil {
			return err
		}
		for _, p := range used {
			if !slices.Contains(passages, p) {
				return ErrInsufficientContext
			}
		}
		return nil
	default:
		return ErrInvalidContext
	}
}

func (s lessonSources) findSourceByID(ctx context.Context, actor string, resource Context, sourceID string) (knowledgePassage, bool, error) {
	switch resource.Type {
	case WorldMap:
		const pageSize = 32
		if s.catalogue == nil {
			return knowledgePassage{}, false, ErrPolicyUnavailable
		}
		for page := 1; ; page++ {
			result, err := s.catalogue(ctx, actor, delivery.ListFilter{Page: page, PageSize: pageSize})
			if err != nil || ctx.Err() != nil {
				return knowledgePassage{}, false, ErrPolicyUnavailable
			}
			for _, lesson := range result.Lessons {
				for _, p := range s.projectPublished(lesson) {
					if p.ID == sourceID {
						return p, true, nil
					}
				}
			}
			if len(result.Lessons) < pageSize || page*pageSize >= result.Total {
				return knowledgePassage{}, false, nil
			}
		}
	case QuestionReview:
		passages, err := s.fromReview(ctx, actor, resource)
		if err != nil {
			return knowledgePassage{}, false, err
		}
		for _, p := range passages {
			if p.ID == sourceID {
				return p, true, nil
			}
		}
		return knowledgePassage{}, false, nil
	case LessonTeaching:
		passages, err := s.fromTeaching(ctx, actor, resource.ID)
		if err != nil {
			return knowledgePassage{}, false, err
		}
		for _, p := range passages {
			if p.ID == sourceID {
				return p, true, nil
			}
		}
		return knowledgePassage{}, false, nil
	default:
		return knowledgePassage{}, false, ErrInvalidContext
	}
}

func (s lessonSources) retrieve(ctx context.Context, actor string, request ChatRequest) ([]knowledgePassage, error) {
	var candidates []knowledgePassage
	var err error
	switch request.Context.Type {
	case WorldMap:
		candidates, err = s.fromMap(ctx, actor, request.Message)
	case QuestionReview:
		candidates, err = s.fromReview(ctx, actor, request.Context)
	default:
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
	if request.Action == SuggestPractice {
		return r.resolvePracticeSuggestion(ctx, actor)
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

func (r ContextResolver) resolvePracticeSuggestion(ctx context.Context, actor string) (LearningContext, error) {
	var profile LearnerStudyProfile
	if r.Profile != nil {
		var err error
		profile, err = r.Profile.ReadStudyProfile(ctx, actor)
		if err != nil {
			return LearningContext{}, err
		}
	}
	var unlocked []UnlockedLessonSummary
	if r.sources != nil {
		var err error
		unlocked, err = r.sources.listUnlockedLessons(ctx, actor)
		if err != nil {
			return LearningContext{}, err
		}
	}
	return LearningContext{Profile: &profile, UnlockedLessons: unlocked}, nil
}
