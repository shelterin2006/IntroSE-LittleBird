package birdie

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/persistence"
)

type ReviewApproval interface {
	AllowQuestion(attempts.VersionRef) bool
	AllowResource(attempts.VersionRef) bool
}

type SubmittedReviewReader struct {
	Pool     *pgxpool.Pool
	Approval ReviewApproval
	Media    attempts.PinnedMediaReader
	// QuestAttempts excludes FG07 development reviews from the approved FG08 flow.
	QuestAttempts        bool
	autoApprovePublished bool
}

const ownedReview = `
	FROM lesson_attempts a
	JOIN attempt_items i ON i.attempt_id=a.id
	JOIN attempt_results r ON r.attempt_id=a.id
	WHERE a.id::text=$1 AND a.owner_id::text=$2 AND i.question_id::text=$3
		AND a.status='submitted' AND a.submitted_at IS NOT NULL`

func (r SubmittedReviewReader) ownedReview(resource Context) string {
	if resource.Type == mockQuestionReview {
		return ownedReview + ` AND a.kind='test' AND EXISTS (
			SELECT 1 FROM assessment_attempt_details d JOIN assessment_forms f ON f.id=d.form_id
			WHERE d.attempt_id=a.id AND d.form_id=a.target_id AND f.kind IN ('mock_full','mock_partial'))`
	}
	query := ownedReview + " AND a.kind IN ('lesson','diagnostic')"
	if r.QuestAttempts {
		query += ` AND NOT EXISTS (
			SELECT 1 FROM fg07_dev.bindings b WHERE b.attempt_id=a.id)`
	}
	return query
}

type reviewQuery interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func (r SubmittedReviewReader) RecheckReview(ctx context.Context, actor string, resource Context) error {
	return r.recheck(ctx, r.Pool, actor, resource, false, false)
}

func (r SubmittedReviewReader) recheck(ctx context.Context, db reviewQuery, actor string, resource Context, lockRows, lessonOnly bool) error {
	query := "SELECT i.question_version, CASE WHEN a.kind='lesson' THEN a.target_id::text ELSE '' END " + r.ownedReview(resource)
	if lessonOnly {
		query += " AND a.kind='lesson'"
	}
	if lockRows {
		// Keep ownership, submission, and the pinned review rows stable until the write ends.
		query += " FOR SHARE OF a, i, r"
	}
	var version int
	var lessonID string
	err := db.QueryRow(ctx, query, resource.AttemptID, actor, resource.ID).Scan(&version, &lessonID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrContextNotFound
	}
	if err != nil {
		return ErrPolicyUnavailable
	}
	ref := attempts.VersionRef{ID: resource.ID, Version: version}
	return r.approveReviewQuestion(ctx, db, lessonID, ref)
}

func (r SubmittedReviewReader) ResolveReview(ctx context.Context, actor string, resource Context) (ReviewEvidence, error) {
	if err := r.RecheckReview(ctx, actor, resource); err != nil {
		return ReviewEvidence{}, err
	}
	pinned, err := r.readPinnedReview(ctx, actor, resource)
	if err != nil {
		return ReviewEvidence{}, err
	}
	evidence, err := r.project(ctx, pinned.group, pinned.question, pinned.feedback)
	if resource.Type == mockQuestionReview {
		// Mock review explains the stored key, with no details about the learner's answer.
		evidence.Selected = ""
	}
	return evidence, err
}

type pinnedReview struct {
	lesson   attempts.VersionRef
	group    attempts.Group
	question attempts.Question
	feedback attempts.ItemFeedback
}

func (r SubmittedReviewReader) readPinnedReview(ctx context.Context, actor string, resource Context) (pinnedReview, error) {
	var manifestBytes, resultBytes []byte
	var version int
	var kind attempts.AttemptKind
	query := "SELECT a.manifest,r.payload,i.question_version,a.kind " + r.ownedReview(resource)
	err := r.Pool.QueryRow(ctx, query, resource.AttemptID, actor, resource.ID).Scan(&manifestBytes, &resultBytes, &version, &kind)
	if errors.Is(err, pgx.ErrNoRows) {
		return pinnedReview{}, ErrContextNotFound
	}
	if err != nil {
		return pinnedReview{}, ErrPolicyUnavailable
	}
	manifest, err := persistence.DecodeManifest(manifestBytes)
	if err != nil {
		return pinnedReview{}, ErrInsufficientContext
	}
	var result attempts.Result
	if json.Unmarshal(resultBytes, &result) != nil {
		return pinnedReview{}, ErrInsufficientContext
	}
	for _, group := range manifest.Groups {
		for _, question := range group.Questions {
			if question.ID != resource.ID || question.Version != version {
				continue
			}
			for _, feedback := range result.Feedback {
				if feedback.QuestionID == question.ID && feedback.QuestionVersion == question.Version &&
					feedback.GroupID == group.ID && feedback.GroupVersion == group.Version {
					var lesson attempts.VersionRef
					if kind == attempts.AttemptLesson {
						lesson = manifest.Target
					}
					return pinnedReview{lesson, group, question, feedback}, nil
				}
			}
		}
	}
	return pinnedReview{}, ErrInsufficientContext
}

type reviewSources struct {
	lesson   attempts.VersionRef
	passages []knowledgePassage
}

func (r SubmittedReviewReader) NeedsVisualReview(ctx context.Context, actor string, resource Context) (bool, error) {
	pinned, err := r.readPinnedReview(ctx, actor, resource)
	if err != nil {
		return false, err
	}
	if pinned.question.ToeicPart == 1 {
		return true, nil
	}
	for _, item := range pinned.group.Resources {
		if (item.Kind == attempts.ResourceGraphic || item.Kind == attempts.ResourcePhoto) &&
			(containsRef(pinned.question.ResourceRefs, item.VersionRef) || containsRef(pinned.feedback.ReviewResourceRefs, item.VersionRef)) {
			return true, nil
		}
	}
	return false, nil
}

func (r SubmittedReviewReader) ResolveSourceReview(ctx context.Context, actor string, resource Context) (reviewSources, error) {
	pinned, err := r.readPinnedReview(ctx, actor, resource)
	if err != nil {
		return reviewSources{}, err
	}
	q := pinned.question
	if err := r.approveReviewQuestion(ctx, r.Pool, pinned.lesson.ID, q.VersionRef); err != nil {
		return reviewSources{}, err
	}
	id := fmt.Sprintf("question:%s@%d", q.ID, q.Version)
	prompt := q.Prompt
	if prompt == "" {
		prompt = q.SpokenPrompt
	}
	passages := appendKnowledge(nil, id+":prompt", "Question prompt", prompt)
	passages = appendKnowledge(passages, id+":explanation", "Question explanation", pinned.feedback.Explanation)
	passages = appendKnowledge(passages, id+":transcript", "Pinned listening transcript", q.Transcript)
	for _, resource := range pinned.group.Resources {
		if (resource.Kind == attempts.ResourcePassage || resource.Kind == attempts.ResourceDocument) &&
			resource.Available && r.Approval != nil && r.Approval.AllowResource(resource.VersionRef) &&
			(containsRef(q.ResourceRefs, resource.VersionRef) || containsRef(pinned.feedback.ReviewResourceRefs, resource.VersionRef)) {
			passageID := fmt.Sprintf("%s:passage:%s@%d", id, resource.ID, resource.Version)
			passages = appendKnowledge(passages, passageID, "Question passage", resource.Body)
		}
	}
	return reviewSources{lesson: pinned.lesson, passages: passages}, nil
}

func (r SubmittedReviewReader) project(ctx context.Context, group attempts.Group, question attempts.Question, feedback attempts.ItemFeedback) (ReviewEvidence, error) {
	out := ReviewEvidence{ToeicPart: question.ToeicPart, Prompt: question.Prompt, Explanation: feedback.Explanation, Transcript: strings.TrimSpace(question.Transcript),
		References: []string{fmt.Sprintf("question:%s@%d", question.ID, question.Version)}}
	if out.Prompt == "" {
		out.Prompt = question.SpokenPrompt
	}
	if question.ToeicPart >= 1 && question.ToeicPart <= 4 && out.Transcript == "" {
		return ReviewEvidence{}, ErrInsufficientContext
	}
	if feedback.SelectedOptionID == nil {
		out.Selected = "unanswered"
	}
	for _, option := range question.Options {
		choice := option.Label + ". " + option.Text
		out.Choices = append(out.Choices, choice)
		if option.ID == feedback.CorrectOptionID {
			out.Correct = choice
		}
		if feedback.SelectedOptionID != nil && option.ID == *feedback.SelectedOptionID {
			out.Selected = choice
		}
	}
	if out.Correct == "" || out.Selected == "" {
		return ReviewEvidence{}, ErrInsufficientContext
	}
	for _, media := range group.Resources {
		if !containsRef(feedback.ReviewResourceRefs, media.VersionRef) && !containsRef(question.ResourceRefs, media.VersionRef) {
			continue
		}
		switch media.Kind {
		case attempts.ResourcePassage, attempts.ResourceDocument:
			if !media.Available || r.Approval == nil || !r.Approval.AllowResource(media.VersionRef) || strings.TrimSpace(media.Body) == "" {
				return ReviewEvidence{}, ErrInsufficientContext
			}
			out.Passage += media.Body + "\n"
		case attempts.ResourcePhoto, attempts.ResourceGraphic:
			if !media.Available || r.Media == nil || r.Approval == nil || !r.Approval.AllowResource(media.VersionRef) || len(out.Images) >= 3 {
				return ReviewEvidence{}, ErrInsufficientContext
			}
			data, _, err := r.Media.ReadPinnedMedia(ctx, media)
			if err != nil || len(data) == 0 {
				return ReviewEvidence{}, ErrInsufficientContext
			}
			out.Images = append(out.Images, data)
			out.RequiresImage = true
		default:
			continue
		}
		out.References = append(out.References, fmt.Sprintf("resource:%s@%d", media.ID, media.Version))
	}
	if (question.ToeicPart == 1 && len(out.Images) == 0) ||
		(question.ToeicPart >= 6 && out.Passage == "" && len(out.Images) == 0) {
		return ReviewEvidence{}, ErrInsufficientContext
	}
	if out.RequiresImage && strings.TrimSpace(out.Explanation) != "" {
		if approved, ok := r.Approval.(interface {
			AllowTextAlternative(attempts.VersionRef) bool
		}); ok {
			out.RequiresImage = !approved.AllowTextAlternative(question.VersionRef)
		}
	}
	return out, nil
}

func containsRef(refs []attempts.VersionRef, wanted attempts.VersionRef) bool {
	for _, ref := range refs {
		if ref == wanted {
			return true
		}
	}
	return false
}
