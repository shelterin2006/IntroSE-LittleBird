package content

// ValidateQuestionMetadata keeps authentic source numbering separate from the
// FG04 game level. Missing source difficulty remains unknown.
func ValidateQuestionMetadata(number, level *int, status *string) FieldErrors {
	fe := FieldErrors{}
	if number != nil && (*number < 1 || *number > 200) {
		fe["sourceNumber"] = "Source number must be 1–200"
	}
	if (level == nil) != (status == nil) {
		fe["difficultyLevel"] = "Difficulty and status must be supplied together"
	}
	if level != nil && (*level < 1 || *level > 6) {
		fe["difficultyLevel"] = "Source difficulty must be 1–6"
	}
	if status != nil && *status != "automatic_estimate" && *status != "reviewed" {
		fe["difficultyStatus"] = "Invalid difficulty status"
	}
	return fe
}
