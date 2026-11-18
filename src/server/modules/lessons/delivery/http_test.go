package delivery_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/delivery"
	"littlebird/server/modules/lessons/testsupport"
)

func TestHTTPGuardStatusAndSerializerDisclosure(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	store := testsupport.NewMemory([]attempts.Lesson{lesson}, &testsupport.SequenceIDs{}, testsupport.FixedClock{})
	handler := testsupport.IdentityMiddleware(delivery.NewHandler(delivery.NewService(store)).Routes())

	tests := []struct {
		name, persona, path string
		status              int
	}{
		{"anonymous", "", "/lessons", http.StatusUnauthorized},
		{"admin", "admin", "/lessons", http.StatusForbidden},
		{"learner list", "learnerA", "/lessons?toeicPart=7", http.StatusOK},
		{"invalid filter", "learnerA", "/lessons?pageSize=101", http.StatusUnprocessableEntity},
		{"missing lesson", "learnerA", "/lessons/missing", http.StatusNotFound},
		{"learner detail", "learnerA", "/lessons/" + lesson.ID, http.StatusOK},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			if tc.persona != "" {
				req.Header.Set(testsupport.PersonaHeader, tc.persona)
			}
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, req)
			if res.Code != tc.status {
				t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
			}
			if contentType := res.Header().Get("Content-Type"); !strings.Contains(contentType, "application/json") && tc.persona != "unknown" {
				t.Fatalf("content-type=%q", contentType)
			}
			if tc.name == "learner detail" {
				body := res.Body.String()
				if !strings.Contains(body, `"level":`) || !strings.Contains(body, `"levelName":`) {
					t.Fatalf("question level missing from %s", body)
				}
				for _, protected := range []string{"correctOptionId", "explanation", "transcript", "rightsBasis", "educationalReviewRef", "Protected project-authored"} {
					if strings.Contains(body, protected) {
						t.Fatalf("protected value %q leaked in %s", protected, body)
					}
				}
				var envelope map[string]any
				if err := json.Unmarshal(res.Body.Bytes(), &envelope); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}
