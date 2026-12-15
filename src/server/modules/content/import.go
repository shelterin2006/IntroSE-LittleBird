package content

import (
	"context"
	"errors"
	"reflect"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

// DraftImport is a server-only authoring import for Reading Parts 5-7 practice/mixed lessons
// and Parts 1-7 teaching-only lessons. It does not extend learner HTTP DTOs.
type DraftImport struct {
	Lesson    LessonCreate    `json:"lesson"`
	Teachings []TeachingWrite `json:"teachings,omitempty"`
	Questions []QuestionWrite `json:"questions,omitempty"`
}

var importBlank = regexp.MustCompile(`_{2,}`)

func validateImportTeaching(t *TeachingWrite, pos int) error {
	t.Title = strings.TrimSpace(t.Title)
	if t.DisplayPhase == "" {
		t.DisplayPhase = "before"
	}
	fe := FieldErrors{}
	switch t.Kind {
	case "vocabulary", "grammar", "tips_tricks", "strategy", "examples":
	default:
		fe["kind"] = "Choose a supported teaching kind."
	}
	switch t.DisplayPhase {
	case "before", "after", "both":
	default:
		fe["displayPhase"] = "Choose before, after or both."
	}
	if t.Title == "" || utf8.RuneCountInString(t.Title) > 200 {
		fe["title"] = "Enter a title of up to 200 characters."
	}
	if strings.TrimSpace(t.Body) == "" || utf8.RuneCountInString(t.Body) > 20000 {
		fe["body"] = "Enter a body of up to 20000 characters."
	}
	if t.Position != pos {
		fe["position"] = "Teaching positions must be sequential starting at 1."
	}
	if len(fe) > 0 {
		return invalid(fe)
	}
	return nil
}

// ImportDraft reuses FG02 validators and row writers in one transaction per complete lesson.
// A matching retry is read-only. A changed payload or existing published content is never overwritten.
func (s *Service) ImportDraft(ctx context.Context, in DraftImport, actor string) (Lesson, bool, error) {
	normalizeLessonCreate(&in.Lesson)
	if !validID(actor) || (len(in.Questions) == 0 && len(in.Teachings) == 0) {
		return Lesson{}, false, invalid(FieldErrors{"import": "Valid admin actor and at least one question or teaching are required"})
	}
	expectedSkill := SkillReading
	if in.Lesson.ToeicPart >= 1 && in.Lesson.ToeicPart <= 4 {
		expectedSkill = SkillListening
	}
	if in.Lesson.ToeicPart < 1 || in.Lesson.ToeicPart > 7 || in.Lesson.Skill != expectedSkill {
		return Lesson{}, false, invalid(FieldErrors{"import": "Lesson TOEIC Part and skill must match (Parts 1-4 listening, Parts 5-7 reading)"})
	}
	if len(in.Questions) > 0 && in.Lesson.Skill != SkillReading {
		return Lesson{}, false, invalid(FieldErrors{"import": "Only Reading Parts 5-7 question sets or Parts 1-7 teaching-only units are supported"})
	}
	if fe := ValidateLessonCreate(in.Lesson); len(fe) > 0 {
		return Lesson{}, false, invalid(fe)
	}
	for i := range in.Teachings {
		if err := validateImportTeaching(&in.Teachings[i], i+1); err != nil {
			return Lesson{}, false, err
		}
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
		if len(q.Options) != 4 || q.Position != i+1 || q.AudioURL != nil {
			return Lesson{}, false, invalid(FieldErrors{"questions": "Unsupported or incomplete Reading question structure"})
		}
		if in.Lesson.ToeicPart == 5 && (!importBlank.MatchString(q.Prompt) || q.Passage != nil) {
			return Lesson{}, false, invalid(FieldErrors{"questions": "Unsupported or incomplete Part 5 structure"})
		}
		if in.Lesson.ToeicPart >= 6 && (q.Passage == nil || strings.TrimSpace(*q.Passage) == "") {
			return Lesson{}, false, invalid(FieldErrors{"questions": "Reading Parts 6-7 questions require a non-empty passage"})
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
			if l.Title != in.Lesson.Title || l.Description != in.Lesson.Description || l.ToeicPart != in.Lesson.ToeicPart || l.Skill != in.Lesson.Skill || l.CreatedBy != actor {
				return ErrImmutable
			}
			teachings, err := loadTeachings(ctx, tx, l.ID)
			if err != nil {
				return err
			}
			if len(teachings) != len(in.Teachings) {
				return ErrImmutable
			}
			for i, t := range teachings {
				got := TeachingWrite{Kind: t.Kind, Title: t.Title, Body: t.Body, DisplayPhase: t.DisplayPhase, Position: t.Position}
				if got != in.Teachings[i] {
					return ErrImmutable
				}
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
		for _, t := range in.Teachings {
			if _, err := writeTeaching(ctx, tx, out.ID, "", t); err != nil {
				return mapWriteError(err)
			}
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
