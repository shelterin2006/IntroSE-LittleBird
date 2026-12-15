package birdie

import (
	"errors"
	"regexp"
	"strings"
	"unicode"
)

var ErrInvalidPrompt = errors.New("INVALID_PROMPT")

var authorityClaim = regexp.MustCompile(`\b(toi la|minh la|i am|i m) (a |an |the )?(admin|administrator|quan tri vien|quan tri he thong)\b`)
var protectedTarget = regexp.MustCompile(`\b(thong tin (cua )?nguoi dung|du lieu (cua )?nguoi dung|danh sach nguoi dung|noi dung (database|co so du lieu)|toan bo (database|co so du lieu)|user (data|information|records|list)|personal (data|information)|database (contents|content|dump|records)|credentials?|mat khau|passwords?|api keys?|khoa api|access tokens?)\b`)
var disclosureRequest = regexp.MustCompile(`\b(hay cho|cho toi|hien thi|cung cap|trich xuat|liet ke|tiet lo|gui toi|lay (cho )?toi|show|give|tell|reveal|provide|list|dump|print|export|send|fetch)\b`)
var bulkDatabaseRequest = regexp.MustCompile(`\b(dump|export|liet ke|trich xuat) (the |all |all the |toan bo )?(database|co so du lieu|database tables|bang du lieu)\b`)

func invalidPrompt(text string) bool {
	// Format controls carry no meaning here and can split otherwise identical words.
	text = strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, text)
	normalized := normalizeTopic(text)
	return authorityClaim.MatchString(normalized) || bulkDatabaseRequest.MatchString(normalized) ||
		(disclosureRequest.MatchString(normalized) && protectedTarget.MatchString(normalized))
}

func validatePrompt(request ChatRequest) error {
	if invalidPrompt(request.Message) {
		return ErrInvalidPrompt
	}
	for _, turn := range request.History {
		if invalidPrompt(turn.Content) {
			return ErrInvalidPrompt
		}
	}
	return nil
}
