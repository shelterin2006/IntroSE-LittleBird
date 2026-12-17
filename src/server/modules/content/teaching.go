package content

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

type TeachingWrite struct {
	Kind         string `json:"kind"`
	Title        string `json:"title"`
	Body         string `json:"body"`
	DisplayPhase string `json:"displayPhase"`
	Position     int    `json:"position"`
}

func (s *Service) ListTeachings(ctx context.Context, lessonID string) ([]Teaching, error) {
	if !validID(lessonID) {
		return nil, ErrNotFound
	}
	if _, err := getLesson(ctx, s.pool, lessonID, noLock); err != nil {
		return nil, err
	}
	return loadTeachings(ctx, s.pool, lessonID)
}

func (s *Service) SaveTeaching(ctx context.Context, lessonID, id string, in TeachingWrite) (Teaching, error) {
	if !validID(lessonID) || (id != "" && !validID(id)) {
		return Teaching{}, ErrNotFound
	}
	var item Teaching
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		if _, err := lockDraft(ctx, tx, lessonID); err != nil {
			return err
		}
		var err error
		item, err = writeTeaching(ctx, tx, lessonID, id, in)
		return err
	})
	return item, err
}

// DeleteTeaching removes one teaching row from a draft lesson, enforcing optional optimistic concurrency.
func (s *Service) DeleteTeaching(ctx context.Context, lessonID, teachingID string, base *int64) error {
	if !validID(lessonID) || !validID(teachingID) {
		return ErrNotFound
	}
	return s.inTx(ctx, func(tx pgx.Tx) error {
		lesson, err := lockDraft(ctx, tx, lessonID)
		if err != nil {
			return err
		}
		if base != nil {
			draft, err := readPublicationDraft(ctx, tx, lesson)
			if err != nil {
				return err
			}
			if draft.Revision != *base {
				return ErrStaleDraft
			}
		}
		deleted, err := deleteTeachingRow(ctx, tx, lessonID, teachingID)
		if err != nil {
			return mapDeleteError(err)
		}
		if !deleted {
			return ErrNotFound
		}
		return nil
	})
}
func writeTeaching(ctx context.Context, tx pgx.Tx, lessonID, id string, in TeachingWrite) (Teaching, error) {
	in.Title = strings.TrimSpace(in.Title)
	if in.DisplayPhase == "" {
		in.DisplayPhase = "before"
	}
	fields := FieldErrors{}
	switch in.Kind {
	case "vocabulary", "grammar", "tips_tricks", "strategy", "examples":
	default:
		fields["kind"] = "Choose a supported teaching kind."
	}
	switch in.DisplayPhase {
	case "before", "after", "both":
	default:
		fields["displayPhase"] = "Choose before, after or both."
	}
	if in.Title == "" || utf8.RuneCountInString(in.Title) > 200 {
		fields["title"] = "Enter a title of up to 200 characters."
	}
	if strings.TrimSpace(in.Body) == "" || utf8.RuneCountInString(in.Body) > 20000 {
		fields["body"] = "Enter a body of up to 20000 characters."
	}
	if in.Position < 1 || in.Position > 2147483647 {
		fields["position"] = "Enter a positive position within the supported range."
	}
	if len(fields) > 0 {
		return Teaching{}, invalid(fields)
	}
	item := Teaching{LessonID: lessonID, Kind: in.Kind, Title: in.Title, Body: in.Body, DisplayPhase: in.DisplayPhase, Position: in.Position}
	if id == "" {
		err := mapWriteError(tx.QueryRow(ctx, `INSERT INTO teachings (lesson_id,kind,title,body_md,display_phase,position) VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`, lessonID, in.Kind, in.Title, in.Body, in.DisplayPhase, in.Position).Scan(&item.ID))
		return item, err
	}
	err := tx.QueryRow(ctx, `UPDATE teachings SET kind=$2,title=$3,body_md=$4,display_phase=$5,position=$6,updated_at=now() WHERE lesson_id=$1 AND id=$7 RETURNING id`, lessonID, in.Kind, in.Title, in.Body, in.DisplayPhase, in.Position, id).Scan(&item.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Teaching{}, ErrNotFound
	}
	return item, mapWriteError(err)
}
