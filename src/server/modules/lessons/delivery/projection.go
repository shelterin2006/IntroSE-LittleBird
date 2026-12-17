package delivery

import "littlebird/server/modules/lessons/attempts"

type LessonSummary struct {
	TeachingOnly bool           `json:"teachingOnly,omitempty"`
	ID           string         `json:"id"`
	Title        string         `json:"title"`
	Description  string         `json:"description"`
	ToeicPart    int            `json:"toeicPart"`
	Skill        attempts.Skill `json:"skill"`
	Version      int            `json:"version"`
}

type LessonPublic struct {
	LessonSummary
	Teachings []attempts.Teaching `json:"teachings,omitempty"`
	Groups    []GroupPublic       `json:"groups"`
	Tutorial  *TutorialPublic     `json:"tutorial,omitempty"`
}

// TutorialPublic is the teaching-only lesson linked to a gig, shown on the gig's briefing page.
type TutorialPublic struct {
	ID          string              `json:"id"`
	Title       string              `json:"title"`
	Description string              `json:"description"`
	Teachings   []attempts.Teaching `json:"teachings"`
}

type ResourcePublic struct {
	ID          string                `json:"id"`
	Version     int                   `json:"version"`
	Kind        attempts.ResourceKind `json:"kind"`
	Role        string                `json:"role"`
	Order       int                   `json:"order"`
	AccessRef   string                `json:"accessRef"`
	Description string                `json:"description,omitempty"`
}

type OptionPublic struct {
	ID    string  `json:"id"`
	Label string  `json:"label"`
	Text  *string `json:"text,omitempty"`
}

type QuestionPublic struct {
	ID                 string                 `json:"id"`
	Version            int                    `json:"version"`
	GroupID            string                 `json:"groupId"`
	Position           int                    `json:"position"`
	Skill              attempts.Skill         `json:"skill"`
	ToeicPart          int                    `json:"toeicPart"`
	Format             attempts.Format        `json:"format"`
	AnswerType         attempts.AnswerType    `json:"answerType"`
	Level              attempts.QuestionLevel `json:"level"`
	LevelName          string                 `json:"levelName"`
	Topic              string                 `json:"topic"`
	SkillTags          []string               `json:"skillTags"`
	Options            []OptionPublic         `json:"options"`
	ResourceRefs       []attempts.VersionRef  `json:"resourceRefs"`
	Prompt             *string                `json:"prompt,omitempty"`
	Instructions       string                 `json:"instructions,omitempty"`
	BlankRef           string                 `json:"blankRef,omitempty"`
	InsertionPositions []string               `json:"insertionPositions,omitempty"`
}

type GroupPublic struct {
	ID           string                   `json:"id"`
	Version      int                      `json:"version"`
	ToeicPart    int                      `json:"toeicPart"`
	Format       attempts.Format          `json:"format"`
	Convention   attempts.GroupConvention `json:"convention"`
	Position     int                      `json:"position"`
	Instructions string                   `json:"instructions,omitempty"`
	Resources    []ResourcePublic         `json:"resources"`
	Questions    []QuestionPublic         `json:"questions"`
	SourceGroup  *attempts.VersionRef     `json:"sourceGroup,omitempty"`
}

func projectSummary(lesson attempts.Lesson) LessonSummary {
	summary := LessonSummary{ID: lesson.ID, Title: lesson.Title, Description: lesson.Description, Version: lesson.Version}
	if len(lesson.Groups) == 0 {
		summary.ToeicPart, summary.Skill = lesson.ToeicPart, lesson.Skill
		summary.TeachingOnly = lesson.IsTeachingOnly()
		return summary
	}
	summary.ToeicPart = lesson.Groups[0].ToeicPart
	if len(lesson.Groups[0].Questions) > 0 {
		summary.Skill = lesson.Groups[0].Questions[0].Skill
	}
	return summary
}

func ProjectLesson(lesson attempts.Lesson) LessonPublic {
	out := LessonPublic{LessonSummary: projectSummary(lesson), Groups: make([]GroupPublic, 0, len(lesson.Groups))}
	for _, teaching := range lesson.Teachings {
		if len(lesson.Groups) == 0 || teaching.DisplayPhase == "before" || teaching.DisplayPhase == "both" {
			out.Teachings = append(out.Teachings, teaching)
		}
	}
	for _, group := range lesson.Groups {
		gp := GroupPublic{
			ID: group.ID, Version: group.Version, ToeicPart: group.ToeicPart, Format: group.Format,
			Convention: group.Convention, Position: group.Position, Instructions: group.Instructions,
			Resources: make([]ResourcePublic, 0, len(group.Resources)), Questions: make([]QuestionPublic, 0, len(group.Questions)),
		}
		if group.SourceGroup != nil {
			value := *group.SourceGroup
			gp.SourceGroup = &value
		}
		visibleResources := make(map[attempts.VersionRef]bool, len(group.Resources))
		for _, resource := range group.Resources {
			if resource.Protected {
				continue
			}
			visibleResources[resource.VersionRef] = true
			gp.Resources = append(gp.Resources, ResourcePublic{ID: resource.ID, Version: resource.Version, Kind: resource.Kind, Role: resource.Role, Order: resource.Position, AccessRef: resource.AccessRef, Description: resource.Description})
		}
		for _, question := range group.Questions {
			qp := QuestionPublic{
				ID: question.ID, Version: question.Version, GroupID: question.GroupID, Position: question.Position,
				Skill: question.Skill, ToeicPart: question.ToeicPart, Format: question.Format, AnswerType: question.AnswerType,
				Level: question.Level, Topic: question.Topic, SkillTags: append([]string{}, question.SkillTags...),
				Options: make([]OptionPublic, 0, len(question.Options)), ResourceRefs: []attempts.VersionRef{},
				Instructions: question.Instructions, BlankRef: question.BlankRef,
				InsertionPositions: append([]string(nil), question.InsertionPositions...),
			}
			for _, ref := range question.ResourceRefs {
				if visibleResources[ref] {
					qp.ResourceRefs = append(qp.ResourceRefs, ref)
				}
			}
			if definition, ok := attempts.DefinitionForLevel(question.Level); ok {
				qp.LevelName = definition.Name
			}
			if question.ToeicPart >= 3 {
				value := question.Prompt
				qp.Prompt = &value
			}
			for _, option := range question.Options {
				op := OptionPublic{ID: option.ID, Label: option.Label}
				if question.ToeicPart >= 3 {
					value := option.Text
					op.Text = &value
				}
				qp.Options = append(qp.Options, op)
			}
			gp.Questions = append(gp.Questions, qp)
		}
		out.Groups = append(out.Groups, gp)
	}
	return out
}
