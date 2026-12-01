package nexus

import (
	"slices"
	"testing"

	"littlebird/server/modules/lessons/attempts"
)

func TestProvisioningPlanSeparatesUnknownCoverageAndNoOp(t *testing.T) {
	unknown, err := PlanProvisioning(Inventory{}, nil)
	if err != nil || unknown.Action != "blocked-coverage" || unknown.Slots[0].Coverage != "unknown" {
		t.Fatalf("unknown coverage: %+v %v", unknown, err)
	}
	missing, err := PlanProvisioning(Inventory{Complete: true}, nil)
	if err != nil || missing.Slots[0].Coverage != "missing" {
		t.Fatalf("known shortage: %+v %v", missing, err)
	}
	in := Inventory{Groups: sourceGroups(), Complete: true}
	groups, err := SelectDefault(in)
	if err != nil {
		t.Fatal(err)
	}
	current := attempts.Manifest{Kind: attempts.AttemptDiagnostic, Target: attempts.VersionRef{ID: "current", Version: 1}, Groups: groups}
	planned, err := PlanProvisioning(in, &current)
	if err != nil || planned.Action != "no-op" || planned.Checksum == "" {
		t.Fatalf("plan: %+v %v", planned, err)
	}
	current.Target.Version = 2
	changed, err := PlanProvisioning(in, &current)
	if err != nil || changed.Checksum == planned.Checksum {
		t.Fatal("checksum does not pin current form")
	}
	current.Groups = slices.Clone(groups)
	current.Groups[0].Resources = slices.Clone(groups[0].Resources)
	current.Groups[0].Resources[0].Version++
	drifted, err := PlanProvisioning(in, &current)
	if err != nil || drifted.Action != "review-publication" {
		t.Fatalf("changed pinned media must require review: %+v %v", drifted, err)
	}
}
