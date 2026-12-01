package nexus

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/persistence"
)

type SlotAudit struct {
	Slot        int                  `json:"slot"`
	Part        int                  `json:"part"`
	Difficulty  int                  `json:"difficulty"`
	Coverage    string               `json:"coverage"`
	Group       *attempts.VersionRef `json:"group,omitempty"`
	QuestionIDs []string             `json:"questionIds,omitempty"`
}

type ProvisionPlan struct {
	Action          string               `json:"action"`
	ExpectedCurrent *attempts.VersionRef `json:"expectedCurrent"`
	Slots           []SlotAudit          `json:"slots"`
	CandidateHash   string               `json:"candidateHash,omitempty"`
	Checksum        string               `json:"checksum"`
}

// PlanProvisioning performs no I/O. The operator supplies independently verified
// inventory and the observed default, without exposing private item payloads.
func PlanProvisioning(in Inventory, current *attempts.Manifest) (ProvisionPlan, error) {
	out := ProvisionPlan{Action: "review-publication", Slots: make([]SlotAudit, 0, len(defaultSlots))}
	if current != nil {
		target := current.Target
		out.ExpectedCurrent = &target
	}
	groups, err := SelectDefault(in)
	if err != nil && !errors.Is(err, ErrUnknownCoverage) && !errors.Is(err, ErrInsufficientCoverage) {
		return out, err
	}
	if err != nil {
		out.Action = "blocked-coverage"
		for i, s := range defaultSlots {
			coverage := "unknown"
			for _, g := range in.Groups {
				if g.ToeicPart != s.part || (!s.grouped && len(g.Questions) != 1) || !eligible(g) {
					continue
				}
				maximum := 0
				for _, q := range g.Questions {
					maximum = max(maximum, *q.DifficultyLevel)
				}
				if maximum == s.difficulty {
					coverage = "candidate-found"
					break
				}
			}
			if coverage == "unknown" && in.Complete && !errors.Is(err, ErrUnknownCoverage) {
				coverage = "missing"
			}
			out.Slots = append(out.Slots, SlotAudit{Slot: i + 1, Part: s.part, Difficulty: s.difficulty, Coverage: coverage})
		}
	} else {
		for i, g := range groups {
			identity := g.VersionRef
			row := SlotAudit{Slot: i + 1, Part: g.ToeicPart, Difficulty: defaultSlots[i].difficulty, Coverage: "covered", Group: &identity}
			for _, q := range g.Questions {
				row.QuestionIDs = append(row.QuestionIDs, q.ID)
			}
			out.Slots = append(out.Slots, row)
		}
		if current != nil && slices.EqualFunc(current.Groups, groups, func(a, b attempts.Group) bool {
			return a.VersionRef == b.VersionRef && slices.EqualFunc(a.Questions, b.Questions, func(a, b attempts.Question) bool { return a.VersionRef == b.VersionRef })
		}) {
			out.Action = "no-op"
		}
		raw, err := persistence.EncodeManifest(attempts.Manifest{Kind: attempts.AttemptDiagnostic, PlaybackPolicy: attempts.PlaybackRestricted, Groups: groups})
		if err != nil {
			return out, err
		}
		hash := sha256.Sum256(raw)
		out.CandidateHash = hex.EncodeToString(hash[:])
	}
	raw, err := json.Marshal(out)
	if err != nil {
		return out, err
	}
	checksum := sha256.Sum256(raw)
	out.Checksum = hex.EncodeToString(checksum[:])
	return out, nil
}
