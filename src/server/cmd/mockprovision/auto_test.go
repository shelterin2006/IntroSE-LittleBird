package main

import (
	"slices"
	"testing"
)

func TestCompleteExamPrefixes(t *testing.T) {
	rows := []partSlug{
		{slug: "ets-2024-test-1-part-1", part: 1},
		{slug: "ets-2024-test-1-part-2", part: 2},
		{slug: "ets-2024-test-1-part-3", part: 3},
		{slug: "ets-2024-test-1-part-4", part: 4},
		{slug: "ets-2024-test-1-part-5", part: 5},
		{slug: "ets-2024-test-1-part-6", part: 6},
		{slug: "ets-2024-test-1-part-7", part: 7},
		// Incomplete exam (missing part 7)
		{slug: "ets-2024-test-2-part-1", part: 1},
		{slug: "ets-2024-test-2-part-2", part: 2},
		{slug: "ets-2024-test-2-part-3", part: 3},
		{slug: "ets-2024-test-2-part-4", part: 4},
		{slug: "ets-2024-test-2-part-5", part: 5},
		{slug: "ets-2024-test-2-part-6", part: 6},
		// Non-matching slug
		{slug: "s5-teaching-part1-photos", part: 1},
	}

	got := completeExamPrefixes(rows)
	want := []string{"ets-2024-test-1"}
	if !slices.Equal(got, want) {
		t.Fatalf("completeExamPrefixes = %v, want %v", got, want)
	}
}
