package nexus

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSelectionProjectionExcludesPrivatePayload(t *testing.T) {
	group := sourceGroups()[0]
	group.Resources[0].Body = "private-storage-object"
	raw, err := json.Marshal(describeSelection(group))
	if err != nil || !strings.Contains(string(raw), group.Questions[0].ID) || strings.Contains(string(raw), "private-storage-object") {
		t.Fatalf("candidate projection: %s %v", raw, err)
	}
}

func TestFormRevisionRejectsLegacyFullGroupsForNewWrites(t *testing.T) {
	groups, err := SelectDefault(Inventory{Groups: sourceGroups(), Complete: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := validateForm("Legacy matrix", groups); err == nil {
		t.Fatal("write accepted a legacy full-group matrix")
	}
	if _, _, err := validateForm("Partial replacement", groups[:2]); err == nil {
		t.Fatal("write accepted a partial replacement")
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
