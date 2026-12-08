package attempts_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/testsupport"
)

func TestPreparedStartRejectsStaleAndTeachingOnly(t *testing.T) {
	const lessonID = "11111111-1111-4111-8111-111111111111"
	const teachingID = "22222222-2222-4222-8222-222222222222"
	grade := testsupport.ExpandedLesson()
	grade.ID = lessonID
	teaching := attempts.Lesson{VersionRef: attempts.VersionRef{ID: teachingID, Version: 1}, Title: "Teaching", Published: true, Teachings: []attempts.Teaching{{ID: "section"}}}
	ids := &testsupport.SequenceIDs{Prefix: "prepared"}
	clock := testsupport.FixedClock{}
	store := testsupport.NewMemory([]attempts.Lesson{grade, teaching}, ids, clock)
	handler := testsupport.IdentityMiddleware(attempts.NewHandler(attempts.NewService(store, ids, clock)).Routes())
	cases := []struct {
		id, version, code string
		status            int
	}{
		{lessonID, "2", "STALE_VERSION", 409},
		{teachingID, "1", "WRONG_ACTIVITY_KIND", 409},
		{lessonID, "1", "prepared-1", 201},
	}
	for _, c := range cases {
		req := httptest.NewRequest(http.MethodPost, "/lessons/"+c.id+"/prepared-attempts", strings.NewReader(`{"targetId":"`+c.id+`","version":`+c.version+`}`))
		req.Header.Set(testsupport.PersonaHeader, "learnerA")
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != c.status || !strings.Contains(res.Body.String(), c.code) || strings.Contains(res.Body.String(), "correctOptionId") {
			t.Fatalf("status=%d want=%d body=%s", res.Code, c.status, res.Body.String())
		}
		if c.status == http.StatusCreated && !strings.Contains(res.Body.String(), `"playbackPolicy":"restricted"`) {
			t.Fatalf("prepared attempt must restrict playback: %s", res.Body.String())
		}
	}
}

func TestPreparedStartSnapshotsLessonCompletionEXP(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	lesson.CompletionEXP = 30
	ids := &testsupport.SequenceIDs{Prefix: "prepared"}
	clock := testsupport.FixedClock{}
	store := testsupport.NewMemory([]attempts.Lesson{lesson}, ids, clock)
	service := attempts.NewService(store, ids, clock)

	attempt, err := service.StartPreparedLesson(context.Background(), "learnerA", lesson.VersionRef, "")
	if err != nil {
		t.Fatal(err)
	}
	if got := attempt.Manifest.CompletionEXP; got != lesson.CompletionEXP {
		t.Fatalf("prepared attempt completion EXP = %d, want %d", got, lesson.CompletionEXP)
	}
}
