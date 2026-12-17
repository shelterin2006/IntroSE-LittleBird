package birdie

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"littlebird/server/shared/auth"
	"littlebird/server/shared/httpx"
)

func Register(router chi.Router, service *Service) {
	router.Route("/api/birdie", func(r chi.Router) {
		r.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				w.Header().Set("Cache-Control", "no-store")
				next.ServeHTTP(w, req)
			})
		})
		r.Get("/availability", func(w http.ResponseWriter, r *http.Request) {
			actor, ok := learner(w, r)
			if !ok {
				return
			}
			if service == nil {
				writeBirdieError(w, r, ErrAIUnavailable)
				return
			}
			if err := service.checkAssessment(r.Context(), actor); err != nil {
				writeBirdieError(w, r, err)
				return
			}
			var quota *LearnerQuota
			if service.Quota != nil {
				value, err := service.Quota.learnerQuota(r.Context(), actor)
				if err != nil {
					writeBirdieError(w, r, err)
					return
				}
				quota = &value
			}
			httpx.WriteData(w, http.StatusOK, struct {
				Available          bool          `json:"available"`
				Quota              *LearnerQuota `json:"quota,omitempty"`
				KnowledgeAvailable bool          `json:"knowledgeAvailable,omitempty"`
			}{true, quota, service.Resolver.sources != nil})
		})
		r.Post("/chat", func(w http.ResponseWriter, r *http.Request) {
			deadline := time.Now().Add(TotalTimeout)
			ctx, cancel := context.WithDeadline(r.Context(), deadline)
			defer cancel()
			r = r.WithContext(ctx)
			controller := http.NewResponseController(w)
			_ = controller.SetReadDeadline(deadline.Add(-ResponseBudget))
			_ = controller.SetWriteDeadline(deadline)
			actor, ok := learner(w, r)
			if !ok {
				return
			}
			if service == nil {
				writeBirdieError(w, r, ErrAIUnavailable)
				return
			}
			req, err := DecodeChatRequest(r.Body)
			if err != nil {
				writeBirdieError(w, r, err)
				return
			}
			if req.Action != ExplainWithSources {
				writeBirdieError(w, r, ErrInvalidContext)
				return
			}
			if err := req.ValidateActionContext(); err != nil {
				writeBirdieError(w, r, err)
				return
			}
			if err := CheckPrompt(req); err != nil {
				writeBirdieError(w, r, err)
				return
			}
			answer, err := service.Chat(ctx, actor, req)
			if err != nil {
				writeBirdieError(w, r, err)
				return
			}
			httpx.WriteData(w, http.StatusOK, answer)
		})
	})
}

func learner(w http.ResponseWriter, r *http.Request) (string, bool) {
	p, ok := auth.FromContext(r.Context())
	if !ok || p.UserID == "" {
		httpx.WriteError(w, r, httpx.NewError(http.StatusUnauthorized, "UNAUTHENTICATED", "Please sign in to continue.", nil))
		return "", false
	}
	if p.Role != auth.RoleLearner {
		httpx.WriteError(w, r, httpx.NewError(http.StatusForbidden, "FORBIDDEN", "Birdie is available to learners.", nil))
		return "", false
	}
	return p.UserID, true
}

func writeBirdieError(w http.ResponseWriter, r *http.Request, err error) {
	httpx.WriteError(w, r, birdieHTTPError(err))
}

func birdieHTTPError(err error) *httpx.Error {
	status, code, message := http.StatusServiceUnavailable, "AI_UNAVAILABLE", "Birdie is temporarily unavailable."
	switch {
	case errors.Is(err, ErrAssessmentActive):
		status, code, message = http.StatusConflict, "ASSESSMENT_ACTIVE", "Birdie is unavailable during an active timed Mock Test."
	case errors.Is(err, ErrInvalidPrompt):
		status, code, message = http.StatusBadRequest, "INVALID_PROMPT", "Nội dung câu hỏi không hợp lệ."
	case errors.Is(err, ErrInvalidRequest), errors.Is(err, ErrProhibitedData):
		status, code, message = http.StatusBadRequest, "INVALID_REQUEST", "Check your request and remove any private information."
	case errors.Is(err, ErrInvalidContext):
		status, code, message = http.StatusBadRequest, "INVALID_CONTEXT", "This action is unavailable in the current context."
	case errors.Is(err, ErrContextDisabled):
		status, code, message = http.StatusUnprocessableEntity, "CONTEXT_NOT_ENABLED", "Birdie does not support this context yet."
	case errors.Is(err, ErrInsufficientContext):
		status, code, message = http.StatusUnprocessableEntity, "INSUFFICIENT_CONTEXT", "There is not enough evidence to explain this question."
	case errors.Is(err, ErrContextNotFound):
		status, code, message = http.StatusNotFound, "CONTEXT_NOT_FOUND", "This answer review is unavailable."
	case errors.Is(err, ProviderRateLimit), errors.Is(err, ProviderModelLimit):
		status, code, message = http.StatusTooManyRequests, "PROVIDER_RATE_LIMIT", "The AI provider rate limit was reached."
	case errors.Is(err, ErrProviderCooldown):
		status, code, message = http.StatusTooManyRequests, "PROVIDER_COOLDOWN", "The AI provider is cooling down."
	case errors.Is(err, ProviderInvalidCredentials):
		code = "INVALID_CREDENTIALS"
	case errors.Is(err, ErrQuotaStorage):
		code = "QUOTA_STORAGE_UNAVAILABLE"
	case errors.Is(err, ErrLearnerTokenLimit):
		status, code, message = http.StatusTooManyRequests, "LEARNER_TOKEN_LIMIT", "Your daily Birdie token budget is used up."
	case errors.Is(err, ErrRateLimited):
		status, code, message = http.StatusTooManyRequests, "RATE_LIMITED", "Birdie has reached its usage limit. Try again later."
	case errors.Is(err, ErrPolicyUnavailable):
		code = "POLICY_UNAVAILABLE"
	}
	return httpx.NewError(status, code, message, nil)
}

// ExplainMockReview is registered only on the explicit, owned submitted Mock review route.
func (s *Service) ExplainMockReview(ctx context.Context, actor, attemptID, questionID string) (string, error) {
	reply, err := s.Chat(ctx, actor, ChatRequest{
		Action: ExplainMistake, Context: Context{Type: mockQuestionReview, AttemptID: attemptID, ID: questionID},
		Message: "Explain why the correct answer fits this TOEIC question.",
	})
	if err != nil {
		return "", birdieHTTPError(err)
	}
	return reply.Answer, nil
}
