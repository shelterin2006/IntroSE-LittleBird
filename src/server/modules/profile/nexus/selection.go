package nexus

import (
	"errors"
	"fmt"
	"sort"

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

type candidate struct {
	group  attempts.Group
	inPool bool
	key    string
}

func eligible(g attempts.Group) bool {
	if g.Convention != attempts.ConventionStandard {
		return false
	}
	return lessoncontent.ValidateLesson(attempts.Lesson{VersionRef: attempts.VersionRef{ID: "nexus-source", Version: 1}, Title: "NEXUS candidate", Published: true, Groups: []attempts.Group{g}}) == nil
}

func rankPretestCandidates(in Inventory) [][]candidate {
	ranked := make([][]candidate, len(pretestSlots))
	for _, group := range in.Groups {
		if !eligible(group) {
			continue
		}
		for _, question := range group.Questions {
			subset := pretestSubset(group, question)
			if !usablePretestGroup(subset) {
				continue
			}
			c := candidate{group: subset, inPool: in.VerifiedPool[question.ID],
				key: fmt.Sprintf("%s@%010d/%s@%010d", group.ID, group.Version, question.ID, question.Version)}
			for i, s := range pretestSlots {
				if group.ToeicPart == s.part && question.Level == s.level {
					ranked[i] = append(ranked[i], c)
				}
			}
		}
	}
	return ranked
}

// SelectDefault picks the same ten single-item slots enforced at publication.
func SelectDefault(in Inventory) ([]attempts.Group, error) {
	return selectRankedPretest(rankPretestCandidates(in), in.Complete)
}

func selectRankedPretest(ranked [][]candidate, complete bool) ([]attempts.Group, error) {
	for i := range ranked {
		if len(ranked[i]) == 0 {
			if complete {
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
	picked := make([]attempts.Group, len(pretestSlots))
	used := map[string]bool{}
	groups := map[attempts.VersionRef]bool{}
	var choose func(int) bool
	choose = func(i int) bool {
		if i == len(ranked) {
			return true
		}
		for _, c := range ranked[i] {
			group := c.group
			source := *group.SourceGroup
			question := group.Questions[0].ID
			if groups[source] || used[question] {
				continue
			}
			groups[source], used[question] = true, true
			group.Position = i + 1
			picked[i] = group
			if choose(i + 1) {
				return true
			}
			delete(groups, source)
			delete(used, question)
		}
		return false
	}
	if choose(0) {
		return picked, nil
	}
	if !complete {
		return nil, ErrUnknownCoverage
	}
	return nil, ErrInsufficientCoverage
}
