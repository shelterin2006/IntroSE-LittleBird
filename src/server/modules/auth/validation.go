// Package auth contains the authentication domain's input validation.
package auth

import (
	"errors"
	"net/mail"
	"strings"
	"unicode/utf8"
)

// RegisterInput is the untrusted public registration payload. Privileged fields are omitted.
type RegisterInput struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"displayName"`
}

var ErrInvalidRegistration = errors.New("registration input is invalid")

// NormalizeEmail trims surrounding whitespace and lowercases an email address.
func NormalizeEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || len(email) > 254 {
		return "", ErrInvalidRegistration
	}
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email || !strings.Contains(email, "@") {
		return "", ErrInvalidRegistration
	}
	return email, nil
}

// ValidateRegistration enforces FR-003 and validates the normalized email.
func ValidateRegistration(input RegisterInput) error {
	if _, err := NormalizeEmail(input.Email); err != nil {
		return ErrInvalidRegistration
	}
	if length := utf8.RuneCountInString(input.Password); length < 12 || length > 128 {
		return ErrInvalidRegistration
	}
	name := strings.TrimSpace(input.DisplayName)
	if length := utf8.RuneCountInString(name); length < 1 || length > 80 {
		return ErrInvalidRegistration
	}
	return nil
}
