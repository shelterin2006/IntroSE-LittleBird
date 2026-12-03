package content

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"littlebird/server/modules/lessons/attempts"
	lessoncontent "littlebird/server/modules/lessons/content"
)

var (
	errNoMatchingPracticeSet = errors.New("no matching practice set")
	errInvalidPracticePool   = errors.New("invalid practice question pool")
	errInvalidPracticePolicy = errors.New("invalid practice set policy")
)

type practiceBlueprint struct {
	part, minItems, maxItems int
	level                    attempts.QuestionLevel
	tags                     []string
}

type ratedPracticeGroup struct {
	group    attempts.Group
	ratings  map[attempts.VersionRef]int
	source   attempts.VersionRef
	approval practiceGroupApproval
}

type practiceSelection struct {
	groups               []ratedPracticeGroup
	difficultyHundredths int
}

type weightedPracticeGroup struct {
	ratedPracticeGroup
	weight int
}

type practiceChoice struct {
	groupIndex int // One-based; zero means unreachable (except the empty origin).
	previous   int
}

func selectPracticeSet(ctx context.Context, blueprint practiceBlueprint, alphaHundredths int, pool []ratedPracticeGroup) (practiceSelection, error) {
	level, ok := attempts.DefinitionForLevel(blueprint.level)
	if !ok || blueprint.part < 1 || blueprint.part > 7 || len(blueprint.tags) == 0 ||
		blueprint.minItems < 1 || blueprint.maxItems < blueprint.minItems || blueprint.maxItems > 200 ||
		alphaHundredths < 1 || alphaHundredths > 100000 {
		return practiceSelection{}, errInvalidPracticePolicy
	}
	allowedTags := make(map[string]bool, len(blueprint.tags))
	for _, tag := range blueprint.tags {
		if strings.TrimSpace(tag) != tag || tag == "" ||
			(len(tag) == len("part-1") && strings.HasPrefix(tag, "part-") && tag[5] >= '1' && tag[5] <= '7') {
			return practiceSelection{}, errInvalidPracticePolicy
		}
		allowedTags[tag] = true
	}
	groups, err := eligiblePracticeGroups(ctx, blueprint, allowedTags, pool)
	if err != nil {
		return practiceSelection{}, err
	}

	minWeight := (level.MinExperience*100 + alphaHundredths - 1) / alphaHundredths
	maxWeight := blueprint.maxItems * 6
	if level.MaxExperience != nil {
		maxWeight = min(maxWeight, *level.MaxExperience*100/alphaHundredths)
	}
	if minWeight > maxWeight {
		return practiceSelection{}, errNoMatchingPracticeSet
	}

	width := maxWeight + 1
	states := make([]practiceChoice, (blueprint.maxItems+1)*width)
	itemsSeen := 0
	for i, group := range groups {
		if err := ctx.Err(); err != nil {
			return practiceSelection{}, err
		}
		count := len(group.group.Questions)
		// Descending counts ensure that the current group is never used twice.
		for items := min(itemsSeen, blueprint.maxItems-count); items >= 0; items-- {
			for weight := items; weight <= min(items*6, maxWeight-group.weight); weight++ {
				from := items*width + weight
				to := (items+count)*width + weight + group.weight
				if (from == 0 || states[from].groupIndex != 0) && states[to].groupIndex == 0 {
					states[to] = practiceChoice{groupIndex: i + 1, previous: from}
				}
			}
		}
		itemsSeen = min(blueprint.maxItems, itemsSeen+count)
	}
	if err := ctx.Err(); err != nil {
		return practiceSelection{}, err
	}
	for items := blueprint.minItems; items <= itemsSeen; items++ {
		for weight := max(minWeight, items); weight <= min(items*6, maxWeight); weight++ {
			index := items*width + weight
			if states[index].groupIndex == 0 {
				continue
			}
			selected := make([]ratedPracticeGroup, 0, items)
			for index != 0 {
				choice := states[index]
				selected = append(selected, groups[choice.groupIndex-1].ratedPracticeGroup)
				index = choice.previous
			}
			for first, last := 0, len(selected)-1; first < last; first, last = first+1, last-1 {
				selected[first], selected[last] = selected[last], selected[first]
			}
			return practiceSelection{groups: selected, difficultyHundredths: alphaHundredths * weight}, nil
		}
	}
	return practiceSelection{}, errNoMatchingPracticeSet
}

func eligiblePracticeGroups(ctx context.Context, blueprint practiceBlueprint, tags map[string]bool, pool []ratedPracticeGroup) ([]weightedPracticeGroup, error) {
	groups := make([]weightedPracticeGroup, 0, len(pool))
	groupIDs, questionIDs := map[string]bool{}, map[string]bool{}
	for _, candidate := range pool {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		group := candidate.group
		if group.ToeicPart != blueprint.part || len(group.Questions) > blueprint.maxItems {
			continue
		}
		weight := 0
		for _, question := range group.Questions {
			rating := candidate.ratings[question.VersionRef]
			matchesTag := false
			for _, tag := range question.SkillTags {
				if tags[tag] {
					matchesTag = true
					break
				}
			}
			if question.Level != blueprint.level || !matchesTag || rating < 1 || rating > 6 {
				weight = 0
				break
			}
			weight += rating
		}
		if weight == 0 {
			continue
		}
		if group.ToeicPart <= 4 && !verifiedListeningGroup(candidate) {
			continue
		}
		if group.ToeicPart > 4 && lessoncontent.ValidateGroup(group) != nil {
			continue
		}
		if groupIDs[group.ID] {
			return nil, fmt.Errorf("%w: duplicate group %s", errInvalidPracticePool, group.ID)
		}
		groupIDs[group.ID] = true
		for _, question := range group.Questions {
			if questionIDs[question.ID] {
				return nil, fmt.Errorf("%w: duplicate question %s", errInvalidPracticePool, question.ID)
			}
			questionIDs[question.ID] = true
		}
		groups = append(groups, weightedPracticeGroup{ratedPracticeGroup: candidate, weight: weight})
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].group.ID < groups[j].group.ID })
	return groups, nil
}
