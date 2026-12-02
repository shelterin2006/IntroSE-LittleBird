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
	UserID       string
	VocabularyID string
	Note         string
	State        string
	SavedAt      time.Time
}

type memoryStore struct {
	mu       sync.Mutex
	seq      int
	entries  map[string]memoryVocabEntry      // id -> entry
	bySense  map[string]string                // normalized|pos|sense -> id
	cards    map[string]memoryLearnerCard     // userID|vocabID -> card
	contexts map[string][]VocabularyContext   // vocabID -> contexts (append order)
	now      func() time.Time
}

func newMemoryStore() *memoryStore {
	base := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	step := 0
	return &memoryStore{
		entries:  map[string]memoryVocabEntry{},
		bySense:  map[string]string{},
		cards:    map[string]memoryLearnerCard{},
		contexts: map[string][]VocabularyContext{},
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
		MeaningVi:      entry.MeaningVi,
		DefinitionEn:   entry.DefinitionEn,
		IPA:            entry.IPA,
		ExampleEn:      entry.ExampleEn,
		ExampleVi:      entry.ExampleVi,
		Note:           card.Note,
		State:          card.State,
		SavedAt:        card.SavedAt,
	}
	if ctxs := m.contexts[entry.ID]; len(ctxs) > 0 {
		latest := ctxs[len(ctxs)-1]
		item.Context = &latest
	}
	return item
}

func (m *memoryStore) Save(_ context.Context, userID string, input normalizedSaveInput) (VocabularyItem, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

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
			MeaningVi:      input.MeaningVi,
			DefinitionEn:   input.DefinitionEn,
			IPA:            input.IPA,
			ExampleEn:      input.ExampleEn,
			ExampleVi:      input.ExampleVi,
		}
		m.bySense[sense] = vocabID
	}

	cardKey := userID + "|" + vocabID
	if existing, exists := m.cards[cardKey]; exists {
		return VocabularyItem{}, &AlreadySavedError{Existing: m.buildItemLocked(existing)}
	}

	card := memoryLearnerCard{
		UserID:       userID,
		VocabularyID: vocabID,
		Note:         input.Note,
		State:        "new",
		SavedAt:      m.now(),
	}
	m.cards[cardKey] = card

	if input.Context != nil {
		m.contexts[vocabID] = append(m.contexts[vocabID], VocabularyContext{
			ID:          m.nextUUID(),
			LessonID:    input.Context.LessonID,
			QuestionID:  input.Context.QuestionID,
			TeachingID:  input.Context.TeachingID,
			SourceType:  input.Context.SourceType,
			ContextText: input.Context.ContextText,
			LessonTitle: input.Context.LessonTitle,
			ToeicPart:   input.Context.ToeicPart,
			CreatedAt:   m.now(),
		})
	}
	return m.buildItemLocked(card), nil
}

func (m *memoryStore) List(_ context.Context, userID string, filter ListFilter) ([]VocabularyItem, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	queryLower := strings.ToLower(filter.Query)
	items := make([]VocabularyItem, 0)
	for _, card := range m.cards {
		if card.UserID != userID {
			continue
		}
		item := m.buildItemLocked(card)
		if filter.LessonID != "" {
			matchedLesson := false
			for _, c := range m.contexts[card.VocabularyID] {
				if c.LessonID != nil && *c.LessonID == filter.LessonID {
					matchedLesson = true
					break
				}
			}
			if !matchedLesson {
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
	if !ok {
		return VocabularyItem{}, ErrNotFound
	}
	return m.buildItemLocked(card), nil
}

func (m *memoryStore) Delete(_ context.Context, userID, vocabularyID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	key := userID + "|" + vocabularyID
	if _, ok := m.cards[key]; !ok {
		return ErrNotFound
	}
	delete(m.cards, key)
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
