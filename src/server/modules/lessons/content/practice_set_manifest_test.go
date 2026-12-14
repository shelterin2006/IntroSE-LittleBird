package content_test

import (
	"fmt"
	"testing"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/content"
	"littlebird/server/modules/lessons/testsupport"
)

func TestCompilePracticeManifestPreservesWholeListeningGroups(t *testing.T) {
	conversation := practiceGroupWithIDs(3)
	talk := practiceGroupWithIDs(4)
	lesson := attempts.Lesson{VersionRef: attempts.VersionRef{ID: "generated", Version: 4}, Published: true, Title: "Generated"}
	compiled, err := content.CompilePracticeManifest(lesson, []attempts.Group{conversation, talk})
	if err != nil {
		t.Fatal(err)
	}
	for i, source := range []attempts.Group{conversation, talk} {
		group := compiled.Groups[i]
		if group.Position != i+1 || group.ID != source.ID || len(group.Questions) != 3 || len(group.Resources) != 2 {
			t.Fatalf("source exercise changed: %+v", group)
		}
		for j, question := range group.Questions {
			if question.ID != source.Questions[j].ID || question.GroupID != source.ID || question.ResourceRefs[0] != source.Resources[0].VersionRef {
				t.Fatalf("question lost its source and shared audio: %+v", question)
			}
		}
	}
	if conversation.Position != 7 || talk.Position != 7 {
		t.Fatal("source group positions changed during compilation")
	}
	talk.Resources[0].ID = conversation.Resources[0].ID
	for i := range talk.Questions {
		talk.Questions[i].ResourceRefs[0] = talk.Resources[0].VersionRef
	}
	if _, err := content.CompilePracticeManifest(lesson, []attempts.Group{conversation, talk}); err == nil {
		t.Fatal("cannot persist two groups sharing the same attempt-wide resource ID")
	}
}

func practiceGroupWithIDs(part int) attempts.Group {
	uuid := func(index int) string { return fmt.Sprintf("a000000%d-0000-4000-8000-%012d", part, index) }
	group := testsupport.PracticeGroup(part)
	group.ID, group.Position = uuid(1), 7
	refs := make([]attempts.VersionRef, 0, len(group.Resources))
	for i := range group.Resources {
		group.Resources[i].ID = uuid(2 + i)
		refs = append(refs, group.Resources[i].VersionRef)
	}
	for i := range group.Questions {
		q := &group.Questions[i]
		q.ID, q.GroupID, q.ResourceRefs = uuid(10+i), group.ID, refs
		for j := range q.Options {
			q.Options[j].ID = uuid(20 + i*4 + j)
		}
		q.CorrectOptionID = q.Options[0].ID
	}
	return group
}
