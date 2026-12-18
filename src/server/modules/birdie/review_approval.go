package birdie

import (
	"context"

	"littlebird/server/modules/lessons/attempts"
)

const publishedLessonFilter = `
		FROM lessons l JOIN fg04_lesson_manifests m ON m.lesson_id=l.id
		WHERE l.id=$1::text::uuid AND l.status='published'
			AND (
				NOT EXISTS (SELECT 1 FROM practice_set_series s WHERE s.lesson_id=l.id)
				OR EXISTS (
					SELECT 1 FROM practice_set_series s
					JOIN practice_set_revisions r ON r.series_id=s.id
					WHERE s.lesson_id=l.id AND r.status='published' AND r.revision=m.content_version
				)
			)`

func (r SubmittedReviewReader) approveReviewQuestion(ctx context.Context, db reviewQuery, lessonID string, ref attempts.VersionRef) error {
	if r.Approval != nil && r.Approval.AllowQuestion(ref) {
		return nil
	}
	if !r.autoApprovePublished || lessonID == "" {
		return ErrInsufficientContext
	}

	// Match the pinned question version against the current published lesson.
	query := `SELECT EXISTS (
		SELECT 1` + publishedLessonFilter + `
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

func (r SubmittedReviewReader) approveReviewResource(ctx context.Context, db reviewQuery, lessonID string, ref attempts.VersionRef) (bool, error) {
	if r.Approval != nil && r.Approval.AllowResource(ref) {
		return true, nil
	}
	if !r.autoApprovePublished || lessonID == "" || db == nil {
		return false, nil
	}
	query := `SELECT EXISTS (
		SELECT 1` + publishedLessonFilter + `
			AND m.payload #> '{lesson,groups}' @> jsonb_build_array(
				jsonb_build_object('resources', jsonb_build_array(
					jsonb_build_object('id', $2::text, 'version', $3::int))))
	)`
	var approved bool
	if err := db.QueryRow(ctx, query, lessonID, ref.ID, ref.Version).Scan(&approved); err != nil {
		return false, ErrPolicyUnavailable
	}
	return approved, nil
}

const publishedAssessmentFilter = `
		FROM assessment_forms f JOIN assessment_manifests m ON m.form_id=f.id
		WHERE f.id=$1::text::uuid AND f.status='published' AND m.schema_version=1`

func (r SubmittedReviewReader) approveAssessmentQuestion(ctx context.Context, db reviewQuery, formID string, ref attempts.VersionRef) error {
	if r.Approval != nil && r.Approval.AllowQuestion(ref) {
		return nil
	}
	if !r.autoApprovePublished || formID == "" || db == nil {
		return ErrInsufficientContext
	}
	query := `SELECT EXISTS (
		SELECT 1` + publishedAssessmentFilter + `
			AND m.payload #> '{groups}' @> jsonb_build_array(
				jsonb_build_object('questions', jsonb_build_array(
					jsonb_build_object('id', $2::text, 'version', $3::int))))
	)`
	var approved bool
	if err := db.QueryRow(ctx, query, formID, ref.ID, ref.Version).Scan(&approved); err != nil {
		return ErrPolicyUnavailable
	}
	if !approved {
		return ErrInsufficientContext
	}
	return nil
}

func (r SubmittedReviewReader) approveAssessmentResource(ctx context.Context, db reviewQuery, formID string, ref attempts.VersionRef) (bool, error) {
	if r.Approval != nil && r.Approval.AllowResource(ref) {
		return true, nil
	}
	if !r.autoApprovePublished || formID == "" || db == nil {
		return false, nil
	}
	query := `SELECT EXISTS (
		SELECT 1` + publishedAssessmentFilter + `
			AND m.payload #> '{groups}' @> jsonb_build_array(
				jsonb_build_object('resources', jsonb_build_array(
					jsonb_build_object('id', $2::text, 'version', $3::int))))
	)`
	var approved bool
	if err := db.QueryRow(ctx, query, formID, ref.ID, ref.Version).Scan(&approved); err != nil {
		return false, ErrPolicyUnavailable
	}
	return approved, nil
}
