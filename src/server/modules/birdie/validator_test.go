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
	permissions := AllowedReferences{Evidence: map[string]struct{}{"pinned": {}}}
	for _, tc := range []struct {
		name, body string
		action     Action
		ok         bool
	}{
		{"valid free chat", base, ExplainContent, true},
		{"valid review reference", withEvidence, ExplainMistake, true},
		{"free chat lesson suggestion", withLesson, ExplainContent, false},
		{"free chat evidence", withEvidence, ExplainContent, false},
		{"valid RAG reference", withEvidence, ExplainWithSources, true},
		{"missing RAG source", base, ExplainWithSources, false},
		{"invented RAG source", strings.Replace(withEvidence, "pinned", "invented", 1), ExplainWithSources, false},
		{"duplicate RAG source", strings.Replace(withEvidence, `"pinned"`, `"pinned","pinned"`, 1), ExplainWithSources, false},
		{"review lesson", withLesson, ExplainMistake, false},
		{"RAG lesson suggestion", strings.Replace(withLesson, `"evidenceRefs":[]`, `"evidenceRefs":["pinned"]`, 1), ExplainWithSources, false},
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
		{"evidence id", 160, func(r *ChatResponse, v string) { r.EvidenceRefs = []string{v} }},
	} {
		t.Run(tc.field, func(t *testing.T) {
			for _, n := range []int{tc.max, tc.max + 1} {
				res := fixtureCandidate()
				value := strings.Repeat("ắ", n)
				tc.assign(&res, value)
				assertCandidate(t, res, AllowedReferences{Evidence: map[string]struct{}{value: {}}}, n == tc.max)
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
		{"evidence", 16, func(r *ChatResponse) { r.EvidenceRefs = append(r.EvidenceRefs, "id") }},
	} {
		t.Run(tc.field, func(t *testing.T) {
			res := fixtureCandidate()
			for i := 0; i < tc.max; i++ {
				tc.add(&res)
			}
			allow := AllowedReferences{Evidence: map[string]struct{}{"id": {}}}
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
	_, err = ValidateCandidate(payload, ExplainMistake, allow)
	if (err == nil) != ok {
		t.Fatalf("validation error=%v, want success=%v", err, ok)
	}
}

func TestValidateAgentSchemasAndCitations(t *testing.T) {
	allowedTools := map[string]bool{ToolSearchCatalogue: true, ToolGetSourceExcerpt: true}
	allowedRefs := AllowedReferences{Evidence: map[string]struct{}{
		"s1": {}, "s2": {}, "s3": {}, "s4": {}, "s5": {},
	}}

	// ValidateAgentPlan
	if plan, err := ValidateAgentPlan([]byte(`{"decision":"abstain","toolCalls":[]}`), allowedTools); err != nil || plan.Decision != "abstain" {
		t.Fatalf("valid abstain plan failed: %+v %v", plan, err)
	}
	if plan, err := ValidateAgentPlan([]byte(`{"decision":"retrieve","toolCalls":[{"tool":"search_catalogue","query":"since and for","contentTypes":["teaching"],"sourceId":""}]}`), allowedTools); err != nil || len(plan.ToolCalls) != 1 {
		t.Fatalf("valid retrieve plan failed: %+v %v", plan, err)
	}
	for _, bad := range []string{
		`{"decision":"retrieve","toolCalls":[]}`,
		`{"decision":"abstain","toolCalls":[{"tool":"search_catalogue","query":"x","contentTypes":[],"sourceId":""}]}`,
		`{"decision":"retrieve","toolCalls":[{"tool":"search_lesson","query":"x","contentTypes":[],"sourceId":""}]}`,
		`{"decision":"retrieve","toolCalls":[{"tool":"search_catalogue","query":"a","contentTypes":[],"sourceId":""},{"tool":"search_catalogue","query":"b","contentTypes":[],"sourceId":""},{"tool":"search_catalogue","query":"c","contentTypes":[],"sourceId":""}]}`,
	} {
		if _, err := ValidateAgentPlan([]byte(bad), allowedTools); err == nil {
			t.Errorf("expected invalid plan for %s", bad)
		}
	}

	// ValidateAgentStep (flat grader/router: answer, refine, direct_llm, abstain)
	if step, err := ValidateAgentStep([]byte(`{"decision":"answer","toolCalls":[]}`), allowedTools, true, 1); err != nil || step.Decision != "answer" {
		t.Fatalf("valid answer step failed: %+v %v", step, err)
	}
	if _, err := ValidateAgentStep([]byte(`{"decision":"answer","toolCalls":[]}`), allowedTools, false, 1); err == nil {
		t.Fatal("answer step must fail when workingEvidence is empty")
	}
	if step, err := ValidateAgentStep([]byte(`{"decision":"refine","toolCalls":[{"tool":"get_source_excerpt","query":"","contentTypes":[],"sourceId":"s1"}]}`), allowedTools, true, 1); err != nil || step.Decision != "refine" {
		t.Fatalf("valid refine step failed: %+v %v", step, err)
	}
	if _, err := ValidateAgentStep([]byte(`{"decision":"refine","toolCalls":[{"tool":"get_source_excerpt","query":"","contentTypes":[],"sourceId":"s1"}]}`), allowedTools, true, 0); err == nil {
		t.Fatal("refine must be rejected when remainingRounds == 0")
	}
	if step, err := ValidateAgentStep([]byte(`{"decision":"direct_llm","toolCalls":[]}`), allowedTools, false, 1); err != nil || step.Decision != "direct_llm" {
		t.Fatalf("valid direct_llm step failed: %+v %v", step, err)
	}
	if plan, err := ValidateAgentPlan([]byte(`{"decision":"direct_llm","toolCalls":[]}`), allowedTools); err != nil || plan.Decision != "direct_llm" {
		t.Fatalf("valid direct_llm plan failed: %+v %v", plan, err)
	}

	// ValidateAgentFinal (flat grounded birdie_response with 1-4 distinct refs)
	validResp := `{"answer":"Giải thích.","examples":[],"keyTakeaway":"","relatedConcepts":[],"recommendedLessonIds":[],"evidenceRefs":["s1","s2","s3","s4"],"followUpQuestions":[]}`
	if final, err := ValidateAgentFinal([]byte(validResp), allowedRefs); err != nil || len(final.EvidenceRefs) != 4 {
		t.Fatalf("valid 4-source final answer failed: %+v %v", final, err)
	}
	fiveRefs := strings.Replace(validResp, `"s4"`, `"s4","s5"`, 1)
	if _, err := ValidateAgentFinal([]byte(fiveRefs), allowedRefs); err == nil {
		t.Fatal("expected rejection for >4 citations")
	}
	dupRefs := strings.Replace(validResp, `"s4"`, `"s1"`, 1)
	if _, err := ValidateAgentFinal([]byte(dupRefs), allowedRefs); err == nil {
		t.Fatal("expected rejection for duplicate citations across 4 refs")
	}
	if _, err := ValidateAgentFinal([]byte(`{"decision":"answer","response":null}`), allowedRefs); err == nil {
		t.Fatal("wrapper with null response must fail flat ValidateAgentFinal")
	}
}
