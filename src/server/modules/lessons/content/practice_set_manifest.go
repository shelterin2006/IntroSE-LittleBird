package content

import (
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"littlebird/server/modules/lessons/attempts"
)

// CompilePracticeManifest preserves bank identities and only assigns new group positions.
func CompilePracticeManifest(lesson attempts.Lesson, groups []attempts.Group) (attempts.Lesson, error) {
	groups = append([]attempts.Group(nil), groups...)
	seenGroups, seenQuestions, seenOptions, seenResources := map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
	addID := func(ids map[string]bool, id string) bool {
		var parsed pgtype.UUID
		if len(id) != 36 || strings.ToLower(id) != id || parsed.Scan(id) != nil || ids[id] {
			return false
		}
		ids[id] = true
		return true
	}
	for i := range groups {
		group := &groups[i]
		group.Position = i + 1
		if !addID(seenGroups, group.ID) {
			return attempts.Lesson{}, fmt.Errorf("invalid or duplicate practice group identity")
		}
		for _, question := range group.Questions {
			if !addID(seenQuestions, question.ID) {
				return attempts.Lesson{}, fmt.Errorf("invalid or duplicate practice question identity")
			}
			for _, option := range question.Options {
				if !addID(seenOptions, option.ID) {
					return attempts.Lesson{}, fmt.Errorf("invalid or duplicate practice option identity")
				}
			}
		}
		for _, resource := range group.Resources {
			if !addID(seenResources, resource.ID) {
				return attempts.Lesson{}, fmt.Errorf("invalid or duplicate practice resource identity")
			}
		}
	}
	lesson.Groups = groups
	return lesson, ValidateLesson(lesson)
}
