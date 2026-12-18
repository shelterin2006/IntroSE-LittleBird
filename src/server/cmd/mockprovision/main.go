// Command mockprovision publishes full mock forms from previously imported TOEIC lessons.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/persistence"
	"littlebird/server/shared/db"
)

var prefixPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
var partCounts = [...]int{6, 25, 39, 30, 30, 16, 54}

type conversion struct {
	Version   string `json:"version"`
	Listening []int  `json:"listening"`
	Reading   []int  `json:"reading"`
}

func main() {
	if err := run(os.Args[1:], os.Getenv("DATABASE_URL"), os.Stdout); err != nil && !errors.Is(err, flag.ErrHelp) {
		log.Fatal(err)
	}
}

func examPrefixes(value string) ([]string, error) {
	var out []string
	seen := map[string]bool{}
	for _, raw := range strings.Split(value, ",") {
		prefix := strings.TrimSpace(raw)
		if len(prefix) > 90 || !prefixPattern.MatchString(prefix) {
			return nil, fmt.Errorf("invalid exam prefix %q", prefix)
		}
		if seen[prefix] {
			return nil, fmt.Errorf("duplicate exam prefix %q", prefix)
		}
		seen[prefix] = true
		out = append(out, prefix)
	}
	slices.Sort(out)
	return out, nil
}

func validateConversion(c conversion) bool {
	if strings.TrimSpace(c.Version) != c.Version || c.Version == "" || len(c.Version) > 100 {
		return false
	}
	for _, scores := range [][]int{c.Listening, c.Reading} {
		if len(scores) != 101 {
			return false
		}
		for i, v := range scores {
			if v < 5 || v > 495 || v%5 != 0 || (i > 0 && v < scores[i-1]) {
				return false
			}
		}
	}
	return true
}

type partSlug struct {
	slug string
	part int
}

func completeExamPrefixes(rows []partSlug) []string {
	partsByPrefix := map[string]map[int]bool{}
	for _, row := range rows {
		if row.part < 1 || row.part > 7 {
			continue
		}
		suffix := fmt.Sprintf("-part-%d", row.part)
		if !strings.HasSuffix(row.slug, suffix) {
			continue
		}
		prefix := strings.TrimSuffix(row.slug, suffix)
		if len(prefix) == 0 || len(prefix) > 90 || !prefixPattern.MatchString(prefix) {
			continue
		}
		if partsByPrefix[prefix] == nil {
			partsByPrefix[prefix] = map[int]bool{}
		}
		partsByPrefix[prefix][row.part] = true
	}
	var out []string
	for prefix, parts := range partsByPrefix {
		if len(parts) == 7 {
			out = append(out, prefix)
		}
	}
	slices.Sort(out)
	return out
}

func runAuto(ctx context.Context, pool *pgxpool.Pool, output io.Writer) error {
	rows, err := pool.Query(ctx, `
		SELECT l.slug, l.toeic_part
		FROM lessons l
		JOIN fg04_lesson_manifests m ON m.lesson_id = l.id AND m.content_version = l.version
		WHERE l.status IN ('draft', 'published') AND l.toeic_part BETWEEN 1 AND 7`)
	if err != nil {
		return err
	}
	var found []partSlug
	for rows.Next() {
		var item partSlug
		if err := rows.Scan(&item.slug, &item.part); err != nil {
			rows.Close()
			return err
		}
		found = append(found, item)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	prefixes := completeExamPrefixes(found)
	if len(prefixes) == 0 {
		fmt.Fprintln(output, "mockprovision: no complete 7-part exams found; skipping")
		return nil
	}
	published := 0
	for _, prefix := range prefixes {
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			return publish(ctx, tx, prefix, conversion{})
		})
		if err != nil {
			fmt.Fprintf(output, "mockprovision: skipping %s: %v\n", prefix, err)
			continue
		}
		published++
		fmt.Fprintf(output, "Published %s (auto)\n", prefix)
	}
	fmt.Fprintf(output, "mockprovision: verified %d/%d complete exam(s)\n", published, len(prefixes))
	return nil
}

func run(args []string, dsn string, output io.Writer) error {
	flags := flag.NewFlagSet("mockprovision", flag.ContinueOnError)
	flags.SetOutput(output)
	auto := flags.Bool("auto", false, "auto-discover and idempotently publish all complete 7-part exams from DATABASE_URL")
	exams := flags.String("exams", "", "comma-separated imported exam prefixes")
	database := flags.String("database", "", "database name; must match DATABASE_URL")
	cleanup := flags.Bool("cleanup-placeholders", false, "archive the two seedmock fixtures after successful provisioning")
	conversionsPath := flags.String("conversions", "", "optional approved per-prefix JSON map: {prefix:{version,listening:[101 scores],reading:[101 scores]}}")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *auto {
		if flags.NArg() != 0 {
			return errors.New("do not pass positional arguments with -auto")
		}
		if strings.TrimSpace(dsn) == "" {
			return errors.New("DATABASE_URL is missing or invalid")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		pool, err := db.Open(ctx, dsn)
		if err != nil {
			return err
		}
		defer pool.Close()
		return runAuto(ctx, pool, output)
	}
	if *exams == "" || *database == "" || flags.NArg() != 0 {
		return errors.New("provide -exams and -database without positional arguments")
	}
	prefixes, err := examPrefixes(*exams)
	if err != nil {
		return err
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil || strings.TrimSpace(dsn) == "" {
		return errors.New("DATABASE_URL is missing or invalid")
	}
	if cfg.ConnConfig.Database != *database {
		return fmt.Errorf("-database %q does not match the DATABASE_URL database", *database)
	}
	conversions := map[string]conversion{}
	if *conversionsPath != "" {
		raw, err := os.ReadFile(*conversionsPath)
		if err != nil {
			return fmt.Errorf("read conversion tables: %w", err)
		}
		if err := json.Unmarshal(raw, &conversions); err != nil {
			return fmt.Errorf("decode conversion tables: %w", err)
		}
		for _, name := range prefixes {
			if !validateConversion(conversions[name]) {
				return fmt.Errorf("%s: expected a version and two nondecreasing 101-entry conversion tables in 5-point increments (5–495)", name)
			}
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool, err := db.Open(ctx, dsn)
	if err != nil {
		return err
	}
	defer pool.Close()
	var archived int64
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var actual string
		if err := tx.QueryRow(ctx, "SELECT current_database()").Scan(&actual); err != nil {
			return err
		}
		if actual != *database {
			return errors.New("connected database does not match -database")
		}
		for _, prefix := range prefixes {
			if err := publish(ctx, tx, prefix, conversions[prefix]); err != nil {
				return fmt.Errorf("%s: %w", prefix, err)
			}
		}
		if *cleanup {
			tag, err := tx.Exec(ctx, `UPDATE assessment_forms SET status='archived' WHERE status='published' AND version=1 AND
    ((id='60000000-0000-4000-8000-000000000001' AND slug='fg10-dev-partial' AND kind='mock_partial') OR
     (id='60000000-0000-4000-8000-000000000002' AND slug='fg10-dev-full' AND kind='mock_full'))`)
			if err != nil {
				return err
			}
			archived = tag.RowsAffected()
		}
		return nil
	})
	if err != nil {
		return err
	}
	for _, prefix := range prefixes {
		if conversions[prefix].Version == "" {
			fmt.Fprintf(output, "Published %s (scaled estimate unavailable: no approved conversion supplied)\n", prefix)
		} else {
			fmt.Fprintf(output, "Published %s\n", prefix)
		}
	}
	if *cleanup {
		fmt.Fprintf(output, "Archived %d seedmock placeholder form(s)\n", archived)
	}
	return nil
}

func stableID(name string) string {
	sum := sha256.Sum256([]byte("littlebird/mockprovision/" + name))
	sum[6] = sum[6]&0x0f | 0x80
	sum[8] = sum[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", sum[:4], sum[4:6], sum[6:8], sum[8:10], sum[10:16])
}

type questionRow struct {
	key, explanation string
	options          []attempts.Option
}

func loadPart(ctx context.Context, tx pgx.Tx, slug string, part int) (attempts.Lesson, string, error) {
	var id, owner string
	var version int
	var raw []byte
	err := tx.QueryRow(ctx, `SELECT l.id::text,l.created_by::text,l.version,m.payload FROM lessons l
  JOIN fg04_lesson_manifests m ON m.lesson_id=l.id AND m.content_version=l.version
  WHERE l.slug=$1 AND l.toeic_part=$2 AND l.status IN ('draft','published') FOR SHARE OF l,m`, slug, part).Scan(&id, &owner, &version, &raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return attempts.Lesson{}, "", fmt.Errorf("missing imported Part %d lesson snapshot (%s)", part, slug)
	}
	if err != nil {
		return attempts.Lesson{}, "", err
	}
	lesson, err := persistence.DecodeLesson(raw)
	if err != nil {
		return attempts.Lesson{}, "", err
	}
	if lesson.ID != id || lesson.Version != version {
		return attempts.Lesson{}, "", fmt.Errorf("Part %d snapshot identity does not match the lesson", part)
	}
	rows, err := tx.Query(ctx, `SELECT q.id::text,COALESCE(k.correct_option_id::text,''),q.explanation,
  COALESCE((SELECT jsonb_agg(jsonb_build_object('id',o.id,'label',o.label,'text',o.text) ORDER BY o.label)
   FROM question_options o WHERE o.question_id=q.id),'[]'::jsonb)
  FROM questions q LEFT JOIN answer_keys k ON k.question_id=q.id WHERE q.lesson_id=$1`, id)
	if err != nil {
		return attempts.Lesson{}, "", err
	}
	defer rows.Close()
	stored := map[string]questionRow{}
	for rows.Next() {
		var question string
		var r questionRow
		if err := rows.Scan(&question, &r.key, &r.explanation, &r.options); err != nil {
			return attempts.Lesson{}, "", err
		}
		stored[question] = r
	}
	if err := rows.Err(); err != nil {
		return attempts.Lesson{}, "", err
	}
	if err := verifyPart(lesson, part, stored); err != nil {
		return attempts.Lesson{}, "", err
	}
	return lesson, owner, nil
}

func verifyPart(lesson attempts.Lesson, part int, stored map[string]questionRow) error {
	seen := map[string]bool{}
	for _, g := range lesson.Groups {
		if g.ToeicPart != part {
			return fmt.Errorf("Part %d contains a group for Part %d", part, g.ToeicPart)
		}
		for _, q := range g.Questions {
			row, ok := stored[q.ID]
			if !ok || seen[q.ID] || row.key == "" || row.key != q.CorrectOptionID || row.explanation != q.Explanation || len(row.options) != len(q.Options) {
				return fmt.Errorf("Part %d question %s does not match stored content", part, q.ID)
			}
			for _, o := range q.Options {
				if !slices.Contains(row.options, o) {
					return fmt.Errorf("Part %d question %s option differs from stored content", part, q.ID)
				}
			}
			seen[q.ID] = true
		}
	}
	if len(seen) != len(stored) || len(seen) != partCounts[part-1] {
		return fmt.Errorf("Part %d: expected %d questions, found %d in snapshot and %d in lesson", part, partCounts[part-1], len(seen), len(stored))
	}
	return nil
}

func appendPart(manifest *attempts.Manifest, lesson attempts.Lesson) {
	for _, g := range lesson.Groups {
		g.Position = len(manifest.Groups) + 1
		// A media asset can be reused by multiple groups; attempt_resources needs an ID per group.
		remapped := map[attempts.VersionRef]attempts.VersionRef{}
		for i := range g.Resources {
			r := &g.Resources[i]
			origin := r.VersionRef
			r.ID = stableID("resource/" + g.ID + "/" + r.ID)
			r.AccessRef = "/api/v1/attempts/{attemptId}/resources/" + r.ID
			remapped[origin] = r.VersionRef
		}
		for i := range g.Questions {
			q := &g.Questions[i]
			for _, refs := range [][]attempts.VersionRef{q.ResourceRefs, q.ReviewResourceRefs} {
				for i, v := range refs {
					if ref, ok := remapped[v]; ok {
						refs[i] = ref
					}
				}
			}
		}
		manifest.Groups = append(manifest.Groups, g)
	}
}

func publish(ctx context.Context, tx pgx.Tx, prefix string, c conversion) error {
	id := stableID("form/" + prefix)
	slug := prefix + "-mock-full"
	form := attempts.MockForm{Scope: "mock_full", Manifest: attempts.Manifest{Kind: attempts.AttemptTest, Target: attempts.VersionRef{ID: id, Version: 1}, PlaybackPolicy: attempts.PlaybackRestricted}, Policy: attempts.MockPolicy{LimitSeconds: 7200, ScoringVersion: "conversion-unavailable-v1"}}
	if c.Version != "" {
		form.Policy.ScoringVersion = c.Version
		form.Policy.Scores = map[attempts.Skill][]int{attempts.SkillListening: c.Listening, attempts.SkillReading: c.Reading}
	}
	var creator string
	for part := 1; part <= 7; part++ {
		lesson, owner, err := loadPart(ctx, tx, fmt.Sprintf("%s-part-%d", prefix, part), part)
		if err != nil {
			return err
		}
		if part == 1 {
			creator = owner
			form.Title = strings.TrimSuffix(lesson.Title, " · Part 1") + " · Full Mock Test"
		}
		appendPart(&form.Manifest, lesson)
	}
	if !attempts.ValidateMockForm(&form) {
		return errors.New("imported lessons do not form a valid 200-question full mock")
	}
	raw, err := persistence.EncodeManifest(form.Manifest)
	if err != nil {
		return err
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(raw, &doc); err != nil {
		return err
	}
	doc["timePolicy"], err = json.Marshal(form.Policy)
	if err != nil {
		return err
	}
	payload, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	hash := fmt.Sprintf("%x", sha256.Sum256(payload))
	if _, err := tx.Exec(ctx, `INSERT INTO assessment_forms(id,slug,title,version,kind,status,created_by,published_at)
  VALUES ($1,$2,$3,1,'mock_full','published',$4,now()) ON CONFLICT(id) DO NOTHING`, id, slug, form.Title, creator); err != nil {
		return err
	}
	var match bool
	if err := tx.QueryRow(ctx, `SELECT slug=$2 AND title=$3 AND version=1 AND kind='mock_full' AND status='published' AND created_by=$4 FROM assessment_forms WHERE id=$1 FOR UPDATE`, id, slug, form.Title, creator).Scan(&match); err != nil {
		return err
	}
	if !match {
		return errors.New("existing form differs from the requested published form")
	}
	if _, err := tx.Exec(ctx, `INSERT INTO assessment_manifests(form_id,schema_version,payload,content_hash)
  VALUES ($1,1,$2::jsonb,$3) ON CONFLICT(form_id) DO NOTHING`, id, string(payload), hash); err != nil {
		return err
	}
	if err := tx.QueryRow(ctx, `SELECT schema_version=1 AND payload=$2::jsonb AND content_hash=$3 FROM assessment_manifests WHERE form_id=$1`, id, string(payload), hash).Scan(&match); err != nil {
		return err
	}
	if !match {
		return errors.New("published snapshot differs; publish a new form version instead of rewriting it")
	}
	var questions []string
	for _, g := range form.Manifest.Groups {
		for _, q := range g.Questions {
			questions = append(questions, q.ID)
		}
	}
	_, err = tx.Exec(ctx, `INSERT INTO assessment_question_refs(form_id,question_id) SELECT $1,q::uuid FROM unnest($2::text[]) AS refs(q) ON CONFLICT DO NOTHING`, id, questions)
	return err
}
