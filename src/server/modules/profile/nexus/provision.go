package nexus

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/persistence"
)

type SlotAudit struct {
	Slot        int                    `json:"slot"`
	Part        int                    `json:"part"`
	Level       attempts.QuestionLevel `json:"level"`
	Coverage    string                 `json:"coverage"`
	Group       *attempts.VersionRef   `json:"group,omitempty"`
	QuestionIDs []string               `json:"questionIds,omitempty"`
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
	out := ProvisionPlan{Action: "review-publication", Slots: make([]SlotAudit, 0, len(pretestSlots))}
	if current != nil {
		target := current.Target
		out.ExpectedCurrent = &target
	}
	ranked := rankPretestCandidates(in)
	groups, err := selectRankedPretest(ranked, in.Complete)
	if err != nil && !errors.Is(err, ErrUnknownCoverage) && !errors.Is(err, ErrInsufficientCoverage) {
		return out, err
	}
	if err != nil {
		out.Action = "blocked-coverage"
		for i, s := range pretestSlots {
			coverage := "unknown"
			if groups[i].ID != "" {
				coverage = "candidate-found"
			}
			if coverage == "unknown" && in.Complete && !errors.Is(err, ErrUnknownCoverage) {
				coverage = "missing"
			}
			out.Slots = append(out.Slots, SlotAudit{Slot: i + 1, Part: s.part, Level: s.level, Coverage: coverage})
		}
	} else {
		for i, g := range groups {
			identity := *g.SourceGroup
			row := SlotAudit{Slot: i + 1, Part: g.ToeicPart, Level: pretestSlots[i].level, Coverage: "covered", Group: &identity}
			for _, q := range g.Questions {
				row.QuestionIDs = append(row.QuestionIDs, q.ID)
			}
			out.Slots = append(out.Slots, row)
		}
		candidate := attempts.Manifest{Kind: attempts.AttemptDiagnostic, PlaybackPolicy: attempts.PlaybackRestricted, Groups: groups}
		raw, err := persistence.EncodeManifest(candidate)
		if err != nil {
			return out, err
		}
		if current != nil {
			candidate.Groups = current.Groups
			currentRaw, err := persistence.EncodeManifest(candidate)
			if err != nil {
				return out, err
			}
			if bytes.Equal(currentRaw, raw) {
				out.Action = "no-op"
			}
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
