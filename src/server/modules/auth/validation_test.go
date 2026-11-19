package auth

import (
	"encoding/base64"
	"testing"
)

func TestNormalizeEmail(t *testing.T) {
	got, err := NormalizeEmail("  Learner@Example.COM \t")
	if err != nil {
		t.Fatalf("NormalizeEmail() error = %v", err)
	}
	if got != "learner@example.com" {
		t.Fatalf("NormalizeEmail() = %q, want %q", got, "learner@example.com")
	}
}

func TestValidateRegistration(t *testing.T) {
	tests := []struct {
		name  string
		input RegisterInput
		valid bool
	}{
		{"valid input", RegisterInput{Email: "a@example.com", Password: "correct horse battery staple", DisplayName: "Learner"}, true},
		{"invalid email", RegisterInput{Email: "bad", Password: "correct horse battery staple", DisplayName: "Learner"}, false},
		{"short password", RegisterInput{Email: "a@example.com", Password: "short", DisplayName: "Learner"}, false},
		{"blank name", RegisterInput{Email: "a@example.com", Password: "correct horse battery staple", DisplayName: "  "}, false},
		{"overlong name", RegisterInput{Email: "a@example.com", Password: "correct horse battery staple", DisplayName: string(make([]byte, 81))}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidateRegistration(tt.input); (err == nil) != tt.valid {
				t.Fatalf("ValidateRegistration() error = %v, valid = %v; want valid %v", err, err == nil, tt.valid)
			}
		})
	}
}

func TestPasswordHashRoundTrip(t *testing.T) {
	hash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}
	if hash == "correct horse battery staple" || hash == "" {
		t.Fatal("HashPassword() did not return a protected password hash")
	}
	if !VerifyPassword(hash, "correct horse battery staple") {
		t.Fatal("VerifyPassword() rejected the correct password")
	}
	if VerifyPassword(hash, "wrong password") {
		t.Fatal("VerifyPassword() accepted an incorrect password")
	}
}

func TestSessionTokenIsOpaqueAndHasDigest(t *testing.T) {
	token, digest, err := NewSessionToken()
	if err != nil {
		t.Fatalf("NewSessionToken() error = %v", err)
	}
	if token == "" || len(digest) != 32 {
		t.Fatalf("token/digest lengths = %d/%d, want nonempty/32", len(token), len(digest))
	}
	if token == string(digest) {
		t.Fatal("raw session token equals its stored digest")
	}
	other, otherDigest, err := NewSessionToken()
	if err != nil {
		t.Fatal(err)
	}
	if token == other || string(digest) == string(otherDigest) {
		t.Fatal("session tokens must be independently random")
	}
}

func TestPasswordVerificationRejectsMalformedHashes(t *testing.T) {
	for _, hash := range []string{"", "plaintext", "$argon2id$v=19$m=0,t=0,p=0$x$x"} {
		if VerifyPassword(hash, "correct horse battery staple") {
			t.Fatalf("malformed hash accepted: %q", hash)
		}
	}
}

func TestSessionCookieRejectsNonCanonicalOrWrongLengthTokens(t *testing.T) {
	for _, token := range []string{"", "%%%", base64.RawURLEncoding.EncodeToString([]byte("short")), base64.RawURLEncoding.EncodeToString(make([]byte, 33)), base64.RawURLEncoding.EncodeToString(make([]byte, 32)) + "\n"} {
		if _, err := decodeSessionToken(token); err == nil {
			t.Fatalf("invalid session token accepted: %q", token)
		}
	}
}
