package attempts

import "testing"

func TestQuestionLevelCatalogIsContiguousAndReaches7500(t *testing.T) {
	catalog := QuestionLevelCatalog()
	if len(catalog) != 10 {
		t.Fatalf("levels=%d, want 10", len(catalog))
	}
	wantMin := 0
	for i, definition := range catalog {
		if definition.Level != QuestionLevel(i+1) {
			t.Fatalf("index %d level=%d", i, definition.Level)
		}
		if definition.Name == "" || definition.Focus == "" {
			t.Fatalf("incomplete level=%#v", definition)
		}
		if definition.MinExperience != wantMin {
			t.Fatalf("level %d min=%d, want %d", definition.Level, definition.MinExperience, wantMin)
		}
		if i < len(catalog)-1 {
			if definition.MaxExperience == nil {
				t.Fatalf("level %d has no upper bound", definition.Level)
			}
			wantMin = *definition.MaxExperience + 1
		} else if definition.MaxExperience != nil {
			t.Fatal("level 10 must be open-ended")
		}
	}
	if catalog[9].MinExperience != ExperienceToNightCityLegend {
		t.Fatalf("level 10 threshold=%d", catalog[9].MinExperience)
	}
	if catalog[9].TargetFullMockScore == nil || *catalog[9].TargetFullMockScore != 650 {
		t.Fatalf("level 10 mock target=%v", catalog[9].TargetFullMockScore)
	}
}

func TestQuestionLevelCatalogReturnsDefensiveCopies(t *testing.T) {
	catalog := QuestionLevelCatalog()
	*catalog[0].MaxExperience = 9999
	catalog[0].Name = "changed"
	definition, _ := DefinitionForLevel(LevelNewArrival)
	if definition.Name != "New Arrival" || definition.MaxExperience == nil || *definition.MaxExperience != 199 {
		t.Fatalf("catalog mutation leaked: %#v", definition)
	}
}

func TestLevelForExperienceBoundaries(t *testing.T) {
	tests := []struct {
		experience int
		level      QuestionLevel
		ok         bool
	}{
		{-1, 0, false}, {0, 1, true}, {199, 1, true}, {200, 2, true}, {499, 2, true},
		{500, 3, true}, {999, 3, true}, {1000, 4, true}, {1699, 4, true},
		{1700, 5, true}, {2499, 5, true}, {2500, 6, true}, {3499, 6, true},
		{3500, 7, true}, {4699, 7, true}, {4700, 8, true}, {5999, 8, true},
		{6000, 9, true}, {7499, 9, true}, {7500, 10, true}, {100000, 10, true},
	}
	for _, tc := range tests {
		definition, ok := LevelForExperience(tc.experience)
		if ok != tc.ok || definition.Level != tc.level {
			t.Errorf("experience %d => level %d ok=%v, want level %d ok=%v", tc.experience, definition.Level, ok, tc.level, tc.ok)
		}
	}
}
