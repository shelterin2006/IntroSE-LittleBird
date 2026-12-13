package birdie

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestValidateCandidate(t *testing.T) {
	base := `{"answer":"Giải thích.","examples":[],"keyTakeaway":"","relatedConcepts":[],"recommendedLessonIds":[],"evidenceRefs":[],"followUpQuestions":[]}`
	withLesson := strings.Replace(base, `"recommendedLessonIds":[]`, `"recommendedLessonIds":["allowed"]`, 1)
	withEvidence := strings.Replace(base, `"evidenceRefs":[]`, `"evidenceRefs":["pinned"]`, 1)
	permissions := AllowedReferences{Lessons: map[string]struct{}{"allowed": {}}, Evidence: map[string]struct{}{"pinned": {}}}
	for _, tc := range []struct {
		name, body string
		action     Action
		ok         bool
	}{
		{"valid free chat", base, ExplainContent, true},
		{"valid review reference", withEvidence, ExplainMistake, true},
		{"valid practice link", withLesson, SuggestPractice, true},
		{"free chat evidence", withEvidence, ExplainContent, false},
		{"valid RAG reference", withEvidence, ExplainWithSources, true},
		{"missing RAG source", base, ExplainWithSources, false},
		{"invented RAG source", strings.Replace(withEvidence, "pinned", "invented", 1), ExplainWithSources, false},
		{"duplicate RAG source", strings.Replace(withEvidence, `"pinned"`, `"pinned","pinned"`, 1), ExplainWithSources, false},
		{"review lesson", withLesson, ExplainMistake, false},
		{"unknown practice link", strings.Replace(withLesson, "allowed", "other", 1), SuggestPractice, false},
		{"unknown evidence", strings.Replace(withEvidence, "pinned", "other", 1), ExplainMistake, false},
		{"missing field", strings.Replace(base, `,"followUpQuestions":[]`, "", 1), ExplainContent, false},
		{"null field", strings.Replace(base, `"examples":[]`, `"examples":null`, 1), ExplainContent, false},
		{"invalid JSON", base + "{}", ExplainContent, false},
		{"answer at bound", strings.Replace(base, "Giải thích.", strings.Repeat("ắ", 1800), 1), ExplainContent, true},
		{"answer over bound", strings.Replace(base, "Giải thích.", strings.Repeat("ắ", 1801), 1), ExplainContent, false},
		{"too many concepts", strings.Replace(base, `"relatedConcepts":[]`, `"relatedConcepts":["1","2","3","4","5","6"]`, 1), ExplainContent, false},
		{"example missing language", strings.Replace(base, `"examples":[]`, `"examples":[{"english":"example"}]`, 1), ExplainContent, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ValidateCandidate([]byte(tc.body), tc.action, permissions)
			if (err == nil) != tc.ok {
				t.Fatalf("error = %v, want success = %v", err, tc.ok)
			}
		})
	}
}

// All sizes are measured in decoded Unicode code points.
func TestCandidateFieldLimits(t *testing.T) {
	for _, tc := range []struct {
		field  string
		max    int
		assign func(*ChatResponse, string)
	}{
		{"key", 400, func(r *ChatResponse, v string) { r.KeyTakeaway = v }},
		{"English example", 300, func(r *ChatResponse, v string) { r.Examples = []Example{{English: v, Vietnamese: "dịch"}} }},
		{"Vietnamese example", 300, func(r *ChatResponse, v string) { r.Examples = []Example{{English: "example", Vietnamese: v}} }},
		{"concept", 120, func(r *ChatResponse, v string) { r.RelatedConcepts = []string{v} }},
		{"followup", 200, func(r *ChatResponse, v string) { r.FollowUpQuestions = []string{v} }},
		{"lesson id", 160, func(r *ChatResponse, v string) { r.RecommendedLessonIDs = []string{v} }},
		{"evidence id", 160, func(r *ChatResponse, v string) { r.EvidenceRefs = []string{v} }},
	} {
		t.Run(tc.field, func(t *testing.T) {
			for _, n := range []int{tc.max, tc.max + 1} {
				res := fixtureCandidate()
				value := strings.Repeat("ắ", n)
				tc.assign(&res, value)
				assertCandidate(t, res, AllowedReferences{Lessons: map[string]struct{}{value: {}}, Evidence: map[string]struct{}{value: {}}}, n == tc.max)
			}
		})
	}
}

func TestCandidateListLimits(t *testing.T) {
	for _, tc := range []struct {
		field string
		max   int
		add   func(*ChatResponse)
	}{
		{"examples", 3, func(r *ChatResponse) {
			r.Examples = append(r.Examples, Example{English: "example", Vietnamese: "dịch"})
		}},
		{"concepts", 5, func(r *ChatResponse) { r.RelatedConcepts = append(r.RelatedConcepts, "id") }},
		{"followups", 3, func(r *ChatResponse) { r.FollowUpQuestions = append(r.FollowUpQuestions, "id") }},
		{"lessons", 3, func(r *ChatResponse) { r.RecommendedLessonIDs = append(r.RecommendedLessonIDs, "id") }},
		{"evidence", 16, func(r *ChatResponse) { r.EvidenceRefs = append(r.EvidenceRefs, "id") }},
	} {
		t.Run(tc.field, func(t *testing.T) {
			res := fixtureCandidate()
			for i := 0; i < tc.max; i++ {
				tc.add(&res)
			}
			allow := AllowedReferences{Lessons: map[string]struct{}{"id": {}}, Evidence: map[string]struct{}{"id": {}}}
			assertCandidate(t, res, allow, true)
			tc.add(&res)
			assertCandidate(t, res, allow, false)
		})
	}
}

func fixtureCandidate() ChatResponse {
	return ChatResponse{
		Answer: "answer", Examples: []Example{}, RelatedConcepts: []string{},
		RecommendedLessonIDs: []string{}, EvidenceRefs: []string{}, FollowUpQuestions: []string{},
	}
}

func assertCandidate(t *testing.T, res ChatResponse, allow AllowedReferences, ok bool) {
	t.Helper()
	payload, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ValidateCandidate(payload, SuggestPractice, allow)
	if (err == nil) != ok {
		t.Fatalf("validation error=%v, want success=%v", err, ok)
	}
}
