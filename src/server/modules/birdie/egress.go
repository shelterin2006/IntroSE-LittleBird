package birdie

import (
	"errors"
	"regexp"
	"strings"
)

var ErrProhibitedData = errors.New("prohibited data in provider input")

var privateContact = regexp.MustCompile(`(?i)[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}|\b(?:\+?[0-9][ .()\-]?){9,15}\b`)
var credentialMarker = regexp.MustCompile(`(?i)\bbearer[ \t]+[a-z0-9_.\-]+|\b(?:gsk|sk|ghp|github_pat|cfut|xpl)[\-_][a-z0-9_\-]+|\bAIza[a-z0-9_\-]{35}|\bAQ\.[a-z0-9_\-]{30,}|-----BEGIN [A-Z ]*PRIVATE KEY-----`)
var sensitiveAssignment = regexp.MustCompile(`(?i)\b(?:password|passwd|passcode|secret[ \t_-]+(?:key|token|password|code|value)|api[ \t_-]*key|access[ \t_-]*token|auth[ \t_-]*token|private[ \t_-]*key|otp)\b[ \t]*(?:is|=|:)[ \t]*["']?\S{4,}["']?`)
var syntheticSecretValue = regexp.MustCompile(`(?i)\bsecret\b[ \t]*(?:is|=|:)[ \t]*["']?[a-z0-9_\-]*[0-9_][a-z0-9_\-]{2,}["']?`)

func checkOutboundText(text, secret string) error {
	if (secret != "" && strings.Contains(text, secret)) ||
		privateContact.MatchString(text) ||
		credentialMarker.MatchString(text) ||
		sensitiveAssignment.MatchString(text) ||
		syntheticSecretValue.MatchString(text) {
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
