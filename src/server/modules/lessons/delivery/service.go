package delivery

import (
	"context"
	"errors"
	"fmt"
	"littlebird/server/modules/lessons/attempts"

	lessoncontent "littlebird/server/modules/lessons/content"
)

type Service struct {
	content     ContentReader
	mediaOrigin string
	media       attempts.PinnedMediaReader
}

var ErrInvalidFilter = errors.New("invalid lesson list filter")

func NewService(content ContentReader) *Service { return &Service{content: content} }

func (s *Service) WithPreparedMedia(origin string, reader attempts.PinnedMediaReader) *Service {
	s.mediaOrigin = origin
	s.media = reader
	return s
}

func (s *Service) List(ctx context.Context, ownerID string, filter ListFilter) ([]LessonSummary, int, error) {
	if filter.Page == 0 {
		filter.Page = 1
	}
	if filter.PageSize == 0 {
		filter.PageSize = 20
	}
	if filter.Page < 1 || filter.PageSize < 1 || filter.PageSize > 100 || filter.ToeicPart < 0 || filter.ToeicPart > 7 {
		return nil, 0, fmt.Errorf("%w", ErrInvalidFilter)
	}
	page, err := s.content.ListPublished(ctx, ownerID, filter)
	if err != nil {
		return nil, 0, err
	}
	items := make([]LessonSummary, 0, len(page.Lessons))
	for _, lesson := range page.Lessons {
		if err := validateReadableLesson(lesson); err != nil {
			return nil, 0, err
		}
		items = append(items, projectSummary(lesson))
	}
	return items, page.Total, nil
}

func (s *Service) Detail(ctx context.Context, ownerID, lessonID string) (LessonPublic, error) {
	lesson, err := s.content.PublishedLessonForOwner(ctx, ownerID, lessonID)
	if err != nil {
		return LessonPublic{}, err
	}
	if err := validateReadableLesson(lesson); err != nil {
		return LessonPublic{}, err
	}
	out := ProjectLesson(lesson)
	if reader, ok := s.content.(TutorialReader); ok {
		tutorial, err := reader.LessonTutorial(ctx, lessonID)
		switch {
		case err == nil:
			out.Tutorial = &TutorialPublic{ID: tutorial.ID, Title: tutorial.Title, Description: tutorial.Description, Teachings: tutorial.Teachings}
		case !errors.Is(err, attempts.ErrNotFound):
			return LessonPublic{}, err
		}
	}
	return out, nil
}

func validateReadableLesson(lesson attempts.Lesson) error {
	if lesson.IsTeachingOnly() && lesson.Published {
		return nil
	}
	return lessoncontent.ValidateLesson(lesson)
}
