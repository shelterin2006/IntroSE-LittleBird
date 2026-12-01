package content

import (
	"context"
	"errors"
	"slices"

	"github.com/jackc/pgx/v5"

	"littlebird/server/modules/lessons/attempts"
	lessoncontent "littlebird/server/modules/lessons/content"
	"littlebird/server/modules/lessons/persistence"
)

var (
	errPracticeReviewRequired = errors.New("practice revision requires review")
	errPracticeStale          = errors.New("practice revision is no longer eligible for publication")
)

func (s *Service) reviewPracticeDraft(ctx context.Context, reviewer, revisionID string) error {
	return s.inTx(ctx, func(tx pgx.Tx) error {
		return recordPracticeReview(ctx, tx, revisionID, reviewer)
	})
}

func (s *Service) publishPracticeDraft(ctx context.Context, revisionID string) (practiceBinding, error) {
	var binding practiceBinding
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		pub, err := loadPracticePublication(ctx, tx, revisionID)
		if err != nil {
			return err
		}
		if pub.published {
			binding = pub.binding
			return nil
		}
		// Generation and publication take this location lock before writing a series.
		policy, err := loadPracticePolicy(ctx, tx, pub.LocationID, practiceDraftRequest{TargetLevel: pub.TargetLevel, SetKey: pub.SetKey})
		if errors.Is(err, ErrNotFound) {
			return errPracticeStale
		}
		if err != nil {
			return err
		}
		pub, err = loadPracticePublication(ctx, tx, revisionID)
		if err != nil {
			return err
		}
		if pub.published {
			binding = pub.binding
			return nil
		}
		if !pub.reviewed {
			return errPracticeReviewRequired
		}
		if pub.Status != StatusDraft || !policy.worldPublishable ||
			pub.mapID != policy.mapID || pub.blueprintID != policy.blueprintID ||
			pub.PolicyVersion != policy.policyVersion || pub.alpha != policy.alphaHundredths {
			return errPracticeStale
		}
		sources := make([]string, 0, len(pub.Groups))
		for _, group := range pub.Groups {
			sources = append(sources, group.Source.ID)
		}
		bank, err := loadPracticeBankSources(ctx, tx, policy.part, sources)
		if errors.Is(err, errInvalidPracticePool) {
			return errPracticeStale
		}
		if err != nil {
			return err
		}
		members, err := readPracticeMembers(ctx, tx, revisionID)
		if err != nil {
			return err
		}
		groups, err := practiceGroupsForPublication(ctx, pub.practiceDraft, policy, bank, members)
		if err != nil {
			return err
		}
		lesson, nextBinding, err := bindPracticeLesson(ctx, tx, pub, policy)
		if err != nil {
			return err
		}
		compiled, err := lessoncontent.CompilePracticeManifest(attempts.Lesson{
			VersionRef: attempts.VersionRef{ID: lesson.ID, Version: lesson.Version},
			Title:      lesson.Title, Description: lesson.Description, Published: true, CreatedAt: lesson.CreatedAt,
		}, groups)
		if err != nil {
			return errPracticeStale
		}
		if err := validatePracticeOptions(ctx, tx, compiled.Groups); err != nil {
			return err
		}
		payload, err := persistence.EncodeLesson(compiled)
		if err != nil {
			return err
		}
		if err := activatePracticeRevision(ctx, tx, pub, nextBinding, payload); err != nil {
			return err
		}
		binding = nextBinding
		return nil
	})
	return binding, err
}

func practiceGroupsForPublication(ctx context.Context, draft practiceDraft, policy practicePolicy, bank []ratedPracticeGroup, members map[attempts.VersionRef]int) ([]attempts.Group, error) {
	if len(members) != draft.ItemCount || draft.ItemCount < policy.minItems || draft.ItemCount > policy.maxItems {
		return nil, errPracticeStale
	}
	type sourceGroup struct{ source, group attempts.VersionRef }
	byReference := make(map[sourceGroup]ratedPracticeGroup, len(bank))
	for _, group := range bank {
		byReference[sourceGroup{group.source, group.group.VersionRef}] = group
	}
	pinned := make([]ratedPracticeGroup, 0, len(draft.Groups))
	groups := make([]attempts.Group, 0, len(draft.Groups))
	count := 0
	for _, expected := range draft.Groups {
		candidate, found := byReference[sourceGroup{expected.Source, expected.VersionRef}]
		if !found {
			return nil, errPracticeStale
		}
		actual := practiceReferences(candidate)
		digest, err := practiceGroupDigest(candidate.group)
		if err != nil {
			return nil, err
		}
		if draft.sourceDigests[expected.ID] != digest {
			return nil, errPracticeStale
		}
		if actual.ReviewRef != expected.ReviewRef || actual.RightsBasis != expected.RightsBasis ||
			!slices.Equal(actual.Questions, expected.Questions) || !slices.Equal(actual.Resources, expected.Resources) {
			return nil, errPracticeStale
		}
		if policy.part <= 4 && (expected.ListeningCompletenessRef == "" ||
			actual.ListeningCompletenessRef != expected.ListeningCompletenessRef ||
			digest != candidate.approval.ListeningDigest) {
			return nil, errPracticeStale
		}
		for _, question := range actual.Questions {
			rating := members[question]
			if rating == 0 || rating != candidate.ratings[question] {
				return nil, errPracticeStale
			}
			count++
		}
		pinned = append(pinned, candidate)
		groups = append(groups, orderPracticeGroup(candidate.group))
	}
	if count != draft.ItemCount {
		return nil, errPracticeStale
	}
	blueprint := policy.practiceBlueprint
	blueprint.minItems, blueprint.maxItems = count, count
	selection, err := selectPracticeSet(ctx, blueprint, policy.alphaHundredths, pinned)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil || selection.difficultyHundredths != draft.DifficultyHundredths {
		return nil, errPracticeStale
	}
	return groups, nil
}
