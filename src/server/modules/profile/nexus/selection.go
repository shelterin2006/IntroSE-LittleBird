package nexus

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"littlebird/server/modules/lessons/attempts"
	lessoncontent "littlebird/server/modules/lessons/content"
)

var ErrUnknownCoverage = errors.New("NEXUS source coverage is unknown")
var ErrInsufficientCoverage = errors.New("verified NEXUS source has insufficient compatible coverage")

// Inventory holds approved group candidates. Complete attests coverage of the
// inventory, including any eligible bank fallback, rather than fixture validity.
type Inventory struct {
	Groups       []attempts.Group
	VerifiedPool map[string]bool
	Complete     bool
}

type slot struct {
	part, difficulty int
	grouped          bool
}

var defaultSlots = [...]slot{
	{1, 3, false}, {1, 5, false}, {2, 3, false}, {2, 5, false},
	{3, 5, true}, {4, 5, true}, {5, 3, false}, {5, 5, false}, {6, 5, true}, {7, 5, true},
}

type candidate struct {
	group  attempts.Group
	inPool bool
	key    string
}

func eligible(g attempts.Group) bool {
	if g.Convention != attempts.ConventionStandard {
		return false
	}
	seen := make(map[string]bool, len(g.Questions))
	for _, q := range g.Questions {
		if seen[q.ID] || q.DifficultyLevel == nil || *q.DifficultyLevel < 1 || *q.DifficultyLevel > 6 || q.DifficultyStatus == nil ||
			(*q.DifficultyStatus != "reviewed" && *q.DifficultyStatus != "automatic_estimate") {
			return false
		}
		seen[q.ID] = true
	}
	return lessoncontent.ValidateLesson(attempts.Lesson{VersionRef: attempts.VersionRef{ID: "nexus-source", Version: 1}, Title: "NEXUS candidate", Published: true, Groups: []attempts.Group{g}}) == nil
}

// SelectDefault produces the ten display slots. Original question identities
// remain unchanged. Candidate order is stable across inventory permutations.
func SelectDefault(in Inventory) ([]attempts.Group, error) {
	ranked := make([][]candidate, len(defaultSlots))
	for _, g := range in.Groups {
		if !eligible(g) {
			continue
		}
		maxLevel, pool := 0, true
		members := make([]string, 0, len(g.Questions))
		for _, q := range g.Questions {
			maxLevel = max(maxLevel, *q.DifficultyLevel)
			pool = pool && in.VerifiedPool[q.ID]
			members = append(members, fmt.Sprintf("%s@%d", q.ID, q.Version))
		}
		c := candidate{group: g, inPool: pool, key: fmt.Sprintf("%s@%010d/%s", g.ID, g.Version, strings.Join(members, ","))}
		for i, s := range defaultSlots {
			if g.ToeicPart == s.part && maxLevel == s.difficulty && (s.grouped || len(g.Questions) == 1) {
				ranked[i] = append(ranked[i], c)
			}
		}
	}
	for i := range ranked {
		if len(ranked[i]) == 0 {
			if in.Complete {
				return nil, fmt.Errorf("%w: slot %d", ErrInsufficientCoverage, i+1)
			}
			return nil, fmt.Errorf("%w: slot %d", ErrUnknownCoverage, i+1)
		}
		sort.Slice(ranked[i], func(a, b int) bool {
			x, y := ranked[i][a], ranked[i][b]
			if x.inPool != y.inPool {
				return x.inPool
			}
			return x.key < y.key
		})
		for j := 1; j < len(ranked[i]); j++ {
			if ranked[i][j-1].key == ranked[i][j].key {
				return nil, fmt.Errorf("%w: ambiguous source group %s", ErrUnknownCoverage, ranked[i][j].group.ID)
			}
		}
	}
	picked := make([]attempts.Group, len(defaultSlots))
	used := map[string]bool{}
	groups := map[attempts.VersionRef]bool{}
	var choose func(int) bool
	choose = func(i int) bool {
		if i == len(ranked) {
			return true
		}
		for _, c := range ranked[i] {
			g := c.group
			if groups[g.VersionRef] {
				continue
			}
			conflict := false
			for _, q := range g.Questions {
				if used[q.ID] {
					conflict = true
					break
				}
			}
			if conflict {
				continue
			}
			groups[g.VersionRef] = true
			for _, q := range g.Questions {
				used[q.ID] = true
			}
			g.Position = i + 1
			picked[i] = g
			if choose(i + 1) {
				return true
			}
			delete(groups, g.VersionRef)
			for _, q := range g.Questions {
				delete(used, q.ID)
			}
		}
		return false
	}
	if choose(0) {
		return picked, nil
	}
	if !in.Complete {
		return nil, ErrUnknownCoverage
	}
	return nil, ErrInsufficientCoverage
}
