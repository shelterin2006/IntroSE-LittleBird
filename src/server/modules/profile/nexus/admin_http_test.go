package nexus

import (
	"encoding/json"
	"testing"
)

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
