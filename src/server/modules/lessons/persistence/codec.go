package persistence

import (
	"encoding/json"
	"fmt"
	"slices"

	"littlebird/server/modules/lessons/attempts"
)

type questionSecret struct {
	ID                 string                `json:"id"`
	Version            int                   `json:"version"`
	SpokenPrompt       string                `json:"spokenPrompt,omitempty"`
	CorrectOptionID    string                `json:"correctOptionId"`
	Explanation        string                `json:"explanation"`
	Transcript         string                `json:"transcript,omitempty"`
	Evidence           string                `json:"evidence,omitempty"`
	ReviewResourceRefs []attempts.VersionRef `json:"reviewResourceRefs"`
}

type resourceSecret struct {
	ID      string `json:"id"`
	Version int    `json:"version"`
	Body    string `json:"body"`
}

type lessonEnvelope struct {
	SchemaVersion   int              `json:"schemaVersion,omitempty"`
	Lesson          attempts.Lesson  `json:"lesson"`
	QuestionSecrets []questionSecret `json:"questionSecrets"`
	ResourceSecrets []resourceSecret `json:"resourceSecrets"`
}

type manifestEnvelope struct {
	Manifest        attempts.Manifest `json:"manifest"`
	QuestionSecrets []questionSecret  `json:"questionSecrets"`
	ResourceSecrets []resourceSecret  `json:"resourceSecrets"`
}

// DraftDefinition is the ordered, versioned metadata stored in the existing
// fg04_lesson_manifests.payload row while its lesson is a draft.
type DraftDefinition struct {
	LessonID string           `json:"lessonId"`
	Revision int              `json:"revision"`
	Groups   []attempts.Group `json:"groups"`
}

type draftEnvelope struct {
	SchemaVersion   int              `json:"schemaVersion"`
	Draft           DraftDefinition  `json:"draft"`
	QuestionSecrets []questionSecret `json:"questionSecrets,omitempty"`
	ResourceSecrets []resourceSecret `json:"resourceSecrets"`
}

func EncodeDraft(def DraftDefinition) ([]byte, error) {
	if def.LessonID == "" || def.Revision < 1 {
		return nil, fmt.Errorf("encode draft: lesson identity and positive revision are required")
	}
	clean := DraftDefinition{LessonID: def.LessonID, Revision: def.Revision, Groups: make([]attempts.Group, 0, len(def.Groups))}
	for _, source := range def.Groups {
		group := source
		group.Resources = append([]attempts.Resource(nil), source.Resources...)
		group.Questions = make([]attempts.Question, 0, len(source.Questions))
		for _, item := range source.Questions {
			group.Questions = append(group.Questions, attempts.Question{
				VersionRef: item.VersionRef, Position: item.Position, Level: item.Level,
				Topic: item.Topic, SkillTags: append([]string(nil), item.SkillTags...),
				SpokenPrompt: item.SpokenPrompt, Transcript: item.Transcript, Evidence: item.Evidence,
				ReviewResourceRefs: append([]attempts.VersionRef(nil), item.ReviewResourceRefs...),
				BlankRef:           item.BlankRef, InsertionPositions: append([]string(nil), item.InsertionPositions...),
				ResourceRefs: append([]attempts.VersionRef(nil), item.ResourceRefs...),
			})
		}
		clean.Groups = append(clean.Groups, group)
	}
	questionData, resources := collectSecrets(clean.Groups)
	questionData = slices.DeleteFunc(questionData, func(item questionSecret) bool {
		return item.SpokenPrompt == "" && item.Transcript == "" && item.Evidence == "" && len(item.ReviewResourceRefs) == 0
	})
	return json.Marshal(draftEnvelope{SchemaVersion: 1, Draft: clean, QuestionSecrets: questionData, ResourceSecrets: resources})
}

func DecodeDraft(raw []byte) (DraftDefinition, error) {
	var envelope draftEnvelope
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return DraftDefinition{}, fmt.Errorf("decode draft: %w", err)
	}
	if envelope.SchemaVersion != 1 || envelope.Draft.LessonID == "" || envelope.Draft.Revision < 1 {
		return DraftDefinition{}, fmt.Errorf("decode draft: unsupported version or invalid identity")
	}
	restoreSecrets(envelope.Draft.Groups, envelope.QuestionSecrets, envelope.ResourceSecrets)
	return envelope.Draft, nil
}

func EncodeLesson(lesson attempts.Lesson) ([]byte, error) {
	questions, resources := collectSecrets(lesson.Groups)
	version := 0 // Retain the exact historical envelope for question-only lessons.
	if len(lesson.Teachings) > 0 {
		version = 2
	}
	return json.Marshal(lessonEnvelope{SchemaVersion: version, Lesson: lesson, QuestionSecrets: questions, ResourceSecrets: resources})
}

func DecodeLesson(raw []byte) (attempts.Lesson, error) {
	var envelope lessonEnvelope
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return attempts.Lesson{}, fmt.Errorf("decode stored lesson: %w", err)
	}
	if envelope.SchemaVersion != 0 && envelope.SchemaVersion != 2 {
		return attempts.Lesson{}, fmt.Errorf("decode stored lesson: unsupported schema version %d", envelope.SchemaVersion)
	}
	restoreSecrets(envelope.Lesson.Groups, envelope.QuestionSecrets, envelope.ResourceSecrets)
	return envelope.Lesson, nil
}

func EncodeManifest(manifest attempts.Manifest) ([]byte, error) {
	questions, resources := collectSecrets(manifest.Groups)
	return json.Marshal(manifestEnvelope{Manifest: manifest, QuestionSecrets: questions, ResourceSecrets: resources})
}

func DecodeManifest(raw []byte) (attempts.Manifest, error) {
	var envelope manifestEnvelope
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return attempts.Manifest{}, fmt.Errorf("decode stored manifest: %w", err)
	}
	restoreSecrets(envelope.Manifest.Groups, envelope.QuestionSecrets, envelope.ResourceSecrets)
	return envelope.Manifest, nil
}

func collectSecrets(groups []attempts.Group) ([]questionSecret, []resourceSecret) {
	questions := []questionSecret{}
	resources := []resourceSecret{}
	for _, group := range groups {
		for _, question := range group.Questions {
			questions = append(questions, questionSecret{
				ID: question.ID, Version: question.Version, SpokenPrompt: question.SpokenPrompt,
				CorrectOptionID: question.CorrectOptionID, Explanation: question.Explanation,
				Transcript: question.Transcript, Evidence: question.Evidence,
				ReviewResourceRefs: append([]attempts.VersionRef{}, question.ReviewResourceRefs...),
			})
		}
		for _, resource := range group.Resources {
			resources = append(resources, resourceSecret{ID: resource.ID, Version: resource.Version, Body: resource.Body})
		}
	}
	return questions, resources
}

func restoreSecrets(groups []attempts.Group, questions []questionSecret, resources []resourceSecret) {
	questionByVersion := map[string]questionSecret{}
	for _, question := range questions {
		questionByVersion[versionKey(question.ID, question.Version)] = question
	}
	resourceByVersion := map[string]resourceSecret{}
	for _, resource := range resources {
		resourceByVersion[versionKey(resource.ID, resource.Version)] = resource
	}
	for gi := range groups {
		for qi := range groups[gi].Questions {
			question := &groups[gi].Questions[qi]
			if secret, ok := questionByVersion[versionKey(question.ID, question.Version)]; ok {
				question.SpokenPrompt = secret.SpokenPrompt
				question.CorrectOptionID = secret.CorrectOptionID
				question.Explanation = secret.Explanation
				question.Transcript = secret.Transcript
				question.Evidence = secret.Evidence
				question.ReviewResourceRefs = append([]attempts.VersionRef{}, secret.ReviewResourceRefs...)
			}
		}
		for ri := range groups[gi].Resources {
			resource := &groups[gi].Resources[ri]
			if secret, ok := resourceByVersion[versionKey(resource.ID, resource.Version)]; ok {
				resource.Body = secret.Body
			}
		}
	}
}

func versionKey(id string, version int) string { return fmt.Sprintf("%s@%d", id, version) }
