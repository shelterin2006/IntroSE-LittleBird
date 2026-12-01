package content

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/persistence"
)

type practicePolicy struct {
	practiceBlueprint
	mapID            string
	policyVersion    int
	blueprintID      string
	alphaHundredths  int
	title            string
	worldPublishable bool
}

type practiceGroupApproval struct {
	attempts.VersionRef
	ReviewRef                string `json:"reviewRef"`
	RightsBasis              string `json:"rightsBasis"`
	ListeningCompletenessRef string `json:"listeningCompletenessRef"`
	ListeningDigest          string `json:"listeningDigest"`
}

func loadPracticePolicy(ctx context.Context, tx pgx.Tx, locationID string, target practiceDraftRequest) (practicePolicy, error) {
	var policy practicePolicy
	policy.level = target.TargetLevel
	// Serialize generation within a location before selecting the next revision
	// number. Locks on the chosen configuration keep it stable through the draft write.
	err := tx.QueryRow(ctx, `SELECT loc.map_id::text, loc.toeic_part,
		loc.status='published' AND m.status='published' AND greatest(loc.required_level,m.required_level)<=$2
		FROM map_locations loc JOIN game_maps m ON m.id = loc.map_id
		WHERE loc.id = $1 AND loc.kind = 'training' AND loc.status <> 'archived' AND m.status <> 'archived'
		FOR UPDATE OF loc FOR SHARE OF m`, locationID, int(target.TargetLevel)).
		Scan(&policy.mapID, &policy.part, &policy.worldPublishable)
	if errors.Is(err, pgx.ErrNoRows) {
		return practicePolicy{}, ErrNotFound
	}
	if err != nil {
		return practicePolicy{}, err
	}
	err = tx.QueryRow(ctx, `SELECT b.id::text, b.title, b.knowledge_tags, b.min_items, b.max_items,
			p.version, p.alpha_hundredths
		FROM practice_set_blueprints b CROSS JOIN practice_map_policies p
		WHERE b.location_id = $1 AND b.target_level = $2 AND b.set_key = $3 AND b.active
			AND p.map_id = $4 AND p.active
		FOR SHARE OF b, p`, locationID, int(target.TargetLevel), target.SetKey, policy.mapID).
		Scan(&policy.blueprintID, &policy.title, &policy.tags, &policy.minItems, &policy.maxItems, &policy.policyVersion, &policy.alphaHundredths)
	if errors.Is(err, pgx.ErrNoRows) {
		return practicePolicy{}, ErrNotFound
	}
	return policy, err
}

func loadPracticeBank(ctx context.Context, tx pgx.Tx, part int) ([]ratedPracticeGroup, error) {
	return loadPracticeBankSources(ctx, tx, part, nil)
}

func loadPracticeBankSources(ctx context.Context, tx pgx.Tx, part int, sourceIDs []string) ([]ratedPracticeGroup, error) {
	// A single statement reads ratings, approval and source descriptors in the
	// same MVCC snapshot. Keep the selected ratings in the draft membership.
	rows, err := tx.Query(ctx, `WITH approved AS (
			SELECT lesson_id, content_version,
				jsonb_agg(jsonb_build_object('id', group_id, 'version', group_version,
					'reviewRef', review_ref, 'rightsBasis', rights_basis,
					'listeningCompletenessRef', listening_completeness_ref,
					'listeningDigest', encode(listening_descriptor_digest,'hex'))) AS groups
			FROM practice_bank_groups WHERE active GROUP BY lesson_id, content_version
		)
		SELECT l.id::text, m.content_version, m.payload, a.groups,
			COALESCE((SELECT jsonb_object_agg(q.id::text, q.difficulty_level)
				FROM questions q WHERE q.lesson_id = l.id AND q.difficulty_level IS NOT NULL
					AND q.difficulty_status IN ('automatic_estimate', 'reviewed')), '{}'::jsonb)
		FROM approved a
		JOIN fg04_lesson_manifests m ON m.lesson_id = a.lesson_id AND m.content_version = a.content_version
		JOIN lessons l ON l.id = m.lesson_id AND l.version = m.content_version
		WHERE l.status = 'published' AND l.toeic_part = $1
		  AND ($2::text[] IS NULL OR l.id::text=ANY($2))
		  AND NOT EXISTS (SELECT 1 FROM practice_set_series s WHERE s.lesson_id = l.id)`, part, sourceIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pool []ratedPracticeGroup
	for rows.Next() {
		var lessonID string
		var version int
		var payload []byte
		var approvals []practiceGroupApproval
		var ratings map[string]int
		if err := rows.Scan(&lessonID, &version, &payload, &approvals, &ratings); err != nil {
			return nil, err
		}
		lesson, err := persistence.DecodeLesson(payload)
		if err != nil || lesson.ID != lessonID || lesson.Version != version || !lesson.Published {
			return nil, fmt.Errorf("%w: inconsistent approved lesson manifest %s", errInvalidPracticePool, lessonID)
		}
		byGroup := make(map[attempts.VersionRef]practiceGroupApproval, len(approvals))
		for _, approval := range approvals {
			byGroup[approval.VersionRef] = approval
		}
		for _, group := range lesson.Groups {
			approval, approved := byGroup[group.VersionRef]
			if !approved {
				continue
			}
			delete(byGroup, group.VersionRef)
			groupRatings := make(map[attempts.VersionRef]int, len(group.Questions))
			for _, question := range group.Questions {
				if rating, ok := ratings[question.ID]; ok {
					groupRatings[question.VersionRef] = rating
				}
			}
			pool = append(pool, ratedPracticeGroup{group: group, ratings: groupRatings,
				source: lesson.VersionRef, approval: approval})
		}
		if len(byGroup) != 0 {
			return nil, fmt.Errorf("%w: an approved group is missing from lesson %s", errInvalidPracticePool, lessonID)
		}
	}
	return pool, rows.Err()
}

func findPracticeDraft(ctx context.Context, tx pgx.Tx, authorID, key string) (practiceDraft, error) {
	var draft practiceDraft
	err := tx.QueryRow(ctx, `SELECT r.id::text, r.revision, r.status, s.location_id::text, s.target_level,
			s.set_key, r.policy_version, r.item_count, r.difficulty_hundredths, r.groups
		FROM practice_set_revisions r JOIN practice_set_series s ON s.id = r.series_id
		WHERE r.created_by = $1 AND r.idempotency_key = $2`, authorID, key).
		Scan(&draft.RevisionID, &draft.Revision, &draft.Status, &draft.LocationID, &draft.TargetLevel,
			&draft.SetKey, &draft.PolicyVersion, &draft.ItemCount, &draft.DifficultyHundredths, &draft.Groups)
	return draft, err
}

func savePracticeDraft(ctx context.Context, tx pgx.Tx, authorID, key string, policy practicePolicy, draft *practiceDraft, ratings []int) error {
	var seriesID string
	err := tx.QueryRow(ctx, `INSERT INTO practice_set_series (location_id, target_level, set_key)
		VALUES ($1, $2, $3) ON CONFLICT (location_id, target_level, set_key)
		DO UPDATE SET set_key = EXCLUDED.set_key RETURNING id::text`,
		draft.LocationID, int(draft.TargetLevel), draft.SetKey).Scan(&seriesID)
	if err != nil {
		return err
	}
	err = tx.QueryRow(ctx, `INSERT INTO practice_set_revisions
		(series_id, revision, created_by, idempotency_key, blueprint_id, map_id, policy_version,
		 alpha_hundredths, item_count, difficulty_hundredths, groups, source_digests)
		SELECT $1, COALESCE(max(revision), 0) + 1, $2, NULLIF($3, ''), $4, $5, $6, $7, $8, $9, $10, $11
		FROM practice_set_revisions WHERE series_id = $1
		RETURNING id::text, revision, status`,
		seriesID, authorID, key, policy.blueprintID, policy.mapID, policy.policyVersion,
		policy.alphaHundredths, draft.ItemCount, draft.DifficultyHundredths, draft.Groups, draft.sourceDigests).
		Scan(&draft.RevisionID, &draft.Revision, &draft.Status)
	if err != nil {
		return err
	}
	position := 0
	batch := &pgx.Batch{}
	for _, group := range draft.Groups {
		for _, question := range group.Questions {
			batch.Queue(`INSERT INTO practice_set_members
				(revision_id, question_id, question_version, position, difficulty_level) VALUES ($1, $2, $3, $4, $5)`,
				draft.RevisionID, question.ID, question.Version, position+1, ratings[position])
			position++
		}
	}
	return tx.SendBatch(ctx, batch).Close()
}
