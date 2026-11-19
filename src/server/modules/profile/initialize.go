// Package profile owns FG03 profile and onboarding persistence.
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
