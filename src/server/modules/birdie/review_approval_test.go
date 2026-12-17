package birdie

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"

	"littlebird/server/modules/lessons/attempts"
)

func TestAutoApprovePublished(t *testing.T) {
	tests := []struct {
		name, appEnv, flag string
		rag, want, invalid bool
	}{
		{name: "staging opt in", appEnv: "staging", flag: "true", rag: true, want: true},
		{name: "staging default off", appEnv: "staging", rag: true},
		{name: "staging explicitly disabled", appEnv: "staging", flag: "false", rag: true},
		{name: "staging RAG disabled", appEnv: "staging", flag: "true"},
		{name: "staging invalid flag", appEnv: "staging", flag: "all", rag: true, invalid: true},
		{name: "production opt in", appEnv: "production", flag: "true", rag: true, want: true},
		{name: "production default off", appEnv: "production", rag: true},
		{name: "production explicitly disabled", appEnv: "production", flag: "false", rag: true},
		{name: "production RAG disabled", appEnv: "production", flag: "true"},
		{name: "production invalid flag", appEnv: "production", flag: "all", rag: true, invalid: true},
		{name: "development ignored", appEnv: "development", flag: "true", rag: true},
		{name: "unset env ignored", appEnv: "", flag: "true", rag: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := map[string]string{"APP_ENV": tt.appEnv, "BIRDIE_AUTO_APPROVE_PUBLISHED": tt.flag}
			got, err := autoApprovePublished(func(key string) string { return env[key] }, tt.rag)
			if got != tt.want || (err != nil) != tt.invalid {
				t.Fatalf("autoApprovePublished = %v, %v; want %v, invalid=%v", got, err, tt.want, tt.invalid)
			}
		})
	}
}

func TestApproveReviewQuestion(t *testing.T) {
	ref := attempts.VersionRef{ID: "question-id", Version: 2}
	manual := approvedVersions{questions: versionList("question-id@2")}
	tests := []struct {
		name, lessonID      string
		auto, exists, query bool
		approval            ReviewApproval
		dbErr, want         error
	}{
		{name: "manual approval", lessonID: "lesson-id", auto: true, approval: manual},
		{name: "automatic approval disabled", lessonID: "lesson-id", want: ErrInsufficientContext},
		{name: "non-lesson attempt", auto: true, want: ErrInsufficientContext},
		{name: "published lesson contains pinned version", lessonID: "lesson-id", auto: true, exists: true, query: true},
		{name: "pinned version no longer published", lessonID: "lesson-id", auto: true, query: true, want: ErrInsufficientContext},
		{name: "database failure", lessonID: "lesson-id", auto: true, query: true, dbErr: errors.New("database unavailable"), want: ErrPolicyUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := SubmittedReviewReader{Approval: tt.approval, autoApprovePublished: tt.auto}
			queried := false
			db := approvalQuery(func(_ context.Context, _ string, args ...any) pgx.Row {
				queried = true
				if len(args) != 3 || args[0] != tt.lessonID || args[1] != ref.ID || args[2] != ref.Version {
					t.Fatalf("query used unexpected lesson or question version: %v", args)
				}
				return approvalRow(func(dest ...any) error {
					*dest[0].(*bool) = tt.exists
					return tt.dbErr
				})
			})
			err := reader.approveReviewQuestion(t.Context(), db, tt.lessonID, ref)
			if !errors.Is(err, tt.want) || queried != tt.query {
				t.Fatalf("approval = %v, queried=%v; want %v, queried=%v", err, queried, tt.want, tt.query)
			}
		})
	}
}

func TestApproveReviewResource(t *testing.T) {
	ref := attempts.VersionRef{ID: "resource-id", Version: 2}
	manual := approvedVersions{resources: versionList("resource-id@2")}
	tests := []struct {
		name, lessonID               string
		auto, exists, query, wantOK  bool
		approval                     ReviewApproval
		dbErr, wantErr               error
	}{
		{name: "manual approval", lessonID: "lesson-id", auto: false, approval: manual, wantOK: true},
		{name: "automatic approval disabled", lessonID: "lesson-id", auto: false, wantOK: false},
		{name: "published lesson contains pinned resource version", lessonID: "lesson-id", auto: true, exists: true, query: true, wantOK: true},
		{name: "pinned resource version not published", lessonID: "lesson-id", auto: true, exists: false, query: true, wantOK: false},
		{name: "database failure", lessonID: "lesson-id", auto: true, query: true, dbErr: errors.New("database unavailable"), wantErr: ErrPolicyUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := SubmittedReviewReader{Approval: tt.approval, autoApprovePublished: tt.auto}
			queried := false
			db := approvalQuery(func(_ context.Context, _ string, args ...any) pgx.Row {
				queried = true
				if len(args) != 3 || args[0] != tt.lessonID || args[1] != ref.ID || args[2] != ref.Version {
					t.Fatalf("query used unexpected lesson or resource version: %v", args)
				}
				return approvalRow(func(dest ...any) error {
					*dest[0].(*bool) = tt.exists
					return tt.dbErr
				})
			})
			ok, err := reader.approveReviewResource(t.Context(), db, tt.lessonID, ref)
			if ok != tt.wantOK || !errors.Is(err, tt.wantErr) || queried != tt.query {
				t.Fatalf("resource approval = %v, %v (queried=%v); want %v, %v (queried=%v)", ok, err, queried, tt.wantOK, tt.wantErr, tt.query)
			}
		})
	}
}

type approvalQuery func(context.Context, string, ...any) pgx.Row

func (f approvalQuery) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	return f(ctx, sql, args...)
}

type approvalRow func(...any) error

func (f approvalRow) Scan(dest ...any) error { return f(dest...) }
