package content

import (
	"context"
	"errors"
	"reflect"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
)

// DraftImport is a server-only Part 5 authoring pilot. It does not extend learner HTTP DTOs.
type DraftImport struct {
	Lesson    LessonCreate    `json:"lesson"`
	Questions []QuestionWrite `json:"questions"`
}

var importBlank = regexp.MustCompile(`_{2,}`)

// ImportDraft reuses FG02 validators and row writers in one transaction per complete lesson.
// A matching retry is read-only. A changed payload or existing published content is never overwritten.
func (s *Service) ImportDraft(ctx context.Context, in DraftImport, actor string) (Lesson, bool, error) {
	normalizeLessonCreate(&in.Lesson)
	if in.Lesson.ToeicPart != 5 || in.Lesson.Skill != SkillReading || len(in.Questions) == 0 || !validID(actor) {
		return Lesson{}, false, invalid(FieldErrors{"import": "Only complete Part 5 Reading draft units are supported"})
	}
	if fe := ValidateLessonCreate(in.Lesson); len(fe) > 0 {
		return Lesson{}, false, invalid(fe)
	}
	for i := range in.Questions {
		q := &in.Questions[i]
		normalizeQuestionWrite(q)
		if fe := ValidateQuestionWrite(*q, s.audio); len(fe) > 0 {
			return Lesson{}, false, invalid(fe)
		}
		seen := map[string]bool{}
		for _, o := range q.Options {
			value := strings.ToLower(strings.TrimSpace(o.Text))
			if seen[value] {
				return Lesson{}, false, invalid(FieldErrors{"options": "Choices must be distinct"})
			}
			seen[value] = true
		}
		if len(q.Options) != 4 || q.Position != i+1 || !importBlank.MatchString(q.Prompt) || q.AudioURL != nil || q.Passage != nil {
			return Lesson{}, false, invalid(FieldErrors{"questions": "Unsupported or incomplete Part 5 structure"})
		}
	}
	var out Lesson
	created := false
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		var authorized bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id=$1 AND role='admin' AND status='active')`, actor).Scan(&authorized); err != nil {
			return err
		}
		if !authorized {
			return errors.New("import requires an active administrator")
		}
		// Serializes retries even before the slug's row exists.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, in.Lesson.Slug); err != nil {
			return err
		}
		l, err := scanLesson(tx.QueryRow(ctx, `SELECT `+lessonColumns+` FROM lessons l WHERE l.slug=$1 FOR UPDATE`, in.Lesson.Slug))
		if err == nil {
			if l.Title != in.Lesson.Title || l.Description != in.Lesson.Description || l.ToeicPart != 5 || l.Skill != SkillReading || l.CreatedBy != actor {
				return ErrImmutable
			}
			questions, err := loadQuestions(ctx, tx, l.ID)
			if err != nil {
				return err
			}
			if len(questions) != len(in.Questions) {
				return ErrImmutable
			}
			for i, q := range questions {
				want := in.Questions[i]
				got := QuestionWrite{Prompt: q.Prompt, Position: q.Position, Type: q.Type, Explanation: q.Explanation, Passage: q.Passage, AudioURL: q.AudioURL}
				for _, o := range q.Options {
					got.Options = append(got.Options, OptionWrite{Label: o.Label, Text: o.Text})
					if o.ID == q.CorrectOptionID {
						got.CorrectOptionLabel = o.Label
					}
				}
				if !reflect.DeepEqual(got, want) {
					return ErrImmutable
				}
			}
			out = l
			return nil
		}
		if !errors.Is(err, ErrNotFound) {
			return err
		}
		out, err = insertLesson(ctx, tx, in.Lesson, actor)
		if err != nil {
			return mapWriteError(err)
		}
		for _, q := range in.Questions {
			if _, err := insertQuestion(ctx, tx, out.ID, q); err != nil {
				return mapWriteError(err)
			}
		}
		created = true
		return nil
	})
	if err != nil {
		return Lesson{}, false, err
	}
	return out, created, nil
}
