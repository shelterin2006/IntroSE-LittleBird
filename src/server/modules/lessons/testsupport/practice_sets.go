package testsupport

import "littlebird/server/modules/lessons/attempts"

// PracticeGroup provides a project-authored group at the same level and tag
// for comparing the Part filters. Parts 3 and 4 have shared audio and a graphic.
func PracticeGroup(part int) attempts.Group {
	for _, group := range ExpandedLesson().Groups {
		if group.ToeicPart == part {
			for i := range group.Questions {
				group.Questions[i].Level = attempts.LevelStreetKid
				group.Questions[i].SkillTags = []string{"main-idea"}
			}
			return group
		}
	}
	panic("unsupported TOEIC Part for practice fixture")
}
