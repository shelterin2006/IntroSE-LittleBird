package birdie

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestActionContexts(t *testing.T) {
	cases := []struct {
		action  Action
		context string
		want    error
	}{
		{ExplainContent, `{"type":"FREE_CHAT"}`, nil},
		{ExplainWithSources, `{"type":"FREE_CHAT"}`, ErrInvalidContext},
		{ExplainWithSources, `{"type":"LESSON_TEACHING","id":"l"}`, nil},
		{ExplainWithSources, `{"type":"LESSON_TEACHING","id":"l","attemptId":"a"}`, ErrInvalidContext},
		{ExplainMistake, `{"type":"FREE_CHAT"}`, ErrInvalidContext},
		{"SUGGEST_PRACTICE", `{"type":"FREE_CHAT"}`, ErrInvalidContext},
		{ExplainContent, `{"type":"QUESTION_REVIEW","id":"q","attemptId":"a"}`, ErrInvalidContext},
		{ExplainMistake, `{"type":"QUESTION_REVIEW","id":"q","attemptId":"a"}`, nil},
		{ExplainWithSources, `{"type":"QUESTION_REVIEW","id":"q","attemptId":"a"}`, nil},
		{"SUGGEST_PRACTICE", `{"type":"QUESTION_REVIEW","id":"q","attemptId":"a"}`, ErrInvalidContext},
		{ExplainContent, `{"type":"NOTEBOOK_WORD","id":"word"}`, ErrContextDisabled},
		{ExplainContent, `{"type":"SPACED_REVIEW_RESULT","id":"result"}`, ErrContextDisabled},
		{"UNKNOWN", `{"type":"FREE_CHAT"}`, ErrInvalidContext},
		{ExplainContent, `{"type":"FREE_CHAT","id":null}`, ErrInvalidContext},
		{ExplainMistake, `{"type":"QUESTION_REVIEW","id":"q"}`, ErrInvalidContext},
		{ExplainMistake, `{"type":"QUESTION_REVIEW","id":"q","attemptId":null}`, ErrInvalidContext},
	}
	for _, tc := range cases {
		t.Run(string(tc.action)+tc.context, func(t *testing.T) {
			body := fmt.Sprintf(`{"action":%q,"context":%s,"message":"Explanation"}`, tc.action, tc.context)
			req, err := DecodeChatRequest(strings.NewReader(body))
			if err == nil {
				err = req.ValidateActionContext()
			}
			if !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestChatRequestBoundaries(t *testing.T) {
	base := `{"action":"EXPLAIN_CONTENT","context":{"type":"FREE_CHAT"},"message":"question"}`
	withText := func(n int) string {
		return strings.Replace(base, "question", strings.Repeat("ắ", n), 1)
	}
	withHistory := func(n int) string {
		return strings.TrimSuffix(base, "}") + `,"history":[` +
			strings.Join(makeHistory(n), ",") + "]}"
	}
	withID := func(n int) string {
		return strings.Replace(base, `"type":"FREE_CHAT"`, `"type":"QUESTION_REVIEW","attemptId":"a","id":"`+strings.Repeat("ắ", n)+`"`, 1)
	}
	cases := []struct {
		name, body string
		want       error
	}{
		{"body at limit", base + strings.Repeat(" ", MaxRequestBytes-len(base)), nil},
		{"body over limit", base + strings.Repeat(" ", MaxRequestBytes-len(base)+1), ErrInvalidRequest},
		{"message at limit", withText(MaxMessageRunes), nil},
		{"message over limit", withText(MaxMessageRunes + 1), ErrInvalidRequest},
		{"blank", strings.Replace(base, "question", "  ", 1), ErrInvalidRequest},
		{"history at limit", withHistory(MaxHistory), nil},
		{"history over limit", withHistory(MaxHistory + 1), ErrInvalidRequest},
		{"forged role", strings.Replace(withHistory(1), "assistant", "system", 1), ErrInvalidRequest},
		{"history body over limit", strings.Replace(withHistory(1), "reply", strings.Repeat("ắ", MaxMessageRunes+1), 1), ErrInvalidRequest},
		{"id at limit", withID(maxIDRunes), nil},
		{"id over limit", withID(maxIDRunes + 1), ErrInvalidContext},
		{"forged actor", strings.Replace(base, `"message":`, `"actor":"other","message":`, 1), ErrInvalidRequest},
		{"trailing JSON", base + "{}", ErrInvalidRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := DecodeChatRequest(strings.NewReader(tc.body))
			if !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
		})
	}
}

func makeHistory(n int) []string {
	entries := make([]string, n)
	for i := range entries {
		entries[i] = `{"role":"assistant","content":"reply"}`
	}
	return entries
}
