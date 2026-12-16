package birdie

import (
	"fmt"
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
		return utf8.RuneCountInString(word) > 1
	}
}

func containsTopic(normalized, topic string) bool {
	return strings.Contains(" "+normalized+" ", " "+topic+" ")
}

// shortLearningTopic extracts a literal topic only from a standalone, short question.
func shortLearningTopic(request ChatRequest) string {
	if len(request.History) != 0 || !allowsDirectLLM(request.Context.Type) {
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

// exactTopicEvidence only trusts whole approved teaching titles on the shorter path.
func exactTopicEvidence(topic string, candidates []knowledgePassage) []knowledgePassage {
	if topic == "" {
		return nil
	}
	var matches []knowledgePassage
	for _, passage := range candidates {
		if strings.HasPrefix(passage.ID, "teaching:") && normalizeTopic(passage.Title) == topic {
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
