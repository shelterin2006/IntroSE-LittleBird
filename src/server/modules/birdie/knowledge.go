package birdie

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

const (
	maxKnowledgeResults    = 2
	maxWorkingExcerpts     = 4
	maxKnowledgeText       = 500
	maxKnowledgeCandidates = 128
)

type KnowledgeSource struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type knowledgePassage struct {
	KnowledgeSource
	Text string `json:"text"`
}

func appendKnowledge(passages []knowledgePassage, id, title, body string) []knowledgePassage {
	title, body = strings.TrimSpace(title), strings.TrimSpace(body)
	if id == "" || title == "" || body == "" || !utf8.ValidString(title+body) ||
		checkOutboundText(title+" "+body, "") != nil {
		return passages
	}
	titleRunes := []rune(title)
	title = string(titleRunes[:min(len(titleRunes), 100)])
	position := 0
	for _, paragraph := range strings.Split(body, "\n\n") {
		text := []rune(strings.Join(strings.Fields(paragraph), " "))
		for len(text) > 0 && len(passages) < maxKnowledgeCandidates {
			end := min(len(text), maxKnowledgeText)
			if end < len(text) {
				if i := strings.LastIndex(string(text[:end]), ". "); i >= 0 {
					end = utf8.RuneCountInString(string(text[:end])[:i+1])
				} else {
					for i := end - 1; i > 0; i-- {
						if unicode.IsSpace(text[i]) {
							end = i
							break
						}
					}
				}
			}
			excerpt := strings.TrimSpace(string(text[:end]))
			text = text[end:]
			if excerpt != "" {
				position++
				passages = append(passages, knowledgePassage{
					KnowledgeSource: KnowledgeSource{ID: fmt.Sprintf("%s:%d", id, position), Title: title},
					Text:            excerpt,
				})
			}
		}
	}
	return passages
}

func normalizeTopic(text string) string {
	decomposed := norm.NFD.String(strings.ToLower(text))
	plain := strings.Map(func(r rune) rune {
		switch {
		case unicode.Is(unicode.Mn, r):
			return -1
		case r == '\u0111':
			return 'd'
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			return r
		default:
			return ' '
		}
	}, decomposed)
	return strings.Join(strings.Fields(plain), " ")
}

func knowledgeKeyword(word string) bool {
	switch word {
	case "a", "an", "and", "how", "i", "in", "is", "it", "the", "to", "of", "or", "when", "what",
		"which", "with", "why", "do", "does", "use", "using", "explain", "please", "me",
		"va", "la", "gi", "cho", "giai", "thich", "cach", "dung", "tai", "sao", "nhu", "nao", "tu", "nghia":
		return false
	default:
		return utf8.RuneCountInString(word) > 1 || (len(word) == 1 && word[0] >= '0' && word[0] <= '9')
	}
}

func containsTopic(normalized, topic string) bool {
	return strings.Contains(" "+normalized+" ", " "+topic+" ")
}

var lessonOverviewMessage = regexp.MustCompile(`^(?:` +
	`(?:(?:hay|vui long|ban co the) )?(?:tom tat|giai thich|gioi thieu) (?:lai )?(?:giup toi |cho toi )?(?:noi dung )?(?:bai(?: hoc)?(?: (?:nay|hien tai|dang hoc))?|(?:phan|muc|noi dung) (?:nay|hien tai|dang hoc|tren trang))(?: (?:giup toi|cho toi|voi|nhe))?(?: (?:duoc khong|khong))?` +
	`|bai(?: hoc)? nay noi ve (?:gi|dieu gi)|noi dung (?:chinh cua )?bai(?: hoc)? nay la gi` +
	`|(?:(?:please|can you|could you) )?(?:summari[sz]e|explain|give me (?:a |an )?(?:summary|overview) of) (?:this|the|the current) (?:lesson|section|part)(?: please)?` +
	`|what is this (?:lesson|section|part) about)$`)

var reviewQuestionMessage = regexp.MustCompile(`^(?:` +
	`(?:(?:tai|vi|lam) )?sao (?:dap an|cau tra loi|phuong an|lua chon)(?: (?:nay|dung))?(?: lai)? dung(?: vay| the| nhi| a)?` +
	`|(?:(?:hay|vui long|ban co the) )?(?:giai thich|phan tich)(?: lai| ro| them| ngan gon| chi tiet)?(?: (?:giup|cho)(?: toi| minh| em)?)?(?: (?:ngu phap|nghia|ly do|vi sao|tai sao))? (?:(?:cua )?(?:dap an|cau(?: hoi)?|phuong an)(?: (?:nay|dung|hien tai))?)(?: (?:giup toi|cho toi|giup minh|cho minh|voi|nhe|nha))?(?: (?:duoc khong|khong))?` +
	`|(?:(?:please|can you|could you) )?(?:why is (?:this|the|that)(?: keyed| correct)? (?:answer|option|choice) (?:correct|right)|(?:explain|break down|analyze|analyse) (?:(?:why )?(?:this|the|my|that)(?: stored| keyed| correct)? (?:question|answer|option|choice)(?: is correct)?|my (?:stored )?choice and the correct answer)(?: briefly| please)?)` +
	`)$`)

func asksForLessonOverview(request ChatRequest) bool {
	return request.Context.Type == LessonTeaching && lessonOverviewMessage.MatchString(normalizeTopic(request.Message))
}

func asksForReviewOverview(request ChatRequest) bool {
	if request.Context.Type != QuestionReview {
		return false
	}
	normalized := normalizeTopic(request.Message)
	return reviewQuestionMessage.MatchString(normalized) || lessonOverviewMessage.MatchString(normalized)
}

func reviewPassagePriority(id string) int {
	kind, _, _ := strings.Cut(id, ":")
	switch kind {
	case "question":
		switch {
		case strings.Contains(id, ":explanation:"):
			return 0
		case strings.Contains(id, ":prompt:"):
			return 1
		case strings.Contains(id, ":options:"):
			return 2
		case strings.Contains(id, ":passage:"):
			return 3
		case strings.Contains(id, ":transcript:"):
			return 4
		case strings.Contains(id, ":evidence:"):
			return 5
		default:
			return 6
		}
	case "teaching":
		return 7
	case "lesson":
		return 8
	default:
		return 9
	}
}

func prioritizeReviewPassages(passages []knowledgePassage) []knowledgePassage {
	if len(passages) <= 1 {
		return passages
	}
	ordered := make([]knowledgePassage, len(passages))
	copy(ordered, passages)
	sort.SliceStable(ordered, func(i, j int) bool {
		return reviewPassagePriority(ordered[i].ID) < reviewPassagePriority(ordered[j].ID)
	})
	return ordered
}

func reviewOverviewEvidence(passages []knowledgePassage, request ChatRequest) []knowledgePassage {
	if lessonOverviewMessage.MatchString(normalizeTopic(request.Message)) {
		return lessonOverviewEvidence(passages)
	}
	ordered := prioritizeReviewPassages(passages)
	return selectSectionBalanced(ordered, maxWorkingExcerpts)
}

func lessonPassagePriority(id string) int {
	kind, _, _ := strings.Cut(id, ":")
	switch kind {
	case "teaching":
		return 0
	case "lesson":
		return 1
	case "question":
		return 2
	default:
		return 3
	}
}

func prioritizeLessonPassages(passages []knowledgePassage) []knowledgePassage {
	if len(passages) <= 1 {
		return passages
	}
	ordered := make([]knowledgePassage, len(passages))
	copy(ordered, passages)
	sort.SliceStable(ordered, func(i, j int) bool {
		return lessonPassagePriority(ordered[i].ID) < lessonPassagePriority(ordered[j].ID)
	})
	return ordered
}

func passageSectionID(id string) string {
	if end := strings.LastIndexByte(id, ':'); end >= 0 {
		return id[:end]
	}
	return id
}

// Prioritize teaching excerpts (preserving contiguous chunks when they fit),
// then lesson metadata, then visible question prompts.
func lessonOverviewEvidence(passages []knowledgePassage) []knowledgePassage {
	ordered := prioritizeLessonPassages(passages)
	var teaching, rest []knowledgePassage
	for _, passage := range ordered {
		if lessonPassagePriority(passage.ID) == 0 {
			teaching = append(teaching, passage)
		} else {
			rest = append(rest, passage)
		}
	}
	overview := make([]knowledgePassage, 0, min(len(ordered), maxWorkingExcerpts))
	if len(teaching) <= maxWorkingExcerpts {
		overview = append(overview, teaching...)
	} else {
		overview = selectSectionBalanced(teaching, maxWorkingExcerpts)
	}
	if len(overview) < maxWorkingExcerpts && len(rest) > 0 {
		overview = append(overview, selectSectionBalanced(rest, maxWorkingExcerpts-len(overview))...)
	}
	return overview
}

func selectSectionBalanced(passages []knowledgePassage, limit int) []knowledgePassage {
	if limit <= 0 || len(passages) == 0 {
		return nil
	}
	selected := make([]knowledgePassage, 0, min(len(passages), limit))
	var continuations []knowledgePassage
	seen := make(map[string]bool, limit)
	for _, passage := range passages {
		section := passageSectionID(passage.ID)
		if seen[section] {
			if len(continuations) < limit {
				continuations = append(continuations, passage)
			}
			continue
		}
		seen[section] = true
		selected = append(selected, passage)
		if len(selected) == limit {
			return selected
		}
	}
	return append(selected, continuations[:min(len(continuations), limit-len(selected))]...)
}

// shortLearningTopic extracts a literal topic only from a standalone, short question.
func shortLearningTopic(request ChatRequest) string {
	if len(request.History) != 0 || (request.Context.Type != WorldMap && request.Context.Type != LessonTeaching) {
		return ""
	}
	message := strings.TrimRight(strings.TrimSpace(request.Message), "?!.")
	if strings.ContainsAny(message, "?!.;\n\r") {
		return ""
	}
	topic := normalizeTopic(message)
	for _, prefix := range []string{"when do i use ", "how do i use ", "what does ", "explain ", "khi nao dung ", "cach dung ", "giai thich "} {
		if rest, ok := strings.CutPrefix(topic, prefix); ok {
			topic = rest
			break
		}
	}
	for _, suffix := range []string{" mean", " nghia la gi", " la gi"} {
		if rest, ok := strings.CutSuffix(topic, suffix); ok {
			topic = rest
			break
		}
	}
	words := strings.Fields(topic)
	if len(words) == 0 || len(words) > 5 {
		return ""
	}
	return topic
}

func singleTopic(topic string) bool {
	if topic == "" {
		return false
	}
	for _, connector := range []string{"and", "or", "plus", "versus", "vs", "compare", "between", "va", "hoac", "voi", "so sanh", "phan biet"} {
		if containsTopic(topic, connector) {
			return false
		}
	}
	return true
}

// exactTopicEvidence trusts whole titles of approved lessons and teachings.
func exactTopicEvidence(topic string, candidates []knowledgePassage) []knowledgePassage {
	if topic == "" {
		return nil
	}
	var matches []knowledgePassage
	englishTopic := strings.ReplaceAll(topic, " va ", " and ")
	for _, passage := range candidates {
		title := normalizeTopic(passage.Title)
		kind, _, _ := strings.Cut(passage.ID, ":")
		if (kind == "lesson" || kind == "teaching") && (title == topic || title == englishTopic) {
			matches = append(matches, passage)
			if len(matches) == maxKnowledgeResults {
				break
			}
		}
	}
	return matches
}

func relevantLessonEvidence(topic string, candidates []knowledgePassage) []knowledgePassage {
	if matches := exactTopicEvidence(topic, candidates); len(matches) > 0 || topic == "" {
		return matches
	}
	// A complete multiword phrase in a lesson excerpt is stronger than fuzzy
	// keyword overlap. Leave single words and partial hits to the evidence grader.
	words := 0
	for _, word := range strings.Fields(topic) {
		if knowledgeKeyword(word) {
			words++
		}
	}
	if words < 2 {
		return nil
	}
	var matches []knowledgePassage
	for _, passage := range candidates {
		if containsTopic(normalizeTopic(passage.Text), topic) {
			matches = append(matches, passage)
			if len(matches) == maxKnowledgeResults {
				break
			}
		}
	}
	return matches
}

func retrieveKnowledge(message string, candidates []knowledgePassage) []knowledgePassage {
	query := normalizeTopic(message)
	words := strings.Fields(query)
	terms := map[string]bool{}
	phrases := map[string]int{}
	for i, word := range words {
		if knowledgeKeyword(word) {
			terms[word] = true
		}
		for size := 2; size <= 4 && i+size <= len(words); size++ {
			phrase := words[i : i+size]
			contentWords := 0
			for _, term := range phrase {
				if knowledgeKeyword(term) {
					contentWords++
				}
			}
			if contentWords >= 2 {
				phrases[strings.Join(phrase, " ")] = size
			}
		}
	}
	type match struct {
		passage knowledgePassage
		score   int
	}
	var hits []match
	for _, passage := range candidates {
		title, body := normalizeTopic(passage.Title), normalizeTopic(passage.Text)
		count, bodyCount, phraseScore := 0, 0, 0
		for term := range terms {
			inBody := containsTopic(body, term)
			if inBody || containsTopic(title, term) {
				count++
			}
			if inBody {
				bodyCount++
			}
		}
		for phrase, size := range phrases {
			if containsTopic(title, phrase) || containsTopic(body, phrase) {
				phraseScore = max(phraseScore, size)
			}
		}
		if count >= 2 || (len(terms) == 1 && count == 1) {
			hits = append(hits, match{passage, 20*phraseScore + 2*count + bodyCount})
		}
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].score != hits[j].score {
			return hits[i].score > hits[j].score
		}
		return hits[i].passage.ID < hits[j].passage.ID
	})
	passages := make([]knowledgePassage, 0, min(len(hits), maxKnowledgeResults))
	seen := make(map[string]bool, maxKnowledgeResults)
	for _, hit := range hits {
		if seen[hit.passage.ID] {
			continue
		}
		seen[hit.passage.ID] = true
		passages = append(passages, hit.passage)
		if len(passages) == maxKnowledgeResults {
			break
		}
	}
	return passages
}
