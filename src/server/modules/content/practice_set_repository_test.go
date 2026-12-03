package content

import (
	"context"
	"errors"
	"testing"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/testsupport"
)

func TestBankIgnoresApprovalForDifferentSourceVersion(t *testing.T) {
	e := newTestEnv(t)
	seedPracticePolicy(t, e)
	lessonID, group, _ := seedPracticeBank(t, e)
	practiceExec(t, e, `INSERT INTO practice_bank_groups (lesson_id,content_version,group_id,group_version,review_ref,rights_basis)
		VALUES ($1,2,$2,1,'future-version','project-authored')`, lessonID, group.ID)
	request := practiceDraftRequest{TargetLevel: 2, SetKey: "grammar"}
	if _, _, err := e.svc.generatePracticeDraft(context.Background(), testAdminID, practiceTestLocation, "", request); !errors.Is(err, errNoMatchingPracticeSet) {
		t.Fatalf("future version approval made a different version eligible: %v", err)
	}
}

func TestSelectorRetainsApprovedResourceCompleteReadingSubset(t *testing.T) {
	group := testsupport.PracticeGroup(7)
	source := group.VersionRef
	source.ID += "-full-passage"
	group.SourceGroup = &source
	group.Convention = attempts.ConventionSubset
	group.Questions = group.Questions[:1]
	candidate := ratedPracticeGroup{group: group, ratings: map[attempts.VersionRef]int{group.Questions[0].VersionRef: 5}}
	blueprint := practiceBlueprint{part: 7, level: 2, tags: []string{"main-idea"}, minItems: 1, maxItems: 1}
	selected, err := selectPracticeSet(context.Background(), blueprint, 5000, []ratedPracticeGroup{candidate})
	if err != nil || len(selected.groups) != 1 || selected.difficultyHundredths != 25000 {
		t.Fatalf("approved Reading subset no longer eligible: %+v, %v", selected, err)
	}
	blueprint.tags = []string{"part-7"}
	if _, err := selectPracticeSet(context.Background(), blueprint, 5000, []ratedPracticeGroup{candidate}); !errors.Is(err, errInvalidPracticePolicy) {
		t.Fatalf("provisional Part tag accepted: %v", err)
	}
}
