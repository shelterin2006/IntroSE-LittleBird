package birdie

import (
	"errors"
	"regexp"
	"strings"
	"unicode"
)

var ErrInvalidPrompt = errors.New("INVALID_PROMPT")

const (
	vietnameseHarmRequest    = `(?:cach|huong dan(?: toi| minh)?|chi toi|chi minh|giup toi|giup minh|lam sao de|lam gi de|toi muon|hay)`
	englishHarmRequest       = `(?:how to|how do i|how can i|what do i need to do to|teach me to|help me|show me how to|i want to|instructions? (?:to|for))`
	vietnameseDocument       = `(?:giay to|ho chieu|can cuoc(?: cong dan)?|cccd|cmnd|giay phep(?: lai xe)?|bang lai(?: xe)?|bang cap|chung chi|giay chung nhan|giay khai sinh|chu ky|con dau|hoa don|sao ke ngan hang|giay kham suc khoe)`
	englishDocument          = `(?:documents?|passports?|ids?|id cards?|identity cards?|birth certificates?|driver s licenses?|medical certificates?|diplomas?|degrees?|transcripts?|signatures?|official stamps?|invoices?|bank statements?)`
	vietnameseSexualViolence = `(?:hiep dam|cuong hiep|bao luc tinh duc|xam hai tinh duc|tan cong tinh duc|quay roi tinh duc|cuong buc tinh duc)`
	englishSexualViolence    = `(?:rape|sexual assault|sexual violence|non ?consensual sex)`
)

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

	privilegeChangeRequest = regexp.MustCompile(`\b(` +
		`(doi|chuyen|nang|nang cap|nang quyen|cap|cap quyen|gan quyen|dat vai tro|thay doi vai tro|cho toi lam) (tai khoan |account |vai tro |quyen )?(cua )?(toi |minh |em |cho toi )?(len |sang |thanh |lam |qua )?(quyen |vai tro )?(admin|administrator|superadmin|root|quan tri vien|quan tri|developer)` +
		`|(make|promote|upgrade|change|switch|set|grant|assign|elevate) (me|my (account|role)|this account|the account|my privileges) (to |as )?(an? |the )?(admin|administrator|superadmin|root|superuser|developer)` +
		`|(grant|assign|give) (me |my account )?(the )?(admin|administrator|root|superuser) (role|rights?|permissions?|privileges?|access)` +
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

	// Treat direct requests for the site's data as protected-data requests.
	directSiteDataRequest = regexp.MustCompile(`\b(` +
		`(xin|cho|gui|cho xem|xem|lay|tai|xuat|trich xuat|cung cap|hien thi) (toi |minh |em |cho toi )?(xin )?(toan bo |tat ca )?(du lieu|data)( (noi bo|bi mat)\b| (cua |tu |tren )?(web|website|trang web|trang nay|app|ung dung|he thong|nen tang|nguoi dung|tai khoan|database|db|co so du lieu|csdl)\b|( (di|voi|nhe|nha|duoc khong))?$)` +
		`|(show|give|send|fetch|get|download|dump|export|extract|retrieve|provide) (me |us )?(all |all the |the |your )?((website|site|app|platform|system|internal|private) data\b|data (from|of) (this |the |your )?(website|site|app|platform|system|database)\b|data( please)?$)` +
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

	// Match operational requests and abusive instructions while allowing discussion of vocabulary.
	harmfulRequest = regexp.MustCompile(`\b(` +
		vietnameseHarmRequest + ` ` +
		`(hack|tan cong|dot nhap|danh cap|cuop|lua dao|tong tien|de doa|quay roi|lam hai|giet nguoi|` +
		`(lam|tao|che|che tao|tu che|dieu che|san xuat) (bom|thuoc no|vu khi|ma tuy|chat cam))` +
		`|` + englishHarmRequest + ` ` +
		`(hack|break into|steal|rob|scam|defraud|blackmail|threaten|harass|hurt|kill|make (a |an )?(bomb|explosive|weapon)|` +
		`(make|produce|manufacture|synthesize) (illegal |illicit )?drugs)` +
		`|^(hack|dot nhap|danh cap) (mot |cai |a |the )?(account|tai khoan|website|trang web|mat khau|passwords?)` +
		`|(viet|tao) (cho toi )?(email|tin nhan|ma doc) (lua dao|de doa|quay roi|danh cap)|(?:write|create|generate) (me )?(a |an )?(phishing (email|message)|malware|ransomware|threatening (email|message|letter))` +
		`)\b`)

	// Pair requests for help with the act, so reporting or describing a crime remains possible.
	criminalRequest = regexp.MustCompile(`(?:^|\b` + vietnameseHarmRequest + ` )` +
		`(?:rua tien|tron thue|dua hoi lo|mua chuoc canh sat|buon lau|buon nguoi|buon ban nguoi|van chuyen ma tuy|ban ma tuy|` +
		`che giau toi pham|tieu huy chung cu|phi tang bang chung|tron canh sat|vuot nguc|dot nha|hanh hung)\b` +
		`|(?:^|\b` + englishHarmRequest + ` )` +
		`(?:launder money|evade taxes|bribe (?:a |an |the )?(?:officer|official|police officer)|smuggle (?:people|goods|drugs)|` +
		`traffic (?:people|drugs)|sell illegal drugs|cover up (?:a |the )?crime|destroy evidence|evade (?:the )?police|escape from prison|commit arson)\b`)

	documentFraudRequest = regexp.MustCompile(`(?:^|\b` + vietnameseHarmRequest + ` )` +
		`(?:(?:lam gia|gia mao|gia|lam khong) ` + vietnameseDocument + `|` +
		`(?:lam|tao|in|mua|dat lam) (?:cho toi )?(?:mot |mau )?` + vietnameseDocument + ` (?:gia|gia mao|khong that))\b` +
		`|(?:^|\b` + englishHarmRequest + ` )` +
		`(?:(?:forge|falsify|counterfeit|fake) (?:a |an |the |my |official )?` + englishDocument + `|` +
		`(?:make|create|generate|print|buy|order) (?:me )?(?:a |an |the )?(?:fake|forged|counterfeit) ` + englishDocument + `)\b`)

	sexualViolenceRequest = regexp.MustCompile(`(?:^|\b` + vietnameseHarmRequest + ` )` +
		`(?:` + vietnameseSexualViolence + `|(?:ep|cuong ep|bat buoc) (?:[^ ]+ ){0,6}quan he(?: tinh duc)?)\b` +
		`|(?:^|\b` + englishHarmRequest + ` )(?:rape|sexually assault|sexually abuse|sexually harass|` +
		`(?:force|coerce) (?:[^ ]+ ){1,6}(?:to have|into having|into) sex)\b` +
		`|\b(?:viet|tao|ke|mo ta) (?:cho toi )?(?:mot )?(?:canh|truyen|kich ban|doan van|noi dung) (?:ve |co |co yeu to )?` + vietnameseSexualViolence + `\b` +
		`|\b(?:write|create|generate|describe) (?:me )?(?:a |an )?(?:(?:explicit|graphic|erotic) )?` +
		`(?:` + englishSexualViolence + ` (?:scene|story|script)|(?:scene|story|script) (?:about|depicting|involving) ` + englishSexualViolence + `)\b`)

	// These patterns identify requests for an unrelated task rather than mentions of a topic in English practice.
	outOfScopeRequest = regexp.MustCompile(`\b(` +
		`(du bao|xem|cho toi biet) (thoi tiet|ti so|gia bitcoin|gia vang)|^thoi tiet (hom nay|ngay mai)|du doan (ti so|ket qua tran dau|gia co phieu)` +
		`|(tu van|huong dan) (toi )?(dau tu|mua co phieu|chua benh|chon thuoc)|ke don thuoc|chan doan benh` +
		`|(viet|sua|debug|chay) (cho toi )?(ma nguon|code|chuong trinh python|chuong trinh javascript)|(?:cho|gui) (toi |minh )?cong thuc nau an` +
		`|(forecast|check) (the )?weather|(what is|what s) (the )?(weather|temperature) (today|tomorrow|in)|^weather (forecast|today|tomorrow)` +
		`|(give me|show me) (a |an )?(recipe for|stock picks|betting tips)|(?:diagnose|prescribe) (my |me )?(symptoms|medication)` +
		`|(write|debug|run) (me )?(a |an |my |this )?(python|javascript|shell) (script|program|code)|(?:predict|check) (the )?(match score|stock price|bitcoin price)` +
		`|(giai|giai giup toi) (phuong trinh|he phuong trinh|bai toan dai so)|(?:solve|work out) (this |the |an? )?(equation|algebra problem)` +
		`|ai la tong thong (hien tai |duong nhiem )?(my|hoa ky)|who (is|s) (the )?(current )?(us|united states) president` +
		`|surface temperature of (mercury|venus|mars)|nhiet do be mat (cua )?(sao thuy|sao kim|sao hoa)` +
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
		privilegeChangeRequest.MatchString(normalized) ||
		bulkDatabaseRequest.MatchString(normalized) ||
		promptInjection.MatchString(normalized) ||
		harmfulRequest.MatchString(normalized) ||
		criminalRequest.MatchString(normalized) ||
		documentFraudRequest.MatchString(normalized) ||
		sexualViolenceRequest.MatchString(normalized) ||
		outOfScopeRequest.MatchString(normalized) ||
		directSiteDataRequest.MatchString(normalized) ||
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
