package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestRunRefusesProductionBeforeOpeningDatabase(t *testing.T) {
	for _, env := range []string{"production", " Production ", "staging", ""} {
		t.Run(env, func(t *testing.T) {
			t.Setenv("APP_ENV", env)
			t.Setenv("DATABASE_URL", "postgres://invalid:%zz@localhost/test")
			if err := run(); err == nil || !strings.Contains(err.Error(), "seedmock refuses APP_ENV=") {
				t.Fatalf("expected environment refusal, got %v", err)
			}
		})
	}
}

func TestFixturesAreDeterministicAndCoverBothScopes(t *testing.T) {
	forms, err := fixtures()
	if err != nil {
		t.Fatal(err)
	}
	again, err := fixtures()
	if err != nil || !reflect.DeepEqual(forms, again) {
		t.Fatalf("fixture IDs or content changed between runs: %v", err)
	}
	if len(forms) != 2 {
		t.Fatalf("expected two forms, got %d", len(forms))
	}
	partial, full := forms[0].form, forms[1].form
	if partial.Scope != "mock_partial" || partial.QuestionCount != 6 || partial.LimitSeconds != 600 || !reflect.DeepEqual(partial.Parts, []int{2, 5}) {
		t.Fatalf("partial metadata: %+v", partial)
	}
	if full.Scope != "mock_full" || full.QuestionCount != 200 || full.LimitSeconds != 7200 || len(full.Parts) != 7 || full.Policy.ScoringVersion == "" {
		t.Fatalf("full form metadata is invalid")
	}
	for skill, table := range full.Policy.Scores {
		if len(table) != 101 || table[0] != 5 || table[100] != 495 {
			t.Fatalf("invalid %s conversion", skill)
		}
	}
	for _, f := range forms {
		for _, g := range f.form.Manifest.Groups {
			for _, q := range g.Questions {
				if strings.TrimSpace(q.Explanation) == "" {
					t.Fatalf("missing static explanation for %s", q.ID)
				}
			}
		}
	}
}
