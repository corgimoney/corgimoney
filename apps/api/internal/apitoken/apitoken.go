// Package apitoken mints and hashes personal access tokens.
//
// A token is "corgi_pat_" followed by 32 random bytes, base64url
// encoded (43 chars). Only the SHA-256 hash (hex) is stored, so a
// database leak does not leak usable credentials, and bearer lookup is
// one indexed probe on the hash. A fast hash is correct here: the token
// itself carries 256 bits of entropy, unlike a human password.
package apitoken

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"
)

// Prefix identifies Corgi Money personal access tokens in an
// Authorization header (and in secret scanners).
const Prefix = "corgi_pat_"

// Generate returns a new plaintext token and the hash to store.
func Generate() (plaintext, hash string, err error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", "", err
	}
	plaintext = Prefix + base64.RawURLEncoding.EncodeToString(raw)
	return plaintext, Hash(plaintext), nil
}

// Hash returns the stored form of a plaintext token.
func Hash(plaintext string) string {
	sum := sha256.Sum256([]byte(plaintext))
	return hex.EncodeToString(sum[:])
}

// LooksLikeToken reports whether s has the token prefix and a plausible
// body, so auth can reject garbage before hitting the database.
func LooksLikeToken(s string) bool {
	if !strings.HasPrefix(s, Prefix) {
		return false
	}
	body := s[len(Prefix):]
	if len(body) < 32 || len(body) > 128 {
		return false
	}
	_, err := base64.RawURLEncoding.DecodeString(body)
	return err == nil
}
