package birdie

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/delivery"
)

type demoLessonJSON struct {
	Part        int    `json:"part"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Teaching    *struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	} `json:"teaching"`
	Questions []struct {
		Prompt      string   `json:"prompt"`
		Explanation string   `json:"explanation"`
		Options     []string `json:"options"`
		Correct     int      `json:"correct"`
	} `json:"questions"`
}

func loadDemoLessonsForBirdieTest(t *testing.T) []attempts.Lesson {
	t.Helper()
	path := filepath.Join("..", "..", "cmd", "api", "testdata", "birdie-lessons.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read mock lessons fixture: %v", err)
	}
	var items []demoLessonJSON
	if err := json.Unmarshal(raw, &items); err != nil {
		t.Fatalf("decode mock lessons fixture: %v", err)
	}
	lessons := make([]attempts.Lesson, 0, len(items))
	for _, item := range items {
		skill := attempts.SkillReading
		if item.Part <= 4 {
			skill = attempts.SkillListening
		}
		lessonID := fmt.Sprintf("b3100000-0000-4000-8000-%012d", item.Part)
		lesson := attempts.Lesson{
			VersionRef:  attempts.VersionRef{ID: lessonID, Version: 1},
			ToeicPart:   item.Part,
			Skill:       skill,
			Title:       item.Title,
			Description: item.Description,
			Published:   true,
		}
		if item.Teaching != nil {
			lesson.Kind = "teaching"
			lesson.Teachings = []attempts.Teaching{{
				ID:           fmt.Sprintf("b3200000-0000-4000-8000-%012d", item.Part),
				Kind:         "strategy",
				Title:        item.Teaching.Title,
				Body:         item.Teaching.Body,
				Position:     1,
				DisplayPhase: "before",
			}}
		}
		if len(item.Questions) > 0 {
			group := attempts.Group{
				VersionRef: attempts.VersionRef{ID: fmt.Sprintf("b3300000-0000-4000-8000-%012d", item.Part), Version: 1},
				ToeicPart:  item.Part,
				Position:   1,
			}
			for qi, q := range item.Questions {
				group.Questions = append(group.Questions, attempts.Question{
					VersionRef:  attempts.VersionRef{ID: fmt.Sprintf("b3400000-0000-4000-8000-%06d%06d", item.Part, qi+1), Version: 1},
					GroupID:     group.ID,
					Position:    qi + 1,
					Skill:       skill,
					ToeicPart:   item.Part,
					Prompt:      q.Prompt,
					Explanation: q.Explanation,
				})
			}
			lesson.Groups = []attempts.Group{group}
		}
		lessons = append(lessons, lesson)
	}
	return lessons
}

func demoLessonSources(lessons []attempts.Lesson) *lessonSources {
	byID := make(map[string]attempts.Lesson, len(lessons))
	for _, lesson := range lessons {
		byID[lesson.ID] = lesson
	}
	return &lessonSources{
		lesson: func(_ context.Context, _ string, id string) (attempts.Lesson, error) {
			lesson, ok := byID[id]
			if !ok {
				return attempts.Lesson{}, attempts.ErrNotFound
			}
			return lesson, nil
		},
		catalogue: func(_ context.Context, _ string, filter delivery.ListFilter) (delivery.LessonPage, error) {
			start := (filter.Page - 1) * filter.PageSize
			if start >= len(lessons) {
				return delivery.LessonPage{Total: len(lessons)}, nil
			}
			end := min(start+filter.PageSize, len(lessons))
			return delivery.LessonPage{Lessons: lessons[start:end], Total: len(lessons)}, nil
		},
		allowLesson:   func(attempts.VersionRef) bool { return true },
		allowQuestion: func(attempts.VersionRef) bool { return true },
	}
}

func newMockDemoDeepSeekServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Messages []struct {
				Content string `json:"content"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Messages) != 2 {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		var input struct {
			Stage           string            `json:"stage"`
			ContextType     ContextType       `json:"contextType"`
			Message         string            `json:"message"`
			RemainingRounds int               `json:"remainingRounds"`
			LessonSources   []KnowledgeSource `json:"lessonSources"`
			WorkingEvidence []struct {
				ID    string `json:"id"`
				Title string `json:"title"`
				Text  string `json:"text"`
			} `json:"workingEvidence"`
		}
		if err := json.Unmarshal([]byte(req.Messages[1].Content), &input); err != nil {
			http.Error(w, "bad payload", http.StatusBadRequest)
			return
		}
		lower := strings.ToLower(input.Message)
		tool := ToolSearchCatalogue
		if input.ContextType == LessonTeaching {
			tool = ToolSearchLesson
		}
		var out any
		switch input.Stage {
		case "plan":
			switch {
			case strings.Contains(lower, "horse"):
				out = AgentPlan{Decision: "direct_llm", ToolCalls: []AgentToolCall{}}
			case strings.Contains(lower, "however") || strings.Contains(lower, "therefore") || strings.Contains(lower, "từ nối") || strings.Contains(lower, "part 6"):
				out = AgentPlan{
					Decision: "retrieve",
					ToolCalls: []AgentToolCall{{
						Tool:         tool,
						Query:        "Part 6 text completion connectors",
						ContentTypes: []string{"teaching", "lesson"},
						SourceID:     "",
					}},
				}
			case len(input.LessonSources) > 0 && (strings.Contains(lower, "tóm tắt") || strings.Contains(lower, "bài này") || strings.Contains(lower, "phần này") || strings.Contains(lower, "ý chính")):
				calls := make([]AgentToolCall, 0, min(len(input.LessonSources), 2))
				for _, src := range input.LessonSources[:min(len(input.LessonSources), 2)] {
					calls = append(calls, AgentToolCall{Tool: ToolGetSourceExcerpt, SourceID: src.ID, ContentTypes: []string{}})
				}
				out = AgentPlan{Decision: "retrieve", ToolCalls: calls}
			default:
				out = AgentPlan{
					Decision: "retrieve",
					ToolCalls: []AgentToolCall{{
						Tool:         tool,
						Query:        input.Message,
						ContentTypes: []string{},
						SourceID:     "",
					}},
				}
			}
		case "step":
			if len(input.WorkingEvidence) > 0 {
				out = AgentStep{Decision: "answer", ToolCalls: []AgentToolCall{}}
			} else {
				out = AgentStep{Decision: "direct_llm", ToolCalls: []AgentToolCall{}}
			}
		case "final":
			refs := make([]string, 0, len(input.WorkingEvidence))
			var snippets []string
			for _, e := range input.WorkingEvidence {
				refs = append(refs, e.ID)
				snippets = append(snippets, e.Text)
			}
			out = ChatResponse{
				Answer:               "Dựa trên bài học: " + strings.Join(snippets, " "),
				Examples:             []Example{},
				KeyTakeaway:          "Nội dung bám sát nguồn bài học.",
				RelatedConcepts:      []string{},
				RecommendedLessonIDs: []string{},
				EvidenceRefs:         refs,
				FollowUpQuestions:    []string{},
			}
		case "direct_llm":
			ans := "Trả lời từ chế độ LLM trực tiếp cho câu hỏi ngoài nguồn bài học."
			if strings.Contains(lower, "horse") {
				ans = "\"Horse\" nghĩa là con ngựa."
			} else if strings.Contains(lower, "however") || strings.Contains(lower, "therefore") {
				ans = "\"However\" dùng để chỉ sự tương phản (tuy nhiên), còn \"therefore\" dùng để chỉ kết quả (do đó)."
			}
			out = ChatResponse{
				Answer:               ans,
				Examples:             []Example{},
				KeyTakeaway:          "Kiến thức tiếng Anh tổng quát (LLM mode).",
				RelatedConcepts:      []string{},
				RecommendedLessonIDs: []string{},
				EvidenceRefs:         []string{},
				FollowUpQuestions:    []string{},
			}
		default:
			http.Error(w, "unknown stage", http.StatusBadRequest)
			return
		}
		payload, err := json.Marshal(out)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, fmt.Sprintf(`{"choices":[{"message":{"content":%q}}],"usage":{"total_tokens":60,"completion_tokens":25}}`, string(payload)))
	}))
}

func TestBirdieDemoMapAndLessonRouting(t *testing.T) {
	lessons := loadDemoLessonsForBirdieTest(t)
	if len(lessons) != 6 {
		t.Fatalf("expected 6 demo lessons, got %d", len(lessons))
	}
	part1 := lessons[0]
	part6 := lessons[5]

	var client *ExperientialClient
	live := strings.EqualFold(strings.TrimSpace(os.Getenv("BIRDIE_LIVE_TEST")), "true")
	if live {
		apiKey := strings.TrimSpace(os.Getenv("LLM_API_KEY"))
		if apiKey == "" {
			apiKey = strings.TrimSpace(os.Getenv("EXPLABS_API_KEY"))
		}
		if apiKey == "" {
			t.Fatal("BIRDIE_LIVE_TEST=true requires LLM_API_KEY (or EXPLABS_API_KEY)")
		}
		baseURL := strings.TrimSpace(os.Getenv("LLM_BASE_URL"))
		if baseURL == "" {
			baseURL = defaultProviderBaseURL
		}
		client = NewExperientialClient(ExperientialConfig{
			APIKey:          apiKey,
			BaseURL:         baseURL,
			MaxTokens:       MaxOutputTokens,
			ReasoningEffort: "low",
		}, &http.Client{Timeout: 45 * time.Second})
	} else {
		srv := newMockDemoDeepSeekServer(t)
		defer srv.Close()
		client = NewExperientialClient(ExperientialConfig{
			APIKey:          "fixture-key",
			BaseURL:         srv.URL,
			MaxTokens:       MaxOutputTokens,
			ReasoningEffort: "low",
		}, srv.Client())
	}

	quota, err := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(100000))
	if err != nil {
		t.Fatal(err)
	}
	svc := Service{
		Resolver:  ContextResolver{sources: demoLessonSources(lessons)},
		Generator: client,
		Quota:     quota,
		DispatchFallback: func(ctx context.Context, _ string, _ ChatRequest, _ LearningContext, send func(context.Context, func(error)) (ModelResult, error)) (ModelResult, error) {
			return send(ctx, nil)
		},
	}

	part1TeachingPrefix := "teaching:" + part1.Teachings[0].ID + "@1:"
	part6TeachingPrefix := "teaching:" + part6.Teachings[0].ID + "@1:"
	part6LessonPrefix := "lesson:" + part6.ID + "@1:"

	cases := []struct {
		name            string
		ctx             Context
		message         string
		wantMode        string
		wantSourcePrefs []string
		forbidPrefix    string
		wantAnyTerms    []string
	}{
		{
			name:         "Map_LLM_OutsideSource",
			ctx:          Context{Type: WorldMap},
			message:      "Horse là gì?",
			wantMode:     ResponseModeLLM,
			wantAnyTerms: []string{"ngựa", "horse"},
		},
		{
			name:            "Map_RAG_MockLessonPart6",
			ctx:             Context{Type: WorldMap},
			message:         "Mẹo làm Part 6?",
			wantMode:        ResponseModeRAG,
			wantSourcePrefs: []string{part6TeachingPrefix, part6LessonPrefix},
			wantAnyTerms:    []string{"however", "therefore", "từ nối", "connector", "chỗ trống", "blank", "email", "ngữ cảnh", "context", "đọc lại", "ngữ pháp"},
		},
		{
			name:         "LessonPart1_LLM_OutsideSource",
			ctx:          Context{Type: LessonTeaching, ID: part1.ID},
			message:      "Horse là gì?",
			wantMode:     ResponseModeLLM,
			wantAnyTerms: []string{"ngựa", "horse"},
		},
		{
			name:            "LessonPart1_RAG_CurrentLesson",
			ctx:             Context{Type: LessonTeaching, ID: part1.ID},
			message:         "Ý chính là gì?",
			wantMode:        ResponseModeRAG,
			wantSourcePrefs: []string{part1TeachingPrefix},
			forbidPrefix:    part6TeachingPrefix,
			wantAnyTerms:    []string{"present continuous", "passive", "hiện tại tiếp diễn", "bị động", "hành động", "vị trí", "action", "position", "tranh"},
		},
		{
			name:         "LessonPart1_CrossLessonPart6_AutoSwitchesToLLM",
			ctx:          Context{Type: LessonTeaching, ID: part1.ID},
			message:      "Trong TOEIC Part 6, từ nối however và therefore dùng thế nào?",
			wantMode:     ResponseModeLLM,
			forbidPrefix: part6TeachingPrefix,
			wantAnyTerms: []string{"however", "therefore", "tương phản", "kết quả", "contrast", "result"},
		},
	}

	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if live && i > 0 {
				time.Sleep(35 * time.Second)
			}
			runOnce := func() (ChatResponse, error) {
				if live {
					freshQuota, qErr := NewQuota(time.Now, time.Now().Add(-time.Second), 100, testBudgets(100000))
					if qErr != nil {
						return ChatResponse{}, qErr
					}
					svc.Quota = freshQuota
				}
				ctx, cancel := context.WithTimeout(t.Context(), TotalTimeout)
				defer cancel()
				return svc.Chat(ctx, "demo-learner", ChatRequest{
					Action:  ExplainWithSources,
					Context: tc.ctx,
					Message: tc.message,
				})
			}
			resp, err := runOnce()
			if live && (errors.Is(err, ErrRateLimited) || errors.Is(err, ProviderRateLimit)) {
				t.Logf("[%s] hit upstream 429 (%v); waiting 65s for free-tier window reset", tc.name, err)
				time.Sleep(65 * time.Second)
				resp, err = runOnce()
			}
			if err != nil {
				t.Fatalf("Chat failed: %v", err)
			}
			t.Logf("[%s] mode=%s sources=%v answer=%q", tc.name, resp.Mode, resp.Sources, resp.Answer)
			if resp.Mode != tc.wantMode {
				t.Fatalf("mode = %q, want %q (sources=%+v, answer=%q)", resp.Mode, tc.wantMode, resp.Sources, resp.Answer)
			}
			if tc.wantMode == ResponseModeLLM {
				if len(resp.Sources) != 0 || len(resp.EvidenceRefs) != 0 {
					t.Fatalf("LLM mode must have empty sources/evidenceRefs, got sources=%+v refs=%v", resp.Sources, resp.EvidenceRefs)
				}
			} else {
				if len(resp.Sources) == 0 {
					t.Fatalf("RAG mode must return verified sources, got empty")
				}
				matchedPrefix := false
				for _, src := range resp.Sources {
					for _, pref := range tc.wantSourcePrefs {
						if strings.HasPrefix(src.ID, pref) {
							matchedPrefix = true
						}
					}
					if tc.forbidPrefix != "" && strings.HasPrefix(src.ID, tc.forbidPrefix) {
						t.Fatalf("cross-lesson leak detected: got forbidden source %+v", src)
					}
				}
				if !matchedPrefix {
					t.Fatalf("expected at least one source matching %v, got %+v", tc.wantSourcePrefs, resp.Sources)
				}
			}
			lowerAns := strings.ToLower(resp.Answer)
			matchedTerm := false
			for _, term := range tc.wantAnyTerms {
				if strings.Contains(lowerAns, term) {
					matchedTerm = true
					break
				}
			}
			if !matchedTerm {
				t.Fatalf("answer did not look relevant (expected one of %v): %q", tc.wantAnyTerms, resp.Answer)
			}
		})
	}
}
