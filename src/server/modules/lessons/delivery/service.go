package delivery

import (
	"context"
	"errors"
	"fmt"

	lessoncontent "littlebird/server/modules/lessons/content"
)

type Service struct{ content ContentReader }

var ErrInvalidFilter = errors.New("invalid lesson list filter")

func NewService(content ContentReader) *Service { return &Service{content: content} }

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
		if err := lessoncontent.ValidateLesson(lesson); err != nil {
			return nil, 0, err
		}
		items = append(items, projectSummary(lesson))
	}
	return items, page.Total, nil
}

func (s *Service) Detail(ctx context.Context, ownerID, lessonID string) (LessonPublic, error) {
	if err := s.content.AuthorizeLesson(ctx, ownerID, lessonID); err != nil {
		return LessonPublic{}, err
	}
	lesson, err := s.content.PublishedLesson(ctx, lessonID)
	if err != nil {
		return LessonPublic{}, err
	}
	if err := lessoncontent.ValidateLesson(lesson); err != nil {
		return LessonPublic{}, err
	}
	return ProjectLesson(lesson), nil
}
