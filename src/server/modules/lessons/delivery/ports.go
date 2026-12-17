// Package delivery exposes learner-safe lesson discovery through a storage-independent reader.
package delivery

import (
	"context"

	"littlebird/server/modules/lessons/attempts"
)

type ListFilter struct {
	Page      int
	PageSize  int
	ToeicPart int
}

type LessonPage struct {
	Lessons []attempts.Lesson
	Total   int
}

// ContentReader returns privileged descriptors to the delivery service. Projection to learner
// DTOs happens after validation and must omit protected keys, transcripts and review data.
type ContentReader interface {
	ListPublished(ctx context.Context, ownerID string, filter ListFilter) (LessonPage, error)
	PublishedLessonForOwner(ctx context.Context, ownerID, lessonID string) (attempts.Lesson, error)
}

// TutorialReader returns the published tutorial linked to a gig lesson, or attempts.ErrNotFound
// when the lesson has none.
type TutorialReader interface {
	LessonTutorial(ctx context.Context, lessonID string) (attempts.Lesson, error)
}

// ResourceReader never accepts arbitrary URLs; it resolves an original version through an
// authorized attempt membership and state.
type ResourceReader interface {
	AttemptResource(ctx context.Context, ownerID, attemptID string, ref attempts.VersionRef) (attempts.Resource, error)
}
