// Command importexam loads one extracted TOEIC exam (export manifest schema 2.0, such as the
// ETS 2024 Test 1 Kaggle export) as one FG04 lesson per TOEIC part.
//
// The export stays outside Git. Audio and pictures are referenced by URL: -media-base is prefixed
// to each relative file path (for local development, point MEDIA_FIXTURES_DIR at the export's parent
// folder and use /media/fixtures/<export folder>/). All lessons are written in one transaction and
// re-running the command with the same export updates the same rows.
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
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	fg02content "littlebird/server/modules/content"
	"littlebird/server/modules/lessons/attempts"
	lessoncontent "littlebird/server/modules/lessons/content"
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
		ID    string `json:"id"`
		Title string `json:"title"`
	} `json:"exam"`
	Groups []struct {
		ID        string     `json:"id"`
		Part      int        `json:"part"`
		First     int        `json:"first"`
		Last      int        `json:"last"`
		AssetRefs []assetRef `json:"asset_refs"`
	} `json:"groups"`
	Questions []struct {
		ID         string            `json:"id"`
		Number     int               `json:"number"`
		Part       int               `json:"part"`
		GroupID    string            `json:"group_id"`
		Difficulty *exportDifficulty `json:"difficulty"`
	} `json:"questions"`
	Assets []exportAsset `json:"assets"`
}

type exportDifficulty struct {
	Level  *int    `json:"level"`
	Status *string `json:"review_status"`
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
	slug          string
	part          int
	published     bool
	audioURLs     map[string]string // question ID -> group audio URL for the FG02 row
	sourceNumbers map[string]int    // question ID -> authentic export ordinal
	first         int               // first and last exam question numbers in this part
	last          int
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

// partLevels is a provisional difficulty by part until reviewers classify each question.
var partLevels = map[int]attempts.QuestionLevel{
	1: attempts.LevelStreetKid, 2: attempts.LevelMercenary, 3: attempts.LevelSolo, 4: attempts.LevelSolo,
	5: attempts.LevelAfterlifeRegular, 6: attempts.LevelAfterlifeRegular, 7: attempts.LevelNetrunner,
}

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
	difficulty := map[int]*exportDifficulty{}
	for _, q := range manifest.Questions {
		if q.Number < 1 || q.Number > 200 || q.ID == "" {
			return nil, fmt.Errorf("invalid source question ordinal or ID")
		}
		if _, exists := questionIDs[q.Number]; exists {
			return nil, fmt.Errorf("duplicate source question ordinal %d", q.Number)
		}
		questionsByGroup[q.GroupID] = append(questionsByGroup[q.GroupID], q.Number)
		questionIDs[q.Number] = q.ID
		if q.Difficulty != nil {
			if q.Difficulty.Level == nil || q.Difficulty.Status == nil {
				return nil, fmt.Errorf("question %d: difficulty requires level and review_status", q.Number)
			}
			if fields := fg02content.ValidateQuestionMetadata(&q.Number, q.Difficulty.Level, q.Difficulty.Status); len(fields) > 0 {
				return nil, fmt.Errorf("question %d: invalid source difficulty or review status", q.Number)
			}
			difficulty[q.Number] = q.Difficulty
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
	created := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	for _, g := range groups {
		format, ok := partFormats[g.Part]
		if !ok {
			return nil, fmt.Errorf("group %s has unknown part %d", g.ID, g.Part)
		}
		lesson := byPart[g.Part]
		if lesson == nil {
			slug := fmt.Sprintf("%s-part-%d", manifest.Exam.ID, g.Part)
			lesson = &importedLesson{slug: slug, part: g.Part, published: publish, audioURLs: map[string]string{}, sourceNumbers: map[string]int{}, first: g.First}
			lesson.VersionRef = attempts.VersionRef{ID: stableUUID(slug), Version: 1}
			lesson.Title = fmt.Sprintf("%s · Part %d", examShortTitle(manifest.Exam.Title), g.Part)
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
		case 3, 4:
			if lines := strings.SplitN(transcript, "\n", 2); len(lines) > 0 && strings.HasPrefix(lines[0], "Questions") {
				group.Instructions = lines[0]
			}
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
			question, err := buildQuestion(dir, questionIDs[number], number, position+1, group, transcript, resourceRefs)
			if err != nil {
				return nil, err
			}
			if source := difficulty[number]; source != nil {
				question.DifficultyLevel, question.DifficultyStatus = source.Level, source.Status
			}
			group.Questions = append(group.Questions, question)
			lesson.sourceNumbers[question.ID] = number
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
		if _, err := fg02content.CompilePublication(lesson.Lesson); err != nil {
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

func buildQuestion(dir, externalID string, number, position int, group attempts.Group, transcript string, refs []attempts.VersionRef) (attempts.Question, error) {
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
		Level: partLevels[group.ToeicPart], Topic: fmt.Sprintf("TOEIC Part %d", group.ToeicPart),
		SkillTags: []string{fmt.Sprintf("part-%d", group.ToeicPart)}, Transcript: transcript, ResourceRefs: refs,
		Explanation: fmt.Sprintf("Correct answer: (%s), from the official answer key. A reviewed explanation has not been added yet.", file.Answer),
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
	tag, err := tx.Exec(ctx, `INSERT INTO lessons
		(id,slug,title,description,toeic_part,skill,status,version,created_by,published_at,created_at,updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$11)
		ON CONFLICT (id) DO UPDATE SET title=EXCLUDED.title,description=EXCLUDED.description,status=EXCLUDED.status,
		published_at=COALESCE(lessons.published_at,EXCLUDED.published_at),updated_at=now() WHERE lessons.status='draft'`,
		lesson.ID, lesson.slug, lesson.Title, lesson.Description, lesson.part, skill, status, lesson.Version,
		adminID, publishedAt, lesson.CreatedAt)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("published or archived content requires a separate draft")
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
			tag, err := tx.Exec(ctx, `INSERT INTO questions (id,lesson_id,prompt,position,audio_url,explanation,source_number,difficulty_level,difficulty_status)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) ON CONFLICT (id) DO UPDATE SET prompt=EXCLUDED.prompt,
				position=EXCLUDED.position,audio_url=EXCLUDED.audio_url,explanation=EXCLUDED.explanation,
				source_number=COALESCE(questions.source_number, EXCLUDED.source_number),
                difficulty_level=CASE WHEN questions.difficulty_status='reviewed' AND EXCLUDED.difficulty_status='automatic_estimate' THEN questions.difficulty_level ELSE COALESCE(EXCLUDED.difficulty_level, questions.difficulty_level) END,
                difficulty_status=CASE WHEN questions.difficulty_status='reviewed' AND EXCLUDED.difficulty_status='automatic_estimate' THEN questions.difficulty_status ELSE COALESCE(EXCLUDED.difficulty_status, questions.difficulty_status) END,
                updated_at=now() WHERE questions.lesson_id=EXCLUDED.lesson_id`,
				question.ID, lesson.ID, prompt, position, audioURL, question.Explanation, lesson.sourceNumbers[question.ID], question.DifficultyLevel, question.DifficultyStatus)
			if err != nil {
				return err
			}
			if tag.RowsAffected() != 1 {
				return fmt.Errorf("question %s belongs to another lesson", question.ID)
			}
			for _, option := range question.Options {
				tag, err := tx.Exec(ctx, `INSERT INTO question_options (id,question_id,label,text) VALUES ($1,$2,$3,$4)
					ON CONFLICT (id) DO UPDATE SET label=EXCLUDED.label,text=EXCLUDED.text,updated_at=now() WHERE question_options.question_id=EXCLUDED.question_id`,
					option.ID, question.ID, option.Label, option.Text)
				if err != nil {
					return err
				}
				if tag.RowsAffected() != 1 {
					return fmt.Errorf("option %s belongs to another question", option.ID)
				}
			}
			if _, err := tx.Exec(ctx, `INSERT INTO answer_keys (question_id,correct_option_id) VALUES ($1,$2)
				ON CONFLICT (question_id) DO UPDATE SET correct_option_id=EXCLUDED.correct_option_id,updated_at=now()`,
				question.ID, question.CorrectOptionID); err != nil {
				return err
			}
		}
	}
	for _, teaching := range lesson.Teachings {
		tag, err := tx.Exec(ctx, `INSERT INTO teachings (id,lesson_id,kind,title,body_md,display_phase,position)
			VALUES ($1,$2,$3,$4,$5,$6,$7) ON CONFLICT (id) DO UPDATE SET
			kind=EXCLUDED.kind,title=EXCLUDED.title,body_md=EXCLUDED.body_md,
			display_phase=EXCLUDED.display_phase,position=EXCLUDED.position,updated_at=now() WHERE teachings.lesson_id=EXCLUDED.lesson_id`,
			teaching.ID, lesson.ID, teaching.Kind, teaching.Title, teaching.Body, teaching.DisplayPhase, teaching.Position)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("teaching %s belongs to another lesson", teaching.ID)
		}
	}
	draft := fg02content.Lesson{ID: lesson.ID, Title: lesson.Title, Description: lesson.Description,
		ToeicPart: lesson.part, Skill: string(skill), Status: fg02content.StatusDraft,
		Version: lesson.Version, CreatedAt: lesson.CreatedAt}
	payload, err := fg02content.CompileStoredPublicationCandidate(ctx, tx, draft, lesson.Groups)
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
