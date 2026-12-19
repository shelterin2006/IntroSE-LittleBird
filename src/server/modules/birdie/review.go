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
		AND a.status='submitted' AND a.submitted_at IS NOT NULL
		AND a.kind IN ('lesson','diagnostic','test')`

func (r SubmittedReviewReader) ownedReview(lessonOnly bool) string {
	query := ownedReview
	if lessonOnly {
		query += " AND a.kind='lesson'"
	}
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
	query := "SELECT i.question_version, a.kind, a.target_id::text " + r.ownedReview(lessonOnly)
	if lockRows {
		// Keep ownership, submission, and the pinned review rows stable until the write ends.
		query += " FOR SHARE OF a, i, r"
	}
	var version int
	var kind, targetID string
	err := db.QueryRow(ctx, query, resource.AttemptID, actor, resource.ID).Scan(&version, &kind, &targetID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrContextNotFound
	}
	if err != nil {
		return ErrPolicyUnavailable
	}
	ref := attempts.VersionRef{ID: resource.ID, Version: version}
	if kind == string(attempts.AttemptLesson) {
		return r.approveReviewQuestion(ctx, db, targetID, ref)
	}
	return r.approveAssessmentQuestion(ctx, db, targetID, ref)
}

func (r SubmittedReviewReader) ResolveReview(ctx context.Context, actor string, resource Context) (ReviewEvidence, error) {
	if err := r.RecheckReview(ctx, actor, resource); err != nil {
		return ReviewEvidence{}, err
	}
	pinned, err := r.readPinnedReview(ctx, actor, resource, false)
	if err != nil {
		return ReviewEvidence{}, err
	}
	return r.project(ctx, pinned.group, pinned.question, pinned.feedback)
}

type pinnedReview struct {
	kind     attempts.AttemptKind
	lesson   attempts.VersionRef
	group    attempts.Group
	question attempts.Question
	feedback attempts.ItemFeedback
}

func (r SubmittedReviewReader) readPinnedReview(ctx context.Context, actor string, resource Context, lessonOnly bool) (pinnedReview, error) {
	var manifestBytes, resultBytes []byte
	var version int
	query := "SELECT a.manifest,r.payload,i.question_version " + r.ownedReview(lessonOnly)
	err := r.Pool.QueryRow(ctx, query, resource.AttemptID, actor, resource.ID).Scan(&manifestBytes, &resultBytes, &version)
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
					return pinnedReview{manifest.Kind, manifest.Target, group, question, feedback}, nil
				}
			}
		}
	}
	return pinnedReview{}, ErrInsufficientContext
}

type reviewSources struct {
	kind          attempts.AttemptKind
	lesson        attempts.VersionRef
	passages      []knowledgePassage
	images        [][]byte
	requiresImage bool
	review        *ReviewEvidence
}

func (r SubmittedReviewReader) ResolveSourceReview(ctx context.Context, actor string, resource Context) (reviewSources, error) {
	pinned, err := r.readPinnedReview(ctx, actor, resource, false)
	if err != nil {
		return reviewSources{}, err
	}
	return r.buildSourceReview(ctx, r.Pool, pinned)
}

func (r SubmittedReviewReader) buildSourceReview(ctx context.Context, db reviewQuery, pinned pinnedReview) (reviewSources, error) {
	q := pinned.question
	if pinned.kind == "" || pinned.kind == attempts.AttemptLesson {
		if err := r.approveReviewQuestion(ctx, db, pinned.lesson.ID, q.VersionRef); err != nil {
			return reviewSources{}, err
		}
	} else {
		if err := r.approveAssessmentQuestion(ctx, db, pinned.lesson.ID, q.VersionRef); err != nil {
			return reviewSources{}, err
		}
	}
	approveRes := func(ref attempts.VersionRef) (bool, error) {
		if pinned.kind == "" || pinned.kind == attempts.AttemptLesson {
			return r.approveReviewResource(ctx, db, pinned.lesson.ID, ref)
		}
		return r.approveAssessmentResource(ctx, db, pinned.lesson.ID, ref)
	}
	id := fmt.Sprintf("question:%s@%d", q.ID, q.Version)
	prompt := q.Prompt
	if prompt == "" {
		prompt = q.SpokenPrompt
	}
	passages := appendKnowledge(nil, id+":prompt", "Question prompt", prompt)
	passages = appendKnowledge(passages, id+":explanation", "Question explanation", pinned.feedback.Explanation)
	if optionsSummary := formatReviewOptions(q.Options, pinned.feedback.CorrectOptionID); optionsSummary != "" {
		passages = appendKnowledge(passages, id+":options", "Question options and answer key", optionsSummary)
	}
	if strings.TrimSpace(pinned.feedback.Evidence) != "" {
		passages = appendKnowledge(passages, id+":evidence", "Question evidence", pinned.feedback.Evidence)
	}
	if strings.TrimSpace(q.Transcript) != "" {
		passages = appendKnowledge(passages, id+":transcript", "Question transcript", q.Transcript)
	}
	var images [][]byte
	var requiresImage bool
	for _, resource := range pinned.group.Resources {
		referenced := containsRef(q.ResourceRefs, resource.VersionRef) || containsRef(pinned.feedback.ReviewResourceRefs, resource.VersionRef)
		if !referenced {
			continue
		}
		switch resource.Kind {
		case attempts.ResourcePassage, attempts.ResourceDocument:
			if !resource.Available {
				continue
			}
			approved, err := approveRes(resource.VersionRef)
			if err != nil {
				return reviewSources{}, err
			}
			if !approved {
				continue
			}
			passageID := fmt.Sprintf("%s:passage:%s@%d", id, resource.ID, resource.Version)
			passages = appendKnowledge(passages, passageID, "Question passage", resource.Body)
		case attempts.ResourcePhoto, attempts.ResourceGraphic:
			if !resource.Available || r.Media == nil || len(images) >= 3 {
				return reviewSources{}, ErrInsufficientContext
			}
			approved, err := approveRes(resource.VersionRef)
			if err != nil {
				return reviewSources{}, err
			}
			if !approved {
				return reviewSources{}, ErrInsufficientContext
			}
			data, _, err := r.Media.ReadPinnedMedia(ctx, resource)
			if err != nil || len(data) == 0 {
				return reviewSources{}, ErrInsufficientContext
			}
			images = append(images, data)
			requiresImage = true
		}
	}
	if q.ToeicPart == 1 && len(images) == 0 {
		allowTextAlt := false
		if strings.TrimSpace(pinned.feedback.Explanation) != "" {
			if approved, ok := r.Approval.(interface {
				AllowTextAlternative(attempts.VersionRef) bool
			}); ok {
				allowTextAlt = approved.AllowTextAlternative(q.VersionRef)
			}
		}
		if !allowTextAlt {
			return reviewSources{}, ErrInsufficientContext
		}
	}
	out := reviewSources{
		kind:          pinned.kind,
		lesson:        pinned.lesson,
		passages:      passages,
		images:        images,
		requiresImage: requiresImage,
	}
	if requiresImage {
		reviewEv := ReviewEvidence{
			ToeicPart:     q.ToeicPart,
			Prompt:        prompt,
			Explanation:   pinned.feedback.Explanation,
			Transcript:    strings.TrimSpace(q.Transcript),
			Images:        images,
			RequiresImage: true,
		}
		for _, opt := range q.Options {
			choice := opt.Label + ". " + opt.Text
			reviewEv.Choices = append(reviewEv.Choices, choice)
			if opt.ID == pinned.feedback.CorrectOptionID {
				reviewEv.Correct = choice
			}
			if pinned.feedback.SelectedOptionID != nil && opt.ID == *pinned.feedback.SelectedOptionID {
				reviewEv.Selected = choice
			}
		}
		if reviewEv.Selected == "" {
			reviewEv.Selected = "unanswered"
		}
		for _, p := range passages {
			reviewEv.References = append(reviewEv.References, p.ID)
		}
		out.review = &reviewEv
	}
	return out, nil
}

func formatReviewOptions(options []attempts.Option, correctOptionID string) string {
	if len(options) == 0 {
		return ""
	}
	parts := make([]string, 0, len(options))
	var correct string
	for _, opt := range options {
		label := strings.TrimSpace(opt.Label)
		text := strings.TrimSpace(opt.Text)
		entry := label
		if text != "" {
			if label != "" {
				entry = label + ". " + text
			} else {
				entry = text
			}
		}
		if entry != "" {
			parts = append(parts, entry)
		}
		if opt.ID != "" && opt.ID == correctOptionID && entry != "" {
			correct = entry
		}
	}
	if len(parts) == 0 {
		return ""
	}
	summary := "Options: " + strings.Join(parts, " | ")
	if correct != "" {
		summary += "\nCorrect answer: " + correct
	}
	return summary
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
			if !media.Available || !r.Approval.AllowResource(media.VersionRef) || strings.TrimSpace(media.Body) == "" {
				return ReviewEvidence{}, ErrInsufficientContext
			}
			out.Passage += media.Body + "\n"
		case attempts.ResourcePhoto, attempts.ResourceGraphic:
			if !media.Available || r.Media == nil || !r.Approval.AllowResource(media.VersionRef) || len(out.Images) >= 3 {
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
