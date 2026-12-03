package world

import "testing"

func TestOpenMapUsesPlayerLevelAndDoesNotGateItsZones(t *testing.T) {
	for _, tc := range []struct {
		exp      int
		required int
		open     bool
	}{
		{0, 1, true}, {0, 7, false},
		{199, 2, false}, {200, 2, true},
		{499, 3, false}, {500, 3, true},
		{999, 4, false}, {1000, 4, true},
		{1699, 5, false}, {1700, 5, true},
		{2499, 6, false}, {2500, 6, true},
		{3499, 7, false}, {3500, 7, true},
		{4699, 8, false}, {4700, 8, true},
		{5999, 9, false}, {6000, 9, true},
		{7499, 10, false}, {7500, 10, true},
	} {
		if got := Eligible(tc.exp, tc.required); got != tc.open {
			t.Errorf("EXP %d map level %d: open=%t want %t", tc.exp, tc.required, got, tc.open)
		}
	}
	if !Eligible(0, 1) {
		t.Fatal("Part 7 in Night City must not require level 7")
	}
}

func TestInvalidMapLevelFailsClosed(t *testing.T) {
	for _, required := range []int{-1, 0, 11} {
		if Eligible(7500, required) {
			t.Errorf("invalid required level %d opened a map", required)
		}
	}
	if Eligible(-1, 1) {
		t.Fatal("negative EXP opened a map")
	}
}
