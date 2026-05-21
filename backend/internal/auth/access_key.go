package auth

import (
	"crypto/rand"
	"encoding/hex"

	"golang.org/x/crypto/bcrypt"
)

// GenerateAccessKey returns a fresh 32-byte hex string prefixed with "sdk_"
// (SynchroDev key — easy to spot in logs/leaks). The plaintext is shown to
// the admin once; only the bcrypt hash is stored.
//
// Returned tuple: (plaintext, prefix, hash, err)
//   prefix is the first 6 chars after the "sdk_" tag — admin UI shows it
//   so a developer can identify their key without revealing the secret.
func GenerateAccessKey() (plaintext, prefix, hash string, err error) {
	buf := make([]byte, 32)
	if _, err = rand.Read(buf); err != nil {
		return "", "", "", err
	}
	plaintext = "sdk_" + hex.EncodeToString(buf)
	prefix = plaintext[:10] // "sdk_" + 6 hex chars

	h, err := bcrypt.GenerateFromPassword([]byte(plaintext), bcrypt.DefaultCost)
	if err != nil {
		return "", "", "", err
	}
	hash = string(h)
	return plaintext, prefix, hash, nil
}

// VerifyAccessKey checks the plaintext key against a stored hash.
func VerifyAccessKey(plaintext, hash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plaintext)) == nil
}
