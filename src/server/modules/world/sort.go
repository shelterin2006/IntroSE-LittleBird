package world

import (
	"slices"
	"strings"
)

// compareNaturalTitle orders lesson/activity titles numerically across embedded
// digit sequences so "Test 2" always precedes "Test 10".
func compareNaturalTitle(a, b string) int {
	la, lb := strings.ToLower(strings.TrimSpace(a)), strings.ToLower(strings.TrimSpace(b))
	if cmp := compareNaturalSegments(la, lb); cmp != 0 {
		return cmp
	}
	return strings.Compare(a, b)
}

func compareNaturalSegments(a, b string) int {
	ia, ib := 0, 0
	for ia < len(a) && ib < len(b) {
		da := isASCIIDigit(a[ia])
		db := isASCIIDigit(b[ib])
		if da && db {
			ea := scanDigits(a, ia)
			eb := scanDigits(b, ib)
			if cmp := compareDigitRuns(a[ia:ea], b[ib:eb]); cmp != 0 {
				return cmp
			}
			ia, ib = ea, eb
			continue
		}
		if a[ia] != b[ib] {
			if a[ia] < b[ib] {
				return -1
			}
			return 1
		}
		ia++
		ib++
	}
	switch {
	case ia < len(a):
		return 1
	case ib < len(b):
		return -1
	default:
		return 0
	}
}

func isASCIIDigit(ch byte) bool { return ch >= '0' && ch <= '9' }

func scanDigits(s string, start int) int {
	i := start
	for i < len(s) && isASCIIDigit(s[i]) {
		i++
	}
	return i
}

func compareDigitRuns(a, b string) int {
	na := strings.TrimLeft(a, "0")
	nb := strings.TrimLeft(b, "0")
	if len(na) != len(nb) {
		if len(na) < len(nb) {
			return -1
		}
		return 1
	}
	if cmp := strings.Compare(na, nb); cmp != 0 {
		return cmp
	}
	// Tie-break equal numeric values (e.g. "04" vs "4") by raw length.
	if len(a) != len(b) {
		if len(a) < len(b) {
			return -1
		}
		return 1
	}
	return 0
}

// sortUnplacedActivities preserves configured placement order for placed activities
// while sorting unplaced activities by natural numeric title ("Test 1".."Test 10").
func sortUnplacedActivities(activities []Activity) {
	firstUnplaced := -1
	for i, a := range activities {
		if a.PlacementID == "" {
			firstUnplaced = i
			break
		}
	}
	if firstUnplaced < 0 {
		return
	}
	placed := make([]Activity, 0, len(activities))
	unplaced := make([]Activity, 0, len(activities)-firstUnplaced)
	for _, a := range activities {
		if a.PlacementID == "" {
			unplaced = append(unplaced, a)
		} else {
			placed = append(placed, a)
		}
	}
	slices.SortStableFunc(unplaced, func(a, b Activity) int {
		if cmp := compareNaturalTitle(a.Title, b.Title); cmp != 0 {
			return cmp
		}
		return strings.Compare(a.LessonID, b.LessonID)
	})
	copy(activities, placed)
	copy(activities[len(placed):], unplaced)
}
