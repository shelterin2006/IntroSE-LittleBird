package auth

import (
	"context"
	"crypto/sha256"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"littlebird/server/shared/httpx"
)

type account struct {
	ID     string `json:"id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	Status string `json:"status"`
}

// RetentionPolicy returns an affirmative decision only when the account owner
// has established eligibility under the approved retention policy.
type RetentionPolicy func(context.Context, pgx.Tx, string) (bool, error)

type adminAccounts struct {
	retention RetentionPolicy
	pool      *pgxpool.Pool
	profile   ProfileInitializer
}

// RegisterAdminAccounts uses the application's admin and origin guards.
func RegisterAdminAccounts(r chi.Router, pool *pgxpool.Pool, profile ProfileInitializer, guard func(http.Handler) http.Handler, policies ...RetentionPolicy) {
	h := adminAccounts{pool: pool, profile: profile}
	if len(policies) > 0 {
		h.retention = policies[0]
	}
	r.Route("/api/v1/admin/users", func(r chi.Router) {
		r.Use(guard)
		r.Method(http.MethodGet, "/", adminAccountHandler(h.list))
		r.Method(http.MethodPost, "/", adminAccountHandler(h.create))
		r.Method(http.MethodPatch, "/{id}", adminAccountHandler(h.update))
		r.Method(http.MethodPost, "/{id}/revoke-sessions", adminAccountHandler(h.revoke))
		r.Method(http.MethodDelete, "/{id}", adminAccountHandler(h.remove))
	})
}

// Keep database diagnostics containing account data out of the shared request log.
func adminAccountHandler(handler httpx.HandlerFunc) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		err := handler(w, r)
		var safe *httpx.Error
		if err == nil || errors.As(err, &safe) {
			return err
		}
		return accountError(500, "INTERNAL_ERROR", "The account operation could not be completed.")
	}
}

func accountError(status int, code, message string) error {
	return httpx.NewError(status, code, message, nil)
}

func accountDBError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return accountError(404, "NOT_FOUND", "Account was not found.")
	}
	var dbErr *pgconn.PgError
	if errors.As(err, &dbErr) && dbErr.Code == "23505" {
		return accountError(409, "DUPLICATE_EMAIL", "An account already uses that email.")
	}
	return err
}

func (h adminAccounts) write(r *http.Request, fn func(context.Context, pgx.Tx) error) error {
	if h.pool == nil {
		return accountError(503, "SERVICE_UNAVAILABLE", "Accounts are temporarily unavailable.")
	}
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		return accountError(401, "UNAUTHENTICATED", "Sign in again.")
	}
	token, err := decodeSessionToken(cookie.Value)
	if err != nil {
		return accountError(401, "UNAUTHENTICATED", "Sign in again.")
	}
	digest := sha256.Sum256(token)
	ctx := r.Context()
	return pgx.BeginFunc(ctx, h.pool, func(tx pgx.Tx) error {
		// Serialize all account administration before rechecking the caller and counting active admins.
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(724198106001)"); err != nil {
			return err
		}
		var role string
		err := tx.QueryRow(ctx, `SELECT u.role FROM users u JOIN sessions s ON s.user_id=u.id
    WHERE s.token_hash=$1 AND s.revoked_at IS NULL AND s.expires_at>now() AND u.status='active'
    FOR SHARE OF u,s`, digest[:]).Scan(&role)
		if errors.Is(err, pgx.ErrNoRows) {
			return accountError(401, "UNAUTHENTICATED", "Sign in again.")
		}
		if err != nil {
			return err
		}
		if role != "admin" {
			return accountError(403, "FORBIDDEN", "Administrator access is required.")
		}
		return accountDBError(fn(ctx, tx))
	})
}

func accountPage(raw string, fallback, max int) (int, bool) {
	if raw == "" {
		return fallback, true
	}
	n, err := strconv.Atoi(raw)
	return n, err == nil && n >= 1 && n <= max
}

func (h adminAccounts) list(w http.ResponseWriter, r *http.Request) error {
	if h.pool == nil {
		return accountError(503, "SERVICE_UNAVAILABLE", "Accounts are temporarily unavailable.")
	}
	page, ok := accountPage(r.URL.Query().Get("page"), 1, 2147483647)
	size, sizeOK := accountPage(r.URL.Query().Get("pageSize"), 20, 100)
	if !ok || !sizeOK {
		return accountError(422, "VALIDATION_ERROR", "Invalid pagination.")
	}
	tx, err := h.pool.BeginTx(r.Context(), pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	var total int
	if err := tx.QueryRow(r.Context(), "SELECT count(*) FROM users").Scan(&total); err != nil {
		return err
	}
	rows, err := tx.Query(r.Context(), "SELECT id::text,email,role,status FROM users ORDER BY created_at,id LIMIT $1 OFFSET $2", size, int64(page-1)*int64(size))
	if err != nil {
		return err
	}
	defer rows.Close()
	items := []account{}
	for rows.Next() {
		var item account
		if err := rows.Scan(&item.ID, &item.Email, &item.Role, &item.Status); err != nil {
			return err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if err := tx.Commit(r.Context()); err != nil {
		return err
	}
	httpx.WriteList(w, items, httpx.Meta{Page: page, PageSize: size, Total: total})
	return nil
}

func validRole(role string) bool { return role == "admin" || role == "learner" }

func (h adminAccounts) create(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		return err
	}
	if !validRole(in.Role) || ValidateRegistration(RegisterInput{Email: in.Email, Password: in.Password, DisplayName: "Learner"}) != nil {
		return accountError(422, "VALIDATION_ERROR", "Invalid account details.")
	}
	email, _ := NormalizeEmail(in.Email)
	hash, err := HashPassword(in.Password)
	if err != nil {
		return err
	}
	var item account
	err = h.write(r, func(ctx context.Context, tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `INSERT INTO users (email,password_hash,role,status)
    VALUES ($1,$2,$3,'active') RETURNING id::text,email,role,status`, email, hash, in.Role).Scan(&item.ID, &item.Email, &item.Role, &item.Status); err != nil {
			return err
		}
		if in.Role == "learner" && h.profile != nil {
			return h.profile(ctx, tx, item.ID, "Learner")
		}
		return nil
	})
	if err != nil {
		return err
	}
	httpx.WriteData(w, http.StatusCreated, item)
	return nil
}

func getAccountID(r *http.Request) (pgtype.UUID, error) {
	var id pgtype.UUID
	if err := id.Scan(chi.URLParam(r, "id")); err != nil || !id.Valid {
		return id, accountError(404, "NOT_FOUND", "Account was not found.")
	}
	return id, nil
}

func lockAccount(ctx context.Context, tx pgx.Tx, id pgtype.UUID) (account, error) {
	var item account
	err := tx.QueryRow(ctx, "SELECT id::text,email,role,status FROM users WHERE id=$1 FOR UPDATE", id).Scan(&item.ID, &item.Email, &item.Role, &item.Status)
	return item, err
}

func revokeAccountSessions(ctx context.Context, tx pgx.Tx, id pgtype.UUID) error {
	_, err := tx.Exec(ctx, "UPDATE sessions SET revoked_at=now() WHERE user_id=$1 AND revoked_at IS NULL", id)
	return err
}

func losesAdmin(current account, role, status string) bool {
	return current.Role == "admin" && current.Status == "active" && (role != "admin" || status != "active")
}

func (h adminAccounts) update(w http.ResponseWriter, r *http.Request) error {
	id, err := getAccountID(r)
	if err != nil {
		return err
	}
	var in struct {
		Role   *string `json:"role"`
		Status *string `json:"status"`
	}
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		return err
	}
	if (in.Role == nil && in.Status == nil) || (in.Role != nil && !validRole(*in.Role)) || (in.Status != nil && *in.Status != "active" && *in.Status != "disabled") {
		return accountError(422, "VALIDATION_ERROR", "Invalid account change.")
	}
	var item account
	err = h.write(r, func(ctx context.Context, tx pgx.Tx) error {
		current, err := lockAccount(ctx, tx, id)
		if err != nil {
			return err
		}
		item = current
		if in.Role != nil {
			item.Role = *in.Role
		}
		if in.Status != nil {
			item.Status = *in.Status
		}
		if losesAdmin(current, item.Role, item.Status) {
			var admins int
			if err := tx.QueryRow(ctx, "SELECT count(*) FROM users WHERE role='admin' AND status='active'").Scan(&admins); err != nil {
				return err
			}
			if admins <= 1 {
				return accountError(409, "LAST_ADMIN", "At least one active administrator must remain.")
			}
		}
		if current.Role == item.Role && current.Status == item.Status {
			return nil
		}
		if _, err := tx.Exec(ctx, "UPDATE users SET role=$2,status=$3,updated_at=now() WHERE id=$1", id, item.Role, item.Status); err != nil {
			return err
		}
		if current.Role != item.Role || item.Status == "disabled" {
			return revokeAccountSessions(ctx, tx, id)
		}
		return nil
	})
	if err != nil {
		return err
	}
	httpx.WriteData(w, http.StatusOK, item)
	return nil
}

func (h adminAccounts) revoke(w http.ResponseWriter, r *http.Request) error {
	id, err := getAccountID(r)
	if err != nil {
		return err
	}
	if err := h.write(r, func(ctx context.Context, tx pgx.Tx) error {
		if _, err := lockAccount(ctx, tx, id); err != nil {
			return err
		}
		return revokeAccountSessions(ctx, tx, id)
	}); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func deletionRestricted() error {
	return accountError(409, "DELETION_RESTRICTED", "Retention or account dependencies prevent deletion. Disable the account or revoke its sessions.")
}

func (h adminAccounts) remove(w http.ResponseWriter, r *http.Request) error {
	id, err := getAccountID(r)
	if err != nil {
		return err
	}
	err = h.write(r, func(ctx context.Context, tx pgx.Tx) error {
		item, err := lockAccount(ctx, tx, id)
		if err != nil {
			return err
		}
		if h.retention == nil {
			return deletionRestricted()
		}
		allowed, err := h.retention(ctx, tx, item.ID)
		if err != nil || !allowed {
			return deletionRestricted()
		}
		var dependent bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM lessons WHERE created_by=$1)
     OR EXISTS(SELECT 1 FROM assessment_forms WHERE created_by=$1)
     OR EXISTS(SELECT 1 FROM practice_set_revisions WHERE created_by=$1 OR reviewed_by=$1)`, id).Scan(&dependent); err != nil || dependent {
			return deletionRestricted()
		}
		if item.Role == "admin" && item.Status == "active" {
			var active int
			if err := tx.QueryRow(ctx, "SELECT count(*) FROM users WHERE role='admin' AND status='active'").Scan(&active); err != nil {
				return err
			}
			if active <= 1 {
				return accountError(409, "LAST_ADMIN", "At least one active administrator must remain.")
			}
		}
		// Remove learner-owned personal data in FK-safe order before deleting the user row.
		cleanupStmts := []string{
			`DELETE FROM lesson_exp_awards WHERE owner_id=$1 OR attempt_id IN (SELECT id FROM lesson_attempts WHERE owner_id=$1)`,
			`DELETE FROM assessment_score_summaries WHERE attempt_id IN (SELECT id FROM lesson_attempts WHERE owner_id=$1)`,
			`DELETE FROM assessment_attempt_details WHERE attempt_id IN (SELECT id FROM lesson_attempts WHERE owner_id=$1)`,
			`DELETE FROM diagnostic_results WHERE attempt_id IN (SELECT id FROM lesson_attempts WHERE owner_id=$1)`,
			`DELETE FROM attempt_results WHERE attempt_id IN (SELECT id FROM lesson_attempts WHERE owner_id=$1)`,
			`DELETE FROM lesson_attempts WHERE owner_id=$1`,
			`DELETE FROM vocabulary_review_events WHERE user_id=$1`,
			`DELETE FROM learner_vocabulary WHERE user_id=$1`,
			`DELETE FROM profiles WHERE user_id=$1`,
		}
		for _, stmt := range cleanupStmts {
			if _, err := tx.Exec(ctx, stmt, id); err != nil {
				var dbErr *pgconn.PgError
				if errors.As(err, &dbErr) && (dbErr.Code == "23503" || dbErr.Code == "23001") {
					return deletionRestricted()
				}
				return err
			}
		}
		if _, err := tx.Exec(ctx, "DELETE FROM users WHERE id=$1", id); err != nil {
			var dbErr *pgconn.PgError
			if errors.As(err, &dbErr) && (dbErr.Code == "23503" || dbErr.Code == "23001") {
				return deletionRestricted()
			}
			return err
		}
		return nil
	})
	if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// RecheckAdminSession keeps the active administrator and session stable until
// a caller-owned transaction commits its privileged change.
func RecheckAdminSession(r *http.Request, tx pgx.Tx) error {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		return accountError(401, "UNAUTHENTICATED", "Sign in again.")
	}
	token, err := decodeSessionToken(cookie.Value)
	if err != nil {
		return accountError(401, "UNAUTHENTICATED", "Sign in again.")
	}
	digest := sha256.Sum256(token)
	var role string
	err = tx.QueryRow(r.Context(), `SELECT u.role FROM users u JOIN sessions s ON s.user_id=u.id
 WHERE s.token_hash=$1 AND s.revoked_at IS NULL AND s.expires_at>now() AND u.status='active'
 FOR SHARE OF u,s`, digest[:]).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		return accountError(401, "UNAUTHENTICATED", "Sign in again.")
	}
	if err != nil {
		return accountError(503, "SERVICE_UNAVAILABLE", "Authorization could not be verified.")
	}
	if role != "admin" {
		return accountError(403, "FORBIDDEN", "Administrator access is required.")
	}
	return nil
}
