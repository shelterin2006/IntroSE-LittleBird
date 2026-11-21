package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
)

// NewSessionToken returns a browser token and the SHA-256 digest persisted by the server.
func NewSessionToken() (string, []byte, error) {
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return "", nil, err
	}
	return base64.RawURLEncoding.EncodeToString(secret), sha256Bytes(secret), nil
}

func sha256Bytes(secret []byte) []byte {
	digest := sha256.Sum256(secret)
	return digest[:]
}
