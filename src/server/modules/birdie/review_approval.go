package birdie

import (
	"context"

	"littlebird/server/modules/lessons/attempts"
)

func (r SubmittedReviewReader) approveReviewQuestion(ctx context.Context, db reviewQuery, lessonID string, ref attempts.VersionRef) error {
	if r.Approval != nil && r.Approval.AllowQuestion(ref) {
		return nil
	}
	if !r.autoApprovePublished || lessonID == "" {
		return ErrInsufficientContext
	}

	// Match the pinned question version against the current published lesson.
	query := `SELECT EXISTS (
		SELECT 1
		FROM lessons l JOIN fg04_lesson_manifests m ON m.lesson_id=l.id
		WHERE l.id=$1::text::uuid AND l.status='published'
			AND NOT EXISTS (SELECT 1 FROM practice_set_series s WHERE s.lesson_id=l.id)
			AND m.payload #> '{lesson,groups}' @> jsonb_build_array(
				jsonb_build_object('questions', jsonb_build_array(
					jsonb_build_object('id', $2::text, 'version', $3::int))))
	)`
	var approved bool
	if err := db.QueryRow(ctx, query, lessonID, ref.ID, ref.Version).Scan(&approved); err != nil {
		return ErrPolicyUnavailable
	}
	if !approved {
		return ErrInsufficientContext
	}
	return nil
}
