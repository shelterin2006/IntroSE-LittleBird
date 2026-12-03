// Package world owns player-level map access. Training zones inside an open map
// do not have their own player-level gate.
package world

import "littlebird/server/modules/lessons/attempts"

// Eligible uses the same inclusive EXP thresholds as the learner progress summary.
// Invalid map configuration fails closed rather than opening a map accidentally.
func Eligible(experience, requiredLevel int) bool {
	if requiredLevel < 1 || requiredLevel > 10 {
		return false
	}
	level, ok := attempts.LevelForExperience(experience)
	return ok && int(level.Level) >= requiredLevel
}
