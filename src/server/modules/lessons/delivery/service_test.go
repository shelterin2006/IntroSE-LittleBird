package delivery_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/delivery"
	"littlebird/server/modules/lessons/testsupport"
)

func TestServiceProjectsAllFormatsWithoutProtectedPartOneTwoText(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	store := testsupport.NewMemory([]attempts.Lesson{lesson}, &testsupport.SequenceIDs{Prefix: "id"}, testsupport.FixedClock{})
	service := delivery.NewService(store)
	got, err := service.Detail(context.Background(), "learner", lesson.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Groups) != 10 {
		t.Fatalf("groups=%d", len(got.Groups))
	}
	formats := map[attempts.Format]bool{}
	for _, group := range got.Groups {
		formats[group.Format] = true
		for _, question := range group.Questions {
			if question.ToeicPart <= 2 {
				if question.Prompt != nil {
					t.Fatalf("Part %d prompt leaked", question.ToeicPart)
				}
				for _, option := range question.Options {
					if option.Text != nil {
						t.Fatalf("Part %d option text leaked", question.ToeicPart)
					}
				}
			} else {
				if question.Prompt == nil {
					t.Fatalf("Part %d prompt missing", question.ToeicPart)
				}
				for _, option := range question.Options {
					if option.Text == nil {
						t.Fatalf("Part %d option text missing", question.ToeicPart)
					}
				}
			}
		}
	}
	if len(formats) != 9 {
		t.Fatalf("formats=%d", len(formats))
	}
}

func TestProjectLessonOmitsProtectedResourceAndNestedReference(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	group := &lesson.Groups[0]
	secret := attempts.Resource{VersionRef: attempts.VersionRef{ID: "secret-resource-marker", Version: 9}, Kind: attempts.ResourceAudio, Role: "review", Position: 99, AccessRef: "secret-url-marker", Protected: true, Available: true}
	group.Resources = append(group.Resources, secret)
	group.Questions[0].ResourceRefs = append(group.Questions[0].ResourceRefs, secret.VersionRef)
	public := delivery.ProjectLesson(lesson)
	serialized, err := json.Marshal(public)
	if err != nil || strings.Contains(string(serialized), "secret-resource-marker") || strings.Contains(string(serialized), "secret-url-marker") {
		t.Fatalf("protected marker in serialized lesson: %s %v", serialized, err)
	}
	for _, resource := range public.Groups[0].Resources {
		if resource.ID == secret.ID || resource.AccessRef == secret.AccessRef {
			t.Fatal("protected resource leaked")
		}
	}
	for _, ref := range public.Groups[0].Questions[0].ResourceRefs {
		if ref == secret.VersionRef {
			t.Fatal("protected nested resource reference leaked")
		}
	}
	if len(group.Resources) != len(public.Groups[0].Resources)+1 {
		t.Fatal("projection mutated or dropped visible resources")
	}
}

func TestServiceListsOnlyPublishedWithPartFilterAndPagination(t *testing.T) {
	published := testsupport.ExpandedLesson()
	archived := testsupport.ExpandedLesson()
	archived.ID = "archived"
	archived.Published = false
	store := testsupport.NewMemory([]attempts.Lesson{published, archived}, &testsupport.SequenceIDs{Prefix: "id"}, testsupport.FixedClock{})
	service := delivery.NewService(store)
	items, total, err := service.List(context.Background(), "learner", delivery.ListFilter{Page: 1, PageSize: 20, ToeicPart: 6})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(items) != 1 || items[0].ID != published.ID {
		t.Fatalf("items=%#v total=%d", items, total)
	}
	items, total, err = service.List(context.Background(), "learner", delivery.ListFilter{Page: 2, PageSize: 20, ToeicPart: 6})
	if err != nil || total != 1 || len(items) != 0 {
		t.Fatalf("empty page items=%#v total=%d err=%v", items, total, err)
	}
}

func TestServiceRejectsInvalidFiltersAndInvalidPublishedContent(t *testing.T) {
	store := testsupport.NewMemory([]attempts.Lesson{testsupport.ExpandedLesson()}, &testsupport.SequenceIDs{}, testsupport.FixedClock{})
	service := delivery.NewService(store)
	for _, filter := range []delivery.ListFilter{{Page: -1}, {PageSize: 101}, {ToeicPart: 8}} {
		if _, _, err := service.List(context.Background(), "learner", filter); err == nil {
			t.Fatalf("filter %#v accepted", filter)
		}
	}
	invalid := testsupport.InvalidLessons()["foreign-key"]
	store = testsupport.NewMemory([]attempts.Lesson{invalid}, &testsupport.SequenceIDs{}, testsupport.FixedClock{})
	if _, err := delivery.NewService(store).Detail(context.Background(), "learner", invalid.ID); err == nil {
		t.Fatal("invalid content served")
	}
}

func TestServiceDeliversTeachingOnlyAndMixedLessons(t *testing.T) {
	mixed := testsupport.ExpandedLesson()
	mixed.Teachings = []attempts.Teaching{{ID: "intro", Title: "Intro", Body: "Study this.", Position: 1, DisplayPhase: "both"}, {ID: "review", Body: "Review-only note.", Position: 2, DisplayPhase: "after"}}
	teaching := attempts.Lesson{VersionRef: attempts.VersionRef{ID: "read", Version: 1}, Published: true, Title: "Read", ToeicPart: 7, Skill: attempts.SkillReading, Teachings: mixed.Teachings}
	store := testsupport.NewMemory([]attempts.Lesson{mixed, teaching}, &testsupport.SequenceIDs{Prefix: "id"}, testsupport.FixedClock{})
	s := delivery.NewService(store)
	ctx := context.Background()
	page, total, err := s.List(ctx, "learner", delivery.ListFilter{})
	if err != nil || total != 2 || len(page) != 2 {
		t.Fatalf("list: %v %d %v", page, total, err)
	}
	only, err := s.Detail(ctx, "learner", teaching.ID)
	if err != nil || len(only.Groups) != 0 || len(only.Teachings) != 2 || !only.TeachingOnly || only.ToeicPart != 7 || only.Skill != attempts.SkillReading {
		t.Fatalf("Teaching-only: %+v %v", only, err)
	}
	got, err := s.Detail(ctx, "learner", mixed.ID)
	if err != nil || len(got.Groups) == 0 || len(got.Teachings) != 1 || got.Teachings[0].ID != "intro" {
		t.Fatalf("Mixed: %+v %v", got, err)
	}
	raw, err := json.Marshal(got)
	if err != nil || strings.Contains(string(raw), "correctOptionId") || strings.Contains(string(raw), "Review-only note.") {
		t.Fatalf("unexpected disclosure: %v", err)
	}
}
