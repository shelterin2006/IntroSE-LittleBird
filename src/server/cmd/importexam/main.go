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
	"bytes"
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image"
	_ "image/jpeg" // decode picture sizes
	_ "image/png"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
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
	dir, database, adminEmail string
	media                     mediaConfig
	publish                   bool
}

// mediaConfig says where the export's audio/ and picture/ files are served from and stored.
// URL = base + path; object key = keyPrefix + path in bucket (R2) or under MEDIA_FIXTURES_DIR (local).
type mediaConfig struct {
	base, storage, bucket, keyPrefix string
}

func main() {
	var opts options
	flag.StringVar(&opts.dir, "dir", "", "export folder containing manifest.json")
	flag.StringVar(&opts.media.base, "media-base", "", "URL prefix for audio/ and picture/ paths, ending with /")
	flag.StringVar(&opts.media.storage, "media-storage", "local", "where the media files are stored: local or r2")
	flag.StringVar(&opts.media.bucket, "media-bucket", "fixtures", "R2 bucket (or the local fixtures label)")
	flag.StringVar(&opts.media.keyPrefix, "media-key-prefix", "", "object key prefix in the bucket, ending with / (e.g. ets2024/ets2024-t01/)")
	flag.StringVar(&opts.database, "database", "", "database name; must match DATABASE_URL")
	flag.StringVar(&opts.adminEmail, "admin-email", "", "existing active administrator recorded as the lesson author")
	flag.BoolVar(&opts.publish, "publish", false, "publish the lessons (default: draft, invisible to learners)")
	flag.Parse()
	if err := run(opts, os.Getenv("DATABASE_URL")); err != nil {
		log.Fatal(err)
	}
}

func (m mediaConfig) validate() error {
	switch {
	case !strings.HasSuffix(m.base, "/"):
		return errors.New("-media-base must end with /")
	case m.storage != "local" && m.storage != "r2":
		return errors.New("-media-storage must be local or r2")
	case strings.TrimSpace(m.bucket) == "":
		return errors.New("-media-bucket is required")
	case m.keyPrefix != "" && (!strings.HasSuffix(m.keyPrefix, "/") || strings.HasPrefix(m.keyPrefix, "/")):
		return errors.New("-media-key-prefix must end with / and must not start with /")
	case m.storage == "r2" && !strings.HasSuffix(m.base, "/"+m.keyPrefix):
		// The public URL must point at the same object the database records.
		return errors.New("-media-base must end with /<media-key-prefix> for R2 storage")
	}
	return nil
}

func run(opts options, dsn string) error {
	if opts.dir == "" || opts.adminEmail == "" || opts.database == "" {
		return errors.New("-dir, -database and -admin-email are required")
	}
	if err := opts.media.validate(); err != nil {
		return err
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil || dsn == "" {
		return errors.New("DATABASE_URL is missing or invalid")
	}
	if cfg.ConnConfig.Database != opts.database {
		return fmt.Errorf("-database %q does not match the DATABASE_URL database", opts.database)
	}
	lessons, err := buildLessons(opts.dir, opts.media, opts.publish)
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
		ID         string            `json:"id"`
		Number     int               `json:"number"`
		Part       int               `json:"part"`
		GroupID    string            `json:"group_id"`
		Difficulty *exportDifficulty `json:"difficulty"`
	} `json:"questions"`
	Assets        []exportAsset `json:"assets"`
	StudyGuidance struct {
		PartTips []struct {
			Part int      `json:"part"`
			Tips []string `json:"tips"`
		} `json:"part_tips"`
	} `json:"study_guidance"`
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
	MimeType     string `json:"mime_type"`
	ByteSize     int64  `json:"byte_size"`
	SHA256       string `json:"sha256"`
	ReviewStatus string `json:"review_status"`
	Source       struct {
		StartMS *int `json:"start_ms"`
		EndMS   *int `json:"end_ms"`
	} `json:"source"`
}

type questionFile struct {
	Presentation string  `json:"presentation"`
	Stem         *string `json:"stem"`
	Choices      []struct {
		Label string  `json:"label"`
		Text  *string `json:"text"`
	} `json:"choices"`
	Answer      string `json:"answer"`
	BlankNumber *int   `json:"blank_number"`
	// Explanation comes from a reviewed source; it is never generated.
	ReviewStatus string `json:"review_status"`
	Explanation  *struct {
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
	slug          string
	part          int
	published     bool
	audioURLs     map[string]string
	sourceNumbers map[string]int
	source        map[string]sourceQuestion
	media         []mediaAsset
	tips          *teaching
	first         int
	last          int
}

// sourceQuestion holds what FG02 stores per question beyond the FG04 manifest.
type sourceQuestion struct {
	number           int
	difficultyLevel  *int
	difficultyStatus *string
	media            []mediaLink
}

type mediaLink struct {
	assetID, role string
}

// mediaAsset is one audio or image file in object storage (media_assets).
type mediaAsset struct {
	id, storage, bucket, kind, objectKey, publicURL, mimeType, sha256, sourceRef string
	reviewStatus                                                                 *string
	byteSize                                                                     int64
	durationMS, width, height                                                    *int
}

type teaching struct {
	id, title, body string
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

// partLevels is the provisional learner-facing level by part until reviewers classify each question.
// The export's per-question difficulty (1-6) is stored separately in questions.difficulty_level.
var partLevels = map[int]attempts.QuestionLevel{
	1: attempts.LevelStreetKid, 2: attempts.LevelMercenary, 3: attempts.LevelSolo, 4: attempts.LevelSolo,
	5: attempts.LevelAfterlifeRegular, 6: attempts.LevelAfterlifeRegular, 7: attempts.LevelNetrunner,
}

var difficultyStatuses = map[string]bool{"automatic_estimate": true, "reviewed": true}

var examTestNumber = regexp.MustCompile(`^(.*?)\s*(?:—\s*)?Test\s+(\d+)`)

var spokenChoice = regexp.MustCompile(`^\(?([A-D])[.)]\s*(.+)$`)

func buildLessons(dir string, media mediaConfig, publish bool) ([]importedLesson, error) {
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
	sources := map[string]sourceQuestion{} // keyed by export question ID
	for _, q := range manifest.Questions {
		if q.Number < 1 || q.Number > 200 || q.ID == "" {
			return nil, fmt.Errorf("invalid source question ordinal or ID")
		}
		if _, exists := questionIDs[q.Number]; exists {
			return nil, fmt.Errorf("duplicate source question ordinal %d", q.Number)
		}
		questionsByGroup[q.GroupID] = append(questionsByGroup[q.GroupID], q.Number)
		questionIDs[q.Number] = q.ID
		source := sourceQuestion{number: q.Number}
		if q.Difficulty != nil {
			if q.Difficulty.Level == nil || q.Difficulty.Status == nil {
				return nil, fmt.Errorf("question %d: difficulty requires level and review_status", q.Number)
			}
			if fields := fg02content.ValidateQuestionMetadata(&q.Number, q.Difficulty.Level, q.Difficulty.Status); len(fields) > 0 {
				return nil, fmt.Errorf("question %d: invalid source difficulty or review status outside 1-6", q.Number)
			}
			source.difficultyLevel, source.difficultyStatus = q.Difficulty.Level, q.Difficulty.Status
		}
		sources[q.ID] = source
	}
	tips := map[int][]string{}
	for _, pt := range manifest.StudyGuidance.PartTips {
		tips[pt.Part] = pt.Tips
	}
	examTitle, testNumber := examShortTitle(manifest.Exam.Title), manifest.Exam.TestNumber
	if match := examTestNumber.FindStringSubmatch(manifest.Exam.Title); match != nil {
		examTitle = match[1] + " \u2014 Test " + match[2]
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
	// Lessons list in (created_at, id) order: Test 1 Parts 1-7, then Test 2, and so on.
	created := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC).Add(time.Duration(testNumber) * time.Minute)
	assetDone := map[string]bool{}
	for _, g := range groups {
		format, ok := partFormats[g.Part]
		if !ok {
			return nil, fmt.Errorf("group %s has unknown part %d", g.ID, g.Part)
		}
		lesson := byPart[g.Part]
		if lesson == nil {
			slug := fmt.Sprintf("%s-part-%d", manifest.Exam.ID, g.Part)
			lesson = &importedLesson{slug: slug, part: g.Part, published: publish, audioURLs: map[string]string{}, sourceNumbers: map[string]int{}, source: map[string]sourceQuestion{}, first: g.First}
			lesson.VersionRef = attempts.VersionRef{ID: stableUUID(slug), Version: 1}
			lesson.Kind = "question"
			lesson.Title = fmt.Sprintf("%s · Part %d", examTitle, g.Part)
			if lines := tips[g.Part]; len(lines) > 0 {
				body := make([]string, 0, len(lines))
				for _, line := range lines {
					body = append(body, "- "+strings.TrimSpace(line))
				}
				lesson.tips = &teaching{id: stableUUID(slug + "/tips"), title: fmt.Sprintf("Mẹo Part %d", g.Part), body: strings.Join(body, "\n")}
				lesson.Teachings = []attempts.Teaching{{ID: lesson.tips.id, Kind: "tips_tricks", Title: lesson.tips.title, Body: lesson.tips.body, DisplayPhase: "before", Position: 1}}
			}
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
		var links []mediaLink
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
				resource.Kind, resource.Role, resource.Body = attempts.ResourceAudio, "audio", media.base+asset.Path
				resource.Description = fmt.Sprintf("Audio for questions %s", questionRange(g.First, g.Last))
				audioURL = resource.Body
				links = append(links, mediaLink{assetID: asset.ID, role: "audio"})
			case asset.Kind == "picture" && g.Part == 1:
				resource.Kind, resource.Role, resource.Body = attempts.ResourcePhoto, "photograph", media.base+asset.Path
				resource.Description = fmt.Sprintf("Photograph for question %d", g.First)
				links = append(links, mediaLink{assetID: asset.ID, role: "photo"})
			case asset.Kind == "picture":
				resource.Kind, resource.Role, resource.Body = attempts.ResourceGraphic, "source page", media.base+asset.Path
				resource.Description = fmt.Sprintf("Original page for questions %s", questionRange(g.First, g.Last))
				links = append(links, mediaLink{assetID: asset.ID, role: "page"})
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
			if (asset.Kind == "audio" || asset.Kind == "picture") && !assetDone[asset.ID] {
				file, err := describeMedia(dir, asset, media)
				if err != nil {
					return nil, err
				}
				lesson.media = append(lesson.media, file)
				assetDone[asset.ID] = true
			}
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
			externalID := questionIDs[number]
			question, err := buildQuestion(dir, externalID, number, position+1, group, transcript, resourceRefs)
			if err != nil {
				return nil, err
			}
			source := sources[externalID]
			if question.Prompt == "" {
				question.Prompt = "Listen and choose the best answer."
			}
			question.SourceNumber = new(number)
			question.DifficultyLevel, question.DifficultyStatus = source.difficultyLevel, source.difficultyStatus
			group.Questions = append(group.Questions, question)
			lesson.sourceNumbers[question.ID] = number
			if audioURL != "" {
				lesson.audioURLs[question.ID] = audioURL
			}
			source.media = links
			lesson.source[question.ID] = source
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
	if file.Explanation != nil {
		text, source := strings.TrimSpace(file.Explanation.Text), strings.TrimSpace(file.Explanation.Source)
		if text == "" || source == "" {
			return attempts.Question{}, fmt.Errorf("question %d: an explanation needs both text and source", number)
		}
		question.Explanation = text + "\n\nNgu\u1ed3n: " + source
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
	var existingStatus string
	var existingPayload []byte
	err := tx.QueryRow(ctx, `SELECT l.status, m.payload FROM lessons l
		LEFT JOIN fg04_lesson_manifests m ON m.lesson_id=l.id
		WHERE l.id=$1 FOR UPDATE OF l`, lesson.ID).Scan(&existingStatus, &existingPayload)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if err == nil && existingStatus != "draft" {
		candidate, compileErr := fg02content.CompilePublication(lesson.Lesson)
		if compileErr != nil {
			return compileErr
		}
		var oldValue, newValue any
		if json.Unmarshal(existingPayload, &oldValue) == nil && json.Unmarshal(candidate, &newValue) == nil &&
			existingStatus == "published" && reflect.DeepEqual(oldValue, newValue) {
			return nil
		}

		return fmt.Errorf("published or archived content requires a separate draft")
	}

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
	for _, file := range lesson.media {
		if _, err := tx.Exec(ctx, `INSERT INTO media_assets
			(id,storage,bucket,object_key,public_url,kind,mime_type,byte_size,sha256,duration_ms,width,height,source_ref,review_status)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)
			ON CONFLICT (id) DO UPDATE SET storage=EXCLUDED.storage,bucket=EXCLUDED.bucket,object_key=EXCLUDED.object_key,
			public_url=EXCLUDED.public_url,kind=EXCLUDED.kind,mime_type=EXCLUDED.mime_type,byte_size=EXCLUDED.byte_size,
			sha256=EXCLUDED.sha256,duration_ms=EXCLUDED.duration_ms,width=EXCLUDED.width,height=EXCLUDED.height,
			source_ref=EXCLUDED.source_ref,review_status=EXCLUDED.review_status,updated_at=now()`,
			file.id, file.storage, file.bucket, file.objectKey, file.publicURL, file.kind, file.mimeType,
			file.byteSize, file.sha256, file.durationMS, file.width, file.height, file.sourceRef, file.reviewStatus); err != nil {
			return fmt.Errorf("media %s: %w", file.sourceRef, err)
		}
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
			source := lesson.source[question.ID]
			// Links are rebuilt on every import; the files themselves stay in media_assets.
			if _, err := tx.Exec(ctx, `DELETE FROM question_media WHERE question_id=$1`, question.ID); err != nil {
				return err
			}
			for i, link := range source.media {
				if _, err := tx.Exec(ctx, `INSERT INTO question_media (question_id,media_asset_id,role,position) VALUES ($1,$2,$3,$4)`,
					question.ID, stableUUID(link.assetID), link.role, i+1); err != nil {
					return err
				}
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

var mimeByExtension = map[string]string{".mp3": "audio/mpeg", ".wav": "audio/wav", ".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".webp": "image/webp"}

// describeMedia reads one audio or picture file of the export and returns its media_assets row.
// Size and SHA-256 come from the file and must match the manifest when it records them, so a
// truncated or replaced download is rejected before anything is written.
func describeMedia(dir string, asset exportAsset, media mediaConfig) (mediaAsset, error) {
	raw, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(asset.Path)))
	if err != nil {
		return mediaAsset{}, fmt.Errorf("media %s: %w", asset.ID, err)
	}
	sum := sha256.Sum256(raw)
	file := mediaAsset{
		id: stableUUID(asset.ID), storage: media.storage, bucket: media.bucket, objectKey: media.keyPrefix + asset.Path,
		publicURL: media.base + asset.Path, mimeType: asset.MimeType, byteSize: int64(len(raw)), sha256: hex.EncodeToString(sum[:]),
		sourceRef: asset.ID,
	}
	if asset.ReviewStatus != "" {
		file.reviewStatus = &asset.ReviewStatus
	}
	if asset.ByteSize != 0 && asset.ByteSize != file.byteSize || asset.SHA256 != "" && !strings.EqualFold(asset.SHA256, file.sha256) {
		return mediaAsset{}, fmt.Errorf("media %s: file size or SHA-256 does not match the manifest", asset.ID)
	}
	if file.mimeType == "" {
		file.mimeType = mimeByExtension[strings.ToLower(filepath.Ext(asset.Path))]
	}
	switch {
	case asset.Kind == "audio" && strings.HasPrefix(file.mimeType, "audio/"):
		file.kind = "audio"
		if s, e := asset.Source.StartMS, asset.Source.EndMS; s != nil && e != nil && *e > *s {
			file.durationMS = new(*e - *s)
		}
	case asset.Kind == "picture" && strings.HasPrefix(file.mimeType, "image/"):
		file.kind = "image"
		if config, _, err := image.DecodeConfig(bytes.NewReader(raw)); err == nil {
			file.width, file.height = new(config.Width), new(config.Height)
		}
	default:
		return mediaAsset{}, fmt.Errorf("media %s: kind %q with MIME type %q is not audio or image", asset.ID, asset.Kind, file.mimeType)
	}
	return file, nil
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
