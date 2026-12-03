package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"littlebird/server/modules/lessons/attempts"
)

func TestReadOnlyCommandRejectsWriteAndWrongTargetWithoutConnecting(t *testing.T) {
	if err := run([]string{"apply"}, "", io.Discard); err == nil {
		t.Fatal("read-only command accepted apply")
	}
	approved := filepath.Join(t.TempDir(), "selection.json")
	if err := os.WriteFile(approved, []byte(`{"role":"auditor"}`), 0600); err != nil {
		t.Fatal(err)
	}
	err := run([]string{"audit", "--selection", approved}, "postgres://auditor:secret@127.0.0.1/littlebird_production", io.Discard)
	if err == nil || strings.Contains(err.Error(), "secret") || !strings.Contains(err.Error(), "approved staging") {
		t.Fatalf("wrong target rejection: %v", err)
	}
}

func TestInventoryRequiresExactMediaVersionAndKnownPool(t *testing.T) {
	media := attempts.VersionRef{ID: "photo", Version: 2}
	group := attempts.Group{
		Resources: []attempts.Resource{{VersionRef: media, Kind: attempts.ResourcePhoto, Available: true}},
		Questions: []attempts.Question{{VersionRef: attempts.VersionRef{ID: "q1", Version: 1}}},
	}
	approved := selection{InventoryComplete: true, VerifiedPool: []string{"q1", "absent"}, VerifiedMedia: []attempts.VersionRef{{ID: "photo", Version: 1}}}
	unverified := buildInventory([]attempts.Group{group}, approved)
	if unverified.Complete || len(unverified.Groups) != 0 || unverified.VerifiedPool["absent"] {
		t.Fatalf("unverified inventory: %+v", unverified)
	}
	approved.VerifiedMedia = []attempts.VersionRef{media}
	approved.VerifiedPool = []string{"q1"}
	verified := buildInventory([]attempts.Group{group}, approved)
	if !verified.Complete || len(verified.Groups) != 1 || !verified.VerifiedPool["q1"] {
		t.Fatalf("verified inventory: %+v", verified)
	}
}
