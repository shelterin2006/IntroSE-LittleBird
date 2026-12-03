package attempts_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/grading"
	"littlebird/server/modules/lessons/testsupport"
)

func TestAttemptHTTPGuardsStrictBodiesAndOwnership(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	ids := &testsupport.SequenceIDs{Prefix: "attempt"}
	clock := testsupport.FixedClock{Value: time.Now()}
	store := testsupport.NewMemory([]attempts.Lesson{lesson}, ids, clock)
	service := attempts.NewService(store, ids, clock)
	handler := testsupport.IdentityMiddleware(attempts.NewHandler(service).Routes())

	request := func(method, path, persona, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if persona != "" {
			req.Header.Set(testsupport.PersonaHeader, persona)
		}
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		return res
	}
	if res := request(http.MethodPost, "/lessons/"+lesson.ID+"/attempts", "", ""); res.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous=%d", res.Code)
	}
	if res := request(http.MethodPost, "/lessons/"+lesson.ID+"/attempts", "admin", ""); res.Code != http.StatusForbidden {
		t.Fatalf("admin=%d", res.Code)
	}
	if res := request(http.MethodPost, "/lessons/"+lesson.ID+"/attempts", "learnerA", `{"score":100}`); res.Code != http.StatusBadRequest {
		t.Fatalf("protected start=%d %s", res.Code, res.Body.String())
	}

	started, err := service.StartLesson(context.Background(), "00000000-0000-0000-0000-0000000000a1", lesson.ID)
	if err != nil {
		t.Fatal(err)
	}
	q := started.Manifest.Groups[0].Questions[0]
	if res := request(http.MethodGet, "/attempts/"+started.ID, "learnerB", ""); res.Code != http.StatusNotFound {
		t.Fatalf("foreign read=%d", res.Code)
	}
	if res := request(http.MethodPut, "/attempts/"+started.ID+"/answers/"+q.ID, "learnerA", `{"selectedOptionId":"`+q.Options[0].ID+`","isCorrect":true}`); res.Code != http.StatusUnprocessableEntity {
		t.Fatalf("extra save=%d %s", res.Code, res.Body.String())
	}
	if res := request(http.MethodPut, "/attempts/"+started.ID+"/answers/"+q.ID, "learnerA", `{"selectedOptionId":"`+q.Options[0].ID+`"}`); res.Code != http.StatusOK {
		t.Fatalf("save=%d %s", res.Code, res.Body.String())
	}
	if res := request(http.MethodGet, "/attempts/"+started.ID, "learnerA", ""); res.Code != http.StatusOK || strings.Contains(res.Body.String(), "correctOption") || strings.Contains(res.Body.String(), "transcript") {
		t.Fatalf("read=%d %s", res.Code, res.Body.String())
	}
}

func TestQuestBoundAttemptUsesAccessGuardWithoutChangingStandalone(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	ids := &testsupport.SequenceIDs{Prefix: "attempt"}
	clock := testsupport.FixedClock{Value: time.Now()}
	store := testsupport.NewMemory([]attempts.Lesson{lesson}, ids, clock)
	const owner = "00000000-0000-0000-0000-0000000000a1"
	var binding *attempts.QuestContext
	revoked := false
	guard := func(ctx context.Context, tx attempts.Transaction, ownerID, attemptID string, action attempts.AttemptAccessAction) (*attempts.QuestContext, error) {
		if ownerID != owner {
			t.Fatal("guard received the foreign owner")
		}
		if binding == nil || attemptID != binding.AttemptID {
			return nil, nil
		}
		bound, err := tx.Attempt(ctx, attemptID)
		if err != nil || bound.OwnerID != owner {
			t.Fatalf("guard could not see the owned attempt in the same transaction: %v", err)
		}
		if revoked {
			return nil, attempts.ErrNotFound
		}
		switch action {
		case attempts.AttemptAccessRead:
			return binding, nil
		case attempts.AttemptAccessSubmit:
			return nil, attempts.ErrConflict
		default:
			return nil, nil
		}
	}
	service := attempts.NewService(store, ids, clock, attempts.WithGrader(grading.Grade), attempts.WithAccessGuard(guard))
	handler := testsupport.IdentityMiddleware(attempts.NewHandler(service).Routes())
	request := func(method, path, persona, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set(testsupport.PersonaHeader, persona)
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		return res
	}
	started, err := service.StartLesson(context.Background(), owner, lesson.ID)
	if err != nil {
		t.Fatal(err)
	}
	binding = &attempts.QuestContext{ContractVersion: "fg07-dev/v0", QuestID: "dev-starter", CheckpointID: "first", AttemptID: started.ID}
	path := "/attempts/" + started.ID
	res := request(http.MethodGet, path, "learnerA", "")
	var envelope struct {
		Data struct {
			QuestContext *attempts.QuestContext `json:"questContext"`
		} `json:"data"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &envelope); err != nil || res.Code != http.StatusOK || envelope.Data.QuestContext == nil || *envelope.Data.QuestContext != *binding {
		t.Fatalf("owned read=%d %s", res.Code, res.Body)
	}
	if res := request(http.MethodGet, path, "learnerB", ""); res.Code != http.StatusNotFound || strings.Contains(res.Body.String(), "questContext") {
		t.Fatalf("foreign read=%d %s", res.Code, res.Body)
	}
	if res := request(http.MethodPost, path+"/submit", "learnerA", ""); res.Code != http.StatusConflict {
		t.Fatalf("generic submit=%d %s", res.Code, res.Body)
	}
	bound, err := service.Read(context.Background(), owner, started.ID)
	if err != nil || bound.Status != attempts.StatusInProgress || bound.Result != nil {
		t.Fatalf("generic submit changed bound attempt: %#v %v", bound, err)
	}
	question := started.Manifest.Groups[0].Questions[0]
	answerPath := path + "/answers/" + question.ID
	answerBody := `{"selectedOptionId":"` + question.Options[0].ID + `"}`
	if res := request(http.MethodPut, answerPath, "learnerA", answerBody); res.Code != http.StatusOK {
		t.Fatalf("owned answer save=%d %s", res.Code, res.Body)
	}
	resource := started.Manifest.Groups[0].Resources[1]
	resourcePath := path + "/resources/" + resource.ID + "?version=" + strconv.Itoa(resource.Version)
	if res := request(http.MethodGet, resourcePath, "learnerA", ""); res.Code != http.StatusOK {
		t.Fatalf("owned resource=%d %s", res.Code, res.Body)
	}
	revoked = true
	if res := request(http.MethodGet, resourcePath, "learnerA", ""); res.Code != http.StatusNotFound {
		t.Fatalf("revoked resource=%d %s", res.Code, res.Body)
	}
	if res := request(http.MethodPut, answerPath, "learnerA", answerBody); res.Code != http.StatusNotFound {
		t.Fatalf("revoked answer save=%d %s", res.Code, res.Body)
	}
	if res := request(http.MethodGet, path, "learnerA", ""); res.Code != http.StatusNotFound {
		t.Fatalf("revoked read=%d %s", res.Code, res.Body)
	}
	standalone, err := service.StartLesson(context.Background(), owner, lesson.ID)
	if err != nil {
		t.Fatal(err)
	}
	standalonePath := "/attempts/" + standalone.ID
	if res := request(http.MethodGet, standalonePath, "learnerA", ""); res.Code != http.StatusOK || strings.Contains(res.Body.String(), "questContext") {
		t.Fatalf("standalone read=%d %s", res.Code, res.Body)
	}
	if res := request(http.MethodPost, standalonePath+"/submit", "learnerA", ""); res.Code != http.StatusOK {
		t.Fatalf("standalone submit=%d %s", res.Code, res.Body)
	}
}

func TestAttemptResponseMatchesOpenAPIFields(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	ids := &testsupport.SequenceIDs{Prefix: "attempt"}
	clock := testsupport.FixedClock{Value: time.Now()}
	store := testsupport.NewMemory([]attempts.Lesson{lesson}, ids, clock)
	service := attempts.NewService(store, ids, clock)
	handler := testsupport.IdentityMiddleware(attempts.NewHandler(service).Routes())
	started, err := service.StartLesson(context.Background(), "00000000-0000-0000-0000-0000000000a1", lesson.ID)
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodGet, "/attempts/"+started.ID, nil)
	req.Header.Set(testsupport.PersonaHeader, "learnerA")
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("read=%d %s", res.Code, res.Body.String())
	}

	var envelope struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	assertJSONFields(t, envelope.Data,
		[]string{"id", "kind", "targetId", "contentVersion", "playbackPolicy", "status", "groups", "answers", "startedAt", "submittedAt"},
		[]string{"id", "kind", "targetId", "contentVersion", "playbackPolicy", "status", "groups", "answers", "startedAt", "submittedAt", "result"},
	)
	groups, ok := envelope.Data["groups"].([]any)
	if !ok || len(groups) == 0 {
		t.Fatalf("groups=%T %#v", envelope.Data["groups"], envelope.Data["groups"])
	}
	group, ok := groups[0].(map[string]any)
	if !ok {
		t.Fatalf("group type=%T", groups[0])
	}
	assertJSONFields(t, group,
		[]string{"id", "version", "toeicPart", "format", "convention", "position", "resources", "questions"},
		[]string{"id", "version", "toeicPart", "format", "convention", "position", "instructions", "resources", "questions", "sourceGroup"},
	)
	questions, ok := group["questions"].([]any)
	if !ok || len(questions) == 0 {
		t.Fatalf("questions=%T %#v", group["questions"], group["questions"])
	}
	question, ok := questions[0].(map[string]any)
	if !ok {
		t.Fatalf("question type=%T", questions[0])
	}
	assertJSONFields(t, question,
		[]string{"id", "version", "groupId", "position", "skill", "toeicPart", "format", "answerType", "level", "levelName", "topic", "skillTags", "options", "resourceRefs"},
		[]string{"id", "version", "groupId", "position", "skill", "toeicPart", "format", "answerType", "level", "levelName", "topic", "skillTags", "options", "resourceRefs", "prompt", "instructions", "blankRef", "insertionPositions"},
	)
}

func assertJSONFields(t *testing.T, object map[string]any, required, allowed []string) {
	t.Helper()
	for _, field := range required {
		if _, ok := object[field]; !ok {
			t.Errorf("OpenAPI field %q missing from %#v", field, object)
		}
	}
	allowedSet := make(map[string]bool, len(allowed))
	for _, field := range allowed {
		allowedSet[field] = true
	}
	for field := range object {
		if !allowedSet[field] {
			t.Errorf("additional OpenAPI-disallowed field %q present in %#v", field, object)
		}
	}
}

func TestSubmitHTTPReturnsOwnerOnlyStableFeedbackAndRejectsProtectedBody(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	ids := &testsupport.SequenceIDs{Prefix: "attempt"}
	clock := testsupport.FixedClock{Value: time.Now()}
	store := testsupport.NewMemory([]attempts.Lesson{lesson}, ids, clock)
	service := attempts.NewService(store, ids, clock, attempts.WithGrader(grading.Grade))
	handler := testsupport.IdentityMiddleware(attempts.NewHandler(service).Routes())
	owner := "00000000-0000-0000-0000-0000000000a1"
	started, err := service.StartLesson(context.Background(), owner, lesson.ID)
	if err != nil {
		t.Fatal(err)
	}

	request := func(persona, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/attempts/"+started.ID+"/submit", strings.NewReader(body))
		req.Header.Set(testsupport.PersonaHeader, persona)
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		return res
	}
	if res := request("learnerB", ""); res.Code != http.StatusNotFound {
		t.Fatalf("foreign=%d", res.Code)
	}
	if res := request("learnerA", `{"answers":[],"score":990}`); res.Code != http.StatusBadRequest {
		t.Fatalf("protected body=%d %s", res.Code, res.Body.String())
	}
	first := request("learnerA", "")
	if first.Code != http.StatusOK {
		t.Fatalf("submit=%d %s", first.Code, first.Body.String())
	}
	second := request("learnerA", "{}")
	if second.Code != http.StatusOK || second.Body.String() != first.Body.String() {
		t.Fatalf("replay changed\nfirst=%s\nsecond=%s", first.Body.String(), second.Body.String())
	}
	body := first.Body.String()
	for _, required := range []string{"feedback", "correctOptionId", "explanation", "unansweredCount", "practiceScoreEstimate"} {
		if !strings.Contains(body, required) {
			t.Fatalf("missing %q in %s", required, body)
		}
	}
	q := started.Manifest.Groups[0].Questions[0]
	readReq := httptest.NewRequest(http.MethodGet, "/attempts/"+started.ID, nil)
	readReq.Header.Set(testsupport.PersonaHeader, "learnerA")
	readRes := httptest.NewRecorder()
	handler.ServeHTTP(readRes, readReq)
	if readRes.Code != http.StatusOK || strings.Contains(readRes.Body.String(), "Protected project-authored transcript") {
		t.Fatalf("submitted attempt must retain the OpenAPI GroupPublic projection: %d %s", readRes.Code, readRes.Body.String())
	}
	req := httptest.NewRequest(http.MethodPut, "/attempts/"+started.ID+"/answers/"+q.ID, strings.NewReader(`{"selectedOptionId":"`+q.Options[0].ID+`"}`))
	req.Header.Set(testsupport.PersonaHeader, "learnerA")
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusConflict {
		t.Fatalf("post-submit save=%d %s", res.Code, res.Body.String())
	}
}

type pinnedMediaReaderFunc func(context.Context, attempts.Resource) ([]byte, string, error)

func (f pinnedMediaReaderFunc) ReadPinnedMedia(ctx context.Context, resource attempts.Resource) ([]byte, string, error) {
	return f(ctx, resource)
}

func TestResourceHTTPScopesOwnerVersionAndAttemptState(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	lesson.Groups[0].Resources[0].Protected = true
	lesson.Groups[0].Resources[0].Body = "protected review payload"
	ids := &testsupport.SequenceIDs{Prefix: "attempt"}
	clock := testsupport.FixedClock{Value: time.Now()}
	store := testsupport.NewMemory([]attempts.Lesson{lesson}, ids, clock)
	service := attempts.NewService(store, ids, clock, attempts.WithGrader(grading.Grade))
	var reads []attempts.VersionRef
	reader := pinnedMediaReaderFunc(func(_ context.Context, resource attempts.Resource) ([]byte, string, error) {
		reads = append(reads, resource.VersionRef)
		return []byte("pinned photo fixture"), "image/png", nil
	})
	handler := testsupport.IdentityMiddleware(attempts.NewHandler(service).WithPinnedMedia(reader).Routes())
	owner := "00000000-0000-0000-0000-0000000000a1"
	started, err := service.StartLesson(context.Background(), owner, lesson.ID)
	if err != nil {
		t.Fatal(err)
	}
	protected := started.Manifest.Groups[0].Resources[0]
	active := started.Manifest.Groups[0].Resources[1]
	request := func(persona string, resource attempts.Resource, version int, suffix ...string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/attempts/"+started.ID+"/resources/"+resource.ID+strings.Join(suffix, "")+"?version="+strconv.Itoa(version), nil)
		req.Header.Set(testsupport.PersonaHeader, persona)
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		return res
	}
	if res := request("learnerB", active, active.Version); res.Code != http.StatusNotFound {
		t.Fatalf("foreign=%d", res.Code)
	}
	if res := request("learnerA", active, active.Version+1); res.Code != http.StatusNotFound {
		t.Fatalf("wrong version=%d", res.Code)
	}
	if res := request("learnerA", protected, protected.Version); res.Code != http.StatusConflict || strings.Contains(res.Body.String(), "protected review payload") {
		t.Fatalf("active protected=%d %s", res.Code, res.Body.String())
	}
	if res := request("learnerA", active, active.Version); res.Code != http.StatusOK {
		t.Fatalf("active media=%d %s", res.Code, res.Body.String())
	}
	for _, scenario := range []struct {
		persona string
		version int
		status  int
	}{{"learnerB", protected.Version, http.StatusNotFound}, {"learnerA", protected.Version + 1, http.StatusNotFound}, {"learnerA", protected.Version, http.StatusConflict}} {
		if res := request(scenario.persona, protected, scenario.version, "/bytes"); res.Code != scenario.status {
			t.Fatalf("private bytes denial: %d %s", res.Code, res.Body.String())
		}
	}
	if len(reads) != 0 {
		t.Fatalf("denied requests reached storage: %v", reads)
	}
	if _, err := service.Submit(context.Background(), owner, started.ID); err != nil {
		t.Fatal(err)
	}
	if res := request("learnerA", protected, protected.Version); res.Code != http.StatusOK || !strings.Contains(res.Body.String(), "protected review payload") {
		t.Fatalf("submitted protected=%d %s", res.Code, res.Body.String())
	}
	res := request("learnerA", protected, protected.Version, "/bytes")
	if res.Code != http.StatusOK || res.Body.String() != "pinned photo fixture" ||
		res.Header().Get("Cache-Control") != "private, no-store" || res.Header().Get("Content-Type") != "image/png" ||
		len(reads) != 1 || reads[0] != protected.VersionRef {
		t.Fatalf("pinned photo: %d %s %v", res.Code, res.Body.String(), reads)
	}
}

func TestActiveAttemptJSONExcludesProtectedResourceDescriptors(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	secret := "private-review-marker-734"
	lesson.Groups[0].Resources[0].Protected = true
	lesson.Groups[0].Resources[0].AccessRef = secret
	lesson.Groups[0].Resources[0].Description = secret
	lesson.Groups[0].Questions[0].Explanation = secret
	ids := &testsupport.SequenceIDs{Prefix: "attempt"}
	clock := testsupport.FixedClock{Value: time.Now()}
	store := testsupport.NewMemory([]attempts.Lesson{lesson}, ids, clock)
	service := attempts.NewService(store, ids, clock)
	handler := testsupport.IdentityMiddleware(attempts.NewHandler(service).Routes())
	request := httptest.NewRequest(http.MethodPost, "/lessons/"+lesson.ID+"/attempts", nil)
	request.Header.Set(testsupport.PersonaHeader, "learnerA")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("start=%d %s", response.Code, response.Body.String())
	}
	public := response.Body.String()
	for _, forbidden := range []string{secret, "correctOptionId", "questionSecrets", "resourceSecrets", "reviewResourceRefs", "isCorrect", "transcript", "explanation"} {
		if strings.Contains(public, forbidden) {
			t.Fatalf("active response disclosed %q", forbidden)
		}
	}
	if !strings.Contains(public, lesson.Groups[0].Resources[1].ID) || !strings.Contains(public, lesson.Groups[0].Questions[0].ID) {
		t.Fatal("public response lost visible content")
	}
	if lesson.Groups[0].Resources[0].AccessRef != secret {
		t.Fatal("projection mutated the authoritative lesson")
	}
}

func TestTeachingOnlyStartHTTPReturnsReaderGuidance(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	teaching := attempts.Lesson{VersionRef: attempts.VersionRef{ID: "teaching", Version: 1}, Title: "Teaching", Published: true, Teachings: []attempts.Teaching{{ID: "section", Title: "Study"}}}
	ids := &testsupport.SequenceIDs{Prefix: "attempt"}
	clock := testsupport.FixedClock{}
	store := testsupport.NewMemory([]attempts.Lesson{lesson, teaching}, ids, clock)
	h := testsupport.IdentityMiddleware(attempts.NewHandler(attempts.NewService(store, ids, clock)).Routes())
	cases := []struct {
		path string
		body any
	}{
		{"/lessons/teaching/attempts", map[string]string{}},
		{"/diagnostics/sample/attempts", map[string]string{"listeningLessonId": "teaching", "readingLessonId": lesson.ID}},
		{"/diagnostics/sample/attempts", map[string]string{"listeningLessonId": lesson.ID, "readingLessonId": "teaching"}},
	}
	for _, c := range cases {
		raw, err := json.Marshal(c.body)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, c.path, strings.NewReader(string(raw)))
		req.Header.Set(testsupport.PersonaHeader, "learnerA")
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		h.ServeHTTP(res, req)
		if res.Code != http.StatusUnprocessableEntity || !strings.Contains(res.Body.String(), "CONTENT_INVALID") || !strings.Contains(res.Body.String(), "read its teachings") {
			t.Fatalf("%s: %d %s", c.path, res.Code, res.Body.String())
		}
	}
}
