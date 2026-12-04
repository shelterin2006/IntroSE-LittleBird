package nexus

import (
	"errors"
	"fmt"
	"sort"

	"littlebird/server/modules/lessons/attempts"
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

func rankPretestCandidates(in Inventory) [][]candidate {
	ranked := make([][]candidate, len(pretestSlots))
	for _, group := range in.Groups {
		for _, question := range group.Questions {
			subset, ok := pretestCandidate(group, question)
			if !ok {
				continue
			}
			c := candidate{group: subset, inPool: in.VerifiedPool[question.ID],
				key: fmt.Sprintf("%s@%010d/%s@%010d", group.ID, group.Version, question.ID, question.Version)}
			for i, slot := range pretestSlots {
				if group.ToeicPart == slot.part && question.Level == slot.level {
					ranked[i] = append(ranked[i], c)
				}
			}
		}
	}
	return ranked
}

// SelectDefault picks the same ten single-item slots enforced at publication.
func SelectDefault(in Inventory) ([]attempts.Group, error) {
	groups, err := selectRankedPretest(rankPretestCandidates(in), in.Complete)
	if err != nil {
		return nil, err
	}
	return groups, nil
}

func selectRankedPretest(ranked [][]candidate, complete bool) ([]attempts.Group, error) {
	picked := make([]attempts.Group, len(ranked))
	usedQuestions := map[string]bool{}
	usedSources := map[attempts.VersionRef]bool{}
	questionOwners := map[string]attempts.VersionRef{}
	sourceParts := map[attempts.VersionRef]int{}
	var firstMissing int
	for i, choices := range ranked {
		sort.Slice(choices, func(a, b int) bool {
			x, y := choices[a], choices[b]
			if x.inPool != y.inPool {
				return x.inPool
			}
			return x.key < y.key
		})
		for j, c := range choices {
			source, question := *c.group.SourceGroup, c.group.Questions[0].ID
			owner, ownerKnown := questionOwners[question]
			part, partKnown := sourceParts[source]
			if (j > 0 && choices[j-1].key == c.key) ||
				(ownerKnown && owner != source) || (partKnown && part != c.group.ToeicPart) {
				return picked, fmt.Errorf("%w: ambiguous source %s", ErrUnknownCoverage, source.ID)
			}
			questionOwners[question], sourceParts[source] = source, c.group.ToeicPart
			if picked[i].ID == "" && !usedQuestions[question] && !usedSources[source] {
				c.group.Position = i + 1
				picked[i] = c.group
				usedQuestions[question], usedSources[source] = true, true
			}
		}
		if picked[i].ID == "" && firstMissing == 0 {
			firstMissing = i + 1
		}
	}
	if firstMissing > 0 {
		err := ErrUnknownCoverage
		if complete {
			err = ErrInsufficientCoverage
		}
		return picked, fmt.Errorf("%w: slot %d", err, firstMissing)
	}
	return picked, nil
}
