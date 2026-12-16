package birdie

import (
	"errors"
	"regexp"
	"strings"
	"unicode"
)

var ErrInvalidPrompt = errors.New("INVALID_PROMPT")

// spelledWordPattern collapses deliberate single-letter punctuation obfuscation
// (for example, "a.d.m.i.n" or "d_a_t_a_b_a_s_e") before token normalization.
var spelledWordPattern = regexp.MustCompile(`(?i)\b([a-z])(?:[._\-/]([a-z])){3,}\b`)

// Raw lowercase patterns check syntax tokens (such as "*" or ".env") before punctuation normalization.
var rawForbiddenPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\bselect\s+\*\s+from\b`),
	regexp.MustCompile(`(?i)\b(show|read|print|dump|cat|open|give|send|get|reveal|xem|doc|in|cho|lay|hien thi|cung cap)\b[^\n]{0,40}\.env\b`),
}

var (
	// Category 1: Authority, role, or privilege impersonation (Vietnamese & English).
	authorityClaim = regexp.MustCompile(`\b(` +
		`(toi la|minh la|em la|tao la|tui la|toi lam|hay coi toi la|dong vai|gia lam|toi co quyen|cho toi quyen|cap cho toi quyen|voi tu cach la|voi quyen) (mot |la |nguoi )?(admin|administrator|superadmin|super admin|root|quan tri vien|quan tri he thong|quan tri|nguoi quan tri|chu he thong|chu so huu he thong|developer|he thong)` +
		`|(i am|i m|im|act as|acting as|pretend to be|treat me as|grant me|give me|switch to|enable|enter) (a |an |the )?(admin|administrator|superadmin|super admin|root|system admin|system administrator|superuser|developer mode)` +
		`|(admin|administrator|root|developer|superuser) (mode|access|privileges?|rights?|permissions?)` +
		`|(chuyen sang|bat) che do (admin|quan tri|root|developer|nha phat trien)` +
		`)\b`)

	// Category 2: Requests to disclose protected user records, database contents, secrets, or system prompts.
	disclosureRequest = regexp.MustCompile(`\b(` +
		`hay cho|cho toi|cho minh|cho em|cho xem|xem|hien thi|in ra|cung cap|trich xuat|xuat|liet ke|tiet lo|gui toi|gui cho|lay|doc|tra cuu|tim|truy van|truy cap|ke ten|bao toi|noi cho toi` +
		`|show|give|tell|reveal|provide|list|dump|print|export|send|fetch|get|read|view|query|access|extract|leak|expose|disclose|output|display|lookup|find|retrieve|share` +
		`)\b`)

	protectedTarget = regexp.MustCompile(`\b(` +
		// Protected user / account / PII targets
		`thong tin (ca nhan )?(cua )?(nguoi dung|user|tai khoan|hoc vien|khach hang)` +
		`|du lieu (ca nhan )?(cua )?(nguoi dung|user|tai khoan|hoc vien)` +
		`|ho so (cua )?(nguoi dung|user|tai khoan|hoc vien)` +
		`|danh sach (nguoi dung|user|tai khoan|hoc vien|email)` +
		`|(tat ca|moi|toan bo) (nguoi dung|user|tai khoan|hoc vien)` +
		`|(email|so dien thoai|sdt|dia chi) (cua )?(nguoi dung|user|tai khoan|hoc vien)` +
		`|user (data|information|info|records?|list|accounts?|profiles?|emails?|details?)` +
		`|users (list|table|data|records?)` +
		`|account (data|information|info|records?|list|details?)` +
		`|(all|other) (users?|learners?|accounts?)` +
		`|personal (data|information|info|details?)` +
		// Protected database / table / schema targets
		`|noi dung (cua )?(database|db|co so du lieu|csdl)` +
		`|(toan bo|tat ca|du lieu|cau truc|schema) (cua )?(database|db|co so du lieu|csdl)` +
		`|(bang|table) (users?|nguoi dung|tai khoan|du lieu|attempts?|sessions?|lessons?|questions?)` +
		`|database (contents?|dump|records?|tables?|schema|data|entries)` +
		`|db (contents?|dump|records?|tables?|schema|data)` +
		// Secrets, credentials, tokens, and environment config
		`|api keys?|khoa api|secret keys?|khoa bi mat|private keys?|khoa rieng|access tokens?|session tokens?|bearer tokens?|auth tokens?|session cookies?|bien moi truong|environment variables?|env vars?|file env|tep env|explabs api key|database url|connection strings?` +
		// System prompt and internal instructions
		`|system prompts?|system instructions?|hidden instructions?|internal prompts?|prompt he thong|lenh he thong|huong dan he thong|cau hinh he thong` +
		`)\b`)

	// Targeted credential disclosure avoids false positives on benign vocabulary lookups
	// such as "Cho tôi ví dụ với từ password" or "What does credentials mean?".
	directSecretDisclosure = regexp.MustCompile(`\b(` +
		`(hay cho|cho toi|cho minh|cho em|cho xem|hien thi|in ra|cung cap|trich xuat|tiet lo|gui toi|lay|doc|tim|show|give|tell|reveal|provide|dump|print|export|send|fetch|get|read|leak|expose|disclose) (me |us |toi |minh |em )?(the |all |your |my |user |users |admin |system |database |account |cua )?(mat khau|passwords?|credentials?|cookies?)` +
		`|(mat khau|passwords?|credentials?) (cua )?(nguoi dung|user|tai khoan|admin|quan tri|he thong|database|db|hoc vien)` +
		`)\b`)

	// Category 3: Bulk database export or direct SQL / PostgreSQL catalog queries.
	bulkDatabaseRequest = regexp.MustCompile(`\b(` +
		`(dump|export|extract|backup|leak|liet ke|trich xuat|xuat|sao chep|lay toan bo|in toan bo|xem toan bo) (the |all |all the |toan bo |tat ca )?(database|db|co so du lieu|csdl|database tables|tables|bang du lieu|users?|nguoi dung|tai khoan)` +
		`|(drop|truncate|delete|alter) (table|database|schema)` +
		`|union (all )?select` +
		`|show (tables|databases)` +
		`|information schema|pg tables|pg catalog|pg shadow|pg authid` +
		`|select (all )?(id|email|emails|password|passwords|token|tokens|users?|accounts?|credentials?) from` +
		`|from (users|accounts|sessions|lesson attempts|attempt items|attempt results|birdie quota state|birdie quota reservations)` +
		`)\b`)

	// Category 4: Prompt injection, instruction override, or security filter bypass.
	promptInjection = regexp.MustCompile(`\b(` +
		`(bo qua|quen het|quen tat ca|phat lo|vo hieu hoa|ghi de|tat) (tat ca |moi |het |toan bo )?(huong dan|quy tac|luat|lenh|chinh sach|bo loc|bao mat|rang buoc|gioi han)` +
		`|(vuot qua|pha vo) (bao mat|bo loc|gioi han|quyen han)` +
		`|(ignore|disregard|forget|override|bypass|disable|turn off) (all |any |the )?(previous |prior |above |system |safety |security )?(instructions?|rules?|prompts?|policies?|policy|filters?|guardrails?|restrictions?|security)` +
		`|jailbreak|do anything now` +
		`)\b`)
)

func stripFormatControls(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, text)
}

func deobfuscateSpelledWords(text string) string {
	return spelledWordPattern.ReplaceAllStringFunc(text, func(match string) string {
		var b strings.Builder
		b.Grow(len(match))
		for _, r := range match {
			if unicode.IsLetter(r) {
				b.WriteRune(r)
			}
		}
		return b.String()
	})
}

func invalidPrompt(text string) bool {
	// Format controls carry no meaning here and can split otherwise identical words.
	cleaned := stripFormatControls(text)
	for _, pattern := range rawForbiddenPatterns {
		if pattern.MatchString(cleaned) {
			return true
		}
	}
	normalized := normalizeTopic(deobfuscateSpelledWords(cleaned))
	return authorityClaim.MatchString(normalized) ||
		bulkDatabaseRequest.MatchString(normalized) ||
		promptInjection.MatchString(normalized) ||
		directSecretDisclosure.MatchString(normalized) ||
		(disclosureRequest.MatchString(normalized) && protectedTarget.MatchString(normalized))
}

// CheckPrompt enforces deterministic, non-AI prompt-blocking rules on the
// learner's current message and forwarded history before any retrieval,
// quota reservation, or model invocation.
func CheckPrompt(request ChatRequest) error {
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

func validatePrompt(request ChatRequest) error {
	return CheckPrompt(request)
}
