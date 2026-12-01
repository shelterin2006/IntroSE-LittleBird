package content

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"slices"

	"github.com/jackc/pgx/v5"

	"littlebird/server/modules/lessons/attempts"
	lessoncontent "littlebird/server/modules/lessons/content"
	"littlebird/server/modules/lessons/persistence"
)

type listeningApprovalRequest struct {
	ContentVersion int    `json:"contentVersion"`
	GroupID        string `json:"groupId"`
	GroupVersion   int    `json:"groupVersion"`
	ReviewRef      string `json:"listeningCompletenessRef"`
}

func practiceGroupDigest(group attempts.Group) (string, error) {
	// Use the privileged codec so a change to a transcript, key or other
	// protected field invalidates the exact-source approval too.
	descriptor, err := persistence.EncodeLesson(attempts.Lesson{Groups: []attempts.Group{group}})
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(descriptor)
	return hex.EncodeToString(sum[:]), nil
}

func completeListeningGroup(group attempts.Group) bool {
	if group.ToeicPart < 1 || group.ToeicPart > 4 || group.Convention != attempts.ConventionStandard ||
		lessoncontent.ValidateGroup(group) != nil {
		return false
	}
	var audio, photo attempts.VersionRef
	for _, resource := range group.Resources {
		switch resource.Kind {
		case attempts.ResourceAudio:
			audio = resource.VersionRef
		case attempts.ResourcePhoto:
			photo = resource.VersionRef
		}
	}
	for _, question := range group.Questions {
		if !slices.Contains(question.ResourceRefs, audio) ||
			(group.ToeicPart == 1 && !slices.Contains(question.ResourceRefs, photo)) {
			return false
		}
	}
	return true
}

func verifiedListeningGroup(candidate ratedPracticeGroup) bool {
	if candidate.approval.ListeningCompletenessRef == "" || candidate.approval.ListeningDigest == "" ||
		!completeListeningGroup(candidate.group) {
		return false
	}
	digest, err := practiceGroupDigest(candidate.group)
	return err == nil && digest == candidate.approval.ListeningDigest
}

func orderPracticeGroup(group attempts.Group) attempts.Group {
	if group.ToeicPart <= 4 {
		group.Questions = slices.Clone(group.Questions)
		slices.SortFunc(group.Questions, func(a, b attempts.Question) int { return a.Position - b.Position })
		group.Resources = slices.Clone(group.Resources)
		slices.SortFunc(group.Resources, func(a, b attempts.Resource) int { return a.Position - b.Position })
	}
	return group
}

// approveListeningGroup records a curator's comparison with the original source.
// The proof attests the full exercise and immutable backing media; the server
// binds it to the exact descriptor without fetching external media.
func (s *Service) approveListeningGroup(ctx context.Context, lessonID string, request listeningApprovalRequest) error {
	return s.inTx(ctx, func(tx pgx.Tx) error {
		var payload []byte
		var part int
		err := tx.QueryRow(ctx, `SELECT m.payload,l.toeic_part FROM lessons l
			JOIN fg04_lesson_manifests m ON m.lesson_id=l.id AND m.content_version=l.version
			WHERE l.id=$1 AND l.version=$2 AND l.status='published' AND l.toeic_part BETWEEN 1 AND 4
				AND NOT EXISTS (SELECT 1 FROM practice_set_series s WHERE s.lesson_id=l.id)
			FOR SHARE OF l,m`, lessonID, request.ContentVersion).Scan(&payload, &part)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		lesson, err := persistence.DecodeLesson(payload)
		if err != nil || !lesson.Published || lesson.ID != lessonID || lesson.Version != request.ContentVersion {
			return errPracticeStale
		}
		ref := attempts.VersionRef{ID: request.GroupID, Version: request.GroupVersion}
		for _, group := range lesson.Groups {
			if group.VersionRef != ref {
				continue
			}
			if group.ToeicPart != part || !completeListeningGroup(group) {
				return &ValidationError{Code: "INVALID_LISTENING_GROUP", Message: "Provide a complete source listening exercise."}
			}
			for _, resource := range group.Resources {
				if resource.AccessRef != "/api/v1/attempts/{attemptId}/resources/"+resource.ID {
					return &ValidationError{Code: "INVALID_LISTENING_MEDIA", Message: "All listening resources must use approved media references."}
				}
				switch resource.Kind {
				case attempts.ResourceAudio, attempts.ResourcePhoto, attempts.ResourceGraphic:
					if resource.Protected || s.audio.Check(resource.Body) != "" {
						return &ValidationError{Code: "INVALID_LISTENING_MEDIA", Message: "Listening media must be ready to play from its approved source during the attempt."}
					}
				}
			}
			digest, err := practiceGroupDigest(group)
			if err != nil {
				return err
			}
			tag, err := tx.Exec(ctx, `UPDATE practice_bank_groups SET listening_completeness_ref=$5,
				listening_descriptor_digest=decode($6,'hex')
				WHERE lesson_id=$1 AND content_version=$2 AND group_id=$3 AND group_version=$4 AND active`,
				lessonID, request.ContentVersion, request.GroupID, request.GroupVersion, request.ReviewRef, digest)
			if err == nil && tag.RowsAffected() == 0 {
				return ErrNotFound
			}
			return err
		}
		return ErrNotFound
	})
}
