package nexus

import (
	"errors"
	"fmt"
	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/testsupport"
	"slices"
	"testing"
)

func sourceGroups() []attempts.Group {
	all := testsupport.ExpandedLesson().Groups
	indices := []int{0, 0, 1, 1, 2, 4, 5, 5, 6, 7}
	groups := make([]attempts.Group, 0, len(indices))
	for i, index := range indices {
		g := all[index]
		g.ID = fmt.Sprintf("%s-slot-%d", g.ID, i)
		g.Questions = slices.Clone(g.Questions)
		for j := range g.Questions {
			q := &g.Questions[j]
			q.ID = fmt.Sprintf("%s-slot-%d", q.ID, i)
			q.GroupID = g.ID
			q.Level = pretestSlots[i].level
		}
		groups = append(groups, g)
	}
	return groups
}

func TestSelectDefaultUsesTenSlotsAndPrefersVerifiedPool(t *testing.T) {
	groups := sourceGroups()
	pool := map[string]bool{}
	g := testsupport.ExpandedLesson().Groups[3]
	for i := range g.Questions {
		g.Questions[i].Level = attempts.LevelSolo
		pool[g.Questions[i].ID] = true
	}
	groups = append(groups, g)
	got, err := SelectDefault(Inventory{Groups: groups, VerifiedPool: pool})
	if err != nil {
		t.Fatal(err)
	}
	parts := []int{1, 1, 2, 2, 3, 4, 5, 5, 6, 7}
	seen := map[string]bool{}
	for i, selected := range got {
		if selected.Position != i+1 || selected.ToeicPart != parts[i] || len(selected.Questions) != 1 || selected.Questions[0].Level != pretestSlots[i].level {
			t.Fatalf("invalid slot %d: %+v", i, selected)
		}
		for _, q := range selected.Questions {
			if seen[q.ID] {
				t.Fatalf("duplicate original %s", q.ID)
			}
			seen[q.ID] = true
		}
	}
	if len(got) != 10 || len(seen) != 10 || *got[4].SourceGroup != g.VersionRef {
		t.Fatalf("groups=%d questions=%d part3=%s", len(got), len(seen), got[4].ID)
	}
	slices.Reverse(groups)
	again, err := SelectDefault(Inventory{Groups: groups, VerifiedPool: pool})
	if err != nil {
		t.Fatal(err)
	}
	for i := range got {
		if got[i].ID != again[i].ID {
			t.Fatalf("unstable slot %d", i)
		}
	}
}

func TestSelectDefaultSeparatesUnknownCoverageFromVerifiedShortage(t *testing.T) {
	edits := map[string]func(*attempts.Group){
		"wrong progression level": func(g *attempts.Group) {
			for i := range g.Questions {
				g.Questions[i].Level = attempts.LevelNetrunner
			}
		},
		"missing audio": func(g *attempts.Group) { g.Resources = nil },
	}
	for name, edit := range edits {
		t.Run(name, func(t *testing.T) {
			groups := sourceGroups()
			for i := range groups {
				if groups[i].ToeicPart == 3 {
					edit(&groups[i])
				}
			}
			for _, complete := range []bool{false, true} {
				want := ErrUnknownCoverage
				if complete {
					want = ErrInsufficientCoverage
				}
				if _, err := SelectDefault(Inventory{Groups: groups, Complete: complete}); !errors.Is(err, want) {
					t.Fatal(fmt.Errorf("complete=%t: got %v, want %w", complete, err, want))
				}
			}
		})
	}
}

func TestSelectedQuestionDoesNotDependOnSiblingLevel(t *testing.T) {
	groups := sourceGroups()
	groups[4].Questions[1].Level = 0
	got, err := SelectDefault(Inventory{Groups: groups, Complete: true})
	if err != nil || got[4].Questions[0].ID != groups[4].Questions[0].ID {
		t.Fatalf("valid selected Part 3 question lost: %v", err)
	}
	groups[4].Questions[0].ID = groups[4].Questions[2].ID
	if _, err := SelectDefault(Inventory{Groups: groups, Complete: true}); !errors.Is(err, ErrUnknownCoverage) {
		t.Fatalf("duplicate source question not identified: %v", err)
	}
}

func TestAuditReportsShortageOnlyForUnfilledRepeatedSlot(t *testing.T) {
	groups := sourceGroups()
	groups = slices.Delete(groups, 7, 8)
	for i := range 30 {
		for _, source := range sourceGroups()[:6] {
			suffix := fmt.Sprintf("-extra-%d", i)
			source.ID += suffix
			for q := range source.Questions {
				source.Questions[q].ID += suffix
				source.Questions[q].GroupID = source.ID
			}
			groups = append(groups, source)
		}
	}
	plan, err := PlanProvisioning(Inventory{Groups: groups, Complete: true}, nil)
	if err != nil || plan.Action != "blocked-coverage" || plan.Slots[6].Coverage != "candidate-found" ||
		plan.Slots[7].Coverage != "missing" || plan.Slots[9].Coverage != "candidate-found" {
		t.Fatalf("incorrect repeated-slot shortage: %+v %v", plan, err)
	}
}
