package birdie

import (
	_ "embed"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

const (
	maxKnowledgeResults = 2
	maxKnowledgeText    = 500
)

//go:embed knowledge_demo.json
var demoKnowledge []byte

var knowledgeID = regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`)

type KnowledgeSource struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type knowledgePassage struct {
	KnowledgeSource
	Text string `json:"text"`
}

type knowledgeEntry struct {
	knowledgePassage
	Topics []string `json:"topics"`
}

type knowledgeBase struct {
	entries []knowledgeEntry
}

func loadKnowledge(raw []byte) (*knowledgeBase, error) {
	var entries []knowledgeEntry
	if !utf8.Valid(raw) || decodeStrict(raw, &entries) != nil || len(entries) == 0 {
		return nil, ErrInvalidConfiguration
	}
	ids := make(map[string]bool, len(entries))
	for i := range entries {
		entry := &entries[i]
		if !knowledgeID.MatchString(entry.ID) || ids[entry.ID] ||
			!validText(entry.Title, 100) || !validText(entry.Text, maxKnowledgeText) ||
			len(entry.Topics) == 0 || checkOutboundText(entry.Title+" "+entry.Text, "") != nil {
			return nil, ErrInvalidConfiguration
		}
		ids[entry.ID] = true
		for j, topic := range entry.Topics {
			normalized := normalizeTopic(topic)
			if normalized == "" {
				return nil, ErrInvalidConfiguration
			}
			entry.Topics[j] = normalized
		}
	}
	return &knowledgeBase{entries: entries}, nil
}

func normalizeTopic(text string) string {
	decomposed := norm.NFD.String(strings.ToLower(text))
	plain := strings.Map(func(r rune) rune {
		switch {
		case unicode.Is(unicode.Mn, r):
			return -1
		case r == 'đ':
			return 'd'
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			return r
		default:
			return ' '
		}
	}, decomposed)
	return strings.Join(strings.Fields(plain), " ")
}

func (k *knowledgeBase) retrieve(message string) []knowledgePassage {
	query := normalizeTopic(message)
	padded := " " + query + " "
	type match struct {
		passage knowledgePassage
		score   int
	}
	var hits []match
	for _, entry := range k.entries {
		score := 0
		for _, topic := range entry.Topics {
			words := 1 + strings.Count(topic, " ")
			// Single-word topics only match a direct lookup. Common words such
			// as "since" otherwise match many questions outside the corpus.
			switch {
			case query == topic:
				score = max(score, 2+words)
			case words > 1 && strings.Contains(padded, " "+topic+" "):
				score = max(score, words)
			}
		}
		if score > 0 {
			hits = append(hits, match{entry.knowledgePassage, score})
		}
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].score != hits[j].score {
			return hits[i].score > hits[j].score
		}
		return hits[i].passage.ID < hits[j].passage.ID
	})
	passages := make([]knowledgePassage, 0, min(len(hits), maxKnowledgeResults))
	for _, hit := range hits[:min(len(hits), maxKnowledgeResults)] {
		passages = append(passages, hit.passage)
	}
	return passages
}
