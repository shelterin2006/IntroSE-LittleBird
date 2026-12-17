// Command seedmock publishes sample FG10 forms in development/test databases only.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/persistence"
	"littlebird/server/modules/lessons/testsupport"
	"littlebird/server/shared/db"
)

const fixtureAdminID = "00000000-0000-4000-8000-0000000000a1"

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	env := strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV")))
	if env != "development" && env != "test" {
		return fmt.Errorf("seedmock refuses APP_ENV=%q; use development or test", env)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool, err := db.Open(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer pool.Close()
	forms, err := fixtures()
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO users (id,email,password_hash,role)
   VALUES ($1,'dev-admin@littlebird.invalid','!fixture-no-login','admin') ON CONFLICT (id) DO NOTHING`, fixtureAdminID); err != nil {
			return err
		}
		for _, f := range forms {
			if err := publish(ctx, tx, f); err != nil {
				return fmt.Errorf("seed %s: %w", f.slug, err)
			}
		}
		return nil
	})
}

type fixture struct {
	slug string
	form attempts.MockForm
}

func fixtureID(namespace, value int) string {
	return fmt.Sprintf("%02x000000-0000-4000-8000-%012x", namespace, value)
}

func fixtures() ([]fixture, error) {
	sources := map[int]attempts.Group{}
	for _, group := range testsupport.ExpandedLesson().Groups {
		if _, ok := sources[group.ToeicPart]; !ok && len(group.Questions) > 0 {
			sources[group.ToeicPart] = group
		}
	}
	forms := []fixture{
		{slug: "fg10-dev-partial", form: attempts.MockForm{Scope: "mock_partial", Title: "Dev Fixture — Quick Partial Mock", Policy: attempts.MockPolicy{LimitSeconds: 600}}},
		{slug: "fg10-dev-full", form: attempts.MockForm{Scope: "mock_full", Title: "Dev Fixture — Full-Scope Mock (Synthetic Scores)", Policy: attempts.MockPolicy{LimitSeconds: 7200, ScoringVersion: "dev-fixture-v1", Scores: map[attempts.Skill][]int{attempts.SkillListening: fixtureScores(), attempts.SkillReading: fixtureScores()}}}},
	}
	counts := [][7]int{{0, 3, 0, 0, 3, 0, 0}, {6, 25, 39, 30, 30, 16, 54}}
	for index := range forms {
		f := &forms[index].form
		f.ID = fixtureID(0x60, index+1)
		f.Manifest = attempts.Manifest{Kind: attempts.AttemptTest, Target: attempts.VersionRef{ID: f.ID, Version: 1}, PlaybackPolicy: attempts.PlaybackRestricted}
		for i, count := range counts[index] {
			if count == 0 {
				continue
			}
			part := i + 1
			source, ok := sources[part]
			if !ok {
				return nil, fmt.Errorf("FG04 fixture does not contain Part %d", part)
			}
			// Repeat entire source groups as needed, preserving their question/resource links.
			for remaining := count; remaining > 0; {
				n := min(remaining, len(source.Questions))
				pos := len(f.Manifest.Groups) + 1
				f.Manifest.Groups = append(f.Manifest.Groups, copyGroup(source, index+1, pos, n))
				remaining -= n
			}
		}
		if !attempts.ValidateMockForm(f) {
			return nil, fmt.Errorf("invalid mock fixture %s", forms[index].slug)
		}
	}
	return forms, nil
}

func fixtureScores() []int {
	scores := make([]int, 101)
	// Synthetic lookup for testing UI states, not a TOEIC conversion.
	for i := range scores {
		scores[i] = 5 + 5*(98*i/100)
	}
	return scores
}

func copyGroup(source attempts.Group, form, position, count int) attempts.Group {
	index := form*1000 + position
	g := source
	g.ID, g.Position, g.SourceGroup = fixtureID(0x61, index), position, nil
	g.Resources = append([]attempts.Resource(nil), source.Resources...)
	refs := map[attempts.VersionRef]attempts.VersionRef{}
	for i := range g.Resources {
		r := &g.Resources[i]
		old := r.VersionRef
		r.ID = fixtureID(0x63, index*100+i+1)
		refs[old] = r.VersionRef
		r.AccessRef = "/api/v1/attempts/{attemptId}/resources/" + r.ID
	}
	remap := func(old []attempts.VersionRef) []attempts.VersionRef {
		out := make([]attempts.VersionRef, 0, len(old))
		for _, r := range old {
			if ref, ok := refs[r]; ok {
				out = append(out, ref)
			}
		}
		return out
	}
	g.Questions = append([]attempts.Question(nil), source.Questions[:count]...)
	for i := range g.Questions {
		q := &g.Questions[i]
		key := q.CorrectOptionID
		q.ID, q.GroupID, q.Position = fixtureID(0x62, index*100+i+1), g.ID, i+1
		q.Options = append([]attempts.Option(nil), q.Options...)
		for j := range q.Options {
			o := &q.Options[j]
			id := fixtureID(0x64, index*1000+(i+1)*10+j+1)
			if o.ID == key {
				q.CorrectOptionID = id
			}
			o.ID = id
		}
		q.ResourceRefs, q.ReviewResourceRefs = remap(q.ResourceRefs), remap(q.ReviewResourceRefs)
	}
	return g
}

func publish(ctx context.Context, tx pgx.Tx, f fixture) error {
	form := f.form
	raw, err := persistence.EncodeManifest(form.Manifest)
	if err != nil {
		return err
	}
	var document map[string]json.RawMessage
	if err := json.Unmarshal(raw, &document); err != nil {
		return err
	}
	document["timePolicy"], err = json.Marshal(form.Policy)
	if err != nil {
		return err
	}
	payload, err := json.Marshal(document)
	if err != nil {
		return err
	}
	hash := fmt.Sprintf("%x", sha256.Sum256(payload))
	// Insert-only on existing published versions; never rewrite frozen attempt content.
	if _, err := tx.Exec(ctx, `INSERT INTO assessment_forms (id,slug,title,version,kind,status,created_by,published_at)
  VALUES ($1,$2,$3,1,$4,'published',$5,now()) ON CONFLICT (id) DO NOTHING`, form.ID, f.slug, form.Title, form.Scope, fixtureAdminID); err != nil {
		return err
	}
	var matches bool
	if err := tx.QueryRow(ctx, `SELECT slug=$2 AND title=$3 AND version=1 AND kind=$4 AND status='published' AND created_by=$5
  FROM assessment_forms WHERE id=$1 FOR UPDATE`, form.ID, f.slug, form.Title, form.Scope, fixtureAdminID).Scan(&matches); err != nil {
		return err
	}
	if !matches {
		return fmt.Errorf("fixture form ID already holds a different form")
	}
	for _, g := range form.Manifest.Groups {
		if err := insertGroup(ctx, tx, g); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `INSERT INTO assessment_manifests (form_id,schema_version,payload,content_hash)
  VALUES ($1,1,$2::jsonb,$3) ON CONFLICT (form_id) DO NOTHING`, form.ID, string(payload), hash); err != nil {
		return err
	}
	if err := tx.QueryRow(ctx, `SELECT schema_version=1 AND content_hash=$2 AND payload=$3::jsonb
  FROM assessment_manifests WHERE form_id=$1`, form.ID, hash, string(payload)).Scan(&matches); err != nil {
		return err
	}
	if !matches {
		return fmt.Errorf("fixture manifest differs from the published snapshot; publish a new version instead")
	}
	for _, g := range form.Manifest.Groups {
		for _, q := range g.Questions {
			if _, err := tx.Exec(ctx, `INSERT INTO assessment_question_refs (form_id,question_id)
    VALUES ($1,$2) ON CONFLICT (form_id,question_id) DO NOTHING`, form.ID, q.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

func insertGroup(ctx context.Context, tx pgx.Tx, g attempts.Group) error {
	// Fixture questions require a parent lesson. Keep it draft so it never enters the lesson lobby.
	lessonID := g.ID
	skill := g.Questions[0].Skill
	slug := "fg10-dev-items-" + lessonID
	if _, err := tx.Exec(ctx, `INSERT INTO lessons (id,slug,title,toeic_part,skill,status,created_by)
  VALUES ($1,$2,'FG10 Dev Fixture Items',$3,$4,'draft',$5) ON CONFLICT (id) DO NOTHING`, lessonID, slug, g.ToeicPart, skill, fixtureAdminID); err != nil {
		return err
	}
	for _, q := range g.Questions {
		prompt := q.Prompt
		if prompt == "" {
			prompt = "Listen and choose the best answer."
		}
		if _, err := tx.Exec(ctx, `INSERT INTO questions (id,lesson_id,prompt,position,explanation)
   VALUES ($1,$2,$3,$4,$5) ON CONFLICT (id) DO NOTHING`, q.ID, lessonID, prompt, q.Position, q.Explanation); err != nil {
			return err
		}
		for _, o := range q.Options {
			text := o.Text
			if strings.TrimSpace(text) == "" {
				text = o.Label
			}
			if _, err := tx.Exec(ctx, `INSERT INTO question_options (id,question_id,label,text)
    VALUES ($1,$2,$3,$4) ON CONFLICT (id) DO NOTHING`, o.ID, q.ID, o.Label, text); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `INSERT INTO answer_keys (question_id,correct_option_id)
   VALUES ($1,$2) ON CONFLICT (question_id) DO NOTHING`, q.ID, q.CorrectOptionID); err != nil {
			return err
		}
	}
	return nil
}
