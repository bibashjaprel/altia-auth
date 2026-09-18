package utils

import (
	"crypto/rand"
	"encoding/hex"
)

// GenerateRefreshToken returns a cryptographically random opaque token
// suitable for storing (hashed at rest is a further hardening step callers
// may add) and handing to clients as a refresh token.
func GenerateRefreshToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
