package delivery_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/delivery"
	"littlebird/server/modules/lessons/testsupport"
	"littlebird/server/shared/auth"
	"littlebird/server/shared/contentlang"
)

type stubTranslations struct {
	data map[string]map[string]map[string]contentlang.Translation
}

func (s stubTranslations) Lookup(_ context.Context, entityType, lang string, ids []string) (map[string]contentlang.Translation, error) {
	byEntity := s.data[entityType][lang]
	out := make(map[string]contentlang.Translation)
	for _, id := range ids {
		if tr, ok := byEntity[id]; ok {
			out[id] = tr
		}
	}
	return out, nil
}

// tutorialStore links gig lessons to their tutorials on top of the in-memory content store.
type tutorialStore struct {
	*testsupport.Memory
	tutorials map[string]attempts.Lesson
}

func (s tutorialStore) LessonTutorial(_ context.Context, lessonID string) (attempts.Lesson, error) {
	if tutorial, ok := s.tutorials[lessonID]; ok {
		return tutorial, nil
	}
	return attempts.Lesson{}, attempts.ErrNotFound
}

func TestDeliveryAttachesLocalizedTutorialToItsGigOnly(t *testing.T) {
	gig := testsupport.ExpandedLesson()
	other := testsupport.ExpandedLesson()
	other.ID = "other-gig"
	tutorial := attempts.Lesson{
		VersionRef: attempts.VersionRef{ID: "tutorial-1", Version: 1}, Published: true,
		Title: "Tutorial · Part 5 · Word forms", Description: "Canonical summary", ToeicPart: 5, Skill: attempts.SkillReading,
		Teachings: []attempts.Teaching{
			{ID: "tt-1", Kind: "strategy", Title: "1 · Goal & game plan", Body: "Plan", DisplayPhase: "before", Position: 1},
			{ID: "tt-4", Kind: "tips_tricks", Title: "4 · Tips & traps", Body: "Traps", DisplayPhase: "both", Position: 2},
		},
	}
	store := tutorialStore{
		Memory:    testsupport.NewMemory([]attempts.Lesson{gig, other}, &testsupport.SequenceIDs{}, testsupport.FixedClock{}),
		tutorials: map[string]attempts.Lesson{gig.ID: tutorial},
	}
	tr := stubTranslations{data: map[string]map[string]map[string]contentlang.Translation{
		contentlang.EntityLesson:   {"vi": {"tutorial-1": {Title: "Hướng dẫn · Part 5 · Từ loại", Body: "Tóm tắt"}}},
		contentlang.EntityTeaching: {"vi": {"tt-4": {Title: "4 · Mẹo & bẫy thường gặp", Body: "Bẫy"}}},
	}}
	handler := delivery.NewHandler(delivery.NewService(store)).WithTranslations(tr).Routes()
	get := func(id string) delivery.LessonPublic {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/lessons/"+id, nil)
		req.Header.Set(contentlang.HeaderName, "vi")
		req = req.WithContext(auth.WithPrincipal(req.Context(), auth.Principal{UserID: "learner-1", Role: auth.RoleLearner}))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d %s", id, rec.Code, rec.Body)
		}
		var body struct{ Data delivery.LessonPublic }
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		return body.Data
	}

	withTutorial := get(gig.ID)
	got := withTutorial.Tutorial
	if got == nil || got.ID != "tutorial-1" || got.Title != "Hướng dẫn · Part 5 · Từ loại" || got.Description != "Tóm tắt" {
		t.Fatalf("tutorial header = %+v", got)
	}
	if len(got.Teachings) != 2 || got.Teachings[0].Title != "1 · Goal & game plan" || got.Teachings[1].Title != "4 · Mẹo & bẫy thường gặp" || got.Teachings[1].Body != "Bẫy" {
		t.Fatalf("tutorial sections = %+v", got.Teachings)
	}
	if without := get(other.ID); without.Tutorial != nil {
		t.Fatalf("gig without a linked tutorial got %+v", without.Tutorial)
	}
}

func TestDeliveryLocalizesLessonAndTeachingsByHeaderAndQuery(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	lesson.Teachings = []attempts.Teaching{
		{ID: "t-1", Kind: "strategy", Title: "Canonical Title", Body: "Canonical Body", DisplayPhase: "before", Position: 1},
	}
	repo := testsupport.NewMemory([]attempts.Lesson{lesson}, &testsupport.SequenceIDs{}, testsupport.FixedClock{})
	tr := stubTranslations{
		data: map[string]map[string]map[string]contentlang.Translation{
			contentlang.EntityLesson: {
				"vi": {
					lesson.ID: {Title: "Tiêu đề Tiếng Việt", Body: "Mô tả Tiếng Việt"},
				},
			},
			contentlang.EntityTeaching: {
				"vi": {
					"t-1": {Title: "Mẹo Part 5", Body: "Nội dung bài giảng Tiếng Việt"},
				},
			},
		},
	}
	handler := delivery.NewHandler(delivery.NewService(repo)).WithTranslations(tr).Routes()

	withLearner := func(req *http.Request) *http.Request {
		return req.WithContext(auth.WithPrincipal(req.Context(), auth.Principal{UserID: "learner-1", Role: auth.RoleLearner}))
	}

	// 1. No lang -> canonical values unchanged.
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, withLearner(httptest.NewRequest(http.MethodGet, "/lessons/"+lesson.ID, nil)))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var canonical struct{ Data delivery.LessonPublic }
	if err := json.Unmarshal(rec.Body.Bytes(), &canonical); err != nil {
		t.Fatal(err)
	}
	if canonical.Data.Title != lesson.Title || canonical.Data.Teachings[0].Title != "Canonical Title" {
		t.Fatalf("expected canonical lesson, got %+v", canonical.Data)
	}

	// 2. X-Content-Lang: vi -> Vietnamese overlay applied.
	reqVi := withLearner(httptest.NewRequest(http.MethodGet, "/lessons/"+lesson.ID, nil))
	reqVi.Header.Set(contentlang.HeaderName, "vi")
	recVi := httptest.NewRecorder()
	handler.ServeHTTP(recVi, reqVi)
	var localized struct{ Data delivery.LessonPublic }
	if err := json.Unmarshal(recVi.Body.Bytes(), &localized); err != nil {
		t.Fatal(err)
	}
	if localized.Data.Title != "Tiêu đề Tiếng Việt" || localized.Data.Description != "Mô tả Tiếng Việt" {
		t.Fatalf("lesson not localized: %+v", localized.Data.LessonSummary)
	}
	if localized.Data.Teachings[0].Title != "Mẹo Part 5" || localized.Data.Teachings[0].Body != "Nội dung bài giảng Tiếng Việt" {
		t.Fatalf("teaching not localized: %+v", localized.Data.Teachings[0])
	}

	// 3. ?lang=en without en translation -> graceful fallback to canonical.
	recEn := httptest.NewRecorder()
	handler.ServeHTTP(recEn, withLearner(httptest.NewRequest(http.MethodGet, "/lessons/"+lesson.ID+"?lang=en", nil)))
	var fallback struct{ Data delivery.LessonPublic }
	if err := json.Unmarshal(recEn.Body.Bytes(), &fallback); err != nil {
		t.Fatal(err)
	}
	if fallback.Data.Title != lesson.Title || fallback.Data.Teachings[0].Body != "Canonical Body" {
		t.Fatalf("expected graceful fallback, got %+v", fallback.Data)
	}
}
