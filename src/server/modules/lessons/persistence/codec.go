package persistence

import (
	"encoding/json"
	"fmt"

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
	Lesson          attempts.Lesson  `json:"lesson"`
	QuestionSecrets []questionSecret `json:"questionSecrets"`
	ResourceSecrets []resourceSecret `json:"resourceSecrets"`
}

type manifestEnvelope struct {
	Manifest        attempts.Manifest `json:"manifest"`
	QuestionSecrets []questionSecret  `json:"questionSecrets"`
	ResourceSecrets []resourceSecret  `json:"resourceSecrets"`
}

func EncodeLesson(lesson attempts.Lesson) ([]byte, error) {
	questions, resources := collectSecrets(lesson.Groups)
	return json.Marshal(lessonEnvelope{Lesson: lesson, QuestionSecrets: questions, ResourceSecrets: resources})
}

func DecodeLesson(raw []byte) (attempts.Lesson, error) {
	var envelope lessonEnvelope
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return attempts.Lesson{}, fmt.Errorf("decode stored lesson: %w", err)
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
