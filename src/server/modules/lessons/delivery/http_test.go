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
			if got := res.Header().Get("Cache-Control"); got != "private, no-store" {
				t.Fatalf("learner-specific lesson response cache policy=%q, want private, no-store", got)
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
				var envelope struct {
					Data map[string]any `json:"data"`
				}
				if err := json.Unmarshal(res.Body.Bytes(), &envelope); err != nil {
					t.Fatal(err)
				}
				for _, required := range []string{"id", "title", "description", "toeicPart", "skill", "version", "groups"} {
					if _, ok := envelope.Data[required]; !ok {
						t.Errorf("OpenAPI field %q missing from lesson response", required)
					}
				}
				for _, unexpected := range []string{"toeicParts", "skills"} {
					if _, ok := envelope.Data[unexpected]; ok {
						t.Errorf("non-OpenAPI field %q present in lesson response", unexpected)
					}
				}
				allowed := map[string]bool{"id": true, "title": true, "description": true, "toeicPart": true, "skill": true, "version": true, "groups": true}
				for field := range envelope.Data {
					if !allowed[field] {
						t.Errorf("additional OpenAPI-disallowed field %q present in lesson response", field)
					}
				}
				if _, ok := envelope.Data["toeicPart"].(float64); !ok {
					t.Errorf("toeicPart type=%T, want JSON number", envelope.Data["toeicPart"])
				}
				if _, ok := envelope.Data["skill"].(string); !ok {
					t.Errorf("skill type=%T, want JSON string", envelope.Data["skill"])
				}
			}
		})
	}
}
