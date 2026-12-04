package nexus

import (
	"context"

	"github.com/jackc/pgx/v5"
	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/persistence"
)

const publishedSourceJoin = `FROM lessons l
JOIN fg04_lesson_manifests m ON m.lesson_id=l.id AND m.content_version=l.version`

type sourceReader interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

type PublishedSourceGroup struct {
	attempts.Group
	LessonTitle string
}

// PublishedSourceGroups reads publishable source manifests and retains only
// questions whose database row still belongs to the manifest's lesson.
// Part and limit zero read the entire inventory used by the provisioning audit.
func PublishedSourceGroups(ctx context.Context, db sourceReader, part int, after string, limit int) ([]PublishedSourceGroup, string, error) {
	rows, err := db.Query(ctx, `SELECT l.id::text,l.title,m.payload,
ARRAY(SELECT q.id::text FROM questions q WHERE q.lesson_id=l.id)
`+publishedSourceJoin+`
WHERE l.status='published' AND ($1=0 OR l.toeic_part=$1)
  AND (NULLIF($2,'')::uuid IS NULL OR l.id > NULLIF($2,'')::uuid)
ORDER BY l.id LIMIT NULLIF($3,0)+1`, part, after, limit)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	var groups []PublishedSourceGroup
	last, next := "", ""
	for i := 0; rows.Next(); i++ {
		if limit > 0 && i == limit {
			next = last
			break
		}
		var title string
		var raw []byte
		var ids []string
		if err := rows.Scan(&last, &title, &raw, &ids); err != nil {
			return nil, "", err
		}
		lesson, err := persistence.DecodeLesson(raw)
		if err != nil {
			return nil, "", err
		}
		if !lesson.Published {
			continue
		}
		owned := make(map[string]bool, len(ids))
		for _, id := range ids {
			owned[id] = true
		}
		for _, group := range lesson.Groups {
			if part != 0 && group.ToeicPart != part {
				continue
			}
			questions := group.Questions[:0]
			for _, question := range group.Questions {
				if owned[question.ID] {
					questions = append(questions, question)
				}
			}
			group.Questions = questions
			groups = append(groups, PublishedSourceGroup{Group: group, LessonTitle: title})
		}
	}
	return groups, next, rows.Err()
}
