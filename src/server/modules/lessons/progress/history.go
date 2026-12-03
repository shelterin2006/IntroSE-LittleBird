package progress

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"littlebird/server/shared/auth"
	"littlebird/server/shared/httpx"
)

type HistoryEntry struct {
	AttemptID      string    `json:"attemptId"`
	LessonID       string    `json:"lessonId"`
	ContentVersion int       `json:"contentVersion"`
	SubmittedAt    time.Time `json:"submittedAt"`
	CorrectCount   int       `json:"correctCount"`
	TotalCount     int       `json:"totalCount"`
	ExpAwarded     int       `json:"expAwarded"`
}

type HistoryCursor struct {
	SubmittedAt time.Time
	AttemptID   string
}

type HistoryPage struct {
	Items      []HistoryEntry `json:"items"`
	NextCursor *string        `json:"nextCursor"`
}

var cursorUUID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func (h *Handler) history(w http.ResponseWriter, r *http.Request) error {
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return invalidHistoryQuery()
	}
	limit := 20
	if values, ok := query["limit"]; ok {
		limit, err = strconv.Atoi(values[0])
		if len(values) != 1 || err != nil || limit < 1 || limit > 100 {
			return invalidHistoryQuery()
		}
	}
	var cursor *HistoryCursor
	if values, ok := query["cursor"]; ok {
		if len(values) != 1 || len(values[0]) > 96 {
			return invalidHistoryQuery()
		}
		raw, err := base64.RawURLEncoding.Strict().DecodeString(values[0])
		if err != nil {
			return invalidHistoryQuery()
		}
		timestamp, id, found := strings.Cut(string(raw), "/")
		at, err := time.Parse(time.RFC3339Nano, timestamp)
		if !found || err != nil || at.UTC().Format(time.RFC3339Nano) != timestamp || !cursorUUID.MatchString(id) {
			return invalidHistoryQuery()
		}
		cursor = &HistoryCursor{SubmittedAt: at, AttemptID: id}
	}
	principal, _ := auth.FromContext(r.Context())
	items, err := h.reader.LessonHistory(r.Context(), principal.UserID, cursor, limit+1)
	if err != nil {
		return err
	}
	page := HistoryPage{Items: items}
	if len(items) > limit {
		last := items[limit-1]
		token := base64.RawURLEncoding.EncodeToString([]byte(last.SubmittedAt.Format(time.RFC3339Nano) + "/" + last.AttemptID))
		page.NextCursor = &token
		page.Items = items[:limit]
	}
	if page.Items == nil {
		page.Items = []HistoryEntry{}
	}
	httpx.WriteData(w, http.StatusOK, page)
	return nil
}

func invalidHistoryQuery() error {
	return httpx.NewError(http.StatusBadRequest, "INVALID_HISTORY_QUERY", "Provide a valid history cursor and a limit from 1 to 100.", nil)
}

type HistoryReader interface {
	LessonHistory(ctx context.Context, ownerID string, cursor *HistoryCursor, limit int) ([]HistoryEntry, error)
}
