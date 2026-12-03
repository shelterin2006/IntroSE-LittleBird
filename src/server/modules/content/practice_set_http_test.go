package content

import (
	"net/http"
	"testing"
)

func TestPracticeGenerationRejectsUnauthenticatedAndCallerChosenInputs(t *testing.T) {
	e := newTestEnv(t)
	const request = `{"targetLevel":2,"setKey":"grammar"}`
	e.expect(e.call("", http.MethodPost, practiceTestPath, request), 401, "", nil)
	e.expect(e.call("learner", http.MethodPost, practiceTestPath, request), 403, "", nil)
	for _, field := range []string{"alpha", "weights", "part", "band", "score", "membership"} {
		e.expect(e.admin(http.MethodPost, practiceTestPath, `{"targetLevel":2,"setKey":"grammar","`+field+`":1}`), 400, "", nil)
	}
}
