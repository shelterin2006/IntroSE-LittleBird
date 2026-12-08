package content

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"littlebird/server/modules/lessons/attempts"
)

type practiceBinding struct {
	LessonID    string `json:"lessonId"`
	PlacementID string `json:"placementId"`
}

type practicePublication struct {
	practiceDraft
	seriesID, mapID, blueprintID, authorID string
	alpha                                  int
	reviewed, published                    bool
	binding                                practiceBinding
}

func loadPracticePublication(ctx context.Context, tx pgx.Tx, revisionID string) (practicePublication, error) {
	out := practicePublication{practiceDraft: practiceDraft{RevisionID: revisionID}}
	err := tx.QueryRow(ctx, `SELECT r.revision,r.status,s.location_id::text,s.target_level,s.set_key,
		r.policy_version,r.item_count,r.difficulty_hundredths,r.groups,s.id::text,r.map_id::text,
		r.blueprint_id::text,r.created_by::text,r.alpha_hundredths,r.reviewed_by IS NOT NULL,r.published_payload IS NOT NULL,
		coalesce(s.lesson_id::text,''),coalesce(s.placement_id::text,''),r.source_digests
		FROM practice_set_revisions r JOIN practice_set_series s ON s.id=r.series_id WHERE r.id=$1`,
		revisionID).Scan(&out.Revision, &out.Status, &out.LocationID, &out.TargetLevel, &out.SetKey,
		&out.PolicyVersion, &out.ItemCount, &out.DifficultyHundredths, &out.Groups, &out.seriesID, &out.mapID,
		&out.blueprintID, &out.authorID, &out.alpha, &out.reviewed, &out.published, &out.binding.LessonID, &out.binding.PlacementID,
		&out.sourceDigests)
	if errors.Is(err, pgx.ErrNoRows) {
		return practicePublication{}, ErrNotFound
	}
	return out, err
}

func readPracticeMembers(ctx context.Context, tx pgx.Tx, revisionID string) (map[attempts.VersionRef]int, error) {
	rows, err := tx.Query(ctx, `SELECT question_id::text,question_version,difficulty_level FROM practice_set_members WHERE revision_id=$1`, revisionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	members := make(map[attempts.VersionRef]int)
	for rows.Next() {
		var ref attempts.VersionRef
		var rating int
		if err := rows.Scan(&ref.ID, &ref.Version, &rating); err != nil {
			return nil, err
		}
		members[ref] = rating
	}
	return members, rows.Err()
}

func recordPracticeReview(ctx context.Context, tx pgx.Tx, revisionID, reviewer string) error {
	var reviewedAt time.Time
	err := tx.QueryRow(ctx, `UPDATE practice_set_revisions
		SET reviewed_by=coalesce(reviewed_by,$2),reviewed_at=coalesce(reviewed_at,now())
		WHERE id=$1 AND status='draft' RETURNING reviewed_at`, revisionID, reviewer).Scan(&reviewedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		if _, lookupErr := loadPracticePublication(ctx, tx, revisionID); lookupErr != nil {
			return lookupErr
		}
		return errPracticeStale
	}
	return err
}

func bindPracticeLesson(ctx context.Context, tx pgx.Tx, publication practicePublication, policy practicePolicy) (Lesson, practiceBinding, error) {
	binding := publication.binding
	var lesson Lesson
	var err error
	if binding.LessonID == "" {
		skill := "reading"
		if policy.part <= 4 {
			skill = "listening"
		}
		lesson, err = insertLesson(ctx, tx, LessonCreate{Slug: "practice-" + publication.seriesID,
			Title: policy.title, ToeicPart: policy.part, Skill: skill}, publication.authorID)
		if err != nil {
			return Lesson{}, practiceBinding{}, err
		}
		binding.LessonID = lesson.ID
		err = tx.QueryRow(ctx, `INSERT INTO lesson_placements (location_id,lesson_id,position,status)
			SELECT $1,$2,coalesce(max(position),0)+1,'published' FROM lesson_placements WHERE location_id=$1
			RETURNING id::text`, publication.LocationID, lesson.ID).Scan(&binding.PlacementID)
		if err != nil {
			return Lesson{}, practiceBinding{}, err
		}
		_, err = tx.Exec(ctx, `UPDATE practice_set_series SET lesson_id=$2,placement_id=$3 WHERE id=$1`,
			publication.seriesID, binding.LessonID, binding.PlacementID)
		if err != nil {
			return Lesson{}, practiceBinding{}, err
		}
	} else {
		lesson, err = getLesson(ctx, tx, binding.LessonID, lockUpdate)
		if err != nil {
			return Lesson{}, practiceBinding{}, err
		}
		if lesson.Version >= publication.Revision || lesson.ToeicPart != policy.part {
			return Lesson{}, practiceBinding{}, errPracticeStale
		}
		updated, err := tx.Exec(ctx, `UPDATE lesson_placements SET status='published',updated_at=now()
			WHERE id=$1 AND lesson_id=$2 AND location_id=$3 AND required_level<=$4`,
			binding.PlacementID, lesson.ID, publication.LocationID, int(policy.level))
		if err != nil {
			return Lesson{}, practiceBinding{}, err
		}
		if updated.RowsAffected() != 1 {
			return Lesson{}, practiceBinding{}, errPracticeStale
		}
	}
	lesson, err = scanLesson(tx.QueryRow(ctx, `UPDATE lessons AS l SET status='published',version=$2,title=$3,
		published_at=now(),archived_at=NULL,updated_at=now() WHERE l.id=$1 RETURNING `+lessonColumns,
		binding.LessonID, publication.Revision, policy.title))
	return lesson, binding, err
}

func activatePracticeRevision(ctx context.Context, tx pgx.Tx, publication practicePublication, binding practiceBinding, payload []byte) error {
	if _, err := tx.Exec(ctx, `INSERT INTO fg04_lesson_manifests (lesson_id,content_version,payload) VALUES ($1,$2,$3)
		ON CONFLICT (lesson_id) DO UPDATE SET content_version=excluded.content_version,payload=excluded.payload`,
		binding.LessonID, publication.Revision, payload); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE practice_set_revisions SET status='archived'
		WHERE series_id=$1 AND status='published'`, publication.seriesID); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `UPDATE practice_set_revisions SET status='published',published_payload=$2 WHERE id=$1`,
		publication.RevisionID, payload)
	return err
}

func validatePracticeOptions(ctx context.Context, tx pgx.Tx, groups []attempts.Group) error {
	type bankOption struct {
		QuestionID string `json:"question_id"`
		OptionID   string `json:"option_id"`
		Label      string `json:"label"`
		Correct    bool   `json:"correct"`
	}
	var expected []bankOption
	for _, group := range groups {
		for _, question := range group.Questions {
			for _, option := range question.Options {
				expected = append(expected, bankOption{question.ID, option.ID, option.Label, option.ID == question.CorrectOptionID})
			}
		}
	}
	var matched int
	err := tx.QueryRow(ctx, `SELECT count(*) FROM jsonb_to_recordset($1::jsonb)
		AS item(question_id uuid,option_id uuid,label text,correct boolean)
		JOIN question_options o ON o.id=item.option_id AND o.question_id=item.question_id AND o.label=item.label
		JOIN answer_keys k ON k.question_id=o.question_id AND (k.correct_option_id=o.id)=item.correct`,
		expected).Scan(&matched)
	if err == nil && matched != len(expected) {
		return errPracticeStale
	}
	return err
}
