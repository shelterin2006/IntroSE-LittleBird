package postgres_test

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/grading"
	lessonpostgres "littlebird/server/modules/lessons/persistence/postgres"
	"littlebird/server/modules/lessons/progress"
	"littlebird/server/shared/auth"
)

func TestLessonHistoryPaginatesTiesAndKeepsArchivedResults(t *testing.T) {
	pool := newSchema(t)
	storeLessonFixture(t, pool)
	store := lessonpostgres.NewStore(pool)
	ctx := context.Background()
	at := time.Date(2026, 11, 20, 8, 0, 0, 123456000, time.UTC)
	const earlier = "66000000-0000-4000-8000-000000000011"
	const later = "66000000-0000-4000-8000-000000000012"
	for _, id := range []string{earlier, later} {
		service := attempts.NewService(store, fixedIDs{id: id}, fixedClock{value: at}, attempts.WithGrader(grading.Grade))
		if _, err := service.StartLesson(ctx, storeLearnerA, storeLesson); err != nil {
			t.Fatal(err)
		}
		for range 2 {
			if _, err := service.Submit(ctx, storeLearnerA, id); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err := pool.Exec(ctx, `UPDATE lessons SET status='archived' WHERE id=$1`, storeLesson); err != nil {
		t.Fatal(err)
	}
	router := chi.NewRouter()
	progress.NewHandler(store).Register(router)
	attempts.NewHandler(attempts.NewService(store, lessonpostgres.UUIDGenerator{}, lessonpostgres.Clock{})).Register(router)
	type entry struct {
		AttemptID      string    `json:"attemptId"`
		LessonID       string    `json:"lessonId"`
		ContentVersion int       `json:"contentVersion"`
		SubmittedAt    time.Time `json:"submittedAt"`
		CorrectCount   int       `json:"correctCount"`
		TotalCount     int       `json:"totalCount"`
	}
	type page struct {
		Items      []entry `json:"items"`
		NextCursor *string `json:"nextCursor"`
	}
	request := func(owner, query string) page {
		t.Helper()
		r := httptest.NewRequest("GET", "/progress/me/history?"+query, nil)
		r = r.WithContext(auth.WithPrincipal(r.Context(), auth.Principal{UserID: owner, Role: auth.RoleLearner}))
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		var body struct{ Data page }
		if w.Code != 200 {
			t.Fatalf("history: %d %s", w.Code, w.Body.String())
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		return body.Data
	}
	first := request(storeLearnerA, "limit=1")
	if len(first.Items) != 1 || first.NextCursor == nil ||
		first.Items[0] != (entry{later, storeLesson, 3, at, 0, 2}) {
		t.Fatalf("first page: %+v", first)
	}
	query := "limit=1&cursor=" + url.QueryEscape(*first.NextCursor)
	if second := request(storeLearnerA, query); len(second.Items) != 1 || second.Items[0].AttemptID != earlier || second.NextCursor != nil {
		t.Fatalf("second page: %+v", second)
	}
	if other := request(storeLearnerB, query); other.Items == nil || len(other.Items) != 0 || other.NextCursor != nil {
		t.Fatalf("other owner: %+v", other)
	}
	for _, tc := range []struct {
		owner  string
		status int
	}{{storeLearnerA, 200}, {storeLearnerB, 404}} {
		r := httptest.NewRequest("GET", "/attempts/"+earlier, nil)
		r = r.WithContext(auth.WithPrincipal(r.Context(), auth.Principal{UserID: tc.owner, Role: auth.RoleLearner}))
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		if w.Code != tc.status {
			t.Fatalf("archived attempt detail: %d %s", w.Code, w.Body.String())
		}
	}
	summary, err := progress.Load(ctx, store, storeLearnerA)
	if err != nil || len(summary.Lessons) != 1 || summary.Lessons[0].SubmittedCount != 2 ||
		summary.Lessons[0].LastSubmittedAttemptID == nil || *summary.Lessons[0].LastSubmittedAttemptID != later {
		t.Fatalf("summary: %+v, %v", summary, err)
	}

	// Add older lesson results, plus an assessed diagnostic and an active lesson.
	if _, err := pool.Exec(ctx, `
		WITH seeded AS (
			INSERT INTO lesson_attempts (id,owner_id,kind,target_id,content_version,status,manifest,started_at,submitted_at)
			SELECT gen_random_uuid(), $1, CASE WHEN n=20 THEN 'diagnostic' ELSE 'lesson' END, $2, 2,
				CASE WHEN n=21 THEN 'in_progress' ELSE 'submitted' END, '{}',
				$3::timestamptz - interval '1 day', CASE WHEN n<>21 THEN $3::timestamptz - n * interval '1 second' END
			FROM generate_series(1,21) AS n RETURNING id, status
		)
		INSERT INTO attempt_results (attempt_id,schema_version,total_count,correct_count,incorrect_answered_count,unanswered_count,payload)
		SELECT id,1,1,1,0,0,'{}' FROM seeded WHERE status='submitted'`, storeLearnerA, storeLesson, at); err != nil {
		t.Fatal(err)
	}
	defaultPage := request(storeLearnerA, "")
	if len(defaultPage.Items) != 20 || defaultPage.NextCursor == nil {
		t.Fatalf("default page: %+v", defaultPage)
	}
	if _, err := pool.Exec(ctx, `
		WITH newest AS (
			INSERT INTO lesson_attempts (id,owner_id,kind,target_id,content_version,status,manifest,started_at,submitted_at)
			SELECT gen_random_uuid(),owner_id,kind,target_id,content_version,status,manifest,started_at,submitted_at + interval '1 day'
			FROM lesson_attempts WHERE id=$1 RETURNING id
		)
		INSERT INTO attempt_results (attempt_id,schema_version,total_count,correct_count,incorrect_answered_count,unanswered_count,payload)
		SELECT id,1,1,1,0,0,'{}' FROM newest`, later); err != nil {
		t.Fatal(err)
	}
	lastPage := request(storeLearnerA, "cursor="+url.QueryEscape(*defaultPage.NextCursor))
	all := request(storeLearnerA, "limit=100")
	if len(lastPage.Items) != 1 || lastPage.NextCursor != nil ||
		len(all.Items) != 22 || all.NextCursor != nil || all.Items[21] != lastPage.Items[0] ||
		lastPage.Items[0].ContentVersion != 2 {
		t.Fatalf("last page: %+v; all: %+v", lastPage, all)
	}
}
