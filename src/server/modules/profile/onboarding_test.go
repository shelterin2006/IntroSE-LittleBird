package profile

import "testing"

func validOnboarding() CompleteOnboardingInput {
	return CompleteOnboardingInput{
		DisplayName: "Nguyen Minh Anh", Occupation: "Student", DailyStudyMinutes: 45,
		LearningMotivation: "job_application", CurrentLevel: "Lv 2 - Signal Scout",
		EvaluatedBand: "400-500", TargetScore: 750,
		AssessmentResult: AssessmentSnapshot{
			CorrectCount: 2, TotalQuestions: 4, SkippedCount: 1,
			ListeningCorrect: 1, ListeningTotal: 2, ReadingCorrect: 1, ReadingTotal: 2,
		},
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
		{"blank display name", "displayName", func(input *CompleteOnboardingInput) { input.DisplayName = " " }},
		{"invalid minutes", "dailyStudyMinutes", func(input *CompleteOnboardingInput) { input.DailyStudyMinutes = 181 }},
		{"invalid motivation", "learningMotivation", func(input *CompleteOnboardingInput) { input.LearningMotivation = "unknown" }},
		{"invalid target", "targetScore", func(input *CompleteOnboardingInput) { input.TargetScore = 751 }},
		{"unreconciled total", "assessmentResult", func(input *CompleteOnboardingInput) { input.AssessmentResult.ReadingTotal = 3 }},
		{"unreconciled correct", "assessmentResult", func(input *CompleteOnboardingInput) { input.AssessmentResult.ReadingCorrect = 2 }},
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
