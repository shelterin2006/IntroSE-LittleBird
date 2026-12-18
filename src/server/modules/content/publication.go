package content

import (
	"cmp"
	"context"
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"

	"littlebird/server/modules/lessons/attempts"
	lessoncontent "littlebird/server/modules/lessons/content"
	"littlebird/server/modules/lessons/persistence"
)

// DeterministicUUID derives a stable RFC 4122 UUID string from namespace + key using SHA-256.
func DeterministicUUID(namespace, key string) string {
	sum := sha256.Sum256([]byte(namespace + ":" + key))
	sum[6] = (sum[6] & 0x0f) | 0x50
	sum[8] = (sum[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", sum[0:4], sum[4:6], sum[6:8], sum[8:10], sum[10:16])
}

// CompileDraftPublication binds FG02's authoritative question rows to the ordered
// group and resource references held in the versioned draft definition. The
// definition must name every original question exactly once. Part 5 legacy flat
// drafts can use their independent question identity as the display group ID.
func CompileDraftPublication(draft Lesson, questions []Question, groups []attempts.Group) ([]byte, error) {
	return CompileDraftPublicationWithTeachings(draft, questions, nil, groups)
}

// CompileDraftPublicationWithTeachings resolves both authoritative FG02 row sets
// against one ordered draft definition before invoking the shared compiler.
func CompileDraftPublicationWithTeachings(draft Lesson, questions []Question, teachings []Teaching, groups []attempts.Group) ([]byte, error) {
	if draft.ID == "" || draft.Version < 1 || draft.Status != StatusDraft {
		return nil, fmt.Errorf("compile publication: a versioned draft lesson is required")
	}
	if err := validateDraftClassification(draft); err != nil {
		return nil, err
	}
	if len(questions) == 0 && len(teachings) == 0 {
		return nil, fmt.Errorf("compile publication: questions or teachings are required")
	}
	if len(groups) == 0 && draft.ToeicPart == 5 {
		for i, q := range questions {
			groups = append(groups, attempts.Group{
				VersionRef: attempts.VersionRef{ID: q.ID, Version: 1}, ToeicPart: 5,
				Format: attempts.FormatSentenceCompletion, Convention: attempts.ConventionStandard,
				LegacyFlatPart5: true, Position: i + 1, Questions: []attempts.Question{{VersionRef: attempts.VersionRef{ID: q.ID, Version: 1}, Position: 1, Level: attempts.LevelNewArrival, BlankRef: "__"}},
			})
		}
	}
	if len(groups) == 0 && (draft.ToeicPart == 6 || draft.ToeicPart == 7) && len(questions) > 0 && questions[0].Passage != nil && strings.TrimSpace(*questions[0].Passage) != "" {
		format := attempts.FormatSinglePassage
		if draft.ToeicPart == 6 {
			format = attempts.FormatTextCompletion
		}
		groupID := DeterministicUUID("littlebird-group-1", draft.ID)
		resID := DeterministicUUID("littlebird-passage-1", draft.ID)
		group := attempts.Group{
			VersionRef: attempts.VersionRef{ID: groupID, Version: 1},
			ToeicPart:  draft.ToeicPart,
			Format:     format,
			Convention: attempts.ConventionStandard,
			Position:   1,
			Resources: []attempts.Resource{{
				VersionRef:  attempts.VersionRef{ID: resID, Version: 1},
				Kind:        attempts.ResourcePassage,
				Role:        "passage",
				Position:    1,
				AccessRef:   "/api/v1/attempts/{attemptId}/resources/" + resID,
				Description: *questions[0].Passage,
				Body:        *questions[0].Passage,
				Available:   true,
				Review: attempts.ReviewRecord{
					Source:         "IntroSE-LittleBird original team content",
					RightsBasis:    "Original project-authored material",
					EducationalRef: "docs/test/TASK-79-teaching-lessons-review-checklist.md",
				},
			}},
		}
		for i, q := range questions {
			blankRef := ""
			if draft.ToeicPart == 6 {
				blankRef = fmt.Sprintf("[%d]", i+1)
			}
			group.Questions = append(group.Questions, attempts.Question{
				VersionRef: attempts.VersionRef{ID: q.ID, Version: 1},
				Position:   i + 1,
				Level:      attempts.LevelNewArrival,
				BlankRef:   blankRef,
			})
		}
		groups = []attempts.Group{group}
	}
	if len(groups) == 0 && len(questions) > 0 {
		return nil, fmt.Errorf("compile publication: ordered group membership and versioned resources are required")
	}
	byID := make(map[string]Question, len(questions))
	for _, q := range questions {
		if q.ID == "" || q.LessonID != draft.ID || byID[q.ID].ID != "" {
			return nil, fmt.Errorf("compile publication: duplicate, missing, or foreign original question ID %q", q.ID)
		}
		byID[q.ID] = q
	}
	compiled := attempts.Lesson{VersionRef: attempts.VersionRef{ID: draft.ID, Version: draft.Version}, Title: draft.Title, Description: draft.Description, Published: true, CreatedAt: draft.CreatedAt.UTC(), Kind: "question"}
	if len(questions) == 0 {
		compiled.Kind = "teaching"
		compiled.ToeicPart, compiled.Skill = draft.ToeicPart, attempts.Skill(draft.Skill)
	}
	for _, row := range teachings {
		if row.LessonID != draft.ID {
			return nil, fmt.Errorf("compile publication: teaching %q belongs to another lesson", row.ID)
		}
		compiled.Teachings = append(compiled.Teachings, attempts.Teaching{ID: row.ID, Kind: row.Kind, Title: row.Title, Body: row.Body, Position: row.Position, DisplayPhase: row.DisplayPhase})
	}
	seen := map[string]bool{}
	for _, source := range groups {
		if source.ToeicPart != draft.ToeicPart {
			return nil, fmt.Errorf("compile publication: group %q has wrong Part", source.ID)
		}
		group := source
		if group.Format == attempts.FormatConversation && group.SpeakerCount == 0 {
			group.SpeakerCount = 2
		}
		group.Questions = nil
		for _, member := range source.Questions {
			q, ok := byID[member.ID]
			if !ok || seen[member.ID] || member.Version < 1 {
				return nil, fmt.Errorf("compile publication: group %q has missing, duplicate, or unversioned question %q", source.ID, member.ID)
			}
			seen[member.ID] = true
			if member.Skill != "" && member.Skill != attempts.Skill(draft.Skill) {
				return nil, fmt.Errorf("compile publication: question %q has wrong skill", member.ID)
			}
			member.GroupID, member.ToeicPart, member.Skill, member.Format = group.ID, group.ToeicPart, attempts.Skill(draft.Skill), group.Format
			member.AnswerType = attempts.AnswerSingleChoice
			member.Prompt, member.Explanation, member.CorrectOptionID = q.Prompt, q.Explanation, q.CorrectOptionID
			member.SourceNumber, member.DifficultyLevel, member.DifficultyStatus = q.SourceNumber, q.DifficultyLevel, q.DifficultyStatus
			member.Options = nil
			for _, option := range q.Options {
				member.Options = append(member.Options, attempts.Option{ID: option.ID, Label: option.Label, Text: option.Text})
			}
			if member.Topic == "" {
				member.Topic = fmt.Sprintf("TOEIC Part %d", draft.ToeicPart)
			}
			if len(member.SkillTags) == 0 {
				member.SkillTags = []string{fmt.Sprintf("part-%d", draft.ToeicPart)}
			}
			if member.Level == 0 {
				return nil, fmt.Errorf("compile publication: question %q requires game level metadata", member.ID)
			}
			if member.Position < 1 {
				return nil, fmt.Errorf("compile publication: question %q requires ordered position", member.ID)
			}
			if draft.ToeicPart == 5 && member.BlankRef == "" {
				member.BlankRef = "__"
			}
			if draft.ToeicPart == 6 && member.BlankRef == "" {
				member.BlankRef = fmt.Sprintf("[%d]", member.Position)
			}
			group.Questions = append(group.Questions, member)
		}
		compiled.Groups = append(compiled.Groups, group)
	}
	if len(seen) != len(byID) {
		return nil, fmt.Errorf("compile publication: draft group membership omits original questions")
	}
	return CompilePublication(compiled)
}

// CompileStoredPublicationCandidate is the shared FG02-row boundary used by
// Admin publication and the importer after their candidate rows are written.
func CompileStoredPublicationCandidate(ctx context.Context, q DBTX, draft Lesson, groups []attempts.Group) ([]byte, error) {
	questions, err := loadQuestions(ctx, q, draft.ID)
	if err != nil {
		return nil, err
	}
	teachings, err := loadTeachings(ctx, q, draft.ID)
	if err != nil {
		return nil, err
	}
	return CompileDraftPublicationWithTeachings(draft, questions, teachings, groups)
}

// PreparePublicationCandidate is shared by Admin and importer preparation.
// The publication transaction is owned by T007.
func PreparePublicationCandidate(draft Lesson, questions []Question, rawDraft []byte) ([]byte, error) {
	return PreparePublicationCandidateWithTeachings(draft, questions, nil, rawDraft)
}

func PreparePublicationCandidateWithTeachings(draft Lesson, questions []Question, teachings []Teaching, rawDraft []byte) ([]byte, error) {
	definition, err := persistence.DecodeDraft(rawDraft)
	if err != nil {
		return nil, err
	}
	if definition.LessonID != draft.ID || definition.Revision != draft.Version {
		return nil, fmt.Errorf("compile publication: draft identity or revision is stale")
	}
	return CompileDraftPublicationWithTeachings(draft, questions, teachings, definition.Groups)
}

// CompileTeachingDraftPublication adapts FG02 teaching rows without creating
// graded groups or keys. The caller supplies the complete lesson-owned row set.
func CompileTeachingDraftPublication(draft Lesson, teachings []Teaching) ([]byte, error) {
	return CompileDraftPublicationWithTeachings(draft, nil, teachings, nil)
}

func validateDraftClassification(draft Lesson) error {
	if draft.ToeicPart < 1 || draft.ToeicPart > 7 || (draft.ToeicPart <= 4 && draft.Skill != SkillListening) || (draft.ToeicPart >= 5 && draft.Skill != SkillReading) {
		return fmt.Errorf("compile publication: lesson Part and skill are incompatible")
	}
	return nil
}

// CompilePublication validates a complete FG04 lesson before producing its
// versioned, private storage envelope. It never emits a partial manifest.
func CompilePublication(lesson attempts.Lesson) ([]byte, error) {
	if len(lesson.Groups) == 0 && len(lesson.Teachings) == 0 {
		return nil, fmt.Errorf("compile publication: questions or teachings are required")
	}
	if len(lesson.Teachings) > 0 {
		lesson.Kind = "question"
		if len(lesson.Groups) == 0 {
			lesson.Kind = "teaching"
		}
		lesson.Teachings = slices.Clone(lesson.Teachings)
		slices.SortFunc(lesson.Teachings, func(a, b attempts.Teaching) int { return cmp.Compare(a.Position, b.Position) })
	}
	if len(lesson.Teachings) > 0 {
		if lesson.Kind != "" && lesson.Kind != "teaching" && lesson.Kind != "question" {
			return nil, fmt.Errorf("compile publication: unsupported lesson kind %q", lesson.Kind)
		}
		if lesson.ID == "" || lesson.Version < 1 || !lesson.Published || strings.TrimSpace(lesson.Title) == "" {
			return nil, fmt.Errorf("compile publication: teaching lesson identity, version, title, and published state are required")
		}
		ids, positions := map[string]bool{}, map[int]bool{}
		validKind := map[string]bool{"vocabulary": true, "grammar": true, "tips_tricks": true, "strategy": true, "examples": true}
		validPhase := map[string]bool{"before": true, "after": true, "both": true}
		for _, teaching := range lesson.Teachings {
			if teaching.ID == "" || ids[teaching.ID] || teaching.Position < 1 || positions[teaching.Position] || !validKind[teaching.Kind] || !validPhase[teaching.DisplayPhase] || strings.TrimSpace(teaching.Title) == "" || strings.TrimSpace(teaching.Body) == "" {
				return nil, fmt.Errorf("compile publication: teaching %q needs unique identity/order and valid kind, phase, title, and body", teaching.ID)
			}
			ids[teaching.ID], positions[teaching.Position] = true, true
		}
	}
	if len(lesson.Groups) == 0 {
		return persistence.EncodeLesson(lesson)
	}
	if lesson.Kind != "" && lesson.Kind != "question" {
		return nil, fmt.Errorf("compile publication: unsupported lesson kind %q", lesson.Kind)
	}
	if err := lessoncontent.ValidateLesson(lesson); err != nil {
		return nil, fmt.Errorf("compile publication: %w", err)
	}
	ids := make(map[string]bool)
	for _, group := range lesson.Groups {
		for _, question := range group.Questions {
			if ids[question.ID] {
				return nil, fmt.Errorf("compile publication: duplicate original question ID %q", question.ID)
			}
			ids[question.ID] = true
		}
	}
	return persistence.EncodeLesson(lesson)
}
