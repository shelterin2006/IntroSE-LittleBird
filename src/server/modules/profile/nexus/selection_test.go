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
	chosen := []attempts.Group{all[0], all[1], all[2], all[4], all[5], all[6], all[7]}
	groups := []attempts.Group{}
	for _, g := range chosen {
		g.Questions = slices.Clone(g.Questions)
		for i := range g.Questions {
			g.Questions[i].DifficultyLevel = new(5)
			g.Questions[i].DifficultyStatus = new("reviewed")
		}
		groups = append(groups, g)
		if len(g.Questions) == 1 {
			g.ID += "-difficulty-3"
			g.Questions = slices.Clone(g.Questions)
			g.Questions[0].ID += "-difficulty-3"
			g.Questions[0].GroupID = g.ID
			g.Questions[0].DifficultyLevel = new(3)
			groups = append(groups, g)
		}
	}
	return groups
}

func TestSelectDefaultUsesTenSlotsAndPrefersVerifiedPool(t *testing.T) {
	groups := sourceGroups()
	pool := map[string]bool{}
	g := testsupport.ExpandedLesson().Groups[3]
	for i := range g.Questions {
		g.Questions[i].DifficultyLevel = new(5)
		g.Questions[i].DifficultyStatus = new("automatic_estimate")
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
		if selected.Position != i+1 || selected.ToeicPart != parts[i] {
			t.Fatalf("invalid slot %d: %+v", i, selected)
		}
		for _, q := range selected.Questions {
			if seen[q.ID] {
				t.Fatalf("duplicate original %s", q.ID)
			}
			seen[q.ID] = true
		}
	}
	if len(got) != 10 || len(seen) != 18 || got[4].ID != g.ID {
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
		"unknown member":          func(g *attempts.Group) { g.Questions[0].DifficultyLevel = nil },
		"wrong maximum":           func(g *attempts.Group) { g.Questions[0].DifficultyLevel = new(6) },
		"partial listening group": func(g *attempts.Group) { g.Questions = g.Questions[:2] },
		"missing audio":           func(g *attempts.Group) { g.Resources = nil },
		"duplicate original":      func(g *attempts.Group) { g.Questions[1].ID = g.Questions[0].ID },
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
