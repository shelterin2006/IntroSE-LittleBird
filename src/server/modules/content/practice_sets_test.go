package content

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/testsupport"
)

func TestSelectPracticeSetScoresTenEligibleQuestions(t *testing.T) {
	blueprint := practiceBlueprint{part: 5, level: 2, tags: []string{"grammar"}, minItems: 10, maxItems: 10}
	pool := make([]ratedPracticeGroup, 0, 14)
	for i := range 10 {
		pool = append(pool, practiceQuestionGroup(fmt.Sprintf("match-%02d", i), 2+i/5))
	}
	wrongTag := practiceQuestionGroup("a-wrong-tag", 1)
	wrongTag.group.Questions[0].SkillTags = []string{"vocabulary"}
	wrongLevel := practiceQuestionGroup("a-wrong-level", 1)
	wrongLevel.group.Questions[0].Level = 1
	unrated := practiceQuestionGroup("a-unrated", 1)
	unrated.ratings = nil
	broken := practiceQuestionGroup("a-invalid-content", 1)
	broken.group.Questions[0].CorrectOptionID = ""
	wrongPart := testsupport.ExpandedLesson().Groups[0]
	wrongPart.Questions[0].Level = 2
	wrongPart.Questions[0].SkillTags = []string{"grammar"}
	pool = append(pool, wrongTag, wrongLevel, unrated, broken, ratedPracticeGroup{
		group: wrongPart, ratings: map[attempts.VersionRef]int{wrongPart.Questions[0].VersionRef: 1},
	})

	got, err := selectPracticeSet(context.Background(), blueprint, 1000, pool)
	if err != nil || len(got.groups) != 10 || got.difficultyHundredths != 25000 {
		t.Fatalf("selection = %+v; err = %v; want ten eligible questions at 250.00", got, err)
	}
	for i, group := range got.groups {
		if group.group.ID != fmt.Sprintf("match-%02d", i) {
			t.Errorf("group %d = %s; unexpected knowledge, level, rating or review", i, group.group.ID)
		}
	}
}

func TestSelectPracticeSetUsesExactBandBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name  string
		level attempts.QuestionLevel
		alpha int
		match bool
	}{
		{"just below Lv2", 2, 19999, false},
		{"Lv2 lower bound", 2, 20000, true},
		{"Lv2 upper bound", 2, 49900, true},
		{"just above Lv2", 2, 49901, false},
		{"Lv3 lower bound", 3, 50000, true},
		{"above Lv10 lower bound", 10, 80000, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			minItems := 1
			alpha := tc.alpha
			pool := []ratedPracticeGroup{practiceQuestionGroup("a", 1)}
			if tc.level == 10 {
				// Ten difficulty-1 items at 800.00 produce 8000.00.
				minItems = 10
				for i := 1; i < minItems; i++ {
					pool = append(pool, practiceQuestionGroup(fmt.Sprintf("extra-%d", i), 1))
				}
			}
			for _, group := range pool {
				group.group.Questions[0].Level = tc.level
			}
			blueprint := practiceBlueprint{part: 5, level: tc.level, tags: []string{"grammar"}, minItems: minItems, maxItems: minItems}
			got, err := selectPracticeSet(context.Background(), blueprint, alpha, pool)
			if tc.match {
				if err != nil || got.difficultyHundredths != alpha*minItems {
					t.Fatalf("score = %d; err = %v", got.difficultyHundredths, err)
				}
			} else if !errors.Is(err, errNoMatchingPracticeSet) {
				t.Fatalf("err = %v, want no matching set", err)
			}
		})
	}
}

func TestSelectPracticeSetRespectsEveryLevelBand(t *testing.T) {
	bands := [][2]int{{0, 199}, {200, 499}, {500, 999}, {1000, 1699}, {1700, 2499},
		{2500, 3499}, {3500, 4699}, {4700, 5999}, {6000, 7499}, {7500, -1}}
	for i, band := range bands {
		level := attempts.QuestionLevel(i + 1)
		pool := make([]ratedPracticeGroup, 20)
		for j := range pool {
			pool[j] = practiceQuestionGroup(fmt.Sprintf("group-%02d", j), 5)
			pool[j].group.Questions[0].Level = level
		}
		blueprint := practiceBlueprint{part: 5, level: level, tags: []string{"grammar"}, minItems: 20, maxItems: 20}
		type boundary struct {
			score    int
			accepted bool
		}
		tests := []boundary{{max(1, band[0]), true}}
		if band[0] > 0 {
			tests = append(tests, boundary{band[0] - 1, false})
		}
		if band[1] >= 0 {
			tests = append(tests, boundary{band[1], true}, boundary{band[1] + 1, false})
		}
		for _, tc := range tests {
			t.Run(fmt.Sprintf("level-%d/score-%d", level, tc.score), func(t *testing.T) {
				// 20 items at rating 5 yield 100 units: alpha in hundredths
				// is numerically the same as the expected whole-number score here.
				selection, err := selectPracticeSet(context.Background(), blueprint, tc.score, pool)
				if tc.accepted && (err != nil || selection.difficultyHundredths != tc.score*100) {
					t.Fatalf("passing score lost: %v, %d", err, selection.difficultyHundredths)
				}
				if !tc.accepted && !errors.Is(err, errNoMatchingPracticeSet) {
					t.Fatalf("out-of-band score outcome: %v", err)
				}
			})
		}
		if band[1] >= 0 {
			for _, score := range []int{band[0]*100 - 1, band[1]*100 + 1} {
				for sum := 1; sum <= 1200; sum++ {
					// Some neighboring hundredths cannot be expressed as
					// alpha × an integer rating sum within the configured caps.
					alpha := score / sum
					if alpha < 1 || alpha > 100000 || score%sum != 0 {
						continue
					}
					count := (sum + 5) / 6
					candidates := make([]ratedPracticeGroup, count)
					for j := range candidates {
						candidates[j] = practiceQuestionGroup(fmt.Sprintf("edge-%03d", j), min(6, sum-j*6))
						candidates[j].group.Questions[0].Level = level
					}
					exact := blueprint
					exact.minItems, exact.maxItems = count, count
					if _, err := selectPracticeSet(context.Background(), exact, alpha, candidates); !errors.Is(err, errNoMatchingPracticeSet) {
						t.Errorf("level %d accepted out-of-band hundredths %d: %v", level, score, err)
					}
					break
				}
			}
		}
	}
}

func TestSelectPracticeSetFindsCombinationAndBreaksTiesByStableGroupOrder(t *testing.T) {
	blueprint := practiceBlueprint{part: 5, level: 2, tags: []string{"grammar"}, minItems: 2, maxItems: 2}
	pool := []ratedPracticeGroup{
		practiceQuestionGroup("d", 2), practiceQuestionGroup("c", 3),
		practiceQuestionGroup("a", 1), practiceQuestionGroup("b", 2),
	}
	// At 110.00 each weight unit, only sums of 2, 3, or 4 fit Lv2.
	// The minimum possible is 3, and (a,b) wins the tie against (a,d).
	got, err := selectPracticeSet(context.Background(), blueprint, 11000, pool)
	if err != nil || len(got.groups) != 2 || got.difficultyHundredths != 33000 ||
		got.groups[0].group.ID != "a" || got.groups[1].group.ID != "b" {
		t.Fatalf("selection = %+v; err = %v; want groups a,b at 330.00", got, err)
	}
	_, err = selectPracticeSet(context.Background(), blueprint, 11000, pool[:1])
	if !errors.Is(err, errNoMatchingPracticeSet) {
		t.Fatalf("one group used for a two-item set: %v", err)
	}
}

func TestSelectPracticeSetRejectsConflictingGroupsAndUnavailableSearch(t *testing.T) {
	blueprint := practiceBlueprint{part: 5, level: 2, tags: []string{"grammar"}, minItems: 1, maxItems: 2}
	first := practiceQuestionGroup("a", 2)
	second := practiceQuestionGroup("b", 2)
	second.group.Questions[0].VersionRef = first.group.Questions[0].VersionRef
	second.ratings = first.ratings
	if _, err := selectPracticeSet(context.Background(), blueprint, 10000, []ratedPracticeGroup{first, second}); !errors.Is(err, errInvalidPracticePool) {
		t.Fatalf("err = %v, want conflicting question membership", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := selectPracticeSet(ctx, blueprint, 10000, []ratedPracticeGroup{first}); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want cancelled search, not no match", err)
	}
}

func TestSelectPracticeSetCanSkipAnEarlyGroupToReachBand(t *testing.T) {
	blueprint := practiceBlueprint{part: 5, level: 2, tags: []string{"grammar"}, minItems: 2, maxItems: 2}
	pool := []ratedPracticeGroup{practiceQuestionGroup("a", 1), practiceQuestionGroup("b", 1), practiceQuestionGroup("c", 3)}
	got, err := selectPracticeSet(context.Background(), blueprint, 7000, pool)
	if err != nil || len(got.groups) != 2 || got.difficultyHundredths != 28000 ||
		got.groups[0].group.ID != "a" || got.groups[1].group.ID != "c" {
		t.Fatalf("selection = %+v, err = %v; first two groups score only 140.00 but a,c scores 280.00", got, err)
	}
}

func practiceQuestionGroup(id string, difficulty int) ratedPracticeGroup {
	group := testsupport.ExpandedLesson().Groups[5]
	group.ID = id
	question := &group.Questions[0]
	question.ID = id + "-question"
	question.GroupID = id
	question.Level = 2
	question.SkillTags = []string{"grammar"}
	return ratedPracticeGroup{group: group, ratings: map[attempts.VersionRef]int{question.VersionRef: difficulty}}
}
