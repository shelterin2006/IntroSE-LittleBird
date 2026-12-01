// Command importexam loads one extracted TOEIC exam (export manifest schema 2.0, such as the
// ETS 2024 Test 1 Kaggle export) as one FG04 lesson per TOEIC part.
//
// The export stays outside Git. Audio and pictures are referenced by URL: -media-base is prefixed
// to each relative file path (for local development, point MEDIA_FIXTURES_DIR at the export's parent
// folder and use /media/fixtures/<export folder>/). All lessons are written in one transaction and
// re-running the command with the same export updates the same rows. A per-question
// difficulty.level (1-6 automatic estimate) sets the question level; older exports fall back to a
// provisional level per part.
//
//	go run ./server/cmd/importexam -dir D:/data/ets2024-t01-full \
//	  -media-base /media/fixtures/ets2024-t01-full/ -database littlebird \
//	  -admin-email dev-admin@littlebird.invalid -publish
package main

import (
	"context"
	"crypto/sha1"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/server/modules/lessons/attempts"
	lessoncontent "littlebird/server/modules/lessons/content"
	lessonpersistence "littlebird/server/modules/lessons/persistence"
	"littlebird/server/shared/db"
)

type options struct {
	dir, mediaBase, database, adminEmail string
	publish                              bool
}

func main() {
	var opts options
	flag.StringVar(&opts.dir, "dir", "", "export folder containing manifest.json")
	flag.StringVar(&opts.mediaBase, "media-base", "", "URL prefix for audio/ and picture/ paths, ending with /")
	flag.StringVar(&opts.database, "database", "", "database name; must match DATABASE_URL")
	flag.StringVar(&opts.adminEmail, "admin-email", "", "existing active administrator recorded as the lesson author")
	flag.BoolVar(&opts.publish, "publish", false, "publish the lessons (default: draft, invisible to learners)")
	flag.Parse()
	if err := run(opts, os.Getenv("DATABASE_URL")); err != nil {
		log.Fatal(err)
	}
}

func run(opts options, dsn string) error {
	if opts.dir == "" || opts.adminEmail == "" || opts.database == "" {
		return errors.New("-dir, -database and -admin-email are required")
	}
	if !strings.HasSuffix(opts.mediaBase, "/") {
		return errors.New("-media-base must end with /")
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil || dsn == "" {
		return errors.New("DATABASE_URL is missing or invalid")
	}
	if cfg.ConnConfig.Database != opts.database {
		return fmt.Errorf("-database %q does not match the DATABASE_URL database", opts.database)
	}
	lessons, err := buildLessons(opts.dir, opts.mediaBase, opts.publish)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool, err := db.Open(ctx, dsn)
	if err != nil {
		return err
	}
	defer pool.Close()
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var adminID string
		err := tx.QueryRow(ctx, `SELECT id::text FROM users WHERE email=$1 AND role='admin' AND status='active'`,
			opts.adminEmail).Scan(&adminID)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("no active administrator with email %q", opts.adminEmail)
		}
		if err != nil {
			return err
		}
		for _, lesson := range lessons {
			if err := writeLesson(ctx, tx, lesson, adminID); err != nil {
				return fmt.Errorf("%s: %w", lesson.slug, err)
			}
			log.Printf("imported %s (%d questions, %s)", lesson.slug, lesson.questionCount(), lesson.status())
		}
		return nil
	})
}

// ---------- Export format (manifest schema 2.0) ----------

type exportManifest struct {
	SchemaVersion string `json:"schema_version"`
	Exam          struct {
		ID         string `json:"id"`
		Title      string `json:"title"`
		TestNumber int    `json:"test_number"`
	} `json:"exam"`
	Groups []struct {
		ID        string     `json:"id"`
		Part      int        `json:"part"`
		First     int        `json:"first"`
		Last      int        `json:"last"`
		AssetRefs []assetRef `json:"asset_refs"`
	} `json:"groups"`
	Questions []struct {
		ID         string `json:"id"`
		Number     int    `json:"number"`
		Part       int    `json:"part"`
		GroupID    string `json:"group_id"`
		Difficulty *struct {
			Level int `json:"level"`
		} `json:"difficulty"`
	} `json:"questions"`
	Assets []exportAsset `json:"assets"`
}

type assetRef struct {
	AssetID  string `json:"asset_id"`
	Role     string `json:"role"`
	Position int    `json:"position"`
}

type exportAsset struct {
	ID           string `json:"id"`
	Kind         string `json:"kind"`
	Path         string `json:"path"`
	ReviewStatus string `json:"review_status"`
}

type questionFile struct {
	Presentation string  `json:"presentation"`
	Stem         *string `json:"stem"`
	Choices      []struct {
		Label string  `json:"label"`
		Text  *string `json:"text"`
	} `json:"choices"`
	Answer       string `json:"answer"`
	BlankNumber  *int   `json:"blank_number"`
	ReviewStatus string `json:"review_status"`
	// Explanation is copied from a published explanation source during review; it is never generated.
	Explanation *struct {
		Text   string `json:"text"`
		Source string `json:"source"`
	} `json:"explanation"`
}

type transcriptFile struct {
	Segments []struct {
		Text string `json:"text"`
	} `json:"segments"`
}

type passageFile struct {
	Sections []struct {
		Position int    `json:"position"`
		Text     string `json:"text"`
	} `json:"sections"`
}

// ---------- Mapping to FG04 lessons ----------

type importedLesson struct {
	attempts.Lesson
	slug      string
	part      int
	published bool
	audioURLs map[string]string // question ID -> group audio URL for the FG02 row
	first     int               // first and last exam question numbers in this part
	last      int
}

func (l importedLesson) questionCount() int {
	count := 0
	for _, group := range l.Groups {
		count += len(group.Questions)
	}
	return count
}

func (l importedLesson) status() string {
	if l.published {
		return "published"
	}
	return "draft"
}

var partFormats = map[int]attempts.Format{
	1: attempts.FormatPhotoDescription, 2: attempts.FormatQuestionResponse, 3: attempts.FormatConversation,
	4: attempts.FormatShortTalk, 5: attempts.FormatSentenceCompletion, 6: attempts.FormatTextCompletion,
	// The export keeps documents grouped by source page, not by semantic document, so double and
	// triple passages cannot be split reliably. Part 7 groups are stored as one passage plus the
	// original page images; the group instructions keep the "following documents" wording.
	7: attempts.FormatSinglePassage,
}

// partLevels is the provisional level by part for exports without a per-question difficulty.
var partLevels = map[int]attempts.QuestionLevel{
	1: attempts.LevelStreetKid, 2: attempts.LevelMercenary, 3: attempts.LevelSolo, 4: attempts.LevelSolo,
	5: attempts.LevelAfterlifeRegular, 6: attempts.LevelAfterlifeRegular, 7: attempts.LevelNetrunner,
}

// difficultyLevels maps the export's automatic difficulty estimate (1 very easy … 6 very hard) onto
// the app's ten-level progression. The estimate is rule-based and not reviewed per question.
var difficultyLevels = map[int]attempts.QuestionLevel{
	1: attempts.LevelStreetKid, 2: attempts.LevelMercenary, 3: attempts.LevelAfterlifeRegular,
	4: attempts.LevelNetrunner, 5: attempts.LevelSolo, 6: attempts.LevelEliteMerc,
}

var examTestNumber = regexp.MustCompile(`^(.*?)\s*(?:—\s*)?Test\s+(\d+)`)

var spokenChoice = regexp.MustCompile(`^\(?([A-D])[.)]\s*(.+)$`)

func buildLessons(dir, mediaBase string, publish bool) ([]importedLesson, error) {
	var manifest exportManifest
	if err := readJSON(filepath.Join(dir, "manifest.json"), &manifest); err != nil {
		return nil, err
	}
	if manifest.SchemaVersion != "2.0" {
		return nil, fmt.Errorf("unsupported export schema %q", manifest.SchemaVersion)
	}
	assets := map[string]exportAsset{}
	for _, asset := range manifest.Assets {
		assets[asset.ID] = asset
	}
	questionsByGroup := map[string][]int{}
	questionIDs := map[int]string{}
	levels := map[int]attempts.QuestionLevel{}
	for _, q := range manifest.Questions {
		questionsByGroup[q.GroupID] = append(questionsByGroup[q.GroupID], q.Number)
		questionIDs[q.Number] = q.ID
		levels[q.Number] = partLevels[q.Part]
		if q.Difficulty != nil {
			level, ok := difficultyLevels[q.Difficulty.Level]
			if !ok {
				return nil, fmt.Errorf("question %d: difficulty level %d is outside 1-6", q.Number, q.Difficulty.Level)
			}
			levels[q.Number] = level
		}
	}
	examTitle, testNumber := examShortTitle(manifest.Exam.Title), manifest.Exam.TestNumber
	if match := examTestNumber.FindStringSubmatch(manifest.Exam.Title); match != nil {
		examTitle = match[1] + " — Test " + match[2]
		if testNumber == 0 {
			testNumber, _ = strconv.Atoi(match[2])
		}
	}
	groups := manifest.Groups
	sort.Slice(groups, func(i, j int) bool { return groups[i].First < groups[j].First })

	review := func(status string) attempts.ReviewRecord {
		return attempts.ReviewRecord{
			Source:         manifest.Exam.ID + " extraction export",
			RightsBasis:    "user_authorized: noncommercial educational development use",
			EducationalRef: "export review_status=" + status,
		}
	}
	byPart := map[int]*importedLesson{}
	// Lessons list in (created_at, id) order: Test 1 Part 1-7, then Test 2, and so on.
	created := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC).Add(time.Duration(testNumber) * time.Minute)
	for _, g := range groups {
		format, ok := partFormats[g.Part]
		if !ok {
			return nil, fmt.Errorf("group %s has unknown part %d", g.ID, g.Part)
		}
		lesson := byPart[g.Part]
		if lesson == nil {
			slug := fmt.Sprintf("%s-part-%d", manifest.Exam.ID, g.Part)
			lesson = &importedLesson{slug: slug, part: g.Part, published: publish, audioURLs: map[string]string{}, first: g.First}
			lesson.VersionRef = attempts.VersionRef{ID: stableUUID(slug), Version: 1}
			lesson.Title = fmt.Sprintf("%s · Part %d", examTitle, g.Part)
			lesson.Published = true // The FG04 manifest is validated as startable; lessons.status gates visibility.
			lesson.CreatedAt = created.Add(time.Duration(g.Part) * time.Second)
			byPart[g.Part] = lesson
		}
		group := attempts.Group{
			VersionRef: attempts.VersionRef{ID: stableUUID(g.ID), Version: 1}, ToeicPart: g.Part, Format: format,
			Convention: attempts.ConventionStandard, Position: len(lesson.Groups) + 1,
		}
		var transcript string
		var audioURL string
		refs := append([]assetRef(nil), g.AssetRefs...)
		sort.Slice(refs, func(i, j int) bool { return refs[i].Position < refs[j].Position })
		for _, ref := range refs {
			asset, ok := assets[ref.AssetID]
			if !ok {
				return nil, fmt.Errorf("group %s references missing asset %s", g.ID, ref.AssetID)
			}
			resource := attempts.Resource{
				VersionRef: attempts.VersionRef{ID: stableUUID(asset.ID), Version: 1}, Position: len(group.Resources) + 1,
				Available: true, Review: review(asset.ReviewStatus),
			}
			resource.AccessRef = "/api/v1/attempts/{attemptId}/resources/" + resource.ID
			switch {
			case asset.Kind == "audio":
				resource.Kind, resource.Role, resource.Body = attempts.ResourceAudio, "audio", mediaBase+asset.Path
				resource.Description = fmt.Sprintf("Audio for questions %s", questionRange(g.First, g.Last))
				audioURL = resource.Body
			case asset.Kind == "picture" && g.Part == 1:
				resource.Kind, resource.Role, resource.Body = attempts.ResourcePhoto, "photograph", mediaBase+asset.Path
				resource.Description = fmt.Sprintf("Photograph for question %d", g.First)
			case asset.Kind == "picture":
				resource.Kind, resource.Role, resource.Body = attempts.ResourceGraphic, "source page", mediaBase+asset.Path
				resource.Description = fmt.Sprintf("Original page for questions %s", questionRange(g.First, g.Last))
			case ref.Role == "transcript":
				var file transcriptFile
				if err := readJSON(filepath.Join(dir, asset.Path), &file); err != nil {
					return nil, err
				}
				lines := make([]string, 0, len(file.Segments))
				for _, segment := range file.Segments {
					lines = append(lines, strings.TrimSpace(segment.Text))
				}
				transcript = strings.Join(lines, "\n")
				continue // Server-only: kept on each question, never served before review.
			case ref.Role == "passage":
				var file passageFile
				if err := readJSON(filepath.Join(dir, asset.Path), &file); err != nil {
					return nil, err
				}
				sort.Slice(file.Sections, func(i, j int) bool { return file.Sections[i].Position < file.Sections[j].Position })
				texts := make([]string, 0, len(file.Sections))
				for _, section := range file.Sections {
					texts = append(texts, strings.TrimSpace(section.Text))
				}
				resource.Kind, resource.Role, resource.Body = attempts.ResourcePassage, "passage", strings.Join(texts, "\n\n")
				resource.Description = "Passage text (machine OCR; the original page is authoritative)"
			default:
				return nil, fmt.Errorf("group %s: unsupported asset %s (%s/%s)", g.ID, asset.ID, asset.Kind, ref.Role)
			}
			group.Resources = append(group.Resources, resource)
		}
		switch g.Part {
		case 3:
			group.Instructions = fmt.Sprintf("Questions %s refer to the following conversation.", questionRange(g.First, g.Last))
		case 4:
			group.Instructions = fmt.Sprintf("Questions %s refer to the following talk.", questionRange(g.First, g.Last))
		case 6:
			group.Instructions = fmt.Sprintf("Questions %s refer to the following text.", questionRange(g.First, g.Last))
		case 7:
			group.Instructions = fmt.Sprintf("Questions %s refer to the following document(s).", questionRange(g.First, g.Last))
		}
		if g.Part == 3 {
			group.SpeakerCount = 2
			if strings.Contains(strings.ToLower(transcript), "three speakers") {
				group.SpeakerCount = 3
			}
		}
		resourceRefs := make([]attempts.VersionRef, 0, len(group.Resources))
		for _, resource := range group.Resources {
			resourceRefs = append(resourceRefs, resource.VersionRef)
		}
		numbers := questionsByGroup[g.ID]
		sort.Ints(numbers)
		for position, number := range numbers {
			question, err := buildQuestion(dir, questionIDs[number], number, position+1, levels[number], group, transcript, resourceRefs)
			if err != nil {
				return nil, err
			}
			group.Questions = append(group.Questions, question)
			if audioURL != "" {
				lesson.audioURLs[question.ID] = audioURL
			}
		}
		lesson.Groups = append(lesson.Groups, group)
		lesson.last = g.Last
	}

	parts := make([]int, 0, len(byPart))
	for part := range byPart {
		parts = append(parts, part)
	}
	sort.Ints(parts)
	out := make([]importedLesson, 0, len(parts))
	for _, part := range parts {
		lesson := byPart[part]
		lesson.Description = fmt.Sprintf("Questions %s. Text and audio cuts are machine-extracted and not yet proofread.",
			questionRange(lesson.first, lesson.last))
		if err := lessoncontent.ValidateLesson(lesson.Lesson); err != nil {
			var invalid *lessoncontent.ValidationError
			if errors.As(err, &invalid) {
				return nil, fmt.Errorf("%s is invalid: %+v", lesson.slug, invalid.Issues)
			}
			return nil, err
		}
		out = append(out, *lesson)
	}
	return out, nil
}

func buildQuestion(dir, externalID string, number, position int, level attempts.QuestionLevel, group attempts.Group, transcript string, refs []attempts.VersionRef) (attempts.Question, error) {
	var file questionFile
	if err := readJSON(filepath.Join(dir, "text", externalID+".json"), &file); err != nil {
		return attempts.Question{}, err
	}
	skill := attempts.SkillReading
	if group.ToeicPart <= 4 {
		skill = attempts.SkillListening
	}
	question := attempts.Question{
		VersionRef: attempts.VersionRef{ID: stableUUID(externalID), Version: 1}, GroupID: group.ID, Position: position,
		Skill: skill, ToeicPart: group.ToeicPart, Format: group.Format, AnswerType: attempts.AnswerSingleChoice,
		Level: level, Topic: fmt.Sprintf("TOEIC Part %d", group.ToeicPart),
		SkillTags: []string{fmt.Sprintf("part-%d", group.ToeicPart)}, Transcript: transcript, ResourceRefs: refs,
		Explanation: fmt.Sprintf("Correct answer: (%s), from the official answer key. A reviewed explanation has not been added yet.", file.Answer),
	}
	if file.Explanation != nil {
		text, source := strings.TrimSpace(file.Explanation.Text), strings.TrimSpace(file.Explanation.Source)
		if text == "" || source == "" {
			return attempts.Question{}, fmt.Errorf("question %d: an explanation needs both text and source", number)
		}
		question.Explanation = text + "\n\nNguồn: " + source
		if n := len([]rune(question.Explanation)); n > 10000 {
			return attempts.Question{}, fmt.Errorf("question %d: explanation has %d characters, the limit is 10000", number, n)
		}
	}
	if file.Stem != nil {
		question.Prompt = strings.TrimSpace(*file.Stem)
	}
	switch group.ToeicPart {
	case 5:
		question.BlankRef = fmt.Sprintf("blank-%d", number)
	case 6:
		// Part 6 has no printed stem; the prompt only names the numbered blank in the passage.
		question.BlankRef = fmt.Sprintf("blank-%d", number)
		question.Prompt = fmt.Sprintf("Question %d: choose the best answer for blank %d in the text.", number, number)
	}
	spoken := map[string]string{}
	if file.Presentation == "audio_only" {
		for _, line := range strings.Split(transcript, "\n") {
			if match := spokenChoice.FindStringSubmatch(strings.TrimSpace(line)); match != nil {
				spoken[match[1]] = match[2]
			}
		}
	}
	for _, choice := range file.Choices {
		text := ""
		if choice.Text != nil {
			text = strings.TrimSpace(*choice.Text)
		}
		if text == "" {
			// Part 1/2 choices are spoken. Learners never see this text before submission.
			text = spoken[choice.Label]
		}
		if text == "" {
			text = fmt.Sprintf("Spoken choice (%s)", choice.Label)
		}
		option := attempts.Option{ID: stableUUID(externalID + "/" + choice.Label), Label: choice.Label, Text: text}
		if choice.Label == file.Answer {
			question.CorrectOptionID = option.ID
		}
		question.Options = append(question.Options, option)
	}
	// Machine transcripts can repeat a choice; fall back to labels so options stay distinct.
	seen := map[string]bool{}
	for _, option := range question.Options {
		key := strings.ToLower(option.Text)
		if seen[key] && file.Presentation == "audio_only" {
			for i := range question.Options {
				question.Options[i].Text = fmt.Sprintf("Spoken choice (%s)", question.Options[i].Label)
			}
			break
		}
		seen[key] = true
	}
	if question.CorrectOptionID == "" {
		return attempts.Question{}, fmt.Errorf("question %d: answer %q is not one of its choices", number, file.Answer)
	}
	return question, nil
}

// ---------- Database ----------

func writeLesson(ctx context.Context, tx pgx.Tx, lesson importedLesson, adminID string) error {
	skill := attempts.SkillReading
	if lesson.part <= 4 {
		skill = attempts.SkillListening
	}
	status, publishedAt := "draft", (*time.Time)(nil)
	if lesson.published {
		status, publishedAt = "published", new(time.Now().UTC())
	}
	if _, err := tx.Exec(ctx, `INSERT INTO lessons
		(id,slug,title,description,toeic_part,skill,status,version,created_by,published_at,created_at,updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$11)
		ON CONFLICT (id) DO UPDATE SET title=EXCLUDED.title,description=EXCLUDED.description,status=EXCLUDED.status,
		published_at=COALESCE(lessons.published_at,EXCLUDED.published_at),updated_at=now()`,
		lesson.ID, lesson.slug, lesson.Title, lesson.Description, lesson.part, skill, status, lesson.Version,
		adminID, publishedAt, lesson.CreatedAt); err != nil {
		return err
	}
	// A re-import may update rows but never silently shrink a lesson: FG02 would keep questions that
	// the new FG04 manifest no longer contains.
	keep := map[string]bool{}
	for _, group := range lesson.Groups {
		for _, question := range group.Questions {
			keep[question.ID] = true
		}
	}
	rows, err := tx.Query(ctx, `SELECT id::text FROM questions WHERE lesson_id=$1`, lesson.ID)
	if err != nil {
		return err
	}
	stale := 0
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		if !keep[id] {
			stale++
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	if stale > 0 {
		return fmt.Errorf("the database already has %d question(s) in this lesson that the export does not contain; import the complete export instead", stale)
	}
	position := 0
	for _, group := range lesson.Groups {
		for _, question := range group.Questions {
			position++
			prompt := question.Prompt
			if prompt == "" {
				prompt = "Listen and choose the best answer."
			}
			var audioURL *string
			if value, ok := lesson.audioURLs[question.ID]; ok {
				audioURL = new(value)
			}
			if _, err := tx.Exec(ctx, `INSERT INTO questions (id,lesson_id,prompt,position,audio_url,explanation)
				VALUES ($1,$2,$3,$4,$5,$6) ON CONFLICT (id) DO UPDATE SET prompt=EXCLUDED.prompt,
				position=EXCLUDED.position,audio_url=EXCLUDED.audio_url,explanation=EXCLUDED.explanation,updated_at=now()`,
				question.ID, lesson.ID, prompt, position, audioURL, question.Explanation); err != nil {
				return err
			}
			for _, option := range question.Options {
				if _, err := tx.Exec(ctx, `INSERT INTO question_options (id,question_id,label,text) VALUES ($1,$2,$3,$4)
					ON CONFLICT (id) DO UPDATE SET label=EXCLUDED.label,text=EXCLUDED.text,updated_at=now()`,
					option.ID, question.ID, option.Label, option.Text); err != nil {
					return err
				}
			}
			if _, err := tx.Exec(ctx, `INSERT INTO answer_keys (question_id,correct_option_id) VALUES ($1,$2)
				ON CONFLICT (question_id) DO UPDATE SET correct_option_id=EXCLUDED.correct_option_id,updated_at=now()`,
				question.ID, question.CorrectOptionID); err != nil {
				return err
			}
		}
	}
	payload, err := lessonpersistence.EncodeLesson(lesson.Lesson)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO fg04_lesson_manifests (lesson_id,content_version,payload) VALUES ($1,$2,$3)
		ON CONFLICT (lesson_id) DO UPDATE SET content_version=EXCLUDED.content_version,payload=EXCLUDED.payload,updated_at=now()`,
		lesson.ID, lesson.Version, payload)
	return err
}

// ---------- Helpers ----------

func readJSON(path string, target any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, target); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// stableUUID derives a version-5-style UUID from an export ID, so re-imports update the same rows.
func stableUUID(name string) string {
	sum := sha1.Sum([]byte("littlebird/importexam/" + name))
	sum[6] = (sum[6] & 0x0f) | 0x50
	sum[8] = (sum[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", sum[0:4], sum[4:6], sum[6:8], sum[8:10], sum[10:16])
}

func questionRange(first, last int) string {
	if first == last {
		return fmt.Sprint(first)
	}
	return fmt.Sprintf("%d–%d", first, last)
}

// examShortTitle drops the subtitle in parentheses: "ETS 2024 — Test 1 (Listening + Reading)".
func examShortTitle(title string) string {
	if i := strings.Index(title, " ("); i > 0 {
		return title[:i]
	}
	return title
}
