package content

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"littlebird/server/modules/lessons/attempts"
)

var errPracticeIdempotencyConflict = errors.New("practice set idempotency key was already used for another request")

type practiceDraftRequest struct {
	TargetLevel attempts.QuestionLevel `json:"targetLevel"`
	SetKey      string                 `json:"setKey"`
}

type practiceDraftGroup struct {
	attempts.VersionRef
	Source                   attempts.VersionRef   `json:"source"`
	ReviewRef                string                `json:"reviewRef"`
	RightsBasis              string                `json:"rightsBasis"`
	Questions                []attempts.VersionRef `json:"questions"`
	Resources                []attempts.VersionRef `json:"resources"`
	ListeningCompletenessRef string                `json:"listeningCompletenessRef,omitempty"`
}

type practiceDraft struct {
	RevisionID           string                 `json:"revisionId"`
	Revision             int                    `json:"revision"`
	Status               string                 `json:"status"`
	LocationID           string                 `json:"locationId"`
	TargetLevel          attempts.QuestionLevel `json:"targetLevel"`
	SetKey               string                 `json:"setKey"`
	PolicyVersion        int                    `json:"policyVersion"`
	ItemCount            int                    `json:"itemCount"`
	DifficultyHundredths int                    `json:"difficultyHundredths"`
	Groups               []practiceDraftGroup   `json:"groups"`
	sourceDigests        map[string]string
}

func (s *Service) generatePracticeDraft(ctx context.Context, authorID, locationID, key string, request practiceDraftRequest) (practiceDraft, bool, error) {
	var draft practiceDraft
	var replay bool
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		if key != "" {
			// Lock before any location lock so concurrent retries, including a
			// conflicting request for another location, see the committed result.
			if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 74162))`, authorID+":"+key); err != nil {
				return err
			}
			existing, err := findPracticeDraft(ctx, tx, authorID, key)
			if !errors.Is(err, pgx.ErrNoRows) {
				if err != nil {
					return err
				}
				if existing.LocationID != locationID || existing.TargetLevel != request.TargetLevel || existing.SetKey != request.SetKey {
					return errPracticeIdempotencyConflict
				}
				draft, replay = existing, true
				return nil
			}
		}
		policy, err := loadPracticePolicy(ctx, tx, locationID, request)
		if err != nil {
			return err
		}
		pool, err := loadPracticeBank(ctx, tx, policy.part)
		if err != nil {
			return err
		}
		selection, err := selectPracticeSet(ctx, policy.practiceBlueprint, policy.alphaHundredths, pool)
		if err != nil {
			return err
		}
		draft = practiceDraft{
			LocationID: locationID, TargetLevel: request.TargetLevel, SetKey: request.SetKey,
			PolicyVersion: policy.policyVersion, DifficultyHundredths: selection.difficultyHundredths,
			Groups:        make([]practiceDraftGroup, 0, len(selection.groups)),
			sourceDigests: make(map[string]string),
		}
		var ratings []int
		for _, selected := range selection.groups {
			references := practiceReferences(selected)
			digest, err := practiceGroupDigest(selected.group)
			if err != nil {
				return err
			}
			draft.sourceDigests[references.ID] = digest
			for _, question := range references.Questions {
				ratings = append(ratings, selected.ratings[question])
			}
			draft.Groups = append(draft.Groups, references)
		}
		draft.ItemCount = len(ratings)
		return savePracticeDraft(ctx, tx, authorID, key, policy, &draft, ratings)
	})
	if err != nil {
		return practiceDraft{}, false, err
	}
	return draft, replay, nil
}

func practiceReferences(selected ratedPracticeGroup) practiceDraftGroup {
	group := orderPracticeGroup(selected.group)
	references := practiceDraftGroup{
		VersionRef: group.VersionRef, Source: selected.source,
		ReviewRef: selected.approval.ReviewRef, RightsBasis: selected.approval.RightsBasis,
		Questions: make([]attempts.VersionRef, 0, len(group.Questions)),
		Resources: make([]attempts.VersionRef, 0, len(group.Resources)),
	}
	if group.ToeicPart <= 4 {
		references.ListeningCompletenessRef = selected.approval.ListeningCompletenessRef
	}
	for _, question := range group.Questions {
		references.Questions = append(references.Questions, question.VersionRef)
	}
	for _, resource := range group.Resources {
		references.Resources = append(references.Resources, resource.VersionRef)
	}
	return references
}
