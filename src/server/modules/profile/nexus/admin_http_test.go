package nexus

import (
	"encoding/json"
	"strings"
	"testing"

	"littlebird/server/modules/lessons/attempts"
)

func TestSelectionProjectionExcludesPrivatePayload(t *testing.T) {
	group := sourceGroups()[0]
	group.Resources[0].Body = "private-storage-object"
	raw, err := json.Marshal(describeSelection(group))
	if err != nil || !strings.Contains(string(raw), group.Questions[0].ID) || strings.Contains(string(raw), "private-storage-object") {
		t.Fatalf("candidate projection: %s %v", raw, err)
	}
}

func TestFormRevisionKeepsCompleteGroupsInRequestedOrder(t *testing.T) {
	groups, err := SelectDefault(Inventory{Groups: sourceGroups(), Complete: true})
	if err != nil {
		t.Fatal(err)
	}
	revised := []attempts.Group{groups[9], groups[4]}
	if _, _, err := validateForm("Initial", revised, true); err == nil {
		t.Fatal("initial default accepted a partial matrix")
	}
	_, ordered, err := validateForm("Revised", revised, false)
	if err != nil || len(ordered) != 2 || ordered[0].ID != revised[0].ID || ordered[1].Position != 2 {
		t.Fatalf("revised order: %+v %v", ordered, err)
	}
	if _, _, err := validateForm("Duplicate", append(revised, revised[0]), false); err == nil {
		t.Fatal("revision accepted duplicate group")
	}
	if _, _, err := validateForm("Reading only", revised[:1], false); err == nil {
		t.Fatal("revision accepted missing Listening")
	}
}

func TestExpectedCurrentDistinguishesMissingNullAndVersion(t *testing.T) {
	if _, err := expectedCurrent(nil, true); err == nil {
		t.Fatal("publish accepted missing expected current")
	}
	if ref, err := expectedCurrent(nil, false); err != nil || ref != nil {
		t.Fatalf("missing optional: %+v %v", ref, err)
	}
	if ref, err := expectedCurrent(json.RawMessage("null"), true); err != nil || ref != nil {
		t.Fatalf("reviewed empty current: %+v %v", ref, err)
	}
	if ref, err := expectedCurrent(json.RawMessage(`{"id":"11111111-1111-4111-8111-111111111111","version":2}`), true); err != nil || ref == nil || ref.Version != 2 {
		t.Fatalf("versioned current: %+v %v", ref, err)
	}
	if _, err := expectedCurrent(json.RawMessage(`{"id":"11111111-1111-4111-8111-111111111111","version":2,"other":true}`), true); err == nil {
		t.Fatal("accepted extra expected-current fields")
	}
}
