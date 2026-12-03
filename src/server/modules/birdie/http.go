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
			if err := service.Policy.Check(r.Context(), actor); err != nil {
				writeBirdieError(w, r, err)
				return
			}
			httpx.WriteData(w, http.StatusOK, map[string]bool{"available": true})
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
			if err := service.Policy.Check(r.Context(), actor); err != nil {
				writeBirdieError(w, r, err)
				return
			}
			req, err := DecodeChatRequest(r.Body)
			if err != nil {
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
	status, code, message := http.StatusServiceUnavailable, "AI_UNAVAILABLE", "Birdie tạm thời không khả dụng."
	switch {
	case errors.Is(err, ErrInvalidRequest), errors.Is(err, ErrProhibitedData):
		status, code, message = http.StatusBadRequest, "INVALID_REQUEST", "Hãy kiểm tra yêu cầu và bỏ thông tin riêng tư."
	case errors.Is(err, ErrInvalidContext):
		status, code, message = http.StatusBadRequest, "INVALID_CONTEXT", "Yêu cầu không phù hợp với ngữ cảnh."
	case errors.Is(err, ErrContextDisabled):
		status, code, message = http.StatusUnprocessableEntity, "CONTEXT_NOT_ENABLED", "Chưa mở hỗ trợ ở ngữ cảnh này."
	case errors.Is(err, ErrInsufficientContext):
		status, code, message = http.StatusUnprocessableEntity, "INSUFFICIENT_CONTEXT", "Câu hỏi thiếu nội dung cần thiết để giải thích."
	case errors.Is(err, ErrAssessmentActive):
		status, code, message = http.StatusForbidden, "ASSESSMENT_ACTIVE", "Birdie tạm khóa khi bạn đang làm bài."
	case errors.Is(err, ErrContextNotFound):
		status, code, message = http.StatusNotFound, "CONTEXT_NOT_FOUND", "Không tìm thấy nội dung review khả dụng."
	case errors.Is(err, ErrRateLimited):
		status, code, message = http.StatusTooManyRequests, "RATE_LIMITED", "Đã chạm giới hạn Birdie. Vui lòng thử lại sau."
	case errors.Is(err, ErrPolicyUnavailable):
		code = "POLICY_UNAVAILABLE"
	}
	httpx.WriteError(w, r, httpx.NewError(status, code, message, nil))
}
