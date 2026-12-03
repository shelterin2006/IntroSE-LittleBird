package vocabulary

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"littlebird/database"
	"littlebird/server/shared/auth"
	"littlebird/server/shared/db"
	"littlebird/server/shared/httpx"
)

type memoryVocabEntry struct {
	ID             string
	Word           string
	NormalizedWord string
	PartOfSpeech   string
	SenseKey       string
	MeaningVi      string
	DefinitionEn   string
	IPA            string
	ExampleEn      string
	ExampleVi      string
}

type memoryLearnerCard struct {
	UserID         string
	VocabularyID   string
	MeaningVi      string
	DefinitionEn   string
	IPA            string
	ExampleEn      string
	ExampleVi      string
	Note           string
	State          string
	EaseFactor     float64
	IntervalDays   int
	Repetitions    int
	Lapses         int
	DueAt          time.Time
	LastReviewedAt *time.Time
	SavedAt        time.Time
	DeletedAt      *time.Time
	Context        *VocabularyContext
}

type memoryStore struct {
	mu                sync.Mutex
	seq               int
	entries           map[string]memoryVocabEntry  // id -> entry
	bySense           map[string]string            // normalized|pos|sense -> id
	cards             map[string]memoryLearnerCard // userID|vocabID -> card
	reviewEvents      map[string]ReviewEvent       // eventID -> event
	reviewEventOwner  map[string]string            // eventID -> userID
	restrictedAttempt map[string]string            // attemptID -> kind ('diagnostic', 'zone_trial', 'mock_full', etc.)
	restrictedLesson  map[string]string            // formID -> kind
	restrictedQ       map[string]string            // questionID -> kind
	now               func() time.Time
}

func newMemoryStore() *memoryStore {
	base := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	step := 0
	return &memoryStore{
		entries:           map[string]memoryVocabEntry{},
		bySense:           map[string]string{},
		cards:             map[string]memoryLearnerCard{},
		reviewEvents:      map[string]ReviewEvent{},
		reviewEventOwner:  map[string]string{},
		restrictedAttempt: map[string]string{},
		restrictedLesson:  map[string]string{},
		restrictedQ:       map[string]string{},
		now: func() time.Time {
			step++
			return base.Add(time.Duration(step) * time.Second)
		},
	}
}

func (m *memoryStore) nextUUID() string {
	m.seq++
	return fmt.Sprintf("10000000-0000-4000-8000-%012d", m.seq)
}

func (m *memoryStore) buildItemLocked(card memoryLearnerCard) VocabularyItem {
	entry := m.entries[card.VocabularyID]
	item := VocabularyItem{
		VocabularyID:   entry.ID,
		Word:           entry.Word,
		NormalizedWord: entry.NormalizedWord,
		PartOfSpeech:   entry.PartOfSpeech,
		SenseKey:       entry.SenseKey,
		MeaningVi:      card.MeaningVi,
		DefinitionEn:   card.DefinitionEn,
		IPA:            card.IPA,
		ExampleEn:      card.ExampleEn,
		ExampleVi:      card.ExampleVi,
		Note:           card.Note,
		State:          card.State,
		SavedAt:        card.SavedAt,
	}
	if card.Context != nil {
		ctxCopy := *card.Context
		item.Context = &ctxCopy
	}
	return item
}

func (m *memoryStore) Save(_ context.Context, userID string, input normalizedSaveInput) (VocabularyItem, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if input.Context != nil {
		if input.Context.AttemptID != nil {
			if _, restricted := m.restrictedAttempt[*input.Context.AttemptID]; restricted {
				return VocabularyItem{}, ErrRestrictedContext
			}
		}
		if input.Context.LessonID != nil {
			if _, restricted := m.restrictedLesson[*input.Context.LessonID]; restricted {
				return VocabularyItem{}, ErrRestrictedContext
			}
		}
		if input.Context.QuestionID != nil && input.Context.LessonID == nil {
			if _, restricted := m.restrictedQ[*input.Context.QuestionID]; restricted {
				return VocabularyItem{}, ErrRestrictedContext
			}
		}
	}

	sense := input.NormalizedWord + "|" + input.PartOfSpeech + "|" + input.SenseKey
	vocabID, ok := m.bySense[sense]
	if !ok {
		vocabID = m.nextUUID()
		m.entries[vocabID] = memoryVocabEntry{
			ID:             vocabID,
			Word:           input.Word,
			NormalizedWord: input.NormalizedWord,
			PartOfSpeech:   input.PartOfSpeech,
			SenseKey:       input.SenseKey,
		}
		m.bySense[sense] = vocabID
	}

	cardKey := userID + "|" + vocabID
	if existing, exists := m.cards[cardKey]; exists && existing.DeletedAt == nil {
		return VocabularyItem{}, &AlreadySavedError{Existing: m.buildItemLocked(existing)}
	}

	var savedCtx *VocabularyContext
	if input.Context != nil {
		savedCtx = &VocabularyContext{
			ID:          vocabID,
			LessonID:    input.Context.LessonID,
			QuestionID:  input.Context.QuestionID,
			TeachingID:  input.Context.TeachingID,
			SourceType:  input.Context.SourceType,
			ContextText: input.Context.ContextText,
			LessonTitle: input.Context.LessonTitle,
			ToeicPart:   input.Context.ToeicPart,
			CreatedAt:   m.now(),
		}
	}

	card := memoryLearnerCard{
		UserID:       userID,
		VocabularyID: vocabID,
		MeaningVi:    input.MeaningVi,
		DefinitionEn: input.DefinitionEn,
		IPA:          input.IPA,
		ExampleEn:    input.ExampleEn,
		ExampleVi:    input.ExampleVi,
		Note:         input.Note,
		State:        "new",
		SavedAt:      m.now(),
		DeletedAt:    nil,
		Context:      savedCtx,
	}
	m.cards[cardKey] = card

	return m.buildItemLocked(card), nil
}

func (m *memoryStore) List(_ context.Context, userID string, filter ListFilter) ([]VocabularyItem, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	queryLower := strings.ToLower(filter.Query)
	items := make([]VocabularyItem, 0)
	for _, card := range m.cards {
		if card.UserID != userID || card.DeletedAt != nil {
			continue
		}
		item := m.buildItemLocked(card)
		if filter.LessonID != "" {
			if card.Context == nil || card.Context.LessonID == nil || *card.Context.LessonID != filter.LessonID {
				continue
			}
		}
		if queryLower != "" {
			haystack := strings.ToLower(item.Word + " " + item.NormalizedWord + " " + item.MeaningVi + " " + item.Note)
			if !strings.Contains(haystack, queryLower) {
				continue
			}
		}
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool {
		if !items[i].SavedAt.Equal(items[j].SavedAt) {
			return items[i].SavedAt.After(items[j].SavedAt)
		}
		return items[i].NormalizedWord < items[j].NormalizedWord
	})
	return items, nil
}

func (m *memoryStore) GetByID(_ context.Context, userID, vocabularyID string) (VocabularyItem, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	card, ok := m.cards[userID+"|"+vocabularyID]
	if !ok || card.DeletedAt != nil {
		return VocabularyItem{}, ErrNotFound
	}
	return m.buildItemLocked(card), nil
}

func (m *memoryStore) Delete(_ context.Context, userID, vocabularyID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	key := userID + "|" + vocabularyID
	card, ok := m.cards[key]
	if !ok || card.DeletedAt != nil {
		return ErrNotFound
	}
	now := m.now()
	card.DeletedAt = &now
	m.cards[key] = card
	return nil
}

func newTestRouter(store Store) http.Handler {
	r := chi.NewRouter()
	r.Use(httpx.RequestID)
	r.Route("/api/v1", func(api chi.Router) {
		NewHandlerWithStore(store).Register(api)
	})
	return r
}

func doRequest(router http.Handler, principal *auth.Principal, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if principal != nil {
		req = req.WithContext(auth.WithPrincipal(req.Context(), *principal))
	}
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	return res
}

func TestNormalizeWordAndValidateSaveInput(t *testing.T) {
	if got := NormalizeWord("  Invoice \t\n"); got != "invoice" {
		t.Fatalf("NormalizeWord = %q, want %q", got, "invoice")
	}

	valid := SaveVocabularyInput{
		Word:         "  Reimburse ",
		PartOfSpeech: "Verb",
		MeaningVi:    "hoàn tiền",
		Note:         "Hay gặp trong email Part 7",
		Context: &VocabularyContextInput{
			LessonID:    "00000000-0000-4000-8000-000000000010",
			SourceType:  "lesson",
			ContextText: "The company will reimburse travel expenses.",
			LessonTitle: "Expense Policy",
			ToeicPart:   7,
		},
	}
	if fields := ValidateSaveInput(valid); fields != nil {
		t.Fatalf("valid input rejected: %+v", fields)
	}

	invalid := SaveVocabularyInput{
		Word:         "   ",
		PartOfSpeech: "",
		MeaningVi:    " ",
		Context: &VocabularyContextInput{
			LessonID:    "not-a-uuid",
			SourceType:  "mock",
			ContextText: " ",
			LessonTitle: "",
			ToeicPart:   9,
		},
	}
	fields := ValidateSaveInput(invalid)
	for _, key := range []string{"word", "partOfSpeech", "meaningVi", "context.lessonId", "context.sourceType", "context.contextText", "context.lessonTitle", "context.toeicPart"} {
		if fields[key] == "" {
			t.Fatalf("expected validation error for %s, got %+v", key, fields)
		}
	}
}

func TestVocabularyHandlersSaveDeduplicateListDetailDeleteAndOwnership(t *testing.T) {
	store := newMemoryStore()
	router := newTestRouter(store)

	learnerA := &auth.Principal{UserID: "00000000-0000-4000-8000-0000000000a1", Role: auth.RoleLearner}
	learnerB := &auth.Principal{UserID: "00000000-0000-4000-8000-0000000000b2", Role: auth.RoleLearner}
	admin := &auth.Principal{UserID: "00000000-0000-4000-8000-0000000000ff", Role: auth.RoleAdmin}
	lessonID := "20000000-0000-4000-8000-000000000001"

	// 1. Unauthenticated and non-learner access denied.
	if res := doRequest(router, nil, http.MethodGet, "/api/v1/vocabulary", ""); res.Code != http.StatusUnauthorized {
		t.Fatalf("guest GET status = %d, want 401", res.Code)
	}
	if res := doRequest(router, nil, http.MethodPost, "/api/v1/vocabulary", `{}`); res.Code != http.StatusUnauthorized {
		t.Fatalf("guest POST status = %d, want 401", res.Code)
	}
	if res := doRequest(router, admin, http.MethodGet, "/api/v1/vocabulary", ""); res.Code != http.StatusForbidden {
		t.Fatalf("admin GET status = %d, want 403", res.Code)
	}

	// 2. Client-supplied userId in payload is rejected and never accepted for ownership.
	spoofPayload := `{"userId":"00000000-0000-4000-8000-0000000000b2","word":"invoice","partOfSpeech":"noun","meaningVi":"hóa đơn"}`
	if res := doRequest(router, learnerA, http.MethodPost, "/api/v1/vocabulary", spoofPayload); res.Code != http.StatusUnprocessableEntity {
		t.Fatalf("spoofed userId status = %d, want 422 (%s)", res.Code, res.Body.String())
	}

	// 3. Learner A saves a word with lesson context and Vietnamese meaning/note.
	saveBody := `{
		"word": "Invoice",
		"partOfSpeech": "noun",
		"meaningVi": "hóa đơn",
		"ipa": "/ˈɪn.vɔɪs/",
		"note": "Thường đi với payment due",
		"context": {
			"lessonId": "` + lessonID + `",
			"sourceType": "lesson",
			"contextText": "Please review the attached invoice before Friday.",
			"lessonTitle": "Office Billing & Orders",
			"toeicPart": 7
		}
	}`
	saveRes := doRequest(router, learnerA, http.MethodPost, "/api/v1/vocabulary", saveBody)
	if saveRes.Code != http.StatusCreated {
		t.Fatalf("save status = %d, want 201 (%s)", saveRes.Code, saveRes.Body.String())
	}
	var savedEnvelope struct {
		Data VocabularyItem `json:"data"`
	}
	if err := json.Unmarshal(saveRes.Body.Bytes(), &savedEnvelope); err != nil {
		t.Fatalf("decode save response: %v", err)
	}
	vocabID := savedEnvelope.Data.VocabularyID
	if vocabID == "" || savedEnvelope.Data.NormalizedWord != "invoice" || savedEnvelope.Data.Context == nil || savedEnvelope.Data.Context.LessonTitle != "Office Billing & Orders" {
		t.Fatalf("unexpected saved item: %+v", savedEnvelope.Data)
	}

	// 4. Case/whitespace duplicate returns 409 Conflict with existing entry info.
	dupBody := `{"word":"  INVOICE  ","partOfSpeech":" NOUN ","meaningVi":"hóa đơn thanh toán"}`
	dupRes := doRequest(router, learnerA, http.MethodPost, "/api/v1/vocabulary", dupBody)
	if dupRes.Code != http.StatusConflict {
		t.Fatalf("duplicate status = %d, want 409 (%s)", dupRes.Code, dupRes.Body.String())
	}
	var errEnvelope struct {
		Error struct {
			Code   string            `json:"code"`
			Fields map[string]string `json:"fields"`
		} `json:"error"`
	}
	if err := json.Unmarshal(dupRes.Body.Bytes(), &errEnvelope); err != nil {
		t.Fatalf("decode duplicate error: %v", err)
	}
	if errEnvelope.Error.Code != "VOCABULARY_ALREADY_SAVED" || errEnvelope.Error.Fields["vocabularyId"] != vocabID {
		t.Fatalf("unexpected duplicate error body: %+v", errEnvelope)
	}

	// 5. Cross-user ownership: Learner B sees an empty list, 404 on detail, 404 on delete.
	listB := doRequest(router, learnerB, http.MethodGet, "/api/v1/vocabulary", "")
	if listB.Code != http.StatusOK {
		t.Fatalf("learner B list status = %d, want 200", listB.Code)
	}
	var listEnvelope struct {
		Data VocabularyListResponse `json:"data"`
	}
	if err := json.Unmarshal(listB.Body.Bytes(), &listEnvelope); err != nil {
		t.Fatalf("decode list B: %v", err)
	}
	if len(listEnvelope.Data.Items) != 0 {
		t.Fatalf("learner B saw %d items, want 0", len(listEnvelope.Data.Items))
	}
	if res := doRequest(router, learnerB, http.MethodGet, "/api/v1/vocabulary/"+vocabID, ""); res.Code != http.StatusNotFound {
		t.Fatalf("learner B detail status = %d, want 404", res.Code)
	}
	if res := doRequest(router, learnerB, http.MethodDelete, "/api/v1/vocabulary/"+vocabID, ""); res.Code != http.StatusNotFound {
		t.Fatalf("learner B delete status = %d, want 404", res.Code)
	}

	// 6. Learner B can independently save the same word with their own note.
	saveB := doRequest(router, learnerB, http.MethodPost, "/api/v1/vocabulary", `{"word":"invoice","partOfSpeech":"noun","meaningVi":"hóa đơn","note":"Note riêng của B"}`)
	if saveB.Code != http.StatusCreated {
		t.Fatalf("learner B save status = %d, want 201 (%s)", saveB.Code, saveB.Body.String())
	}

	// 7. Learner A list with ?lesson_id= and ?q= and detail check.
	listA := doRequest(router, learnerA, http.MethodGet, "/api/v1/vocabulary?lesson_id="+lessonID+"&q=h%C3%B3a", "")
	if listA.Code != http.StatusOK {
		t.Fatalf("learner A filtered list status = %d, want 200 (%s)", listA.Code, listA.Body.String())
	}
	if err := json.Unmarshal(listA.Body.Bytes(), &listEnvelope); err != nil {
		t.Fatalf("decode list A: %v", err)
	}
	if len(listEnvelope.Data.Items) != 1 || listEnvelope.Data.Items[0].VocabularyID != vocabID || listEnvelope.Data.Items[0].Note != "Thường đi với payment due" {
		t.Fatalf("unexpected filtered list A: %+v", listEnvelope.Data.Items)
	}

	detailA := doRequest(router, learnerA, http.MethodGet, "/api/v1/vocabulary/"+vocabID, "")
	if detailA.Code != http.StatusOK {
		t.Fatalf("learner A detail status = %d, want 200", detailA.Code)
	}

	// 8. Learner A deletes their entry; subsequent detail/delete returns 404 while Learner B keeps theirs.
	delA := doRequest(router, learnerA, http.MethodDelete, "/api/v1/vocabulary/"+vocabID, "")
	if delA.Code != http.StatusNoContent {
		t.Fatalf("learner A delete status = %d, want 204", delA.Code)
	}
	if res := doRequest(router, learnerA, http.MethodGet, "/api/v1/vocabulary/"+vocabID, ""); res.Code != http.StatusNotFound {
		t.Fatalf("deleted detail status = %d, want 404", res.Code)
	}
	if res := doRequest(router, learnerA, http.MethodDelete, "/api/v1/vocabulary/"+vocabID, ""); res.Code != http.StatusNotFound {
		t.Fatalf("double delete status = %d, want 404", res.Code)
	}
	if res := doRequest(router, learnerB, http.MethodGet, "/api/v1/vocabulary/"+vocabID, ""); res.Code != http.StatusOK {
		t.Fatalf("learner B entry should remain intact, got %d", res.Code)
	}
}

func TestPostgresVocabularyPersistenceAndOwnership(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	var suffix [8]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		t.Fatal(err)
	}
	schema := "vocab_test_" + hex.EncodeToString(suffix[:])
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = admin.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE")
		_ = admin.Close(ctx)
	})

	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	if _, err := db.ApplyMigrations(ctx, pool, database.Migrations, "migrations"); err != nil {
		t.Fatal(err)
	}

	userA := "00000000-0000-4000-8000-0000000000a1"
	userB := "00000000-0000-4000-8000-0000000000b2"
	for _, u := range []struct{ id, email string }{{userA, "a@test.local"}, {userB, "b@test.local"}} {
		if _, err := pool.Exec(ctx, `INSERT INTO users (id, email, password_hash, role, status) VALUES ($1, $2, 'hash', 'learner', 'active')`, u.id, u.email); err != nil {
			t.Fatal(err)
		}
	}
	lessonID := "20000000-0000-4000-8000-000000000007"
	otherLessonID := "20000000-0000-4000-8000-000000000099"
	if _, err := pool.Exec(ctx, `
		INSERT INTO lessons (id, slug, title, description, toeic_part, skill, status, created_by)
		VALUES ($1, 'business-travel-part7', 'Business Travel', 'Part 7 travel emails', 7, 'reading', 'published', $2)`,
		lessonID, userA); err != nil {
		t.Fatal(err)
	}

	router := chi.NewRouter()
	router.Use(httpx.RequestID)
	router.Route("/api/v1", func(api chi.Router) {
		NewHandler(pool).Register(api)
	})

	pA := &auth.Principal{UserID: userA, Role: auth.RoleLearner}
	pB := &auth.Principal{UserID: userB, Role: auth.RoleLearner}

	res := doRequest(router, pA, http.MethodPost, "/api/v1/vocabulary", `{
		"word": "Itinerary",
		"partOfSpeech": "noun",
		"meaningVi": "lịch trình chuyến đi",
		"note": "Part 7 travel emails",
		"context": {
			"lessonId": "`+lessonID+`",
			"sourceType": "lesson",
			"contextText": "Your updated itinerary is attached.",
			"lessonTitle": "Business Travel",
			"toeicPart": 7
		}
	}`)
	if res.Code != http.StatusCreated {
		t.Fatalf("pg save status = %d, want 201 (%s)", res.Code, res.Body.String())
	}
	var saved struct {
		Data VocabularyItem `json:"data"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &saved); err != nil {
		t.Fatal(err)
	}
	if saved.Data.State != "new" {
		t.Fatalf("expected SRS default state=new, got %q", saved.Data.State)
	}

	// Duplicate with different casing/whitespace -> 409
	dup := doRequest(router, pA, http.MethodPost, "/api/v1/vocabulary", `{"word":"  itinerary ","partOfSpeech":"noun","meaningVi":"lịch trình"}`)
	if dup.Code != http.StatusConflict {
		t.Fatalf("pg duplicate status = %d, want 409 (%s)", dup.Code, dup.Body.String())
	}

	// Owner list unfiltered, ?q=, and ?lesson_id= against live PostgreSQL
	decodeList := func(rec *httptest.ResponseRecorder, label string) []VocabularyItem {
		t.Helper()
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d, want 200 (%s)", label, rec.Code, rec.Body.String())
		}
		var env struct {
			Data VocabularyListResponse `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
			t.Fatalf("decode %s: %v", label, err)
		}
		return env.Data.Items
	}
	if items := decodeList(doRequest(router, pA, http.MethodGet, "/api/v1/vocabulary", ""), "pg list unfiltered"); len(items) != 1 || items[0].VocabularyID != saved.Data.VocabularyID {
		t.Fatalf("pg list unfiltered = %+v, want 1 saved item", items)
	}
	if items := decodeList(doRequest(router, pA, http.MethodGet, "/api/v1/vocabulary?q=travel", ""), "pg list ?q=travel"); len(items) != 1 {
		t.Fatalf("pg list ?q=travel = %+v, want 1 item", items)
	}
	if items := decodeList(doRequest(router, pA, http.MethodGet, "/api/v1/vocabulary?q=nomatch", ""), "pg list ?q=nomatch"); len(items) != 0 {
		t.Fatalf("pg list ?q=nomatch = %+v, want 0 items", items)
	}
	if items := decodeList(doRequest(router, pA, http.MethodGet, "/api/v1/vocabulary?lesson_id="+lessonID, ""), "pg list ?lesson_id=match"); len(items) != 1 || items[0].Context == nil || items[0].Context.LessonTitle != "Business Travel" {
		t.Fatalf("pg list ?lesson_id=match = %+v, want 1 item with context", items)
	}
	if items := decodeList(doRequest(router, pA, http.MethodGet, "/api/v1/vocabulary?lesson_id="+otherLessonID, ""), "pg list ?lesson_id=other"); len(items) != 0 {
		t.Fatalf("pg list ?lesson_id=other = %+v, want 0 items", items)
	}

	// Owner detail 200 OK & cross-user detail 404
	detailOK := doRequest(router, pA, http.MethodGet, "/api/v1/vocabulary/"+saved.Data.VocabularyID, "")
	if detailOK.Code != http.StatusOK {
		t.Fatalf("pg owner detail = %d, want 200 (%s)", detailOK.Code, detailOK.Body.String())
	}
	var detailEnv struct {
		Data VocabularyItem `json:"data"`
	}
	if err := json.Unmarshal(detailOK.Body.Bytes(), &detailEnv); err != nil {
		t.Fatal(err)
	}
	if detailEnv.Data.Note != "Part 7 travel emails" || detailEnv.Data.Context == nil || detailEnv.Data.Context.ContextText != "Your updated itinerary is attached." {
		t.Fatalf("pg owner detail mismatch: %+v", detailEnv.Data)
	}
	if crossDetail := doRequest(router, pB, http.MethodGet, "/api/v1/vocabulary/"+saved.Data.VocabularyID, ""); crossDetail.Code != http.StatusNotFound {
		t.Fatalf("pg cross-user detail = %d, want 404", crossDetail.Code)
	}

	// Cross-user delete -> 404
	if cross := doRequest(router, pB, http.MethodDelete, "/api/v1/vocabulary/"+saved.Data.VocabularyID, ""); cross.Code != http.StatusNotFound {
		t.Fatalf("pg cross-user delete = %d, want 404", cross.Code)
	}

	// Owner delete -> 204 and gone on re-read
	if del := doRequest(router, pA, http.MethodDelete, "/api/v1/vocabulary/"+saved.Data.VocabularyID, ""); del.Code != http.StatusNoContent {
		t.Fatalf("pg owner delete = %d, want 204", del.Code)
	}
	if after := doRequest(router, pA, http.MethodGet, "/api/v1/vocabulary/"+saved.Data.VocabularyID, ""); after.Code != http.StatusNotFound {
		t.Fatalf("pg detail after delete = %d, want 404", after.Code)
	}
}

func TestVocabularyPerLearnerIsolationAndBR004(t *testing.T) {
	store := newMemoryStore()
	placementAttemptID := "30000000-0000-4000-8000-000000000001"
	zoneTrialFormID := "30000000-0000-4000-8000-000000000002"
	mockQuestionID := "30000000-0000-4000-8000-000000000003"
	store.restrictedAttempt[placementAttemptID] = "diagnostic"
	store.restrictedLesson[zoneTrialFormID] = "zone_trial"
	store.restrictedQ[mockQuestionID] = "mock_full"

	router := newTestRouter(store)
	learnerA := &auth.Principal{UserID: "00000000-0000-4000-8000-0000000000a1", Role: auth.RoleLearner}
	learnerB := &auth.Principal{UserID: "00000000-0000-4000-8000-0000000000b2", Role: auth.RoleLearner}
	lessonA := "20000000-0000-4000-8000-000000000011"
	lessonB := "20000000-0000-4000-8000-000000000022"

	// Two learners save the same sense with different meanings, sentences, and lesson IDs.
	resA := doRequest(router, learnerA, http.MethodPost, "/api/v1/vocabulary", `{
		"word": "Invoice",
		"partOfSpeech": "noun",
		"meaningVi": "hóa đơn của A",
		"context": {
			"lessonId": "`+lessonA+`",
			"sourceType": "lesson",
			"contextText": "Sentence belonging to learner A.",
			"lessonTitle": "Lesson A",
			"toeicPart": 7
		}
	}`)
	if resA.Code != http.StatusCreated {
		t.Fatalf("learner A save = %d (%s)", resA.Code, resA.Body.String())
	}
	resB := doRequest(router, learnerB, http.MethodPost, "/api/v1/vocabulary", `{
		"word": "invoice",
		"partOfSpeech": "noun",
		"meaningVi": "hóa đơn của B",
		"context": {
			"lessonId": "`+lessonB+`",
			"sourceType": "lesson",
			"contextText": "Sentence belonging to learner B.",
			"lessonTitle": "Lesson B",
			"toeicPart": 6
		}
	}`)
	if resB.Code != http.StatusCreated {
		t.Fatalf("learner B save = %d (%s)", resB.Code, resB.Body.String())
	}

	var envA, envB struct {
		Data VocabularyItem `json:"data"`
	}
	_ = json.Unmarshal(resA.Body.Bytes(), &envA)
	_ = json.Unmarshal(resB.Body.Bytes(), &envB)

	// Detail for A must not leak B's meaning or sentence.
	detA := doRequest(router, learnerA, http.MethodGet, "/api/v1/vocabulary/"+envA.Data.VocabularyID, "")
	if detA.Code != http.StatusOK {
		t.Fatalf("learner A detail = %d", detA.Code)
	}
	var gotA struct {
		Data VocabularyItem `json:"data"`
	}
	_ = json.Unmarshal(detA.Body.Bytes(), &gotA)
	if gotA.Data.MeaningVi != "hóa đơn của A" || gotA.Data.Context == nil || gotA.Data.Context.ContextText != "Sentence belonging to learner A." {
		t.Fatalf("learner A leaked data: %+v", gotA.Data)
	}

	// Filtering A by lessonB must return 0 items (no cross-learner context match).
	listAByLessonB := doRequest(router, learnerA, http.MethodGet, "/api/v1/vocabulary?lesson_id="+lessonB, "")
	var listEnv struct {
		Data VocabularyListResponse `json:"data"`
	}
	_ = json.Unmarshal(listAByLessonB.Body.Bytes(), &listEnv)
	if len(listEnv.Data.Items) != 0 {
		t.Fatalf("learner A filtered by lesson B = %d items, want 0", len(listEnv.Data.Items))
	}

	// BR-004: Placement, Zone Trial, and Mock contexts must be rejected with 403.
	for name, body := range map[string]string{
		"placement": `{"word":"Agenda","partOfSpeech":"noun","meaningVi":"chương trình","context":{"attemptId":"` + placementAttemptID + `","sourceType":"question","contextText":"Placement sentence.","lessonTitle":"Placement","toeicPart":5}}`,
		"zoneTrial": `{"word":"Agenda","partOfSpeech":"noun","meaningVi":"chương trình","context":{"lessonId":"` + zoneTrialFormID + `","sourceType":"question","contextText":"Zone trial sentence.","lessonTitle":"Zone Trial","toeicPart":5}}`,
		"mock":      `{"word":"Agenda","partOfSpeech":"noun","meaningVi":"chương trình","context":{"questionId":"` + mockQuestionID + `","sourceType":"question","contextText":"Mock sentence.","lessonTitle":"Mock Test","toeicPart":5}}`,
	} {
		rec := doRequest(router, learnerA, http.MethodPost, "/api/v1/vocabulary", body)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("BR-004 %s status = %d, want 403 (%s)", name, rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), "VOCABULARY_CONTEXT_RESTRICTED") {
			t.Fatalf("BR-004 %s expected VOCABULARY_CONTEXT_RESTRICTED, got %s", name, rec.Body.String())
		}
	}
}

func TestPostgresVocabularyIsolationSoftDeleteAndBR004(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	var suffix [8]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		t.Fatal(err)
	}
	schema := "vocab_iso_" + hex.EncodeToString(suffix[:])
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = admin.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE")
		_ = admin.Close(ctx)
	})

	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	if _, err := db.ApplyMigrations(ctx, pool, database.Migrations, "migrations"); err != nil {
		t.Fatal(err)
	}

	userA := "00000000-0000-4000-8000-0000000000a1"
	userB := "00000000-0000-4000-8000-0000000000b2"
	for _, u := range []struct{ id, email string }{{userA, "a@test.local"}, {userB, "b@test.local"}} {
		if _, err := pool.Exec(ctx, `INSERT INTO users (id, email, password_hash, role, status) VALUES ($1, $2, 'hash', 'learner', 'active')`, u.id, u.email); err != nil {
			t.Fatal(err)
		}
	}
	lessonA := "20000000-0000-4000-8000-000000000011"
	lessonB := "20000000-0000-4000-8000-000000000022"
	for _, l := range []struct{ id, slug, title string }{
		{lessonA, "lesson-a", "Lesson A"},
		{lessonB, "lesson-b", "Lesson B"},
	} {
		if _, err := pool.Exec(ctx, `
			INSERT INTO lessons (id, slug, title, description, toeic_part, skill, status, created_by)
			VALUES ($1, $2, $3, 'desc', 7, 'reading', 'published', $4)`,
			l.id, l.slug, l.title, userA); err != nil {
			t.Fatal(err)
		}
	}

	// Create Placement (diagnostic) attempt, Zone Trial form, and Mock form + question ref.
	placementAttemptID := "30000000-0000-4000-8000-000000000001"
	placementTargetID := "30000000-0000-4000-8000-000000000010"
	if _, err := pool.Exec(ctx, `
		INSERT INTO lesson_attempts (id, owner_id, kind, target_id, content_version, status, manifest, started_at)
		VALUES ($1, $2, 'diagnostic', $3, 1, 'in_progress', '{}'::jsonb, now())`,
		placementAttemptID, userA, placementTargetID); err != nil {
		t.Fatal(err)
	}
	zoneTrialFormID := "30000000-0000-4000-8000-000000000002"
	if _, err := pool.Exec(ctx, `
		INSERT INTO assessment_forms (id, slug, title, version, kind, status, required_level, created_by, draft_definition)
		VALUES ($1, 'zone-trial-1', 'Zone Trial 1', 1, 'zone_trial', 'draft', 1, $2, '{}'::jsonb)`,
		zoneTrialFormID, userA); err != nil {
		t.Fatal(err)
	}
	mockFormID := "30000000-0000-4000-8000-000000000003"
	if _, err := pool.Exec(ctx, `
		INSERT INTO assessment_forms (id, slug, title, version, kind, status, required_level, created_by, draft_definition)
		VALUES ($1, 'mock-full-1', 'Mock Full 1', 1, 'mock_full', 'draft', 1, $2, '{}'::jsonb)`,
		mockFormID, userA); err != nil {
		t.Fatal(err)
	}

	router := chi.NewRouter()
	router.Use(httpx.RequestID)
	router.Route("/api/v1", func(api chi.Router) {
		NewHandler(pool).Register(api)
	})

	pA := &auth.Principal{UserID: userA, Role: auth.RoleLearner}
	pB := &auth.Principal{UserID: userB, Role: auth.RoleLearner}

	// 1. Two learners save same sense with different meanings, sentences, and lesson IDs.
	resA := doRequest(router, pA, http.MethodPost, "/api/v1/vocabulary", `{
		"word": "Invoice",
		"partOfSpeech": "noun",
		"meaningVi": "hóa đơn A",
		"context": {"lessonId": "`+lessonA+`", "sourceType": "lesson", "contextText": "Context A", "lessonTitle": "Lesson A", "toeicPart": 7}
	}`)
	if resA.Code != http.StatusCreated {
		t.Fatalf("pg save A = %d (%s)", resA.Code, resA.Body.String())
	}
	resB := doRequest(router, pB, http.MethodPost, "/api/v1/vocabulary", `{
		"word": "invoice",
		"partOfSpeech": "noun",
		"meaningVi": "hóa đơn B",
		"context": {"lessonId": "`+lessonB+`", "sourceType": "lesson", "contextText": "Context B", "lessonTitle": "Lesson B", "toeicPart": 6}
	}`)
	if resB.Code != http.StatusCreated {
		t.Fatalf("pg save B = %d (%s)", resB.Code, resB.Body.String())
	}
	var envA struct {
		Data VocabularyItem `json:"data"`
	}
	_ = json.Unmarshal(resA.Body.Bytes(), &envA)

	// 2. Canonical vocabulary_entries.status must remain 'draft' (not 'published').
	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM vocabulary_entries WHERE id = $1`, envA.Data.VocabularyID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "draft" {
		t.Fatalf("canonical vocabulary_entries.status = %q, want draft", status)
	}

	// 3. Learner A detail and ?lesson_id= filter must not leak Learner B's snapshot.
	detA := doRequest(router, pA, http.MethodGet, "/api/v1/vocabulary/"+envA.Data.VocabularyID, "")
	var gotA struct {
		Data VocabularyItem `json:"data"`
	}
	_ = json.Unmarshal(detA.Body.Bytes(), &gotA)
	if gotA.Data.MeaningVi != "hóa đơn A" || gotA.Data.Context == nil || gotA.Data.Context.ContextText != "Context A" {
		t.Fatalf("pg learner A leaked B data: %+v", gotA.Data)
	}
	listAByB := doRequest(router, pA, http.MethodGet, "/api/v1/vocabulary?lesson_id="+lessonB, "")
	var listEnv struct {
		Data VocabularyListResponse `json:"data"`
	}
	_ = json.Unmarshal(listAByB.Body.Bytes(), &listEnv)
	if len(listEnv.Data.Items) != 0 {
		t.Fatalf("pg learner A ?lesson_id=lessonB returned %d items, want 0", len(listEnv.Data.Items))
	}

	// 4. BR-004: Placement, Zone Trial, and Mock must return 403.
	for name, body := range map[string]string{
		"placement": `{"word":"Agenda","partOfSpeech":"noun","meaningVi":"chương trình","context":{"attemptId":"` + placementAttemptID + `","sourceType":"question","contextText":"Placement","lessonTitle":"Placement","toeicPart":5}}`,
		"zoneTrial": `{"word":"Agenda","partOfSpeech":"noun","meaningVi":"chương trình","context":{"lessonId":"` + zoneTrialFormID + `","sourceType":"question","contextText":"Zone Trial","lessonTitle":"Zone Trial","toeicPart":5}}`,
		"mock":      `{"word":"Agenda","partOfSpeech":"noun","meaningVi":"chương trình","context":{"lessonId":"` + mockFormID + `","sourceType":"question","contextText":"Mock","lessonTitle":"Mock","toeicPart":5}}`,
	} {
		rec := doRequest(router, pA, http.MethodPost, "/api/v1/vocabulary", body)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("pg BR-004 %s status = %d, want 403 (%s)", name, rec.Code, rec.Body.String())
		}
	}

	// 5. Soft-delete preserves T07 vocabulary_review_events (ON DELETE RESTRICT) and allows re-save.
	reviewEventID := "40000000-0000-4000-8000-000000000001"
	if _, err := pool.Exec(ctx, `
		INSERT INTO vocabulary_review_events (
			id, user_id, vocabulary_id, rating,
			previous_due_at, next_due_at, previous_interval_days, next_interval_days, scheduler_version
		)
		VALUES ($1, $2, $3, 'good', now(), now() + interval '1 day', 0, 1, 'sm2-v1')`,
		reviewEventID, userA, envA.Data.VocabularyID); err != nil {
		t.Fatal(err)
	}
	if del := doRequest(router, pA, http.MethodDelete, "/api/v1/vocabulary/"+envA.Data.VocabularyID, ""); del.Code != http.StatusNoContent {
		t.Fatalf("pg soft-delete with review event = %d, want 204 (%s)", del.Code, del.Body.String())
	}
	var eventCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM vocabulary_review_events WHERE id = $1`, reviewEventID).Scan(&eventCount); err != nil {
		t.Fatal(err)
	}
	if eventCount != 1 {
		t.Fatalf("expected review event to be preserved, got count=%d", eventCount)
	}
	resave := doRequest(router, pA, http.MethodPost, "/api/v1/vocabulary", `{
		"word": "Invoice",
		"partOfSpeech": "noun",
		"meaningVi": "hóa đơn A mới"
	}`)
	if resave.Code != http.StatusCreated {
		t.Fatalf("pg re-save after soft-delete = %d, want 201 (%s)", resave.Code, resave.Body.String())
	}
}

func (m *memoryStore) GetReviewQueue(_ context.Context, userID string, now time.Time) (ReviewQueueResponse, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	totalSaved := 0
	items := make([]ReviewCard, 0)
	for _, card := range m.cards {
		if card.UserID != userID || card.DeletedAt != nil {
			continue
		}
		totalSaved++
		dueAt := card.DueAt
		if dueAt.IsZero() {
			dueAt = card.SavedAt
		}
		if dueAt.After(now.UTC()) {
			continue
		}
		entry := m.entries[card.VocabularyID]
		ef := card.EaseFactor
		if ef <= 0 {
			ef = DefaultEaseFactor
		}
		rc := ReviewCard{
			VocabularyID:   entry.ID,
			Word:           entry.Word,
			NormalizedWord: entry.NormalizedWord,
			PartOfSpeech:   entry.PartOfSpeech,
			SenseKey:       entry.SenseKey,
			MeaningVi:      card.MeaningVi,
			DefinitionEn:   card.DefinitionEn,
			IPA:            card.IPA,
			ExampleEn:      card.ExampleEn,
			ExampleVi:      card.ExampleVi,
			Note:           card.Note,
			State:          card.State,
			EaseFactor:     ef,
			IntervalDays:   card.IntervalDays,
			Repetitions:    card.Repetitions,
			Lapses:         card.Lapses,
			DueAt:          dueAt,
			LastReviewedAt: card.LastReviewedAt,
		}
		if card.Context != nil {
			cp := *card.Context
			rc.Context = &cp
		}
		items = append(items, rc)
	}
	sort.Slice(items, func(i, j int) bool {
		if !items[i].DueAt.Equal(items[j].DueAt) {
			return items[i].DueAt.Before(items[j].DueAt)
		}
		return items[i].NormalizedWord < items[j].NormalizedWord
	})
	return ReviewQueueResponse{
		DueCount:        len(items),
		TotalSavedCount: totalSaved,
		Items:           items,
	}, nil
}

func (m *memoryStore) SubmitReview(_ context.Context, userID, vocabularyID, reviewEventID, rating string, now time.Time) (ReviewResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	key := userID + "|" + vocabularyID
	card, ok := m.cards[key]
	if !ok || card.DeletedAt != nil {
		return ReviewResult{}, ErrNotFound
	}
	if card.EaseFactor <= 0 {
		card.EaseFactor = DefaultEaseFactor
	}
	if card.DueAt.IsZero() {
		card.DueAt = card.SavedAt
	}

	if existing, exists := m.reviewEvents[reviewEventID]; exists {
		if m.reviewEventOwner[reviewEventID] != userID || existing.VocabularyID != vocabularyID {
			return ReviewResult{}, ErrReviewEventConflict
		}
		return ReviewResult{
			ReviewEventID:    reviewEventID,
			VocabularyID:     vocabularyID,
			Rating:           existing.Rating,
			State:            card.State,
			IntervalDays:     existing.NextIntervalDays,
			EaseFactor:       card.EaseFactor,
			Repetitions:      card.Repetitions,
			Lapses:           card.Lapses,
			DueAt:            existing.NextDueAt,
			SchedulerVersion: existing.SchedulerVersion,
			ReviewedAt:       existing.ReviewedAt,
			IdempotentReplay: true,
		}, nil
	}

	prev := SRSState{
		State:        card.State,
		EaseFactor:   card.EaseFactor,
		IntervalDays: card.IntervalDays,
		Repetitions:  card.Repetitions,
		Lapses:       card.Lapses,
		DueAt:        card.DueAt,
	}
	next, err := ScheduleReview(prev, rating, now.UTC())
	if err != nil {
		return ReviewResult{}, err
	}
	reviewTime := now.UTC()
	m.reviewEvents[reviewEventID] = ReviewEvent{
		ID:                   reviewEventID,
		VocabularyID:         vocabularyID,
		Rating:               rating,
		PreviousDueAt:        prev.DueAt,
		NextDueAt:            next.DueAt,
		PreviousIntervalDays: prev.IntervalDays,
		NextIntervalDays:     next.IntervalDays,
		SchedulerVersion:     SchedulerVersion,
		ReviewedAt:           reviewTime,
	}
	m.reviewEventOwner[reviewEventID] = userID

	card.State = next.State
	card.EaseFactor = next.EaseFactor
	card.IntervalDays = next.IntervalDays
	card.Repetitions = next.Repetitions
	card.Lapses = next.Lapses
	card.DueAt = next.DueAt
	card.LastReviewedAt = &reviewTime
	m.cards[key] = card

	return ReviewResult{
		ReviewEventID:    reviewEventID,
		VocabularyID:     vocabularyID,
		Rating:           rating,
		State:            next.State,
		IntervalDays:     next.IntervalDays,
		EaseFactor:       next.EaseFactor,
		Repetitions:      next.Repetitions,
		Lapses:           next.Lapses,
		DueAt:            next.DueAt,
		SchedulerVersion: SchedulerVersion,
		ReviewedAt:       reviewTime,
		IdempotentReplay: false,
	}, nil
}

func (m *memoryStore) ListReviews(_ context.Context, userID, vocabularyID string) ([]ReviewEvent, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.cards[userID+"|"+vocabularyID]; !ok {
		return nil, ErrNotFound
	}
	out := make([]ReviewEvent, 0)
	for id, ev := range m.reviewEvents {
		if m.reviewEventOwner[id] == userID && ev.VocabularyID == vocabularyID {
			out = append(out, ev)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].ReviewedAt.After(out[j].ReviewedAt)
	})
	return out, nil
}

func TestReviewQueueAndSubmitHTTP(t *testing.T) {
	store := newMemoryStore()
	router := chi.NewRouter()
	router.Use(httpx.RequestID)
	router.Route("/api/v1", func(api chi.Router) {
		NewHandlerWithStore(store).Register(api)
	})

	learnerA := &auth.Principal{UserID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", Role: auth.RoleLearner}
	learnerB := &auth.Principal{UserID: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", Role: auth.RoleLearner}

	// Unauthenticated -> 401
	if rec := doRequest(router, nil, http.MethodGet, "/api/v1/vocabulary/review-queue", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauth review-queue = %d, want 401", rec.Code)
	}

	// Save a word for learnerA
	saveRec := doRequest(router, learnerA, http.MethodPost, "/api/v1/vocabulary", `{
		"word": "Invoice",
		"partOfSpeech": "noun",
		"meaningVi": "hóa đơn",
		"ipa": "/ˈɪn.vɔɪs/"
	}`)
	if saveRec.Code != http.StatusCreated {
		t.Fatalf("save = %d (%s)", saveRec.Code, saveRec.Body.String())
	}
	var saved struct {
		Data VocabularyItem `json:"data"`
	}
	_ = json.Unmarshal(saveRec.Body.Bytes(), &saved)
	vocabID := saved.Data.VocabularyID

	// Queue shows 1 due card
	qRec := doRequest(router, learnerA, http.MethodGet, "/api/v1/vocabulary/review-queue", "")
	if qRec.Code != http.StatusOK {
		t.Fatalf("review-queue = %d (%s)", qRec.Code, qRec.Body.String())
	}
	var queueEnv struct {
		Data ReviewQueueResponse `json:"data"`
	}
	_ = json.Unmarshal(qRec.Body.Bytes(), &queueEnv)
	if queueEnv.Data.DueCount != 1 || queueEnv.Data.TotalSavedCount != 1 || len(queueEnv.Data.Items) != 1 {
		t.Fatalf("unexpected queue: %+v", queueEnv.Data)
	}

	// Invalid rating -> 422
	badRec := doRequest(router, learnerA, http.MethodPost, "/api/v1/vocabulary/"+vocabID+"/review", `{
		"reviewEventId": "90000000-0000-4000-8000-000000000001",
		"rating": "invalid"
	}`)
	if badRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid rating = %d, want 422", badRec.Code)
	}

	// Cross-user submit -> 404
	crossRec := doRequest(router, learnerB, http.MethodPost, "/api/v1/vocabulary/"+vocabID+"/review", `{
		"reviewEventId": "90000000-0000-4000-8000-000000000002",
		"rating": "good"
	}`)
	if crossRec.Code != http.StatusNotFound {
		t.Fatalf("cross-user submit = %d, want 404", crossRec.Code)
	}

	// Valid submit + idempotent replay
	eventID := "90000000-0000-4000-8000-000000000003"
	body := `{"reviewEventId":"` + eventID + `","rating":"good"}`
	first := doRequest(router, learnerA, http.MethodPost, "/api/v1/vocabulary/"+vocabID+"/review", body)
	if first.Code != http.StatusOK {
		t.Fatalf("first submit = %d (%s)", first.Code, first.Body.String())
	}
	var res1 struct {
		Data ReviewResult `json:"data"`
	}
	_ = json.Unmarshal(first.Body.Bytes(), &res1)
	if res1.Data.State != StateLearning || res1.Data.IntervalDays != 1 || res1.Data.Repetitions != 1 || res1.Data.IdempotentReplay {
		t.Fatalf("unexpected first result: %+v", res1.Data)
	}

	replay := doRequest(router, learnerA, http.MethodPost, "/api/v1/vocabulary/"+vocabID+"/review", body)
	if replay.Code != http.StatusOK {
		t.Fatalf("replay submit = %d (%s)", replay.Code, replay.Body.String())
	}
	var res2 struct {
		Data ReviewResult `json:"data"`
	}
	_ = json.Unmarshal(replay.Body.Bytes(), &res2)
	if !res2.Data.IdempotentReplay || res2.Data.Repetitions != 1 || res2.Data.IntervalDays != 1 {
		t.Fatalf("replay should be idempotent without double-applying: %+v", res2.Data)
	}

	// Soft-delete excludes card from review
	if del := doRequest(router, learnerA, http.MethodDelete, "/api/v1/vocabulary/"+vocabID, ""); del.Code != http.StatusNoContent {
		t.Fatalf("delete = %d, want 204", del.Code)
	}
	afterDel := doRequest(router, learnerA, http.MethodPost, "/api/v1/vocabulary/"+vocabID+"/review", `{
		"reviewEventId": "90000000-0000-4000-8000-000000000004",
		"rating": "easy"
	}`)
	if afterDel.Code != http.StatusNotFound {
		t.Fatalf("review soft-deleted card = %d, want 404", afterDel.Code)
	}
}

func TestPostgresSpacedReviewWorkflow(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	var suffix [8]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		t.Fatal(err)
	}
	schema := "vocab_srs_" + hex.EncodeToString(suffix[:])
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = admin.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE")
		_ = admin.Close(ctx)
	})

	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	if _, err := db.ApplyMigrations(ctx, pool, database.Migrations, "migrations"); err != nil {
		t.Fatal(err)
	}

	userA := "50000000-0000-4000-8000-000000000001"
	userB := "50000000-0000-4000-8000-000000000002"
	for _, u := range []struct {
		id    string
		email string
	}{
		{userA, "srs-a@example.com"},
		{userB, "srs-b@example.com"},
	} {
		if _, err := pool.Exec(ctx, `
			INSERT INTO users (id, email, password_hash, role, status)
			VALUES ($1, $2, 'hash', 'learner', 'active')`,
			u.id, u.email); err != nil {
			t.Fatal(err)
		}
	}

	router := chi.NewRouter()
	router.Use(httpx.RequestID)
	router.Route("/api/v1", func(api chi.Router) {
		NewHandler(pool).Register(api)
	})
	pA := &auth.Principal{UserID: userA, Role: auth.RoleLearner}
	pB := &auth.Principal{UserID: userB, Role: auth.RoleLearner}

	saveWord := func(word, meaning string) string {
		rec := doRequest(router, pA, http.MethodPost, "/api/v1/vocabulary",
			`{"word":"`+word+`","partOfSpeech":"noun","meaningVi":"`+meaning+`"}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("save %s = %d (%s)", word, rec.Code, rec.Body.String())
		}
		var env struct {
			Data VocabularyItem `json:"data"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &env)
		return env.Data.VocabularyID
	}

	idDueEarly := saveWord("Deadline", "hạn chót")
	idDueLate := saveWord("Budget", "ngân sách")
	idFuture := saveWord("Shipment", "lô hàng")
	idDeleted := saveWord("Receipt", "biên lai")

	// Set explicit due timestamps: early < late <= now() < future, and soft-delete idDeleted.
	if _, err := pool.Exec(ctx, `UPDATE learner_vocabulary SET due_at = now() - interval '2 hours' WHERE user_id = $1 AND vocabulary_id = $2`, userA, idDueEarly); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE learner_vocabulary SET due_at = now() - interval '5 minutes' WHERE user_id = $1 AND vocabulary_id = $2`, userA, idDueLate); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE learner_vocabulary SET due_at = now() + interval '2 days' WHERE user_id = $1 AND vocabulary_id = $2`, userA, idFuture); err != nil {
		t.Fatal(err)
	}
	if del := doRequest(router, pA, http.MethodDelete, "/api/v1/vocabulary/"+idDeleted, ""); del.Code != http.StatusNoContent {
		t.Fatalf("delete = %d", del.Code)
	}

	// 1. Due queue returns only active due cards ordered earliest due_at first.
	qRec := doRequest(router, pA, http.MethodGet, "/api/v1/vocabulary/review-queue", "")
	if qRec.Code != http.StatusOK {
		t.Fatalf("pg review-queue = %d (%s)", qRec.Code, qRec.Body.String())
	}
	var qEnv struct {
		Data ReviewQueueResponse `json:"data"`
	}
	_ = json.Unmarshal(qRec.Body.Bytes(), &qEnv)
	if qEnv.Data.DueCount != 2 || qEnv.Data.TotalSavedCount != 3 || len(qEnv.Data.Items) != 2 {
		t.Fatalf("pg queue counts/items = %+v, want dueCount=2 totalSavedCount=3", qEnv.Data)
	}
	if qEnv.Data.Items[0].VocabularyID != idDueEarly || qEnv.Data.Items[1].VocabularyID != idDueLate {
		t.Fatalf("pg queue ordering = [%s, %s], want [%s, %s]",
			qEnv.Data.Items[0].VocabularyID, qEnv.Data.Items[1].VocabularyID, idDueEarly, idDueLate)
	}

	// 2. Transactional review submission + vocabulary_review_events persistence + idempotency.
	eventID := "60000000-0000-4000-8000-000000000001"
	reviewBody := `{"reviewEventId":"` + eventID + `","rating":"good"}`
	sub1 := doRequest(router, pA, http.MethodPost, "/api/v1/vocabulary/"+idDueEarly+"/review", reviewBody)
	if sub1.Code != http.StatusOK {
		t.Fatalf("pg submit 1 = %d (%s)", sub1.Code, sub1.Body.String())
	}
	var r1 struct {
		Data ReviewResult `json:"data"`
	}
	_ = json.Unmarshal(sub1.Body.Bytes(), &r1)
	if r1.Data.State != StateLearning || r1.Data.IntervalDays != 1 || r1.Data.Repetitions != 1 || r1.Data.SchedulerVersion != SchedulerVersion || r1.Data.IdempotentReplay {
		t.Fatalf("pg submit 1 unexpected result: %+v", r1.Data)
	}

	// Retry with same reviewEventId must not double-apply or duplicate history.
	sub2 := doRequest(router, pA, http.MethodPost, "/api/v1/vocabulary/"+idDueEarly+"/review", reviewBody)
	if sub2.Code != http.StatusOK {
		t.Fatalf("pg submit replay = %d (%s)", sub2.Code, sub2.Body.String())
	}
	var r2 struct {
		Data ReviewResult `json:"data"`
	}
	_ = json.Unmarshal(sub2.Body.Bytes(), &r2)
	if !r2.Data.IdempotentReplay || r2.Data.Repetitions != 1 || r2.Data.IntervalDays != 1 {
		t.Fatalf("pg submit replay not idempotent: %+v", r2.Data)
	}
	var evCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM vocabulary_review_events WHERE user_id = $1 AND vocabulary_id = $2`, userA, idDueEarly).Scan(&evCount); err != nil {
		t.Fatal(err)
	}
	if evCount != 1 {
		t.Fatalf("vocabulary_review_events count = %d, want 1", evCount)
	}

	// 3. Invalid rating (422), soft-deleted card (404), cross-user (404), unauthenticated (401).
	if rec := doRequest(router, pA, http.MethodPost, "/api/v1/vocabulary/"+idDueLate+"/review", `{"reviewEventId":"60000000-0000-4000-8000-000000000002","rating":"bad"}`); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("pg invalid rating = %d, want 422", rec.Code)
	}
	if rec := doRequest(router, pA, http.MethodPost, "/api/v1/vocabulary/"+idDeleted+"/review", `{"reviewEventId":"60000000-0000-4000-8000-000000000003","rating":"good"}`); rec.Code != http.StatusNotFound {
		t.Fatalf("pg soft-deleted review = %d, want 404", rec.Code)
	}
	if rec := doRequest(router, pB, http.MethodPost, "/api/v1/vocabulary/"+idDueLate+"/review", `{"reviewEventId":"60000000-0000-4000-8000-000000000004","rating":"good"}`); rec.Code != http.StatusNotFound {
		t.Fatalf("pg cross-user review = %d, want 404", rec.Code)
	}
	if rec := doRequest(router, nil, http.MethodPost, "/api/v1/vocabulary/"+idDueLate+"/review", `{"reviewEventId":"60000000-0000-4000-8000-000000000005","rating":"good"}`); rec.Code != http.StatusUnauthorized {
		t.Fatalf("pg unauth review = %d, want 401", rec.Code)
	}
}
