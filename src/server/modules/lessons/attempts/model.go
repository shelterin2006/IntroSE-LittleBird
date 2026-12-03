// Package attempts defines the storage-independent FG04 lesson and attempt domain.
package attempts

import "time"

type Skill string
type Format string
type AnswerType string
type QuestionLevel int
type GroupConvention string
type ResourceKind string
type AttemptKind string
type AttemptStatus string

const (
	SkillListening Skill = "listening"
	SkillReading   Skill = "reading"

	FormatPhotoDescription   Format = "PHOTO_DESCRIPTION"
	FormatQuestionResponse   Format = "QUESTION_RESPONSE"
	FormatConversation       Format = "CONVERSATION"
	FormatShortTalk          Format = "SHORT_TALK"
	FormatSentenceCompletion Format = "SENTENCE_COMPLETION"
	FormatTextCompletion     Format = "TEXT_COMPLETION"
	FormatSinglePassage      Format = "SINGLE_PASSAGE"
	FormatDoublePassage      Format = "DOUBLE_PASSAGE"
	FormatTriplePassage      Format = "TRIPLE_PASSAGE"

	AnswerSingleChoice AnswerType = "SINGLE_CHOICE"

	LevelNewArrival       QuestionLevel = 1
	LevelStreetKid        QuestionLevel = 2
	LevelMercenary        QuestionLevel = 3
	LevelAfterlifeRegular QuestionLevel = 4
	LevelNetrunner        QuestionLevel = 5
	LevelSolo             QuestionLevel = 6
	LevelEliteMerc        QuestionLevel = 7
	LevelLegend           QuestionLevel = 8
	LevelCorpoElite       QuestionLevel = 9
	LevelNightCityLegend  QuestionLevel = 10

	ConventionStandard GroupConvention = "standard"
	ConventionSubset   GroupConvention = "instructional_subset"

	ResourceAudio    ResourceKind = "audio"
	ResourcePhoto    ResourceKind = "photo"
	ResourceGraphic  ResourceKind = "graphic"
	ResourcePassage  ResourceKind = "passage"
	ResourceDocument ResourceKind = "document"

	AttemptLesson     AttemptKind = "lesson"
	AttemptDiagnostic AttemptKind = "diagnostic"

	StatusInProgress AttemptStatus = "in_progress"
	StatusSubmitted  AttemptStatus = "submitted"
)

// VersionRef identifies immutable content. Version is always positive.
type VersionRef struct {
	ID      string `json:"id"`
	Version int    `json:"version"`
}

// ReviewRecord proves that required review metadata exists. The validator does not
// claim that the educational or rights decision is correct; that remains FG02-owned.
type ReviewRecord struct {
	Source         string `json:"source"`
	RightsBasis    string `json:"rightsBasis"`
	EducationalRef string `json:"educationalReviewRef"`
}

// LevelDefinition is the canonical ten-level learning progression. Experience is cumulative;
// Level 10 has no upper bound. It classifies content but does not award experience.
type LevelDefinition struct {
	Level               QuestionLevel `json:"level"`
	Name                string        `json:"name"`
	MinExperience       int           `json:"minExperience"`
	MaxExperience       *int          `json:"maxExperience,omitempty"`
	Focus               string        `json:"focus"`
	TargetFullMockScore *int          `json:"targetFullMockScore,omitempty"`
}

const ExperienceToNightCityLegend = 7500

var questionLevels = []LevelDefinition{
	levelDefinition(LevelNewArrival, "New Arrival", 0, 199, "Basic vocabulary, pronouns, verbs, and simple sentences"),
	levelDefinition(LevelStreetKid, "Street Kid", 200, 499, "Basic grammar, question-response, and Listening Part 1"),
	levelDefinition(LevelMercenary, "Mercenary", 500, 999, "Parts of speech, verb tenses, prepositions, and Listening Part 2"),
	levelDefinition(LevelAfterlifeRegular, "Afterlife Regular", 1000, 1699, "Incomplete sentences and short passages"),
	levelDefinition(LevelNetrunner, "Netrunner", 1700, 2499, "Keywords, grammar, and reading comprehension"),
	levelDefinition(LevelSolo, "Solo", 2500, 3499, "Listening Parts 3-4 and Reading Parts 6-7"),
	levelDefinition(LevelEliteMerc, "Elite Merc", 3500, 4699, "Paraphrase, inference, and time management"),
	levelDefinition(LevelLegend, "Legend", 4700, 5999, "Advanced practice with improved accuracy and speed"),
	levelDefinition(LevelCorpoElite, "Corpo Elite", 6000, 7499, "Accuracy, speed, and full 200-question mock preparation"),
	{Level: LevelNightCityLegend, Name: "Night City Legend", MinExperience: ExperienceToNightCityLegend, Focus: "Completion target with at least 650 on an approved full mock", TargetFullMockScore: intPointer(650)},
}

func levelDefinition(level QuestionLevel, name string, min, max int, focus string) LevelDefinition {
	upper := max
	return LevelDefinition{Level: level, Name: name, MinExperience: min, MaxExperience: &upper, Focus: focus}
}

func intPointer(value int) *int { return &value }

func DefinitionForLevel(level QuestionLevel) (LevelDefinition, bool) {
	if level < LevelNewArrival || level > LevelNightCityLegend {
		return LevelDefinition{}, false
	}
	return cloneLevelDefinition(questionLevels[int(level)-1]), true
}

func LevelForExperience(experience int) (LevelDefinition, bool) {
	if experience < 0 {
		return LevelDefinition{}, false
	}
	for _, definition := range questionLevels {
		if definition.MaxExperience == nil || experience <= *definition.MaxExperience {
			return cloneLevelDefinition(definition), true
		}
	}
	return LevelDefinition{}, false
}

func QuestionLevelCatalog() []LevelDefinition {
	catalog := make([]LevelDefinition, len(questionLevels))
	for i, definition := range questionLevels {
		catalog[i] = cloneLevelDefinition(definition)
	}
	return catalog
}

func cloneLevelDefinition(definition LevelDefinition) LevelDefinition {
	copy := definition
	if definition.MaxExperience != nil {
		value := *definition.MaxExperience
		copy.MaxExperience = &value
	}
	if definition.TargetFullMockScore != nil {
		value := *definition.TargetFullMockScore
		copy.TargetFullMockScore = &value
	}
	return copy
}

type Resource struct {
	VersionRef
	Kind        ResourceKind `json:"kind"`
	Role        string       `json:"role"`
	Position    int          `json:"position"`
	AccessRef   string       `json:"accessRef"`
	Description string       `json:"description,omitempty"`
	Available   bool         `json:"available"`
	Protected   bool         `json:"protected"`
	Review      ReviewRecord `json:"review"`
	// Body is server-only fixture/source content. Public projection must never copy it blindly.
	Body string `json:"-"`
}

type Option struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Text  string `json:"text"`
}

type Question struct {
	VersionRef
	SourceNumber       *int          `json:"sourceNumber,omitempty"`
	DifficultyLevel    *int          `json:"difficultyLevel,omitempty"`
	DifficultyStatus   *string       `json:"difficultyStatus,omitempty"`
	GroupID            string        `json:"groupId"`
	Position           int           `json:"position"`
	Skill              Skill         `json:"skill"`
	ToeicPart          int           `json:"toeicPart"`
	Format             Format        `json:"format"`
	AnswerType         AnswerType    `json:"answerType"`
	Level              QuestionLevel `json:"level"`
	Topic              string        `json:"topic"`
	SkillTags          []string      `json:"skillTags"`
	Prompt             string        `json:"prompt,omitempty"`
	SpokenPrompt       string        `json:"-"`
	Instructions       string        `json:"instructions,omitempty"`
	Options            []Option      `json:"options"`
	CorrectOptionID    string        `json:"-"`
	Explanation        string        `json:"-"`
	Transcript         string        `json:"-"`
	Evidence           string        `json:"-"`
	ResourceRefs       []VersionRef  `json:"resourceRefs"`
	ReviewResourceRefs []VersionRef  `json:"-"`
	BlankRef           string        `json:"blankRef,omitempty"`
	InsertionPositions []string      `json:"insertionPositions,omitempty"`
}

type Group struct {
	VersionRef
	LegacyFlatPart5 bool            `json:"legacyFlatPart5,omitempty"`
	ToeicPart       int             `json:"toeicPart"`
	Format          Format          `json:"format"`
	Convention      GroupConvention `json:"convention"`
	Position        int             `json:"position"`
	Instructions    string          `json:"instructions,omitempty"`
	SpeakerCount    int             `json:"speakerCount,omitempty"`
	SourceGroup     *VersionRef     `json:"sourceGroup,omitempty"`
	Resources       []Resource      `json:"resources"`
	Questions       []Question      `json:"questions"`
}

type Lesson struct {
	VersionRef
	CompletionEXP int        `json:"completionExp,omitempty"`
	ToeicPart     int        `json:"toeicPart,omitempty"`
	Skill         Skill      `json:"skill,omitempty"`
	Title         string     `json:"title"`
	Description   string     `json:"description"`
	Published     bool       `json:"published"`
	CreatedAt     time.Time  `json:"createdAt"`
	Groups        []Group    `json:"groups"`
	Kind          string     `json:"kind,omitempty"`
	Teachings     []Teaching `json:"teachings,omitempty"`
}

func (l Lesson) IsTeachingOnly() bool { return len(l.Groups) == 0 && len(l.Teachings) > 0 }

// Teaching is lesson-owned instructional content. It has no graded attempt.
type Teaching struct {
	ID           string `json:"id"`
	Kind         string `json:"kind"`
	Title        string `json:"title"`
	Body         string `json:"body"`
	Position     int    `json:"position"`
	DisplayPhase string `json:"displayPhase"`
}

// Manifest is the immutable source snapshot used for one attempt.
type Manifest struct {
	Kind           AttemptKind        `json:"kind"`
	Target         VersionRef         `json:"target"`
	CompletionEXP  int                `json:"completionExp,omitempty"`
	PlaybackPolicy string             `json:"playbackPolicy"`
	Practice       *PracticePlacement `json:"practicePlacement,omitempty"`
	Groups         []Group            `json:"groups"`
}

type PracticePlacement struct {
	LocationID  string `json:"locationId"`
	PlacementID string `json:"placementId"`
	Title       string `json:"title"`
}

type Answer struct {
	QuestionID       string `json:"questionId"`
	SelectedOptionID string `json:"selectedOptionId"`
}

// QuestContext identifies an attempt bound to an authorized Quest activity.
type QuestContext struct {
	ContractVersion string `json:"contractVersion"`
	QuestID         string `json:"questId"`
	CheckpointID    string `json:"checkpointId"`
	AttemptID       string `json:"attemptId"`
	SubmitPending   bool   `json:"submitPending,omitempty"`
}

type Attempt struct {
	ID           string        `json:"id"`
	OwnerID      string        `json:"-"`
	Manifest     Manifest      `json:"manifest"`
	Status       AttemptStatus `json:"status"`
	Answers      []Answer      `json:"answers"`
	StartedAt    time.Time     `json:"startedAt"`
	SubmittedAt  *time.Time    `json:"submittedAt"`
	Result       *Result       `json:"result,omitempty"`
	QuestContext *QuestContext `json:"questContext,omitempty"`
}
