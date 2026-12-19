package attempts

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"littlebird/server/shared/auth"
	"littlebird/server/shared/httpx"
)

// MockBirdieInput deliberately excludes learner identity, response and scores.
type MockBirdieInput struct{ Prompt, CorrectAnswer, Explanation string }
type MockBirdieExplainer func(context.Context, MockBirdieInput) (string, error)

func (h *Handler) WithMockBirdie(explain MockBirdieExplainer) *Handler {
	h.mockBirdie = explain
	return h
}

func (h *Handler) RegisterMocks(r chi.Router) {
	r.Route("/mock-exams", func(r chi.Router) {
		r.Use(requireLearner, func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Cache-Control", "no-store")
				next.ServeHTTP(w, r)
			})
		})
		r.Get("/", httpx.HandlerFunc(h.mockLobby).ServeHTTP)
		r.Post("/{formID}/attempts", httpx.HandlerFunc(h.mockStart).ServeHTTP)
		r.Get("/attempts/{attemptID}", httpx.HandlerFunc(h.mockRequest("read")).ServeHTTP)
		r.Patch("/attempts/{attemptID}/answers", httpx.HandlerFunc(h.mockRequest("save")).ServeHTTP)
		r.Post("/attempts/{attemptID}/submit", httpx.HandlerFunc(h.mockRequest("submit")).ServeHTTP)
		r.Get("/attempts/{attemptID}/result", httpx.HandlerFunc(h.mockRequest("result")).ServeHTTP)
		r.Post("/attempts/{attemptID}/birdie", httpx.HandlerFunc(h.mockRequest("birdie")).ServeHTTP)
	})
}

func mockAccess(ctx context.Context, tx mockTx, owner string) (level, exp int, unlocked bool, err error) {
	reader, ok := tx.(mockLevelReader)
	if !ok {
		return int(MockRequiredLevel), ExperienceToNightCityLegend, true, nil
	}
	exp, err = reader.LearnerExperience(ctx, owner)
	if err != nil {
		return 0, 0, false, err
	}
	def, _ := LevelForExperience(exp)
	return int(def.Level), exp, def.Level >= MockRequiredLevel, nil
}

func (h *Handler) mockLobby(w http.ResponseWriter, r *http.Request) error {
	p, _ := auth.FromContext(r.Context())
	ctx := r.Context()
	var forms []MockForm
	var active *MockRef
	var level, exp int
	var unlocked bool
	err := h.service.mockTransaction(ctx, func(tx mockTx) error {
		var err error
		forms, err = tx.MockForms(ctx, "")
		if err != nil {
			return err
		}
		active, err = tx.ActiveMock(ctx, p.UserID)
		if err != nil {
			return err
		}
		level, exp, unlocked, err = mockAccess(ctx, tx, p.UserID)
		return err
	})
	if err != nil {
		return mapDomainError(err)
	}
	httpx.WriteData(w, 200, map[string]any{
		"forms":         forms,
		"active":        active,
		"level":         level,
		"requiredLevel": int(MockRequiredLevel),
		"exp":           exp,
		"requiredExp":   ExperienceToNightCityLegend,
		"unlocked":      unlocked,
	})
	return nil
}

func (h *Handler) mockStart(w http.ResponseWriter, r *http.Request) error {
	p, _ := auth.FromContext(r.Context())
	ctx := r.Context()
	id := chi.URLParam(r, "formID")
	if !preparedUUID(id) {
		return mapDomainError(ErrNotFound)
	}
	var state mockState
	var active *MockRef
	status := 200
	err := h.service.mockTransaction(ctx, func(tx mockTx) error {
		if err := tx.LockMockOwner(ctx, p.UserID); err != nil {
			return err
		}
		var err error
		active, err = tx.ActiveMock(ctx, p.UserID)
		if err != nil {
			return err
		}
		if active != nil {
			state, err = h.service.mockState(ctx, tx, p.UserID, active.ID, mockAction{})
			if err != nil {
				return err
			}
			if active.FormID == id {
				return nil
			}
			if state.attempt.Status == StatusInProgress {
				return errMockActive
			}
		}
		_, _, unlocked, err := mockAccess(ctx, tx, p.UserID)
		if err != nil {
			return err
		}
		if !unlocked {
			return errMockLocked
		}
		forms, err := tx.MockForms(ctx, id)
		if err != nil {
			return err
		}
		if len(forms) == 0 {
			return ErrNotFound
		}
		f := forms[0]
		now, err := tx.MockTime(ctx)
		if err != nil {
			return err
		}
		a := Attempt{ID: h.service.ids.NewID(), OwnerID: p.UserID, Manifest: f.Manifest, Status: StatusInProgress, StartedAt: now}
		t := MockTiming{Deadline: now.Add(time.Duration(f.LimitSeconds) * time.Second), Policy: f.Policy}
		if err := tx.PutAttempt(ctx, a); err != nil {
			return err
		}
		if err := tx.InsertMockTiming(ctx, a.ID, id, t); err != nil {
			return err
		}
		state = mockState{attempt: a, timing: t, now: now, form: f}
		status = 201
		return nil
	})
	if err == errMockActive {
		return httpx.NewError(409, "MOCK_ACTIVE", "Resume your active mock test first.", map[string]string{"attemptId": active.ID, "formId": active.FormID})
	}
	if err == errMockLocked {
		return httpx.NewError(http.StatusForbidden, "MOCK_LOCKED", "Timed Mock Tests unlock at Level 10 (Night City Legend). Earn EXP in District Map lessons to level up.", nil)
	}
	if err != nil {
		return mapDomainError(err)
	}
	httpx.WriteData(w, status, projectMock(state))
	return nil
}

func mockContent(attempt Attempt) attemptPublic {
	out := projectAttempt(attempt)
	for i := range out.Groups {
		for j := range out.Groups[i].Resources {
			resource := &out.Groups[i].Resources[j]
			resource.AccessRef = "/api/v1/attempts/" + url.PathEscape(attempt.ID) + "/resources/" + url.PathEscape(resource.ID)
		}
	}
	return out
}

func projectMock(s mockState) map[string]any {
	out := map[string]any{"id": s.attempt.ID, "status": s.attempt.Status, "form": s.form, "deadlineAt": s.timing.Deadline.UTC(), "serverNow": s.now.UTC()}
	if s.attempt.Status == StatusInProgress {
		projected := mockContent(s.attempt)
		out["groups"] = projected.Groups
		out["answers"] = projected.Answers
		out["playbackPolicy"] = projected.PlaybackPolicy
		out["position"] = s.timing.Position
	}
	return out
}

func (h *Handler) mockRequest(operation string) func(http.ResponseWriter, *http.Request) error {
	return func(w http.ResponseWriter, r *http.Request) error {
		p, _ := auth.FromContext(r.Context())
		ctx := r.Context()
		id := chi.URLParam(r, "attemptID")
		if !preparedUUID(id) {
			return mapDomainError(ErrNotFound)
		}
		action := mockAction{result: operation == "result" || operation == "birdie"}
		var itemID string
		switch operation {
		case "save":
			var input struct {
				Answer   *Answer `json:"answer"`
				Position *int    `json:"position"`
			}
			if err := httpx.DecodeJSON(w, r, &input); err != nil {
				return err
			}
			if input.Answer == nil && input.Position == nil {
				return httpx.NewError(422, "VALIDATION_ERROR", "Provide an answer or a position.", nil)
			}
			action.answer, action.position = input.Answer, input.Position
		case "submit":
			var input struct {
				Expiry     bool  `json:"expiry"`
				Unanswered []int `json:"unanswered"`
			}
			if r.ContentLength != 0 {
				if err := httpx.DecodeJSON(w, r, &input); err != nil {
					return err
				}
			}
			action.submit, action.expiry, action.unanswered = true, input.Expiry, input.Unanswered
		case "birdie":
			var input struct {
				QuestionID string `json:"questionId"`
			}
			if err := httpx.DecodeJSON(w, r, &input); err != nil {
				return err
			}
			itemID = input.QuestionID
		}
		var state mockState
		var explanation string
		err := h.service.mockTransaction(ctx, func(tx mockTx) error {
			if operation == "birdie" {
				if err := tx.LockMockOwner(ctx, p.UserID); err != nil {
					return err
				}
				active, err := tx.ActiveMock(ctx, p.UserID)
				if err != nil {
					return err
				}
				if active != nil {
					return errMockActive
				}
			}
			var err error
			state, err = h.service.mockState(ctx, tx, p.UserID, id, action)
			if err != nil || operation != "birdie" {
				return err
			}
			for _, g := range state.attempt.Manifest.Groups {
				for _, q := range g.Questions {
					if q.ID != itemID {
						continue
					}
					if h.mockBirdie == nil {
						return httpx.NewError(503, "BIRDIE_UNAVAILABLE", "Birdie AI is not configured. Static review is still available.", nil)
					}
					input := MockBirdieInput{Prompt: q.Prompt, Explanation: q.Explanation}
					for _, o := range q.Options {
						if o.ID == q.CorrectOptionID {
							input.CorrectAnswer = o.Text
							break
						}
					}
					providerCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
					defer cancel()
					explanation, err = h.mockBirdie(providerCtx, input)
					if err != nil {
						return httpx.NewError(503, "BIRDIE_UNAVAILABLE", "Birdie AI is temporarily unavailable. Static review is still available.", nil)
					}
					return nil
				}
			}
			return ErrNotFound
		})
		if err == errMockActive {
			return httpx.NewError(409, "MOCK_ACTIVE", "Birdie is unavailable during a mock test.", nil)
		}
		if err != nil {
			return mapDomainError(err)
		}
		if operation == "birdie" {
			httpx.WriteData(w, 200, map[string]string{"explanation": explanation})
			return nil
		}
		if state.warning != nil {
			values := make([]string, 0, len(state.warning))
			for _, n := range state.warning {
				values = append(values, strconv.Itoa(n))
			}
			return httpx.NewError(409, "UNANSWERED_CHANGED", "Review the current unanswered questions before submitting.", map[string]string{"unanswered": strings.Join(values, ",")})
		}
		if operation == "result" {
			parts := []CategoryResult{}
			for _, v := range state.grade.PartResults {
				if v.TotalCount > 0 {
					parts = append(parts, v)
				}
			}
			state.grade.PartResults = parts
			httpx.WriteData(w, 200, map[string]any{"form": state.form, "groups": mockContent(state.attempt).Groups, "grade": state.grade, "scores": state.scores})
			return nil
		}
		httpx.WriteData(w, 200, projectMock(state))
		return nil
	}
}
