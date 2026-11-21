package profile

import (
	"encoding/json"
	"testing"
)

func validOnboarding() CompleteOnboardingInput {
	return CompleteOnboardingInput{
		DailyStudyMinutes: 45, LearningMotivation: "job_application", TargetScore: 750,
	}
}

func TestValidateOnboarding(t *testing.T) {
	if fields := ValidateOnboarding(validOnboarding()); fields != nil {
		t.Fatalf("valid input rejected: %+v", fields)
	}
	tests := []struct {
		name, field string
		edit        func(*CompleteOnboardingInput)
	}{
		{"invalid minutes", "dailyStudyMinutes", func(input *CompleteOnboardingInput) { input.DailyStudyMinutes = 181 }},
		{"invalid motivation", "learningMotivation", func(input *CompleteOnboardingInput) { input.LearningMotivation = "unknown" }},
		{"invalid target", "targetScore", func(input *CompleteOnboardingInput) { input.TargetScore = 751 }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := validOnboarding()
			tc.edit(&input)
			if fields := ValidateOnboarding(input); fields == nil || fields[tc.field] == "" {
				t.Fatalf("fields=%+v, want %s", fields, tc.field)
			}
		})
	}
}

func TestValidateProfilePatch(t *testing.T) {
	name, occupation, assetID, version := " Learner ", " Student ", "00000000-0000-4000-8000-000000000001", 1
	if fields := ValidateProfilePatch(ProfilePatch{DisplayName: &name, Occupation: &occupation,
		CharacterAssetID: OptionalString{Present: true, Value: &assetID}, ExpectedVersion: &version}); fields != nil {
		t.Fatalf("valid patch rejected: %+v", fields)
	}
	if fields := ValidateProfilePatch(ProfilePatch{}); fields == nil || fields["profile"] == "" {
		t.Fatalf("empty patch fields=%+v", fields)
	}
	blank, long, zero := " ", string(make([]rune, 101)), 0
	badAsset := "not-a-uuid"
	fields := ValidateProfilePatch(ProfilePatch{DisplayName: &blank, Occupation: &long,
		CharacterAssetID: OptionalString{Present: true, Value: &badAsset}, ExpectedVersion: &zero})
	for _, field := range []string{"displayName", "occupation", "characterAssetId", "expectedVersion"} {
		if fields[field] == "" {
			t.Fatalf("fields=%+v, missing %s", fields, field)
		}
	}
}

func TestOptionalCharacterIDDistinguishesMissingNullAndValue(t *testing.T) {
	var missing ProfilePatch
	if err := json.Unmarshal([]byte(`{"displayName":"Learner"}`), &missing); err != nil {
		t.Fatal(err)
	}
	if missing.CharacterAssetID.Present {
		t.Fatal("missing characterAssetId reported present")
	}
	var cleared ProfilePatch
	if err := json.Unmarshal([]byte(`{"characterAssetId":null}`), &cleared); err != nil {
		t.Fatal(err)
	}
	if !cleared.CharacterAssetID.Present || cleared.CharacterAssetID.Value != nil {
		t.Fatalf("cleared=%+v", cleared.CharacterAssetID)
	}
	var selected ProfilePatch
	if err := json.Unmarshal([]byte(`{"characterAssetId":"asset-1"}`), &selected); err != nil {
		t.Fatal(err)
	}
	if !selected.CharacterAssetID.Present || selected.CharacterAssetID.Value == nil || *selected.CharacterAssetID.Value != "asset-1" {
		t.Fatalf("selected=%+v", selected.CharacterAssetID)
	}
}
