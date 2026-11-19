// Package profile owns the initial profile persistence boundary used by registration.
// Profile editing, onboarding and diagnostics remain separate FG03 work.
package profile

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// Initialize joins the caller's user-creation transaction and never commits independently.
func Initialize(ctx context.Context, tx pgx.Tx, userID, displayName string) error {
	_, err := tx.Exec(ctx, `INSERT INTO profiles (user_id,display_name) VALUES ($1,$2)`, userID, displayName)
	return err
}
