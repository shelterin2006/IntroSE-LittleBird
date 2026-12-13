package birdie

import (
	"errors"
	"regexp"
	"strings"
)

var ErrProhibitedData = errors.New("prohibited data in provider input")

var privateContact = regexp.MustCompile(`(?i)[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}|\b(?:\+?[0-9][ .()\-]?){9,15}\b`)
var credentialMarker = regexp.MustCompile(`(?i)\bbearer[ \t]+[a-z0-9_.\-]+|\b(?:gsk|sk|ghp|github_pat)[\-_][a-z0-9_\-]+|-----BEGIN [A-Z ]*PRIVATE KEY-----`)

func checkOutboundText(text, secret string) error {
	if (secret != "" && strings.Contains(text, secret)) ||
		privateContact.MatchString(text) || credentialMarker.MatchString(text) {
		return ErrProhibitedData
	}
	return nil
}

func checkLearningText(request ChatRequest, learning LearningContext, secret string) error {
	texts := []string{request.Message}
	for _, message := range request.History {
		texts = append(texts, message.Content)
	}
	if review := learning.Review; review != nil {
		texts = append(texts, review.Prompt, review.Selected, review.Correct, review.Explanation, review.Transcript, review.Passage)
		texts = append(texts, review.Choices...)
	}
	if practice := learning.Practice; practice != nil {
		texts = append(texts, practice.StartingStage)
		texts = append(texts, practice.Observations...)
		for _, lesson := range practice.Candidates {
			texts = append(texts, lesson.Title)
		}
	}
	for _, passage := range learning.Knowledge {
		texts = append(texts, passage.Title, passage.Text)
	}
	for _, text := range texts {
		if err := checkOutboundText(text, secret); err != nil {
			return err
		}
	}
	return nil
}
