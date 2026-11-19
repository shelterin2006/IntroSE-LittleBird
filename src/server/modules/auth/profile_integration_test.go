package auth

import (
	"context"
	"testing"
	"time"

	"littlebird/server/modules/profile"
)

// Registration must persist its initial profile in the same transaction as the user.
func TestRegistrationCreatesInitialProfile(t *testing.T) {
	pool := authDatabase(t)
	router := NewHandler(pool, Config{SessionTTL: time.Hour}, profile.Initialize).Routes()
	res := authRequest(router, "POST", "/api/v1/auth/register", registrationBody)
	if res.Code != 201 {
		t.Fatalf("registration: %d %s", res.Code, res.Body.String())
	}
	var displayName, email string
	if err := pool.QueryRow(context.Background(), `SELECT p.display_name,u.email FROM profiles p JOIN users u ON p.user_id=u.id`).Scan(&displayName, &email); err != nil {
		t.Fatal(err)
	}
	if displayName != "Phúc" || email != "learner@example.com" {
		t.Fatalf("profile=%q email=%q", displayName, email)
	}
}
